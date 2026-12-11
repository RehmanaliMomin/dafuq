package rules

import "strings"

func init() {
	Register(Rule{
		Name: "rm_root",
		Match: sudoMatch(func(c *Command) bool {
			parts := c.ScriptParts()
			return len(parts) > 0 && contains(parts, "rm") && contains(parts, "/") &&
				!strings.Contains(c.Script, "--no-preserve-root") &&
				strings.Contains(c.Output, "--no-preserve-root")
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one(c.Script + " --no-preserve-root")
		}),
		DisabledByDefault: true,
	})
}
