package rules

// Parity suite: replays every match / get_new_command call that thefuck's own
// tests/rules made (recorded by tools/parity/extract.py into
// testdata/parity/*.json) against the Go port and compares results.
//
//	go test ./internal/rules -run TestParity -v                  # all rules
//	go test ./internal/rules -run 'TestParity/git_push$' -v       # one rule
//	DAFUQ_PARITY_REPORT=../../docs/PARITY.md go test ./internal/rules -run TestParity

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

type parityCase struct {
	Test      string          `json:"test"`
	Fn        string          `json:"fn"`
	Script    string          `json:"script"`
	Output    *string         `json:"output"`
	NewScript string          `json:"new_script"`
	Expected  json.RawMessage `json:"expected"`
	Mocks     []parityMock    `json:"mocks"`
	Fixtures  []string        `json:"fixtures"`
}

type parityMock struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Value  any    `json:"value"`
}

type parityFile struct {
	Rule  string       `json:"rule"`
	Cases []parityCase `json:"cases"`
}

// mockApplier installs a recorded Python mock into the fake System.
// It returns false if it cannot reproduce the mock.
type mockApplier func(v any) bool

// parityHooks maps a mocked Python target (exact match) to an applier. Rule
// tests register hooks for rule-private helpers (e.g. apt_get._get_packages).
var parityHooks = map[string]mockApplier{}

// parityReset restores a rule's package-level overridable vars before each
// case (runs before mocks are applied).
var parityReset = map[string]func(){}

// paritySetup lets a rule prepare per-case state (temp files, cwd, ...).
// It may return a non-empty reason to skip the case (counted as a failure).
var paritySetup = map[string]func(t *testing.T, c *parityCase) string{}

// paritySideEffect verifies a recorded side_effect call. Rules without one
// have their side-effect cases reported as "unverified".
var paritySideEffect = map[string]func(t *testing.T, c *parityCase) error{}

// --- recorded mock value helpers -----------------------------------------

func mv(v any, key string) (any, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	x, ok := m[key]
	return x, ok
}

// mockReturn returns the recorded return_value of a mock.
func mockReturn(v any) (any, bool) { return mv(v, "return_value") }

func mockChild(v any, name string) (any, bool) {
	ch, ok := mv(v, "children")
	if !ok {
		return nil, false
	}
	return mv(ch, name)
}

// mockText turns a recorded value (str or {"__bytes__": ...}) into a string.
func mockText(v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case map[string]any:
		if b, ok := x["__bytes__"].(string); ok {
			return b, true
		}
		if r, ok := x["__repr__"].(string); ok {
			return r, true
		}
	}
	return "", false
}

