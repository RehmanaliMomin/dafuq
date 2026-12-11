package rules

import (
	"regexp"
	"strings"
)

var brewInstallRe = regexp.MustCompile(`Warning: No available formula with the name "(?:[^"]+)". Did you mean (.+)\?`)

func brewInstallSuggestions(s string) []string {
	return strings.Split(strings.ReplaceAll(s, " or ", ", "), ", ")
}

func init() {
	Register(Rule{
		Name: "brew_install",
		Match: forAppAtLeast(func(c *Command) bool {
			return strings.Contains(c.Script, "install") &&
				strings.Contains(c.Output, "No available formula") &&
				strings.Contains(c.Output, "Did you mean")
		}, 2, "brew"),
		GetNewCommand: func(c *Command) []string {
			m := brewInstallRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			var out []string
			for _, formula := range brewInstallSuggestions(m[1]) {
				out = append(out, "brew install "+formula)
			}
			return out
		},
		EnabledByDefaultFn: brewAvailable,
	})
}
