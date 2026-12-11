package rules

import "strings"

// python_execute appends .py when executing python files.
func init() {
	Register(Rule{
		Name: "python_execute",
		Match: forApp(func(c *Command) bool {
			return !strings.HasSuffix(c.Script, ".py")
		}, "python"),
		GetNewCommand: func(c *Command) []string {
			return one(c.Script + ".py")
		},
	})
}
