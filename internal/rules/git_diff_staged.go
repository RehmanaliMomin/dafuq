package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_diff_staged",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "diff") &&
				!strings.Contains(c.Script, "--staged")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(replaceArgument(c.Script, "diff", "diff --staged"))
		}),
	})
}
