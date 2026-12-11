package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "git_pull",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, "pull") && strings.Contains(c.Output, "set-upstream")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			lines := strings.Split(c.Output, "\n")
			if len(lines) < 3 {
				return nil // Python raises IndexError
			}
			line := strings.TrimSpace(lines[len(lines)-3])
			words := strings.Split(line, " ")
			branch := words[len(words)-1]
			setUpstream := strings.ReplaceAll(line, "<remote>", "origin")
			setUpstream = strings.ReplaceAll(setUpstream, "<branch>", branch)
			return one(shells.Current.And(setUpstream, c.Script))
		}),
	})
}
