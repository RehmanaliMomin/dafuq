package rules

import "strings"

func init() {
	Register(Rule{
		Name: "apt_list_upgradable",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "apt list --upgradable")
		}, "apt")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one("apt list --upgradable")
		}),
		EnabledByDefaultFn: aptAvailable,
	})
}
