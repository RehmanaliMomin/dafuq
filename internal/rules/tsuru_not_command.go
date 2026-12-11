package rules

import (
	"regexp"
	"strings"
)

var tsuruNotCommandRe = regexp.MustCompile(`tsuru: "([^"]*)" is not a tsuru command`)

func init() {
	Register(Rule{
		Name: "tsuru_not_command",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, ` is not a tsuru command. See "tsuru help".`) &&
				strings.Contains(c.Output, "\nDid you mean?\n\t")
		}, "tsuru"),
		GetNewCommand: func(c *Command) []string {
			m := tsuruNotCommandRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return replaceCommand(c, m[1], getAllMatchedCommands(c.Output))
		},
	})
}
