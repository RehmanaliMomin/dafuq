package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "terraform_init",
		Match: forApp(func(c *Command) bool {
			out := strings.ToLower(c.Output)
			return strings.Contains(out, "this module is not yet installed") ||
				strings.Contains(out, "initialization required")
		}, "terraform"),
		GetNewCommand: func(c *Command) []string {
			return one(shells.Current.And("terraform init", c.Script))
		},
	})
}
