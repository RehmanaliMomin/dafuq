package rules

import (
	"regexp"
	"strings"
)

var (
	pipUnknownCommandBrokenRe = regexp.MustCompile(`ERROR: unknown command "([^"]+)"`)
	pipUnknownCommandNewRe    = regexp.MustCompile(`maybe you meant "([^"]+)"`)
)

func init() {
	Register(Rule{
		Name: "pip_unknown_command",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.Contains(c.Script, "pip") &&
				strings.Contains(c.Output, "unknown command") &&
				strings.Contains(c.Output, "maybe you meant")
		}, "pip", "pip2", "pip3")),
		GetNewCommand: func(c *Command) []string {
			b := pipUnknownCommandBrokenRe.FindStringSubmatch(c.Output)
			n := pipUnknownCommandNewRe.FindStringSubmatch(c.Output)
			if b == nil || n == nil {
				return nil
			}
			return one(replaceArgument(c.Script, b[1], n[1]))
		},
	})
}
