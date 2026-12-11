package rules

import (
	"regexp"
	"slices"
	"strings"
)

var gitPushArgsRe = regexp.MustCompile(`git push (.*)`)

func init() {
	Register(Rule{
		Name: "git_push",
		Match: gitSupport(func(c *Command) bool {
			return slices.Contains(c.ScriptParts(), "push") &&
				strings.Contains(c.Output, "git push --set-upstream")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			idx := slices.Index(parts, "--set-upstream")
			if idx < 0 {
				idx = slices.Index(parts, "-u")
			}
			if idx >= 0 {
				parts = slices.Delete(parts, idx, idx+1)
				if len(parts) > idx {
					parts = slices.Delete(parts, idx, idx+1)
				}
			} else {
				pushIdx := slices.Index(parts, "push") + 1
				for len(parts) > pushIdx && !strings.HasPrefix(parts[len(parts)-1], "-") {
					parts = parts[:len(parts)-1]
				}
			}
			all := gitPushArgsRe.FindAllStringSubmatch(c.Output, -1)
			if len(all) == 0 {
				return nil
			}
			args := strings.TrimSpace(strings.ReplaceAll(all[len(all)-1][1], "'", `\'`))
			return one(replaceArgument(strings.Join(parts, " "), "push", "push "+args))
		}),
	})
}
