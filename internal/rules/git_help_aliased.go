package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_help_aliased",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "help") && strings.Contains(c.Output, " is aliased to ")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			f := strings.SplitN(c.Output, "`", 3)
			if len(f) < 3 {
				return nil // Python raises IndexError
			}
			aliased := strings.SplitN(f[2], "'", 2)[0]
			aliased = strings.SplitN(aliased, " ", 2)[0]
			return one("git help " + aliased)
		}),
	})
}
