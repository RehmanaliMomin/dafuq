package rules

import "strings"

func init() {
	Register(Rule{
		Name: "man",
		Match: forAppAtLeast(func(c *Command) bool {
			return true
		}, 1, "man"),
		GetNewCommand: func(c *Command) []string {
			if strings.Contains(c.Script, "3") {
				return one(strings.ReplaceAll(c.Script, "3", "2"))
			}
			if strings.Contains(c.Script, "2") {
				return one(strings.ReplaceAll(c.Script, "2", "3"))
			}
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return nil
			}
			lastArg := parts[len(parts)-1]
			helpCommand := lastArg + " --help"

			// No man page for last_arg: suggest `last_arg --help` only.
			if strings.TrimSpace(c.Output) == "No manual entry for "+lastArg {
				return []string{helpCommand}
			}

			withSection := func(sec string) string {
				out := make([]string, 0, len(parts)+1)
				out = append(out, parts[0], sec)
				out = append(out, parts[1:]...)
				return strings.Join(out, "")
			}
			return []string{withSection(" 3 "), withSection(" 2 "), helpCommand}
		},
	})
}
