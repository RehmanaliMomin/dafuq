package rules

import (
	"slices"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "git_branch_list",
		Match: gitSupport(func(c *Command) bool {
			parts := c.ScriptParts()
			// catches "git branch list" in place of "git branch"
			return len(parts) > 0 && slices.Equal(parts[1:], []string{"branch", "list"})
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(shells.Current.And("git branch --delete list", "git branch"))
		}),
	})
}
