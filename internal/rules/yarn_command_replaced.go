package rules

import "regexp"

var yarnCommandReplacedRe = regexp.MustCompile(`Run "(.*)" instead`)

func init() {
	Register(Rule{
		Name: "yarn_command_replaced",
		Match: forAppAtLeast(func(c *Command) bool {
			return yarnCommandReplacedRe.MatchString(c.Output)
		}, 1, "yarn"),
		GetNewCommand: func(c *Command) []string {
			m := yarnCommandReplacedRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return one(m[1])
		},
	})
}
