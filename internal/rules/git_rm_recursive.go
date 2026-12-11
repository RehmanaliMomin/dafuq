package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "git_rm_recursive",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, " rm ") &&
				strings.Contains(c.Output, "fatal: not removing '") &&
				strings.Contains(c.Output, "' recursively without -r")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			idx := slices.Index(parts, "rm")
			if idx < 0 {
				return nil // Python raises ValueError
			}
			parts = slices.Insert(parts, idx+1, "-r")
			return one(strings.Join(parts, " "))
		}),
	})
}
