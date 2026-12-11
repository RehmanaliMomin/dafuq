package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "git_stash",
		Match: gitSupport(func(c *Command) bool {
			// catches "Please commit or stash them" and "Please, commit your
			// changes or stash them before you can switch branches."
			return strings.Contains(c.Output, "or stash them")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(shells.Current.And("git stash", c.Script))
		}),
	})
}
