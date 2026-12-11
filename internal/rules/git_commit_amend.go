package rules

import "slices"

func init() {
	Register(Rule{
		Name: "git_commit_amend",
		Match: gitSupport(func(c *Command) bool {
			return slices.Contains(c.ScriptParts(), "commit")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one("git commit --amend")
		}),
	})
}
