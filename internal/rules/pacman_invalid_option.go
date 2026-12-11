package rules

import (
	"regexp"
	"strings"
)

var pacmanInvalidOptionRe = regexp.MustCompile(` -[dfqrstuv]`)

func init() {
	Register(Rule{
		Name: "pacman_invalid_option",
		Match: sudoMatch(forApp(func(c *Command) bool {
			if !strings.HasPrefix(c.Output, "error: invalid option '-") {
				return false
			}
			for _, opt := range "surqfdvt" {
				if strings.Contains(c.Script, " -"+string(opt)) {
					return true
				}
			}
			return false
		}, "pacman")),
		GetNewCommand: func(c *Command) []string {
			option := pacmanInvalidOptionRe.FindString(c.Script)
			if option == "" {
				return nil
			}
			return one(strings.ReplaceAll(c.Script, option, strings.ToUpper(option)))
		},
		// thefuck sets enabled_by_default = archlinux_env(), a (always
		// truthy) tuple, so this rule is effectively always enabled.
	})
}
