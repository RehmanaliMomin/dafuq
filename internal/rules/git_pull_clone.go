package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_pull_clone",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Output, "fatal: Not a git repository") &&
				strings.Contains(c.Output, "Stopping at filesystem boundary (GIT_DISCOVERY_ACROSS_FILESYSTEM not set).")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(replaceArgument(c.Script, "pull", "clone"))
		}),
	})
}
