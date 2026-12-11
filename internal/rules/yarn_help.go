package rules

import (
	"regexp"
	"strings"
)

var yarnHelpRe = regexp.MustCompile(`Visit ([^ ]*) for documentation about this command.`)

// yarnHelpOpenCommand is thefuck.system.open_command.
func yarnHelpOpenCommand(arg string) string {
	if Sys.GOOS == "windows" {
		return "cmd /c start " + arg
	}
	if which("xdg-open") != "" {
		return "xdg-open " + arg
	}
	return "open " + arg
}

func init() {
	Register(Rule{
		Name: "yarn_help",
		Match: forAppAtLeast(func(c *Command) bool {
			return c.ScriptParts()[1] == "help" &&
				strings.Contains(c.Output, "for documentation about this command.")
		}, 2, "yarn"),
		GetNewCommand: func(c *Command) []string {
			m := yarnHelpRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return one(yarnHelpOpenCommand(m[1]))
		},
	})
}
