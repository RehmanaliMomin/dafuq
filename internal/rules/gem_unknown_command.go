package rules

import (
	"regexp"
	"strings"
)

// Python's `$` (no MULTILINE) also matches before a trailing newline.
var gemUnknownCommandRe = regexp.MustCompile(`Unknown command (.*)\n?$`)

func gemUnknownCommandAllCommands() []string {
	out, _, _ := Sys.Run("gem", "help", "commands")
	var cmds []string
	for _, line := range readLines(out) {
		if strings.HasPrefix(line, "    ") {
			cmds = append(cmds, strings.Split(strings.TrimSpace(line), " ")[0])
		}
	}
	return cmds
}

func init() {
	Register(Rule{
		Name: "gem_unknown_command",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "ERROR:  While executing gem ... (Gem::CommandLineError)") &&
				strings.Contains(c.Output, "Unknown command")
		}, "gem"),
		GetNewCommand: func(c *Command) []string {
			m := gemUnknownCommandRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return replaceCommand(c, m[1], gemUnknownCommandAllCommands())
		},
	})
}
