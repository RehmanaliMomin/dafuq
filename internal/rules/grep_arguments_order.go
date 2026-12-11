package rules

import (
	"slices"
	"strings"
)

func grepArgumentsOrderActualFile(parts []string) (string, bool) {
	if len(parts) < 2 {
		return "", false
	}
	for _, p := range parts[1:] {
		if Sys.IsFile(p) || Sys.IsDir(p) {
			return p, true
		}
	}
	return "", false
}

func init() {
	Register(Rule{
		Name: "grep_arguments_order",
		Match: forApp(func(c *Command) bool {
			f, ok := grepArgumentsOrderActualFile(c.ScriptParts())
			return strings.Contains(c.Output, ": No such file or directory") && ok && f != ""
		}, "grep", "egrep"),
		GetNewCommand: func(c *Command) []string {
			actual, ok := grepArgumentsOrderActualFile(c.ScriptParts())
			if !ok {
				return nil
			}
			parts := slices.Clone(c.ScriptParts())
			// Moves file to the end of the script:
			i := slices.Index(parts, actual)
			parts = append(slices.Delete(parts, i, i+1), actual)
			return one(strings.Join(parts, " "))
		},
	})
}
