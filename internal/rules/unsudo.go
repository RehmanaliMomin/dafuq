package rules

import "strings"

var unsudoPatterns = []string{"you cannot perform this operation as root"}

func init() {
	Register(Rule{
		Name: "unsudo",
		Match: func(c *Command) bool {
			parts := c.ScriptParts()
			if len(parts) > 0 && parts[0] != "sudo" {
				return false
			}
			return containsAny(strings.ToLower(c.Output), unsudoPatterns...)
		},
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return one("")
			}
			return one(strings.Join(parts[1:], " "))
		},
	})
}
