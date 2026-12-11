package rules

import "strings"

func init() {
	Register(Rule{
		Name: "brew_update_formula",
		Match: forAppAtLeast(func(c *Command) bool {
			return strings.Contains(c.Script, "update") &&
				strings.Contains(c.Output, "Error: This command updates brew itself") &&
				strings.Contains(c.Output, "Use `brew upgrade")
		}, 2, "brew"),
		GetNewCommand: func(c *Command) []string {
			return one(strings.ReplaceAll(c.Script, "update", "upgrade"))
		},
	})
}
