package rules

import "strings"

func init() {
	Register(Rule{
		Name: "django_south_ghost",
		Match: func(c *Command) bool {
			return strings.Contains(c.Script, "manage.py") &&
				strings.Contains(c.Script, "migrate") &&
				strings.Contains(c.Output, "or pass --delete-ghost-migrations")
		},
		GetNewCommand: func(c *Command) []string {
			return one(c.Script + " --delete-ghost-migrations")
		},
	})
}
