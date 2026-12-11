// Package engine runs the rules against a command and produces ranked,
// de-duplicated corrections with thefuck's exact ordering semantics.
package engine

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/RehmanaliMomin/dafuq/internal/config"
	"github.com/RehmanaliMomin/dafuq/internal/rules"
)

// Candidate is one corrected command.
type Candidate struct {
	Script     string                                     `json:"command"`
	Rule       string                                     `json:"rule"`
	Priority   int                                        `json:"priority"`
	SideEffect func(old *rules.Command, new string) error `json:"-"`
	// HasSideEffect is true when running it also performs the rule's side effect.
	HasSideEffect bool `json:"side_effect"`
	// AI marks suggestions produced by the AI fallback.
	AI       bool   `json:"ai,omitempty"`
	Provider string `json:"provider,omitempty"`
	// Destructive is set (for AI suggestions) when the safety check flags it.
	Destructive string `json:"destructive,omitempty"`
}

// Rule pairs a registered rule with its effective priority.
type Rule struct {
	*rules.Rule
	Priority int
}

// EnabledRules returns the rules enabled by settings, sorted by priority
// (stable on name, like thefuck's sorted(glob) + sorted(priority)).
func EnabledRules(s *config.Settings) []Rule {
	var out []Rule
	for _, r := range rules.All() {
		if !s.RuleEnabled(r.Name, r.EnabledByDefault()) {
			continue
		}
		out = append(out, Rule{Rule: r, Priority: s.PriorityFor(r.Name, r.Priority)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Priority < out[j].Priority })
	return out
}

// Debugf is an optional debug logger.
type Debugf func(format string, a ...any)

func safeMatch(r Rule, c *rules.Command, dbg Debugf) (ok bool) {
	defer func() {
		if rec := recover(); rec != nil {
			if dbg != nil {
				dbg("rule %s failed in match: %v", r.Name, rec)
			}
			ok = false
		}
	}()
	if c.NoOutput && r.RequiresOutput() {
		return false
	}
	return r.Match(c)
}

func safeNew(r Rule, c *rules.Command, dbg Debugf) (out []string) {
	defer func() {
		if rec := recover(); rec != nil {
			if dbg != nil {
				dbg("rule %s failed in get_new_command: %v", r.Name, rec)
			}
			out = nil
		}
	}()
	return r.GetNewCommand(c)
}

// Correct returns thefuck-ordered corrections: the first candidate of the
// highest-priority matching rule comes first; the rest are sorted by
// priority ((n+1) * rule priority) with duplicates removed.
func Correct(c *rules.Command, rs []Rule, dbg Debugf) []Candidate {
	var all []Candidate
	for _, r := range rs {
		start := time.Now()
		matched := safeMatch(r, c, dbg)
		if dbg != nil && time.Since(start) > 20*time.Millisecond {
			dbg("rule %s took %s", r.Name, time.Since(start))
		}
		if !matched {
			continue
		}
		for n, script := range safeNew(r, c, dbg) {
			if script == c.Script || strings.TrimSpace(script) == "" {
				continue // a "fix" identical to the failed command is noise
			}
			all = append(all, Candidate{
				Script:        script,
				Rule:          r.Name,
				Priority:      (n + 1) * r.Priority,
				SideEffect:    r.SideEffect,
				HasSideEffect: r.SideEffect != nil,
			})
		}
	}
	return Organize(all)
}

// Organize is thefuck's organize_commands.
func Organize(cands []Candidate) []Candidate {
	if len(cands) == 0 {
		return nil
	}
	first := cands[0]
	key := func(c Candidate) string { return fmt.Sprintf("%s\x00%s\x00%v", c.Script, sideKey(c), c.AI) }
	seen := map[string]bool{key(first): true}
	rest := append([]Candidate(nil), cands[1:]...)
	sort.SliceStable(rest, func(i, j int) bool { return rest[i].Priority < rest[j].Priority })
	out := []Candidate{first}
	for _, c := range rest {
		if seen[key(c)] {
			continue
		}
		seen[key(c)] = true
		out = append(out, c)
	}
	return out
}

// thefuck compares (script, side_effect); side effects are per-rule
// functions, so two rules with the same script but different side effects
// are distinct candidates.
func sideKey(c Candidate) string {
	if !c.HasSideEffect {
		return ""
	}
	return c.Rule
}
