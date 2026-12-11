package rules

import (
	"regexp"
	"strings"
)

var (
	dnfNoSuchCommandRe          = regexp.MustCompile(`No such command: (.*)\.`)
	dnfNoSuchCommandOperationRe = regexp.MustCompile(`(?m)^([a-z-]+) +`)
)

func dnfNoSuchCommandOperations() []string {
	out, _, _ := Sys.Run("dnf", "--help")
	var ops []string
	for _, m := range dnfNoSuchCommandOperationRe.FindAllStringSubmatch(out, -1) {
		ops = append(ops, m[1])
	}
	return ops
}

func init() {
	Register(Rule{
		Name: "dnf_no_such_command",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.Contains(strings.ToLower(c.Output), "no such command")
		}, "dnf")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			m := dnfNoSuchCommandRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return replaceCommand(c, m[1], dnfNoSuchCommandOperations())
		}),
		EnabledByDefaultFn: dnfAvailable,
	})
}
