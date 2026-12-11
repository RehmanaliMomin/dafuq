package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "brew_link",
		Match: forAppAtLeast(func(c *Command) bool {
			parts := c.ScriptParts()
			return (parts[1] == "ln" || parts[1] == "link") &&
				strings.Contains(c.Output, "brew link --overwrite --dry-run")
		}, 2, "brew"),
		GetNewCommand: func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			if len(parts) < 2 {
				return nil
			}
			parts[1] = "link"
			parts = slices.Insert(parts, 2, "--overwrite", "--dry-run")
			return one(strings.Join(parts, " "))
		},
	})
}
