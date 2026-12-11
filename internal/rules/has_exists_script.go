package rules

import "strings"

func init() {
	Register(Rule{
		Name: "has_exists_script",
		Match: sudoMatch(func(c *Command) bool {
			parts := c.ScriptParts()
			return len(parts) > 0 && Sys.Exists(parts[0]) &&
				strings.Contains(c.Output, "command not found")
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one("./" + c.Script)
		}),
	})
}
