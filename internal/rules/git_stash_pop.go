package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "git_stash_pop",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "stash") &&
				strings.Contains(c.Script, "pop") &&
				strings.Contains(c.Output, "Your local changes to the following files would be overwritten by merge")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(shells.Current.And("git add --update", "git stash pop", "git reset ."))
		}),
		// make it come before the other applicable rules
		Priority: 900,
	})
}
