package rules

import (
	"regexp"
	"strings"
)

var condaMistypeRe = regexp.MustCompile(`'conda ([^']*)'`)

func init() {
	Register(Rule{
		Name: "conda_mistype",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "Did you mean 'conda")
		}, "conda"),
		GetNewCommand: func(c *Command) []string {
			m := condaMistypeRe.FindAllStringSubmatch(c.Output, -1)
			if len(m) < 2 {
				return nil
			}
			return replaceCommand(c, m[0][1], []string{m[1][1]})
		},
	})
}
