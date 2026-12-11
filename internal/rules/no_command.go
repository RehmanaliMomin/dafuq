package rules

import (
	"strings"
)

func init() {
	Register(Rule{
		Name: "no_command",
		Match: sudoMatch(func(c *Command) bool {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return false
			}
			return which(parts[0]) == "" &&
				containsAny(c.Output, "not found", "is not recognized as") &&
				len(getCloseMatches(parts[0], Sys.AllExecutables(), 0.6)) > 0
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			old := c.ScriptParts()[0]
			var used []string
			for _, s := range Sys.HistoryWithoutCurrent(c) {
				used = append(used, strings.SplitN(s, " ", 2)[0])
			}
			var cmds []string
			if already := getClosest(old, used, 0.6, false); already != "" {
				cmds = append(cmds, already)
			}
			for _, x := range getCloseMatches(old, Sys.AllExecutables(), 0.6) {
				if !contains(cmds, x) {
					cmds = append(cmds, x)
				}
			}
			out := make([]string, len(cmds))
			for i, x := range cmds {
				out[i] = strings.Replace(c.Script, old, x, 1)
			}
			return out
		}),
		Priority: 3000,
	})
}
