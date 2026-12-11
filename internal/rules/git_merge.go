package rules

import (
	"regexp"
	"strings"
)

var (
	gitMergeUnknownRe = regexp.MustCompile(`merge: (.+) - not something we can merge`)
	gitMergeRemoteRe  = regexp.MustCompile(`Did you mean this\?\n\t([^\n]+)`)
)

func init() {
	Register(Rule{
		Name: "git_merge",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "merge") &&
				strings.Contains(c.Output, " - not something we can merge") &&
				strings.Contains(c.Output, "Did you mean this?")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			unknown := gitMergeUnknownRe.FindStringSubmatch(c.Output)
			remote := gitMergeRemoteRe.FindStringSubmatch(c.Output)
			if unknown == nil || remote == nil {
				return nil
			}
			return one(replaceArgument(c.Script, unknown[1], remote[1]))
		}),
	})
}
