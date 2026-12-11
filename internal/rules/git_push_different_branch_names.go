package rules

import (
	"regexp"
	"strings"
)

var gitPushDifferentBranchNamesRe = regexp.MustCompile(`(?m)^ +(git push \S+ \S+)`)

func init() {
	Register(Rule{
		Name: "git_push_different_branch_names",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "push") &&
				strings.Contains(c.Output, "The upstream branch of your current branch does not match")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			m := gitPushDifferentBranchNamesRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return one(m[1])
		}),
	})
}
