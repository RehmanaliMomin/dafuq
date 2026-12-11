package rules

import (
	"regexp"
	"slices"
	"strings"
)

var (
	gitBisectUsageBrokenRe = regexp.MustCompile(`git bisect ([^ $]*).*`)
	gitBisectUsageUsageRe  = regexp.MustCompile(`usage: git bisect \[([^\]]+)\]`)
)

func init() {
	Register(Rule{
		Name: "git_bisect_usage",
		Match: gitSupport(func(c *Command) bool {
			return slices.Contains(c.ScriptParts(), "bisect") &&
				strings.Contains(c.Output, "usage: git bisect")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			broken := gitBisectUsageBrokenRe.FindStringSubmatch(c.Script)
			usage := gitBisectUsageUsageRe.FindStringSubmatch(c.Output)
			if broken == nil || usage == nil {
				return nil
			}
			return replaceCommand(c, broken[1], strings.Split(usage[1], "|"))
		}),
	})
}
