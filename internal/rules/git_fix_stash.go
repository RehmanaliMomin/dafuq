package rules

import (
	"slices"
	"strings"
)

// git's output here is too complicated to be parsed (see thefuck's tests).
var gitFixStashCommands = []string{
	"apply",
	"branch",
	"clear",
	"drop",
	"list",
	"pop",
	"save",
	"show",
}

func init() {
	Register(Rule{
		Name: "git_fix_stash",
		Match: gitSupport(func(c *Command) bool {
			parts := c.ScriptParts()
			if len(parts) > 1 {
				return parts[1] == "stash" && strings.Contains(c.Output, "usage:")
			}
			return false
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) < 3 {
				return nil // Python raises IndexError
			}
			stashCmd := parts[2]
			if fixed := getClosest(stashCmd, gitFixStashCommands, 0.6, false); fixed != "" {
				return one(replaceArgument(c.Script, stashCmd, fixed))
			}
			cmd := slices.Insert(slices.Clone(parts), 2, "save")
			return one(strings.Join(cmd, " "))
		}),
	})
}
