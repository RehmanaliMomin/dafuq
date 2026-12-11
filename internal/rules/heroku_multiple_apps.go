package rules

import (
	"regexp"
	"strings"
)

var herokuMultipleAppsRe = regexp.MustCompile(`([^ ]*) \([^)]*\)`)

func init() {
	Register(Rule{
		Name: "heroku_multiple_apps",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "https://devcenter.heroku.com/articles/multiple-environments")
		}, "heroku"),
		GetNewCommand: func(c *Command) []string {
			var out []string
			for _, m := range herokuMultipleAppsRe.FindAllStringSubmatch(c.Output, -1) {
				out = append(out, c.Script+" --app "+m[1])
			}
			return out
		},
	})
}
