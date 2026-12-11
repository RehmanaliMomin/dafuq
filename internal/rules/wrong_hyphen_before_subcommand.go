package rules

import "strings"

func init() {
	Register(Rule{
		Name: "wrong_hyphen_before_subcommand",
		Match: sudoMatch(func(c *Command) bool {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return false
			}
			first := parts[0]
			execs := Sys.AllExecutables()
			if !strings.Contains(first, "-") || contains(execs, first) {
				return false
			}
			cmd, _, _ := strings.Cut(first, "-")
			return contains(execs, cmd)
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one(strings.Replace(c.Script, "-", " ", 1))
		}),
		Priority:       4500,
		OutputOptional: true,
	})
}
