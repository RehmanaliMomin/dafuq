package rules

import (
	"regexp"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// Python's \w is Unicode-aware; spell it out for RE2.
var gitPushWithoutCommitsRe = regexp.MustCompile(`src refspec [\p{L}\p{N}_]+ does not match any`)

func init() {
	Register(Rule{
		Name: "git_push_without_commits",
		Match: gitSupport(func(c *Command) bool {
			return gitPushWithoutCommitsRe.MatchString(c.Output)
		}),
		// thefuck's get_new_command is not wrapped in @git_support.
		GetNewCommand: func(c *Command) []string {
			return one(shells.Current.And(`git commit -m "Initial commit"`, c.Script))
		},
	})
}
