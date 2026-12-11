package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "git_add_force",
		Match: gitSupport(func(c *Command) bool {
			return slices.Contains(c.ScriptParts(), "add") &&
				strings.Contains(c.Output, "Use -f if you really want to add them.")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(replaceArgument(c.Script, "add", "add --force"))
		}),
	})
}
