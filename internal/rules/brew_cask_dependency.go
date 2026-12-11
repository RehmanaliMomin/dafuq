package rules

import (
	"slices"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func brewCaskDependencyInstallLines(output string) []string {
	var lines []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "brew cask install") {
			lines = append(lines, line)
		}
	}
	return lines
}

func init() {
	Register(Rule{
		Name: "brew_cask_dependency",
		Match: forApp(func(c *Command) bool {
			return slices.Contains(c.ScriptParts(), "install") &&
				strings.Contains(c.Output, "brew cask install")
		}, "brew"),
		GetNewCommand: func(c *Command) []string {
			lines := brewCaskDependencyInstallLines(c.Output)
			if len(lines) == 0 {
				return nil // IndexError in thefuck
			}
			script := lines[0]
			if len(lines) > 1 {
				script = shells.Current.And(lines...)
			}
			return one(shells.Current.And(script, c.Script))
		},
		EnabledByDefaultFn: brewAvailable,
	})
}
