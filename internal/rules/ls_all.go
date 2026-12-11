package rules

import "strings"

func init() {
	Register(Rule{
		Name: "ls_all",
		Match: forApp(func(c *Command) bool {
			return strings.TrimSpace(c.Output) == ""
		}, "ls"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			args := []string{"ls", "-A"}
			if len(parts) > 1 {
				args = append(args, parts[1:]...)
			}
			return one(strings.Join(args, " "))
		},
	})
}
