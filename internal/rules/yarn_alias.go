package rules

import (
	"regexp"
	"strings"
)

var yarnAliasRe = regexp.MustCompile("Did you mean [`\"](?:yarn )?([^`\"]*)[`\"]")

func init() {
	Register(Rule{
		Name: "yarn_alias",
		Match: forAppAtLeast(func(c *Command) bool {
			return strings.Contains(c.Output, "Did you mean")
		}, 1, "yarn"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			m := yarnAliasRe.FindStringSubmatch(c.Output)
			if len(parts) < 2 || m == nil {
				return nil
			}
			return one(replaceArgument(c.Script, parts[1], m[1]))
		},
	})
}
