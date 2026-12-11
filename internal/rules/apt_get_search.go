package rules

import (
	"regexp"
	"strings"
)

var aptGetSearchRe = regexp.MustCompile(`^apt-get`)

func init() {
	Register(Rule{
		Name: "apt_get_search",
		Match: forApp(func(c *Command) bool {
			return strings.HasPrefix(c.Script, "apt-get search")
		}, "apt-get"),
		GetNewCommand: func(c *Command) []string {
			return one(aptGetSearchRe.ReplaceAllLiteralString(c.Script, "apt-cache"))
		},
		EnabledByDefaultFn: aptAvailable,
	})
}
