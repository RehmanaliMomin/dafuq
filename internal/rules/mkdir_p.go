package rules

import (
	"regexp"
	"strings"
)

var mkdirPRe = regexp.MustCompile(`\bmkdir (.*)`)

func init() {
	Register(Rule{
		Name: "mkdir_p",
		Match: sudoMatch(func(c *Command) bool {
			return strings.Contains(c.Script, "mkdir") &&
				strings.Contains(c.Output, "No such file or directory")
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one(mkdirPRe.ReplaceAllString(c.Script, "mkdir -p ${1}"))
		}),
	})
}
