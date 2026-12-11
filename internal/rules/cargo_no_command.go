package rules

import (
	"regexp"
	"strings"
)

var cargoNoCommandRe = regexp.MustCompile("Did you mean `([^`]*)`")

func init() {
	Register(Rule{
		Name: "cargo_no_command",
		Match: forAppAtLeast(func(c *Command) bool {
			return strings.Contains(strings.ToLower(c.Output), "no such subcommand") &&
				strings.Contains(c.Output, "Did you mean")
		}, 1, "cargo"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			m := cargoNoCommandRe.FindStringSubmatch(c.Output)
			if len(parts) < 2 || m == nil {
				return nil
			}
			return one(replaceArgument(c.Script, parts[1], m[1]))
		},
	})
}
