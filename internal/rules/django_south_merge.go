package rules

import "strings"

func init() {
	Register(Rule{
		Name: "django_south_merge",
		Match: func(c *Command) bool {
			return strings.Contains(c.Script, "manage.py") &&
				strings.Contains(c.Script, "migrate") &&
				strings.Contains(c.Output, "--merge: will just attempt the migration")
		},
		GetNewCommand: func(c *Command) []string {
			return one(c.Script + " --merge")
		},
	})
}
