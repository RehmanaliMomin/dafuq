package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_branch_delete",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "branch -d") &&
				strings.Contains(c.Output, "If you are sure you want to delete it")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(replaceArgument(c.Script, "-d", "-D"))
		}),
	})
}
