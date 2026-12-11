// Package rules holds dafuq's correction rules (ported from thefuck) plus the
// small toolkit they share. Adding a rule is one file with an init() that
// calls Register.
package rules

import (
	"sort"
	"strings"
	"sync"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// DefaultPriority mirrors thefuck's DEFAULT_PRIORITY. Lower runs/sorts first.
const DefaultPriority = 1000

// Command is a command that should be fixed: the script as typed and the
// output it produced (stdout+stderr, or just stderr in instant mode).
type Command struct {
	Script string
	Output string
	// NoOutput is true when the output could not be obtained (thefuck's
	// output=None). Rules with RequiresOutput are skipped then.
	NoOutput bool

	parts    []string
	hasParts bool
}

// NewCommand builds a Command with known output.
func NewCommand(script, output string) *Command {
	return &Command{Script: script, Output: output}
}

// ScriptParts is the command split shell-style (thefuck's script_parts).
func (c *Command) ScriptParts() []string {
	if !c.hasParts {
		c.parts = shells.Current.SplitCommand(c.Script)
		if c.parts == nil {
			c.parts = []string{}
		}
		c.hasParts = true
	}
	return c.parts
}

// WithScript returns a copy with a different script (thefuck's update()).
func (c *Command) WithScript(script string) *Command {
	return &Command{Script: script, Output: c.Output, NoOutput: c.NoOutput}
}

// Rule is a correction rule. Field semantics follow thefuck's rule modules:
//
//	match            -> Match
//	get_new_command  -> GetNewCommand (one or more candidates, best first)
//	side_effect      -> SideEffect (runs before the fixed command, optional)
//	priority         -> Priority (0 means DefaultPriority)
//	requires_output  -> !OutputOptional
//	enabled_by_default -> !DisabledByDefault
type Rule struct {
	Name              string
	Match             func(c *Command) bool
	GetNewCommand     func(c *Command) []string
	SideEffect        func(old *Command, newScript string) error
	Priority          int
	OutputOptional    bool
	DisabledByDefault bool
	// EnabledByDefaultFn, when set, decides enablement at runtime (thefuck
	// rules that compute enabled_by_default from installed tools).
	EnabledByDefaultFn func() bool
}

// RequiresOutput reports thefuck's requires_output.
func (r *Rule) RequiresOutput() bool { return !r.OutputOptional }

// EnabledByDefault reports thefuck's enabled_by_default.
func (r *Rule) EnabledByDefault() bool {
	if r.DisabledByDefault {
		return false
	}
	if r.EnabledByDefaultFn != nil {
		return r.EnabledByDefaultFn()
	}
	return true
}

var (
	regMu    sync.Mutex
	registry = map[string]*Rule{}
)

// Register adds a rule to the global registry. It panics on duplicates so a
// copy-pasted rule name is caught by every test run.
func Register(r Rule) {
	regMu.Lock()
	defer regMu.Unlock()
	if r.Name == "" || r.Match == nil || r.GetNewCommand == nil {
		panic("rules: rule needs Name, Match and GetNewCommand")
	}
	if _, dup := registry[r.Name]; dup {
		panic("rules: duplicate rule " + r.Name)
	}
	if r.Priority == 0 {
		r.Priority = DefaultPriority
	}
	registry[r.Name] = &r
}

// All returns every registered rule sorted by name.
func All() []*Rule {
	regMu.Lock()
	defer regMu.Unlock()
	out := make([]*Rule, 0, len(registry))
	for _, r := range registry {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Get returns a rule by name.
func Get(name string) *Rule {
	regMu.Lock()
	defer regMu.Unlock()
	return registry[name]
}

// one is a tiny helper for rules returning a single candidate.
func one(s string) []string { return []string{s} }

// contains reports whether s contains any of subs.
func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}
