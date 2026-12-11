package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_clone_git_clone",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, " git clone ") &&
				strings.Contains(c.Output, "fatal: Too many arguments.")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(strings.Replace(c.Script, " git clone ", " ", 1))
		}),
	})
}
