package rules

import (
	"regexp"
	"strings"
)

var gitLfsMistypeRe = regexp.MustCompile(`Error: unknown command "([^"]*)" for "git-lfs"`)

func init() {
	Register(Rule{
		Name: "git_lfs_mistype",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "lfs") && strings.Contains(c.Output, "Did you mean this?")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			m := gitLfsMistypeRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			matched := getAllMatchedCommands(c.Output, "Did you mean", " for usage.")
			return replaceCommand(c, m[1], matched)
		}),
	})
}
