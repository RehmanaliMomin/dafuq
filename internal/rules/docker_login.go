package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "docker_login",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Script, "docker") &&
				strings.Contains(c.Output, "access denied") &&
				strings.Contains(c.Output, "may require 'docker login'")
		}, "docker"),
		GetNewCommand: func(c *Command) []string {
			return one(shells.Current.And("docker login", c.Script))
		},
	})
}
