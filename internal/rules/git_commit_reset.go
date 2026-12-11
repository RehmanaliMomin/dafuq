package rules

import "slices"

func init() {
	Register(Rule{
		Name: "git_commit_reset",
		Match: gitSupport(func(c *Command) bool {
			return slices.Contains(c.ScriptParts(), "commit")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one("git reset HEAD~")
		}),
	})
}
