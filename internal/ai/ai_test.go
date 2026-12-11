package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/RehmanaliMomin/dafuq/internal/config"
)

// fakeJWT is assembled at runtime so secret scanners don't flag the fixture.
var fakeJWT = strings.Join([]string{"eyJhbGciOiJub25lIn0", "eyJzdWIiOiJ0ZXN0LWZpeHR1cmUifQ", "bm90LWEtcmVhbC1zaWduYXR1cmU"}, ".")

func TestRedact(t *testing.T) {
	in := strings.Join([]string{
		"curl -H 'Authorization: Bearer abcdefghijklmnopqrstuvwxyz123456' https://user:hunter2@example.com",
		"export ANTHROPIC_API_KEY=sk-ant-api03-AAAAAAAAAAAAAAAAAAAAAAAA",
		"OPENAI sk-proj-abcdefghijklmnopqrstuvwxyz0123",
		"aws AKIAIOSFODNN7EXAMPLE",
		"token ghp_abcdefghijklmnopqrstuvwxyz0123456789",
		"mysql -u root -psecretpw db",
		"--password=letmein --api-key xyz123",
		"DB_PASSWORD=swordfish",
		"jwt " + fakeJWT,
		"-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXktdjEAAAAA\n-----END OPENSSH PRIVATE KEY-----",
	}, "\n")
	out := Redact(in)
	for _, secret := range []string{"abcdefghijklmnopqrstuvwxyz123456", "hunter2", "sk-ant-api03", "sk-proj-abc",
		"AKIAIOSFODNN7EXAMPLE", "ghp_abc", "secretpw", "letmein", "xyz123", "swordfish", fakeJWT, "b3BlbnNzaC1rZXktdjEAAAAA"} {
		if strings.Contains(out, secret) {
			t.Errorf("secret %q survived redaction:\n%s", secret, out)
		}
	}
	if !strings.Contains(out, "git") && !strings.Contains(out, "curl") {
		t.Error("over-redacted")
	}
	if Redact("git push origin main") != "git push origin main" {
		t.Error("benign command changed")
	}
}

func TestParseCommands(t *testing.T) {
	cases := map[string][]string{
		`{"commands": ["git push", "git pull"]}`: {"git push", "git pull"},
		"Sure!\n```bash\ngit push\n```":          {"git push"},
		`here: {"command": "ls -la"}`:            {"ls -la"},
		"$ docker ps -a":                         {"docker ps -a"},
		`{"commands": []}`:                       nil,
	}
	for in, want := range cases {
		got := ParseCommands(in)
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("%q: got %q want %q", in, got, want)
		}
	}
}

func TestOllamaMock(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			io.WriteString(w, `{"models":[{"name":"nomic-embed-text:latest","size":1},{"name":"big:70b","size":40000000000},{"name":"llama3.2:1b","size":1300000000}]}`)
		case "/api/chat":
			b, _ := io.ReadAll(r.Body)
			gotBody = string(b)
			io.WriteString(w, `{"message":{"role":"assistant","content":"{\"commands\":[\"git push\",\"rm -rf /\"]}"}}`)
		}
	}))
	defer srv.Close()
	p, err := Select(context.Background(), config.AI{Enabled: true, Provider: "ollama", OllamaURL: srv.URL, Timeout: 2})
	if err != nil {
		t.Fatal(err)
	}
	if p.Name() != "ollama/llama3.2:1b" {
		t.Fatalf("model auto-pick: %s", p.Name())
	}
	sugg, err := Suggest(context.Background(), p, Request{Script: "git psuh --token=supersecretvalue", Output: "error", ExitStatus: 1, Shell: "zsh"}, 100)
	if err != nil || len(sugg) != 2 || sugg[0].Command != "git push" {
		t.Fatalf("%v %v", sugg, err)
	}
	if strings.Contains(gotBody, "supersecretvalue") {
		t.Fatal("secret sent to provider")
	}
	var req map[string]any
	json.Unmarshal([]byte(gotBody), &req)
	if req["model"] != "llama3.2:1b" || req["stream"] != false {
		t.Fatalf("bad request %v", req)
	}
}

