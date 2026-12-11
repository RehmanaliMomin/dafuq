package rules

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// System is every way a rule touches the world outside the Command. Rules
// must go through Sys (never os/exec directly) so tests can fake it, the
// same way thefuck's tests mock.patch `which`, `Popen`, `os.path.isfile`...
type System struct {
	// Which returns the path of an executable on PATH, or "".
	Which func(name string) string
	// AllExecutables lists executables on PATH plus shell aliases
	// (thefuck's get_all_executables).
	AllExecutables func() []string
	// HistoryWithoutCurrent is thefuck's get_valid_history_without_current.
	HistoryWithoutCurrent func(c *Command) []string
	// Run runs an *informational* helper command (e.g. `git branch -a`,
	// `npm run-script`) with a short timeout and returns stdout and stderr.
	Run    func(name string, args ...string) (stdout, stderr string, err error)
	IsFile func(path string) bool
	IsDir  func(path string) bool
	Exists func(path string) bool
	// Access reports os.access(path, X_OK) style checks; mode uses unix.*_OK.
	Access  func(path string, mode uint32) bool
	ListDir func(path string) ([]string, error)
	Getwd   func() (string, error)
	Getenv  func(key string) string
	// ExpandUser expands a leading ~ like os.path.expanduser.
	ExpandUser func(path string) string
	GOOS       string
	// NumCloseMatches is thefuck's settings.num_close_matches.
	NumCloseMatches int
	// ExcludedSearchPathPrefixes is thefuck's excluded_search_path_prefixes.
	ExcludedSearchPathPrefixes []string
	// HistoryLimit keeps only the last N history lines (0 = all).
	HistoryLimit int
	// Alias is the name the user invokes dafuq with (thefuck's TF_ALIAS).
	Alias string
	// Settings holds free-form rule settings (thefuck's default_settings).
	Settings map[string]string
}

// Sys is the live system used by rules.
var Sys = DefaultSystem()

// RunTimeout bounds every helper command a rule runs.
var RunTimeout = 3 * time.Second

// DefaultSystem returns a System backed by the real OS.
func DefaultSystem() *System {
	s := &System{
		Which: func(name string) string {
			p, err := exec.LookPath(name)
			if err != nil {
				return ""
			}
			return p
		},
		Run:    runHelper,
		IsFile: func(p string) bool { st, err := os.Stat(p); return err == nil && st.Mode().IsRegular() },
		IsDir:  func(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() },
		Exists: func(p string) bool { _, err := os.Stat(p); return err == nil },
		Access: func(p string, mode uint32) bool { return unix.Access(p, mode) == nil },
		ListDir: func(p string) ([]string, error) {
			ents, err := os.ReadDir(p)
			if err != nil {
				return nil, err
			}
			out := make([]string, len(ents))
			for i, e := range ents {
				out[i] = e.Name()
			}
			return out, nil
		},
		Getwd:           os.Getwd,
		Getenv:          os.Getenv,
		ExpandUser:      expandUser,
		GOOS:            runtime.GOOS,
		NumCloseMatches: 3,
		Alias:           "fuck",
		Settings:        map[string]string{},
	}
	s.AllExecutables = s.defaultAllExecutables
	s.HistoryWithoutCurrent = s.defaultHistoryWithoutCurrent
	return s
}

func expandUser(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[1:])
		}
	}
	return p
}

func runHelper(name string, args ...string) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), RunTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	cmd.Stdin = nil
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	err := cmd.Run()
	return out.String(), errb.String(), err
}

var (
	execOnce sync.Once
	execList []string
)

func (s *System) defaultAllExecutables() []string {
	execOnce.Do(func() {
		entry := map[string]bool{"dafuq": true, "thefuck": true, s.Alias: true}
		for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
			if !s.includePath(dir) {
				continue
			}
			ents, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, e := range ents {
				if e.IsDir() || entry[e.Name()] {
					continue
				}
				execList = append(execList, e.Name())
			}
		}
		for name := range shells.Current.Aliases() {
			if name != s.Alias {
				execList = append(execList, name)
			}
		}
	})
	return execList
}

func (s *System) includePath(p string) bool {
	for _, x := range s.ExcludedSearchPathPrefixes {
		if strings.HasPrefix(p, x) {
			return false
		}
	}
	return true
}

// history returns shell history lines (oldest first), honouring HistoryLimit.
func (s *System) history() []string {
	file := shells.Current.HistoryFile()
	if file == "" {
		return nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	lines := strings.Split(string(data), "\n")
	if s.HistoryLimit > 0 && len(lines) > s.HistoryLimit {
		lines = lines[len(lines)-s.HistoryLimit:]
	}
	var out []string
	for _, l := range lines {
		if p := strings.TrimSpace(shells.Current.ScriptFromHistory(l)); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (s *System) defaultHistoryWithoutCurrent(c *Command) []string {
	history := s.history()
	alias := s.Alias
	execs := map[string]bool{}
	for _, e := range s.AllExecutables() {
		execs[e] = true
	}
	for _, b := range shells.Current.BuiltinCommands() {
		execs[b] = true
	}
	// thefuck's _not_corrected: drop lines that were immediately followed by
	// the alias (they were the broken commands).
	var notCorrected []string
	prev := ""
	hasPrev := false
	for _, line := range history {
		if hasPrev && line != alias {
			notCorrected = append(notCorrected, prev)
		}
		prev, hasPrev = line, true
	}
	if len(history) > 0 {
		notCorrected = append(notCorrected, history[len(history)-1])
	}
	var out []string
	for _, line := range notCorrected {
		if strings.HasPrefix(line, alias) || line == c.Script {
			continue
		}
		if execs[strings.SplitN(line, " ", 2)[0]] {
			out = append(out, line)
		}
	}
	return out
}
