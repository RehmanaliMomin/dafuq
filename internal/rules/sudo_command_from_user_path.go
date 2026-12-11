package rules

import (
	"regexp"
	"strings"
)

var sudoCommandFromUserPathRe = regexp.MustCompile(`sudo: (.*): command not found`)

// sudoCommandFromUserPathName is _get_command_name ("" when absent).
func sudoCommandFromUserPathName(output string) (string, bool) {
	m := sudoCommandFromUserPathRe.FindStringSubmatch(output)
	if m == nil {
		return "", false
	}
	return m[1], true
}

func init() {
	Register(Rule{
		Name: "sudo_command_from_user_path",
		Match: forApp(func(c *Command) bool {
			if !strings.Contains(c.Output, "command not found") {
				return false
			}
			name, ok := sudoCommandFromUserPathName(c.Output)
			return ok && which(name) != ""
		}, "sudo"),
		GetNewCommand: func(c *Command) []string {
			name, ok := sudoCommandFromUserPathName(c.Output)
			if !ok {
				return nil
			}
			return one(replaceArgument(c.Script, name, `env "PATH=$PATH" `+name))
		},
	})
}
