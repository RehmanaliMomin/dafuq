// Package capture obtains the output of the command being fixed, preferring
// sources that never re-execute it:
//
//  1. explicit output (agent mode / --output)
//  2. instant-mode log: the shell integration tees each command's stderr
//  3. tmux scrollback (tmux capture-pane), when running inside tmux
//  4. re-running the command — only if it is not on the destructive denylist,
//     did not already succeed, and with a timeout + stdin closed.
package capture

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/RehmanaliMomin/dafuq/internal/config"
	"github.com/RehmanaliMomin/dafuq/internal/safety"
	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// MaxOutput caps captured output (bytes).
const MaxOutput = 256 << 10

// Source names where output came from.
type Source string

const (
	SourceExplicit Source = "explicit"
	SourceInstant  Source = "instant-log"
	SourceTmux     Source = "tmux"
	SourceRerun    Source = "rerun"
	SourceNone     Source = "none"
)

// Result is the captured output plus provenance.
type Result struct {
	Output string
	Known  bool
	Source Source
	// Skipped explains why the command was not re-run, if it wasn't.
	Skipped string
}

// Request describes the command whose output we want.
type Request struct {
	Script   string // as typed
	Expanded string // aliases expanded
	// ExitStatus of the command as reported by the shell; -1 if unknown.
	ExitStatus int
	Alias      string
	Settings   *config.Settings
	Debugf     func(format string, a ...any)
}

func (r Request) debugf(format string, a ...any) {
	if r.Debugf != nil {
		r.Debugf(format, a...)
	}
}

