package rules

import (
	"regexp"
	"strings"
)

var (
	// thefuck: (?=az)(?:.*): '(.*)' is not in the '.*' command group.
	// The lookahead only pins the match start to "az", which the following
	// .* must consume anyway (the next literal starts with ':').
	azCliInvalidChoiceRe = regexp.MustCompile(`az(?:.*): '(.*)' is not in the '.*' command group.`)
	azCliOptionsRe       = regexp.MustCompile(`(?m)^The most similar choice to '.*' is:\n\s*(.*)$`)
)

func init() {
	Register(Rule{
		Name: "az_cli",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "is not in the") &&
				strings.Contains(c.Output, "command group")
		}, "az"),
		GetNewCommand: func(c *Command) []string {
			m := azCliInvalidChoiceRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			mistake := m[1]
			var out []string
			for _, o := range azCliOptionsRe.FindAllStringSubmatch(c.Output, -1) {
				out = append(out, replaceArgument(c.Script, mistake, o[1]))
			}
			return out
		},
	})
}
