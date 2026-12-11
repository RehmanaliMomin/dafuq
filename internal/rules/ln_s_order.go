package rules

import (
	"slices"
	"strings"
)

// lnSOrderDestination: when arguments order is wrong the first argument
// will be the destination.
func lnSOrderDestination(parts []string) (string, bool) {
	for _, p := range parts {
		if p != "ln" && p != "-s" && p != "--symbolic" && Sys.Exists(p) {
			return p, true
		}
	}
	return "", false
}

func init() {
	Register(Rule{
		Name: "ln_s_order",
		Match: sudoMatch(func(c *Command) bool {
			parts := c.ScriptParts()
			if len(parts) == 0 || parts[0] != "ln" {
				return false
			}
			if !contains(parts, "-s") && !contains(parts, "--symbolic") {
				return false
			}
			if !strings.Contains(c.Output, "File exists") {
				return false
			}
			d, ok := lnSOrderDestination(parts)
			return ok && d != ""
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			dest, ok := lnSOrderDestination(c.ScriptParts())
			if !ok {
				return nil
			}
			parts := slices.Clone(c.ScriptParts())
			i := slices.Index(parts, dest)
			parts = append(slices.Delete(parts, i, i+1), dest)
			return one(strings.Join(parts, " "))
		}),
	})
}