func mockStrings(v any) ([]string, bool) {
	arr, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, 0, len(arr))
	for _, a := range arr {
		s, ok := mockText(a)
		if !ok {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

func mockBool(v any) (bool, bool) {
	switch x := v.(type) {
	case bool:
		return x, true
	case nil:
		return false, true
	case map[string]any:
		if r, ok := x["__repr__"].(string); ok {
			return r == "True", r == "True" || r == "False"
		}
	}
	return false, false
}

// boolFn builds a path predicate from a mock: return_value or a
// side_effect list consumed call by call.
func boolFn(v any) (func(string) bool, bool) {
	if se, ok := mv(v, "side_effect"); ok {
		if arr, ok := se.([]any); ok {
			i := 0
			return func(string) bool {
				if i >= len(arr) {
					return false
				}
				b, _ := mockBool(arr[i])
				i++
				return b
			}, true
		}
		return nil, false
	}
	rv, ok := mockReturn(v)
	if !ok {
		return nil, false
	}
	b, ok := mockBool(rv)
	return func(string) bool { return b }, ok
}

// genericAppliers handle mocks of thefuck's shared helpers by name suffix.
func genericApplier(target string) mockApplier {
	last := target[strings.LastIndex(target, ".")+1:]
	switch {
	case last == "which":
		return func(v any) bool {
			rv, ok := mockReturn(v)
			if !ok {
				return false
			}
			s, _ := rv.(string)
			Sys.Which = func(string) string { return s }
			return true
		}
	case last == "get_all_executables":
		return func(v any) bool {
			rv, ok := mockReturn(v)
			if !ok {
				return false
			}
			l, ok := mockStrings(rv)
			Sys.AllExecutables = func() []string { return l }
			return ok
		}
	case last == "get_valid_history_without_current":
		return func(v any) bool {
			rv, ok := mockReturn(v)
			if !ok {
				return false
			}
			l, ok := mockStrings(rv)
			Sys.HistoryWithoutCurrent = func(*Command) []string { return l }
			return ok
		}
	case last == "Popen":
		return func(v any) bool {
			if se, ok := mv(v, "side_effect"); ok {
				if _, isExc := mv(se, "__exception__"); isExc {
					Sys.Run = func(string, ...string) (string, string, error) {
						return "", "", fmt.Errorf("mocked Popen error")
					}
					return true
				}
				return false
			}
			rv, ok := mockReturn(v)
			if !ok {
				return false
			}
			var stdout, stderr string
			if o, ok := mockChild(rv, "stdout"); ok {
				stdout, _ = mockText(o)
			}
			if e, ok := mockChild(rv, "stderr"); ok {
				stderr, _ = mockText(e)
			}
			Sys.Run = func(string, ...string) (string, string, error) { return stdout, stderr, nil }
			return true
		}
	case target == "posixpath.isfile" || target == "os.path.isfile":
		return func(v any) bool { f, ok := boolFn(v); Sys.IsFile = f; return ok }
	case target == "posixpath.isdir" || target == "os.path.isdir":
		return func(v any) bool { f, ok := boolFn(v); Sys.IsDir = f; return ok }
	case target == "posixpath.exists" || target == "os.path.exists" || target == "Path.exists":
		return func(v any) bool { f, ok := boolFn(v); Sys.Exists = f; return ok }
	case target == "os.access":
		return func(v any) bool {
			f, ok := boolFn(v)
			Sys.Access = func(p string, _ uint32) bool { return f(p) }
			return ok
		}
	}
	return nil
}

// fakeSystem mirrors the environment the parity data was recorded in:
// an empty PATH, empty HOME and no helper programs.
func fakeSystem() *System {
	s := DefaultSystem()
	s.Which = func(string) string { return "" }
	s.AllExecutables = func() []string { return nil }
	s.HistoryWithoutCurrent = func(*Command) []string { return nil }
	s.Run = func(name string, _ ...string) (string, string, error) {
		return "", "", fmt.Errorf("%s: not found", name)
	}
	s.Getenv = func(string) string { return "" }
	return s
}

type parityResult struct {
	rule                               string
	total, passed, seTotal, seVerified int
	failures                           []string
	missingRule                        bool
}

func runCase(t *testing.T, rule *Rule, fileRule string, c *parityCase) (ok bool, detail string) {
	defer func() {
		if r := recover(); r != nil {
			ok, detail = false, fmt.Sprintf("panic: %v", r)
		}
	}()
	Sys = fakeSystem()
	shells.Current = shells.Generic{}
	dir := t.TempDir()
	old, _ := os.Getwd()
	_ = os.Chdir(dir)
	defer func() { _ = os.Chdir(old) }()

	if reset := parityReset[fileRule]; reset != nil {
		reset()
	}
	for _, m := range c.Mocks {
		ap := parityHooks[m.Target]
		if ap == nil {
			ap = genericApplier(m.Target)
		}
		if ap == nil || !ap(m.Value) {
			return false, "unsupported mock " + m.Target
		}
	}
	if setup := paritySetup[fileRule]; setup != nil {
		if reason := setup(t, c); reason != "" {
			return false, "setup: " + reason
		}
	}
	cmd := &Command{Script: c.Script}
	if c.Output == nil {
		cmd.NoOutput = true
	} else {
		cmd.Output = *c.Output
	}
	switch c.Fn {
	case "match":
		var want bool
		_ = json.Unmarshal(c.Expected, &want)
		got := rule.Match(cmd)
		if got != want {
			return false, fmt.Sprintf("match=%v want %v", got, want)
		}
	case "get_new_command":
		var exp struct {
			Type  string
			Value json.RawMessage
		}
		_ = json.Unmarshal(c.Expected, &exp)
		var want []string
		switch exp.Type {
		case "str":
			var s string
			_ = json.Unmarshal(exp.Value, &s)
			want = []string{s}
		case "list":
			_ = json.Unmarshal(exp.Value, &want)
		default:
			return false, "unsupported expectation " + exp.Type
		}
		got := rule.GetNewCommand(cmd)
		if len(got) == 0 && len(want) == 0 {
			return true, ""
		}
		if !reflect.DeepEqual(got, want) {
			return false, fmt.Sprintf("got %q want %q", got, want)
		}
	case "side_effect":
		check := paritySideEffect[fileRule]
		if check == nil {
			return false, "side effect not verified"
		}
		if err := check(t, c); err != nil {
			return false, err.Error()
		}
	}
	return true, ""
}

func TestParity(t *testing.T) {
	files, err := filepath.Glob("../../testdata/parity/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no parity data: %v", err)
	}
	var results []parityResult
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var pf parityFile
		if err := json.Unmarshal(raw, &pf); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		res := parityResult{rule: pf.Rule}
		t.Run(pf.Rule, func(t *testing.T) {
			rule := Get(goRuleName(pf.Rule))
			for i := range pf.Cases {
				c := &pf.Cases[i]
				if c.Fn == "side_effect" {
					res.seTotal++
				} else {
					res.total++
				}
				if rule == nil {
					res.missingRule = true
					continue
				}
				ok, detail := runCase(t, rule, pf.Rule, c)
				if ok {
					if c.Fn == "side_effect" {
						res.seVerified++
					} else {
						res.passed++
					}
					continue
				}
				msg := fmt.Sprintf("%s %s(%q): %s", c.Test, c.Fn, c.Script, detail)
				res.failures = append(res.failures, msg)
				t.Log(msg)
			}
			if rule == nil {
				t.Logf("rule %s not ported", pf.Rule)
			}
		})
		results = append(results, res)
	}
	var total, passed, seTotal, seVer, missing int
	for _, r := range results {
		total += r.total
		passed += r.passed
		seTotal += r.seTotal
		seVer += r.seVerified
		if r.missingRule {
			missing++
		}
	}
	t.Logf("PARITY: %d/%d match+get_new_command cases pass; side effects verified %d/%d; rules missing %d/%d",
		passed, total, seVer, seTotal, missing, len(results))
	if p := os.Getenv("DAFUQ_PARITY_REPORT"); p != "" {
		writeParityReport(t, p, results, total, passed, seTotal, seVer, missing)
	}
	if b, err := os.ReadFile("../../testdata/parity/BASELINE"); err == nil {
		var base int
		fmt.Sscanf(strings.TrimSpace(string(b)), "%d", &base)
		if passed < base {
			t.Fatalf("parity regressed: %d passing cases < baseline %d", passed, base)
		}
	}
}

