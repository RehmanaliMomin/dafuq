package rules

import (
	"regexp"
	"strings"
)

var herokuNotCommandRe = regexp.MustCompile(`Run heroku _ to run ([^.]*)`)

func init() {
	Register(Rule{
		Name: "heroku_not_command",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "Run heroku _ to run")
		}, "heroku"),
		GetNewCommand: func(c *Command) []string {
			m := herokuNotCommandRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return one(m[1])
		},
	})
}