func TestOllamaUnavailableIsFast(t *testing.T) {
	start := time.Now()
	_, err := Select(context.Background(), config.AI{Enabled: true, Provider: "ollama", OllamaURL: "http://127.0.0.1:1", Timeout: 5})
	if !errors.Is(err, ErrUnavailable) || time.Since(start) > time.Second {
		t.Fatalf("err=%v took %s", err, time.Since(start))
	}
}

func TestCloudNeverAutoSelected(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test")
	t.Setenv("OPENAI_API_KEY", "sk-test")
	// With keys present but the default provider, only ollama is ever tried.
	p, err := Select(context.Background(), config.AI{Enabled: true, Provider: "", OllamaURL: "http://127.0.0.1:1", Timeout: 1})
	if err == nil || p != nil {
		t.Fatalf("expected no provider, got %v", p)
	}
	t.Setenv("ANTHROPIC_API_KEY", "")
	if _, err := Select(context.Background(), config.AI{Enabled: true, Provider: "anthropic"}); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("anthropic without key: %v", err)
	}
	if _, err := Select(context.Background(), config.AI{Enabled: false, Provider: "anthropic"}); !errors.Is(err, ErrDisabled) {
		t.Fatal("disabled")
	}
}

func TestAnthropicMock(t *testing.T) {
	var hdr http.Header
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hdr = r.Header.Clone()
		json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5","stop_reason":"end_turn",
"content":[{"type":"text","text":"{\"commands\":[\"git push --set-upstream origin main\"]}"}],
"usage":{"input_tokens":10,"output_tokens":5}}`)
	}))
	defer srv.Close()
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test-key")
	p, err := Select(context.Background(), config.AI{Enabled: true, Provider: "anthropic", BaseURL: srv.URL, Timeout: 2})
	if err != nil {
		t.Fatal(err)
	}
	sugg, err := Suggest(context.Background(), p, Request{Script: "git push", Output: "no upstream", ExitStatus: 1}, 100)
	if err != nil || len(sugg) != 1 {
		t.Fatalf("%v %v", sugg, err)
	}
	if (hdr.Get("X-Api-Key") != "sk-ant-test-key" && hdr.Get("Authorization") != "Bearer sk-ant-test-key") || hdr.Get("Anthropic-Version") == "" {
		t.Fatalf("headers %v", hdr)
	}
	if body["model"] != "claude-haiku-5-5" {
		t.Fatalf("model %v", body["model"])
	}
}

func TestOpenAIMock(t *testing.T) {
	var auth string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path != "/v1/responses" {
			w.WriteHeader(404)
			return
		}
		io.WriteString(w, `{"output":[{"type":"reasoning"},{"type":"message","role":"assistant","content":[{"type":"output_text","text":"{\"commands\":[\"ls -la\"]}"}]}]}`)
	}))
	defer srv.Close()
	t.Setenv("OPENAI_API_KEY", "sk-test-openai")
	p, err := Select(context.Background(), config.AI{Enabled: true, Provider: "openai", BaseURL: srv.URL, Timeout: 2})
	if err != nil {
		t.Fatal(err)
	}
	sugg, err := Suggest(context.Background(), p, Request{Script: "ls -z", Output: "invalid option", ExitStatus: 2}, 100)
	if err != nil || len(sugg) != 1 || sugg[0].Command != "ls -la" {
		t.Fatalf("%v %v", sugg, err)
	}
	if auth != "Bearer sk-test-openai" || body["model"] != DefaultOpenAIModel || body["store"] != false {
		t.Fatalf("auth=%q body=%v", auth, body)
	}
}

func TestTimeoutAndHTTPErrors(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
	}))
	defer slow.Close()
	t.Setenv("OPENAI_API_KEY", "k")
	p, _ := Select(context.Background(), config.AI{Enabled: true, Provider: "openai", BaseURL: slow.URL, Timeout: 0.2})
	start := time.Now()
	if _, err := Suggest(context.Background(), p, Request{Script: "x"}, 10); err == nil || time.Since(start) > 1500*time.Millisecond {
		t.Fatalf("expected fast timeout, err=%v", err)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer bad.Close()
	p, _ = Select(context.Background(), config.AI{Enabled: true, Provider: "openai", BaseURL: bad.URL, Timeout: 1})
	if _, err := Suggest(context.Background(), p, Request{Script: "x"}, 10); err == nil {
		t.Fatal("expected error on HTTP 500")
	}
}
