package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "git_rebase_no_changes",
		Match: gitSupport(func(c *Command) bool {
			parts := c.ScriptParts()
			return slices.Contains(parts, "rebase") && slices.Contains(parts, "--continue") &&
				strings.Contains(c.Output, "No changes - did you forget to use 'git add'?")
		}),
		// thefuck's get_new_command is not wrapped in @git_support.
		GetNewCommand: func(c *Command) []string {
			return one("git rebase --skip")
		},
	})
}