// goRuleName maps thefuck rule module names to dafuq rule names (identical
// except the odd "test.py" module).
func goRuleName(n string) string { return n }

func writeParityReport(t *testing.T, path string, results []parityResult, total, passed, seTotal, seVer, missing int) {
	var b strings.Builder
	fmt.Fprintf(&b, "# Parity with thefuck's rule tests\n\n")
	fmt.Fprintf(&b, "Generated by `DAFUQ_PARITY_REPORT=docs/PARITY.md go test ./internal/rules -run TestParity`.\n\n")
	fmt.Fprintf(&b, "Every `match` / `get_new_command` call made by thefuck's `tests/rules` suite was recorded (with the mocks the test installed) by `tools/parity/extract.py` and is replayed against the Go rules.\n\n")
	fmt.Fprintf(&b, "**%d / %d** recorded cases pass (%.1f%%). Side-effect calls verified: %d / %d. Rules with recorded tests but no Go port: %d.\n\n",
		passed, total, 100*float64(passed)/float64(max(total, 1)), seVer, seTotal, missing)
	b.WriteString(`## How to read this number

- Expectations are what thefuck itself returned while its own assertions passed (thefuck master
  c7e7e1d, CPython 3.14, empty PATH and HOME so ` + "`which`" + ` / subprocess results are deterministic).
  thefuck's own run: 1628 passed, 16 skipped.
- The suite measures rule logic in isolation, exactly like thefuck's tests do. Shell integration,
  output capture and the selector are covered by separate tests (` + "`test/integration/shells.py`" + `).
- Most mocks are replayed automatically from the recording. A few thefuck tests patch things the
  recorder cannot see (decorator-style ` + "`patch`" + ` on archlinux's subprocess, ` + "`with patch('os.path.exists')`" + `
  blocks, ` + "`monkeypatch.setenv('EDITOR')`" + `, a lambda for ` + "`os.path.isfile`" + `, real tar/zip fixtures).
  For pacman, pacman_not_found, has_exists_script, fix_file, grep_arguments_order,
  path_from_history, dirty_untar, dirty_unzip and ssh_known_hosts those fixtures were rebuilt by
  hand from thefuck's test files in the rule's ` + "`_test.go`" + `, so their cases depend on that reconstruction.
- cargo, cpp11 and test.py have no thefuck tests; they are covered by hand-written Go tests.
- Where thefuck would raise (e.g. IndexError on unexpected input) the Go rules return no
  candidate instead; thefuck's runner swallows those exceptions, so user-visible behaviour matches.

`)
	fmt.Fprintf(&b, "| rule | pass | total | notes |\n|---|---|---|---|\n")
	sort.Slice(results, func(i, j int) bool { return results[i].rule < results[j].rule })
	var fails strings.Builder
	for _, r := range results {
		note := ""
		if r.missingRule {
			note = "not ported"
		} else if r.seTotal > 0 {
			note = fmt.Sprintf("side effects %d/%d", r.seVerified, r.seTotal)
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %s |\n", r.rule, r.passed, r.total, note)
		if len(r.failures) > 0 && !r.missingRule {
			fmt.Fprintf(&fails, "\n### %s\n\n", r.rule)
			for _, f := range r.failures {
				fmt.Fprintf(&fails, "- `%s`\n", strings.ReplaceAll(f, "`", "'"))
			}
		}
	}
	if fails.Len() > 0 {
		b.WriteString("\n## Failing cases\n")
		b.WriteString(fails.String())
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Errorf("write report: %v", err)
	}
}
