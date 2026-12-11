package rules

import "strings"

func init() {
	Register(Rule{
		Name: "apt_upgrade",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return c.Script == "apt list --upgradable" &&
				len(strings.Split(strings.TrimSpace(c.Output), "\n")) > 1
		}, "apt")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one("apt upgrade")
		}),
		EnabledByDefaultFn: aptAvailable,
	})
}
