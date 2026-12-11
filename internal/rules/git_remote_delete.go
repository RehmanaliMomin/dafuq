package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_remote_delete",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "remote delete")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(strings.Replace(c.Script, "delete", "remove", 1))
		}),
	})
}
