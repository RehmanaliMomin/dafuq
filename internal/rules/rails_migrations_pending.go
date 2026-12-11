package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var railsMigrationsPendingRe = regexp.MustCompile(`To resolve this issue, run:\s+(.*?)\n`)

func init() {
	Register(Rule{
		Name: "rails_migrations_pending",
		Match: func(c *Command) bool {
			return strings.Contains(c.Output, "Migrations are pending. To resolve this issue, run:")
		},
		GetNewCommand: func(c *Command) []string {
			m := railsMigrationsPendingRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return one(shells.Current.And(m[1], c.Script))
		},
	})
}
