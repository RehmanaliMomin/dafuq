package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_remote_seturl_add",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "set-url") &&
				strings.Contains(c.Output, "fatal: No such remote")
		}),
		// thefuck's get_new_command is not wrapped in @git_support.
		GetNewCommand: func(c *Command) []string {
			return one(replaceArgument(c.Script, "set-url", "add"))
		},
	})
}
