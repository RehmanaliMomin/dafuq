package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "git_pull_uncommitted_changes",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "pull") &&
				containsAny(c.Output, "You have unstaged changes", "contains uncommitted changes")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(shells.Current.And("git stash", "git pull", "git stash pop"))
		}),
	})
}
