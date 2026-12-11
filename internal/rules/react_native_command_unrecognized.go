package rules

import (
	"regexp"
	"strings"
)

var reactNativeCommandUnrecognizedRe = regexp.MustCompile(`Unrecognized command '(.*)'`)

// reactNativeCommandUnrecognizedCommands is thefuck's _get_commands:
// parses `react-native --help`.
func reactNativeCommandUnrecognizedCommands() []string {
	stdout, _, _ := Sys.Run("react-native", "--help")
	var out []string
	should := false
	for _, line := range readLines(stdout) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(line, "Commands:") {
			should = true
			continue
		}
		if should {
			out = append(out, strings.Split(line, " ")[0])
		}
	}
	return out
}

func init() {
	Register(Rule{
		Name: "react_native_command_unrecognized",
		Match: forApp(func(c *Command) bool {
			return reactNativeCommandUnrecognizedRe.MatchString(c.Output)
		}, "react-native"),
		GetNewCommand: func(c *Command) []string {
			m := reactNativeCommandUnrecognizedRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return replaceCommand(c, m[1], reactNativeCommandUnrecognizedCommands())
		},
	})
}
