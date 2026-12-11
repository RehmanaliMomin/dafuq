package rules

import "strings"

func init() {
	Register(Rule{
		Name: "dry",
		Match: func(c *Command) bool {
			parts := c.ScriptParts()
			return len(parts) >= 2 && parts[0] == parts[1]
		},
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return one("")
			}
			return one(strings.Join(parts[1:], " "))
		},
		// Typing the same word twice is rare, so this comes before e.g. "cd cd foo".
		Priority: 900,
	})
}
