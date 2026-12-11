package rules

import (
	"slices"
	"strings"
)

// systemctl fixes misordered arguments ("Unknown operation 'nginx'.").
func init() {
	Register(Rule{
		Name: "systemctl",
		Match: sudoMatch(forApp(func(c *Command) bool {
			cmd := c.ScriptParts()
			idx := slices.Index(cmd, "systemctl")
			return len(cmd) > 0 && strings.Contains(c.Output, "Unknown operation '") &&
				idx >= 0 && len(cmd)-idx == 3
		}, "systemctl")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			cmd := slices.Clone(c.ScriptParts())
			if len(cmd) < 2 {
				return nil
			}
			n := len(cmd)
			cmd[n-1], cmd[n-2] = cmd[n-2], cmd[n-1]
			return one(strings.Join(cmd, " "))
		}),
	})
}
