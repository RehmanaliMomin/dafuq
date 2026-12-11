package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "git_commit_add",
		Match: gitSupport(func(c *Command) bool {
			return slices.Contains(c.ScriptParts(), "commit") &&
				strings.Contains(c.Output, "no changes added to commit")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			var out []string
			for _, opt := range []string{"-a", "-p"} {
				out = append(out, replaceArgument(c.Script, "commit", "commit "+opt))
			}
			return out
		}),
	})
}
