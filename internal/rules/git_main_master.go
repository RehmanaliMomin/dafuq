package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_main_master",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Output, "'master'") || strings.Contains(c.Output, "'main'")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			if strings.Contains(c.Output, "'master'") {
				return one(strings.ReplaceAll(c.Script, "master", "main"))
			}
			return one(strings.ReplaceAll(c.Script, "main", "master"))
		}),
		Priority: 1200,
	})
}
