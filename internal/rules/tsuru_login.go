package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "tsuru_login",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "not authenticated") &&
				strings.Contains(c.Output, "session has expired")
		}, "tsuru"),
		GetNewCommand: func(c *Command) []string {
			return one(shells.Current.And("tsuru login", c.Script))
		},
	})
}
