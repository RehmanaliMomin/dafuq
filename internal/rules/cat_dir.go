package rules

import "strings"

func init() {
	Register(Rule{
		Name: "cat_dir",
		Match: forAppAtLeast(func(c *Command) bool {
			return strings.HasPrefix(c.Output, "cat: ") && Sys.IsDir(c.ScriptParts()[1])
		}, 1, "cat"),
		GetNewCommand: func(c *Command) []string {
			return one(strings.Replace(c.Script, "cat", "ls", 1))
		},
	})
}
