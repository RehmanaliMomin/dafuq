package rules

import (
	"slices"
	"strings"
)

func init() {
	Register(Rule{
		Name: "choco_install",
		Match: forApp(func(c *Command) bool {
			return (strings.HasPrefix(c.Script, "choco install") || slices.Contains(c.ScriptParts(), "cinst")) &&
				strings.Contains(c.Output, "Installing the following packages")
		}, "choco", "cinst"),
		GetNewCommand: func(c *Command) []string {
			// Find the argument that is the package name.
			for _, part := range c.ScriptParts() {
				if part != "choco" && part != "cinst" && part != "install" &&
					// Leading hyphens are parameters; some packages contain them though
					!strings.HasPrefix(part, "-") &&
					// These are certainly parameters
					!strings.Contains(part, "=") && !strings.Contains(part, "/") {
					return one(strings.ReplaceAll(c.Script, part, part+".install"))
				}
			}
			return nil
		},
		EnabledByDefaultFn: func() bool { return which("choco") != "" || which("cinst") != "" },
	})
}
