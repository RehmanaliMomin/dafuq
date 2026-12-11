package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "git_rm_local_modifications",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, " rm ") &&
				strings.Contains(c.Output, "error: the following file has local modifications") &&
				strings.Contains(c.Output, "use --cached to keep the file, or -f to force removal")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			idx := slices.Index(parts, "rm")
			if idx < 0 {
				return nil // Python raises ValueError
			}
			idx++
			parts = slices.Insert(parts, idx, "--cached")
			out := []string{strings.Join(parts, " ")}
			parts[idx] = "-f"
			return append(out, strings.Join(parts, " "))
		}),
	})
}
