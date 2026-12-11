package rules

import "slices"

var gitHookBypassCommands = []string{"am", "commit", "push"}

func init() {
	Register(Rule{
		Name: "git_hook_bypass",
		Match: gitSupport(func(c *Command) bool {
			for _, h := range gitHookBypassCommands {
				if slices.Contains(c.ScriptParts(), h) {
					return true
				}
			}
			return false
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			for _, h := range gitHookBypassCommands {
				if slices.Contains(c.ScriptParts(), h) {
					return one(replaceArgument(c.Script, h, h+" --no-verify"))
				}
			}
			return nil // Python raises StopIteration
		}),
		Priority:       1100,
		OutputOptional: true,
	})
}
