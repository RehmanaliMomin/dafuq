package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_merge_unrelated",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "merge") &&
				strings.Contains(c.Output, "fatal: refusing to merge unrelated histories")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(c.Script + " --allow-unrelated-histories")
		}),
	})
}
