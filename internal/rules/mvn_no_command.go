package rules

import "strings"

func init() {
	Register(Rule{
		Name: "mvn_no_command",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "No goals have been specified for this build")
		}, "mvn"),
		GetNewCommand: func(c *Command) []string {
			return []string{c.Script + " clean package", c.Script + " clean install"}
		},
	})
}