// Get runs the capture pipeline.
func Get(req Request) Result {
	if out, ok := fromInstantLog(req); ok {
		return Result{Output: out, Known: true, Source: SourceInstant}
	}
	if req.Settings.TmuxCapture {
		if out, ok := fromTmux(req); ok {
			return Result{Output: out, Known: true, Source: SourceTmux}
		}
	}
	return rerun(req)
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*\x07|\r`)

// StripANSI removes terminal escape sequences.
func StripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

func capOutput(s string) string {
	if len(s) > MaxOutput {
		return s[len(s)-MaxOutput:]
	}
	return s
}

// fromInstantLog reads the stderr log written by the instant-mode shell hook.
// The hook records the command line next to the log, so a stale log from a
// different command is never used.
func fromInstantLog(req Request) (string, bool) {
	log := os.Getenv("DAFUQ_OUTPUT_LOG")
	if log == "" {
		return "", false
	}
	cmdLine, err := os.ReadFile(log + ".cmd")
	if err != nil {
		req.debugf("instant log: %v", err)
		return "", false
	}
	if strings.TrimSpace(string(cmdLine)) != strings.TrimSpace(req.Script) {
		req.debugf("instant log is for %q, not %q", cmdLine, req.Script)
		return "", false
	}
	data, err := os.ReadFile(log)
	if err != nil {
		return "", false
	}
	out := StripANSI(string(data))
	if strings.TrimSpace(out) == "" {
		// The command wrote nothing to stderr; its error (if any) went to
		// stdout, which instant mode deliberately leaves alone.
		req.debugf("instant log empty")
		return "", false
	}
	return capOutput(out), true
}

// fromTmux slices the pane scrollback between the last echo of the command
// and the prompt where dafuq was invoked.
func fromTmux(req Request) (string, bool) {
	if os.Getenv("TMUX") == "" {
		return "", false
	}
	tmux, err := exec.LookPath("tmux")
	if err != nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	args := []string{"capture-pane", "-p", "-J", "-S", "-500"}
	if pane := os.Getenv("TMUX_PANE"); pane != "" {
		args = append(args, "-t", pane)
	}
	raw, err := exec.CommandContext(ctx, tmux, args...).Output()
	if err != nil {
		req.debugf("tmux capture-pane: %v", err)
		return "", false
	}
	out, ok := SliceScrollback(string(raw), req.Script, req.Alias)
	if ok {
		req.debugf("output from tmux scrollback (%d bytes)", len(out))
	}
	return out, ok
}

// SliceScrollback finds the output of script in terminal scrollback text.
// It looks for the most recent line ending with the script (the prompt line
// where it was typed) that precedes the line where alias was typed.
func SliceScrollback(screen, script, alias string) (string, bool) {
	lines := strings.Split(strings.TrimRight(StripANSI(screen), "\n "), "\n")
	script = strings.TrimSpace(script)
	if script == "" || len(lines) < 2 {
		return "", false
	}
	end := len(lines)
	// The invocation line(s) of the alias sit at the bottom.
	for i := len(lines) - 1; i >= 0 && i >= len(lines)-3; i-- {
		t := strings.TrimSpace(lines[i])
		if alias != "" && (strings.HasSuffix(t, alias) || strings.Contains(t, alias+" ")) {
			end = i
			break
		}
	}
	for i := end - 1; i >= 0; i-- {
		if strings.HasSuffix(strings.TrimRight(lines[i], " "), script) {
			out := strings.Join(lines[i+1:end], "\n")
			if strings.TrimSpace(out) == "" {
				return "", false
			}
			return capOutput(out), true
		}
	}
	return "", false
}

// ErrNotRerun is returned when policy forbids re-running.
var ErrNotRerun = errors.New("not re-run")

// RerunDecision applies the re-run policy and explains it.
func RerunDecision(req Request) (bool, string) {
	switch req.Settings.Rerun {
	case "never":
		return false, "rerun = never"
	case "always":
		return true, ""
	}
	if v := safety.Check(req.Expanded, req.Settings.RerunDeny...); v.Destructive {
		return false, "looks destructive (" + v.Reason + ")"
	}
	if v := safety.Check(req.Script, req.Settings.RerunDeny...); v.Destructive {
		return false, "looks destructive (" + v.Reason + ")"
	}
	if req.ExitStatus == 0 {
		return false, "it already succeeded (exit 0); re-running would repeat its effects"
	}
	return true, ""
}

func rerun(req Request) Result {
	ok, why := RerunDecision(req)
	if !ok {
		req.debugf("not re-running %q: %s", req.Script, why)
		return Result{Source: SourceNone, Skipped: why}
	}
	parts := shells.SplitCommand(req.Expanded)
	first := ""
	if len(parts) > 0 {
		first = parts[0]
	}
	timeout := req.Settings.WaitFor(first)
	out, err := Run(req.Expanded, timeout, req.Settings.Env)
	if err != nil {
		req.debugf("re-run of %q: %v", req.Expanded, err)
		return Result{Source: SourceNone, Skipped: err.Error()}
	}
	return Result{Output: out, Known: true, Source: SourceRerun}
}

// Run executes script via /bin/sh with stdin closed, stdout+stderr merged,
// the given extra env, in its own process group that is killed on timeout.
func Run(script string, timeout time.Duration, env map[string]string) (string, error) {
	cmd := exec.Command("/bin/sh", "-c", script)
	var buf bytes.Buffer
	cmd.Stdout = &limitedWriter{w: &buf, n: MaxOutput}
	cmd.Stderr = cmd.Stdout
	cmd.Stdin = nil // /dev/null
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done: // a non-zero exit is expected: we want the error output
		_ = err
		return buf.String(), nil
	case <-time.After(timeout):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done //nolint:errcheck // the process was killed; its error is irrelevant
		return "", fmt.Errorf("timed out after %s", timeout)
	}
}

type limitedWriter struct {
	w *bytes.Buffer
	n int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if room := l.n - l.w.Len(); room > 0 {
		if len(p) > room {
			l.w.Write(p[:room])
		} else {
			l.w.Write(p)
		}
	}
	return len(p), nil
}

// Tee copies stdin to stdout and the first MaxOutput bytes to file. It is
// the `dafuq _tee` helper used by instant mode, so a command producing
// gigabytes of stderr cannot fill the disk.
func Tee(file string, in *os.File, out *os.File) error {
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		f = nil
	}
	written := 0
	buf := make([]byte, 32<<10)
	for {
		n, rerr := in.Read(buf)
		if n > 0 {
			_, _ = out.Write(buf[:n])
			if f != nil && written < MaxOutput {
				m := min(n, MaxOutput-written)
				_, _ = f.Write(buf[:m])
				written += m
			}
		}
		if rerr != nil {
			break
		}
	}
	if f != nil {
		return f.Close()
	}
	return nil
}
