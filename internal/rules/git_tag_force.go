package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "git_tag_force",
		Match: gitSupport(func(c *Command) bool {
			return slices.Contains(c.ScriptParts(), "tag") && strings.Contains(c.Output, "already exists")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(replaceArgument(c.Script, "tag", "tag --force"))
		}),
	})
}
