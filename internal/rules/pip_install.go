package rules

import "strings"

func init() {
	Register(Rule{
		Name: "pip_install",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.Contains(c.Script, "pip install") &&
				strings.Contains(c.Output, "Permission denied")
		}, "pip")),
		GetNewCommand: func(c *Command) []string {
			if !strings.Contains(c.Script, "--user") { // add --user (attempt 1)
				return one(strings.ReplaceAll(c.Script, " install ", " install --user "))
			}
			// since --user didn't fix things, let's try sudo (attempt 2)
			return one("sudo " + strings.ReplaceAll(c.Script, " --user", ""))
		},
	})
}
