package rules

import "strings"

func init() {
	Register(Rule{
		Name: "fix_alt_space",
		Match: sudoMatch(func(c *Command) bool {
			return strings.Contains(strings.ToLower(c.Output), "command not found") &&
				strings.Contains(c.Script, " ")
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one(strings.ReplaceAll(c.Script, " ", " "))
		}),
	})
}
