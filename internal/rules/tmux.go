package rules

import (
	"regexp"
	"strings"
)

var tmuxAmbiguousRe = regexp.MustCompile(`^ambiguous command: (.*), could be: (.*)`)

func init() {
	Register(Rule{
		Name: "tmux",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "ambiguous command:") &&
				strings.Contains(c.Output, "could be:")
		}, "tmux"),
		GetNewCommand: func(c *Command) []string {
			m := tmuxAmbiguousRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			var suggestions []string
			for _, s := range strings.Split(m[2], ",") {
				suggestions = append(suggestions, strings.TrimSpace(s))
			}
			return replaceCommand(c, m[1], suggestions)
		},
	})
}
