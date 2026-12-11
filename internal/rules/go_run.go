package rules

import "strings"

// go_run appends .go when compiling go files ("go run foo").
func init() {
	Register(Rule{
		Name: "go_run",
		Match: forApp(func(c *Command) bool {
			return strings.HasPrefix(c.Script, "go run ") && !strings.HasSuffix(c.Script, ".go")
		}, "go"),
		GetNewCommand: func(c *Command) []string {
			return one(c.Script + ".go")
		},
	})
}
