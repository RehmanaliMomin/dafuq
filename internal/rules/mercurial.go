package rules

import (
	"regexp"
	"strings"
)

var (
	mercurialDidYouMeanRe = regexp.MustCompile(`\n\(did you mean one of ([^\?]+)\?\)`)
	mercurialAmbiguousRe  = regexp.MustCompile(`\n    ([^$]+)$`)
)

func mercurialExtractPossibilities(output string) []string {
	if m := mercurialDidYouMeanRe.FindStringSubmatch(output); m != nil {
		return strings.Split(m[1], ", ")
	}
	if m := mercurialAmbiguousRe.FindStringSubmatch(output); m != nil {
		return strings.Split(m[1], " ")
	}
	return nil
}

func init() {
	Register(Rule{
		Name: "mercurial",
		Match: forApp(func(c *Command) bool {
			return (strings.Contains(c.Output, "hg: unknown command") &&
				strings.Contains(c.Output, "(did you mean one of ")) ||
				(strings.Contains(c.Output, "hg: command '") &&
					strings.Contains(c.Output, "' is ambiguous:"))
		}, "hg"),
		GetNewCommand: func(c *Command) []string {
			script := append([]string(nil), c.ScriptParts()...)
			possibilities := mercurialExtractPossibilities(c.Output)
			if len(script) < 2 || len(possibilities) == 0 {
				// IndexError in thefuck (no argument / empty fallback list).
				return nil
			}
			script[1] = getClosest(script[1], possibilities, 0.6, true)
			return one(strings.Join(script, " "))
		},
	})
}
