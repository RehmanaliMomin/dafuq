package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "ls_lah",
		Match: forApp(func(c *Command) bool {
			return len(c.ScriptParts()) > 0 && !strings.Contains(c.Script, "ls -")
		}, "ls"),
		GetNewCommand: func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			if len(parts) == 0 {
				return nil
			}
			parts[0] = "ls -lah"
			return one(strings.Join(parts, " "))
		},
	})
}
