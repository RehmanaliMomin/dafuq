package rules

import "strings"

// javac appends .java when compiling java files.
func init() {
	Register(Rule{
		Name: "javac",
		Match: forApp(func(c *Command) bool {
			return !strings.HasSuffix(c.Script, ".java")
		}, "javac"),
		GetNewCommand: func(c *Command) []string {
			return one(c.Script + ".java")
		},
	})
}
