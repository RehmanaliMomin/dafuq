package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_push_force",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "push") &&
				strings.Contains(c.Output, "! [rejected]") &&
				strings.Contains(c.Output, "failed to push some refs to") &&
				strings.Contains(c.Output, "Updates were rejected because the tip of your current branch is behind")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(replaceArgument(c.Script, "push", "push --force-with-lease"))
		}),
		DisabledByDefault: true,
	})
}
