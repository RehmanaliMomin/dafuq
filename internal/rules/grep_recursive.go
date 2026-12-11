package rules

import "strings"

func init() {
	Register(Rule{
		Name: "grep_recursive",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(strings.ToLower(c.Output), "is a directory")
		}, "grep"),
		GetNewCommand: func(c *Command) []string {
			rest := ""
			if len(c.Script) > 5 {
				rest = c.Script[5:]
			}
			return one("grep -r " + rest)
		},
	})
}
