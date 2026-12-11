package capture

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RehmanaliMomin/dafuq/internal/config"
)

func TestSliceScrollback(t *testing.T) {
	screen := "~/src % ls\nfoo bar\n~/src % git psuh\ngit: 'psuh' is not a git command. See 'git --help'.\n\nThe most similar command is\n\tpush\n~/src % fuck\n"
	out, ok := SliceScrollback(screen, "git psuh", "fuck")
	if !ok || !strings.Contains(out, "is not a git command") || strings.Contains(out, "foo bar") || strings.Contains(out, "fuck") {
		t.Fatalf("got %q %v", out, ok)
	}
	if _, ok := SliceScrollback("~ % ls\nx\n~ % fuck\n", "git psuh", "fuck"); ok {
		t.Fatal("matched a command that is not on screen")
	}
}

func TestRerunDecision(t *testing.T) {
	s := config.Defaults()
	cases := []struct {
		script string
		exit   int
		rerun  string
		want   bool
	}{
		{"git psuh", 1, "safe", true},
		{"git psuh", -1, "safe", true},
		{"git push --force", 1, "safe", false},
		{"rm -rf x", 1, "safe", false},
		{"ls", 0, "safe", false},
		{"git psuh", 1, "never", false},
		{"rm x", 1, "always", true},
	}
	for _, c := range cases {
		s.Rerun = c.rerun
		got, why := RerunDecision(Request{Script: c.script, Expanded: c.script, ExitStatus: c.exit, Settings: s})
		if got != c.want {
			t.Errorf("%q exit=%d rerun=%s: got %v (%s)", c.script, c.exit, c.rerun, got, why)
		}
	}
}

func TestRunTimeoutKillsProcessGroup(t *testing.T) {
	start := time.Now()
	_, err := Run("sleep 5; echo done", 200*time.Millisecond, nil)
	if err == nil || time.Since(start) > 3*time.Second {
		t.Fatalf("expected timeout, err=%v after %s", err, time.Since(start))
	}
	out, err := Run("echo out; echo err >&2; exit 3", time.Second, map[string]string{"LC_ALL": "C"})
	if err != nil || !strings.Contains(out, "out") || !strings.Contains(out, "err") {
		t.Fatalf("got %q %v", out, err)
	}
}

func TestInstantLog(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "x.log")
	t.Setenv("DAFUQ_OUTPUT_LOG", log)
	os.WriteFile(log+".cmd", []byte("git psuh"), 0o600)
	os.WriteFile(log, []byte("\x1b[31mgit: 'psuh' is not a git command\x1b[0m\n"), 0o600)
	s := config.Defaults()
	s.Rerun = "never"
	r := Get(Request{Script: "git psuh", Expanded: "git psuh", ExitStatus: 1, Settings: s})
	if r.Source != SourceInstant || r.Output != "git: 'psuh' is not a git command\n" {
		t.Fatalf("got %+v", r)
	}
	// stale log for another command is ignored
	r = Get(Request{Script: "ls -z", Expanded: "ls -z", ExitStatus: 1, Settings: s})
	if r.Known {
		t.Fatalf("used stale log: %+v", r)
	}
}

func TestTeeCaps(t *testing.T) {
	dir := t.TempDir()
	in, _ := os.Create(filepath.Join(dir, "in"))
	in.Write([]byte(strings.Repeat("x", MaxOutput+1000)))
	in.Seek(0, 0)
	out, _ := os.Create(filepath.Join(dir, "out"))
	if err := Tee(filepath.Join(dir, "log"), in, out); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(filepath.Join(dir, "log"))
	ost, _ := os.Stat(filepath.Join(dir, "out"))
	if st.Size() != MaxOutput || ost.Size() != MaxOutput+1000 {
		t.Fatalf("log=%d out=%d", st.Size(), ost.Size())
	}
}
