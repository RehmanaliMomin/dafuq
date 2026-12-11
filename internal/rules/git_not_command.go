package rules

import (
	"regexp"
	"strings"
)

var gitNotCommandRe = regexp.MustCompile(`git: '([^']*)' is not a git command`)

func init() {
	Register(Rule{
		Name: "git_not_command",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Output, " is not a git command. See 'git --help'.") &&
				containsAny(c.Output, "The most similar command", "Did you mean")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			m := gitNotCommandRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			matched := getAllMatchedCommands(c.Output, "The most similar command", "Did you mean")
			return replaceCommand(c, m[1], matched)
		}),
	})
}
