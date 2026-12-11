package rules

import "strings"

func init() {
	Register(Rule{
		Name: "ag_literal",
		Match: forApp(func(c *Command) bool {
			return strings.HasSuffix(c.Output, "run ag with -Q\n")
		}, "ag"),
		GetNewCommand: func(c *Command) []string {
			return one(strings.Replace(c.Script, "ag", "ag -Q", 1))
		},
	})
}
