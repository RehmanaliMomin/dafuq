package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "git_push_pull",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "push") &&
				strings.Contains(c.Output, "! [rejected]") &&
				strings.Contains(c.Output, "failed to push some refs to") &&
				containsAny(c.Output,
					"Updates were rejected because the tip of your current branch is behind",
					"Updates were rejected because the remote contains work that you do")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(shells.Current.And(replaceArgument(c.Script, "push", "pull"), c.Script))
		}),
	})
}
