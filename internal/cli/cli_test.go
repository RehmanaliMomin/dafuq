package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolate(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("DAFUQ_AI", "false")
	t.Setenv("DAFUQ_SHELL", "zsh")
	t.Setenv("PATH", "/usr/bin:/bin")
}

func run(t *testing.T, stdin string, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Main(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func TestSuggestJSON(t *testing.T) {
	isolate(t)
	code, out, _ := run(t, "", "suggest", "--json", "--command", "git push",
		"--output", "fatal: The current branch feat has no upstream branch.\nTo push the current branch and set the remote as upstream, use\n\n    git push --set-upstream origin feat\n")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var res SuggestResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Candidates[0].Command != "git push --set-upstream origin feat" || res.Candidates[0].Rank != 1 || res.Candidates[0].Rule != "git_push" {
		t.Fatalf("%+v", res)
	}
}

func TestSuggestFlagsDestructive(t *testing.T) {
	isolate(t)
	t.Setenv("DAFUQ_RULES", "DEFAULT_RULES:git_push_force")
	_, out, _ := run(t, "", "suggest", "--json", "--command", "git push", "--output",
		"! [rejected]        master -> master (non-fast-forward)\nerror: failed to push some refs to 'origin'\nhint: Updates were rejected because the tip of your current branch is behind\n")
	if !strings.Contains(out, `"destructive"`) {
		t.Fatalf("force push not flagged destructive: %s", out)
	}
}

func TestSuggestStdinAndNoMatch(t *testing.T) {
	isolate(t)
	code, out, _ := run(t, "ls: invalid\n", "suggest", "--command", "true", "--output", "-")
	if code != 1 || out != "" {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestMCP(t *testing.T) {
	isolate(t)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"suggest_fix","arguments":{"command":"git psuh","output":"git: 'psuh' is not a git command. See 'git --help'.\n\nThe most similar command is\n\tpush"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"nope"}`,
	}, "\n")
	code, out, _ := run(t, in, "mcp")
	if code != 0 {
		t.Fatal(code)
	}
	sc := bufio.NewScanner(strings.NewReader(out))
	var resps []map[string]any
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		resps = append(resps, m)
	}
	if len(resps) != 4 {
		t.Fatalf("want 4 responses (notification has none), got %d: %s", len(resps), out)
	}
	if !strings.Contains(out, `"protocolVersion":"2025-06-18"`) || !strings.Contains(out, `"suggest_fix"`) {
		t.Fatal(out)
	}
	if !strings.Contains(out, `git push`) || resps[3]["error"] == nil {
		t.Fatal(out)
	}
}

func TestAliasPerShell(t *testing.T) {
	isolate(t)
	for shell, want := range map[string]string{
		"zsh": "print -s", "bash": "history -s", "fish": "function oops", "tcsh": "alias oops", "powershell": "function oops", "nu": "def --env oops",
	} {
		_, out, _ := run(t, "", "alias", "oops", "--shell", shell)
		if !strings.Contains(out, want) || !strings.Contains(out, "dafuq") {
			t.Errorf("%s alias missing %q:\n%s", shell, want, out)
		}
	}
	_, out, _ := run(t, "", "alias", "--instant", "--shell", "zsh")
	if !strings.Contains(out, "add-zsh-hook preexec") || !strings.Contains(out, "fuck()") {
		t.Errorf("instant alias:\n%s", out)
	}
}

func TestRawCommandFromHistory(t *testing.T) {
	isolate(t)
	t.Setenv("DAFUQ_HISTORY", "git status\ngit psuh\nfuck")
	if got := rawCommand("", nil, "fuck"); got != "git psuh" {
		t.Fatalf("got %q", got)
	}
	if got := rawCommand("ls -z", nil, "fuck"); got != "ls -z" {
		t.Fatal(got)
	}
}

func TestConfigInit(t *testing.T) {
	isolate(t)
	if code, _, _ := run(t, "", "config", "init"); code != 0 {
		t.Fatal(code)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "dafuq", "config.toml")); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := run(t, "", "config", "show"); code != 0 {
		t.Fatal(code)
	}
}
