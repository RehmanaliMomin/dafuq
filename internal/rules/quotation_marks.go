package rules

import "strings"

// quotation_marks fixes careless " and ' usage (git commit -m 'My Message").
func init() {
	Register(Rule{
		Name: "quotation_marks",
		Match: func(c *Command) bool {
			return strings.Contains(c.Script, "'") && strings.Contains(c.Script, `"`)
		},
		GetNewCommand: func(c *Command) []string {
			return one(strings.ReplaceAll(c.Script, "'", `"`))
		},
	})
}
