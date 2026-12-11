package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "npm_run_script",
		Match: forApp(func(c *Command) bool {
			if !strings.Contains(c.Output, "Usage: npm <command>") {
				return false
			}
			parts := c.ScriptParts()
			for _, p := range parts {
				if strings.HasPrefix(p, "ru") {
					return false
				}
			}
			if len(parts) < 2 {
				return false // IndexError in thefuck
			}
			return slices.Contains(npmGetScripts(), parts[1])
		}, "npm"),
		GetNewCommand: func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			if len(parts) == 0 {
				return nil
			}
			parts = slices.Insert(parts, 1, "run-script")
			return one(strings.Join(parts, " "))
		},
		EnabledByDefaultFn: npmAvailable,
	})
}
