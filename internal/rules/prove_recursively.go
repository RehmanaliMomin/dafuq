package rules

import (
	"slices"
	"strings"
)

func proveRecursivelyIsRecursive(part string) bool {
	if part == "--recurse" {
		return true
	}
	return !strings.HasPrefix(part, "--") && strings.HasPrefix(part, "-") && strings.Contains(part, "r")
}

func proveRecursivelyIsDir(part string) bool {
	return !strings.HasPrefix(part, "-") && Sys.IsDir(part)
}

func init() {
	Register(Rule{
		Name: "prove_recursively",
		Match: forApp(func(c *Command) bool {
			if !strings.Contains(c.Output, "NOTESTS") {
				return false
			}
			args := c.ScriptParts()[1:]
			return !slices.ContainsFunc(args, proveRecursivelyIsRecursive) &&
				slices.ContainsFunc(args, proveRecursivelyIsDir)
		}, "prove"),
		GetNewCommand: func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			parts = slices.Insert(parts, min(1, len(parts)), "-r")
			return one(strings.Join(parts, " "))
		},
	})
}
