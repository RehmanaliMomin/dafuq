package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_diff_no_index",
		Match: gitSupport(func(c *Command) bool {
			files := 0
			if parts := c.ScriptParts(); len(parts) > 2 {
				for _, arg := range parts[2:] {
					if !strings.HasPrefix(arg, "-") {
						files++
					}
				}
			}
			return strings.Contains(c.Script, "diff") &&
				!strings.Contains(c.Script, "--no-index") &&
				files == 2
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			return one(replaceArgument(c.Script, "diff", "diff --no-index"))
		}),
	})
}
