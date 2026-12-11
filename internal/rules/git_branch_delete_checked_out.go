package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "git_branch_delete_checked_out",
		Match: gitSupport(func(c *Command) bool {
			return containsAny(c.Script, "branch -d", "branch -D") &&
				strings.Contains(c.Output, "error: Cannot delete branch '") &&
				strings.Contains(c.Output, "' checked out at '")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(shells.Current.And("git checkout master", replaceArgument(c.Script, "-d", "-D")))
		}),
	})
}
