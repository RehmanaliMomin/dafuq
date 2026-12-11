package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "brew_uninstall",
		Match: forAppAtLeast(func(c *Command) bool {
			parts := c.ScriptParts()
			return (parts[1] == "uninstall" || parts[1] == "rm" || parts[1] == "remove") &&
				strings.Contains(c.Output, "brew uninstall --force")
		}, 2, "brew"),
		GetNewCommand: func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			if len(parts) < 2 {
				return nil
			}
			parts[1] = "uninstall"
			parts = slices.Insert(parts, 2, "--force")
			return one(strings.Join(parts, " "))
		},
	})
}
