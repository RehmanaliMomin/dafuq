package rules

import "strings"

// python_command prefixes `python` when the script is not executable or was
// interpreted as a shell script.
func init() {
	Register(Rule{
		Name: "python_command",
		Match: sudoMatch(func(c *Command) bool {
			parts := c.ScriptParts()
			return len(parts) > 0 && strings.HasSuffix(parts[0], ".py") &&
				containsAny(c.Output, "Permission denied", "command not found")
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one("python " + c.Script)
		}),
	})
}
