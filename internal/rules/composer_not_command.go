package rules

import (
	"regexp"
	"slices"
	"strings"
)

var (
	composerNotCommandBrokenRe = regexp.MustCompile(`Command "([^']*)" is not defined`)
	composerNotCommandThisRe   = regexp.MustCompile(`Did you mean this\?[^\n]*\n\s*([^\n]*)`)
	composerNotCommandOneOfRe  = regexp.MustCompile(`Did you mean one of these\?[^\n]*\n\s*([^\n]*)`)
)

func composerNotCommandRequire(c *Command) bool {
	return slices.Contains(c.ScriptParts(), "install") &&
		strings.Contains(strings.ToLower(c.Output), "composer require")
}

func init() {
	Register(Rule{
		Name: "composer_not_command",
		Match: forApp(func(c *Command) bool {
			out := strings.ToLower(c.Output)
			return strings.Contains(out, "did you mean this?") ||
				strings.Contains(out, "did you mean one of these?") ||
				composerNotCommandRequire(c)
		}, "composer"),
		GetNewCommand: func(c *Command) []string {
			var broken, fixed string
			if composerNotCommandRequire(c) {
				broken, fixed = "install", "require"
			} else {
				b := composerNotCommandBrokenRe.FindStringSubmatch(c.Output)
				if b == nil {
					return nil
				}
				broken = b[1]
				n := composerNotCommandThisRe.FindStringSubmatch(c.Output)
				if n == nil {
					n = composerNotCommandOneOfRe.FindStringSubmatch(c.Output)
				}
				if n == nil {
					return nil
				}
				fixed = strings.TrimSpace(n[1])
			}
			return one(replaceArgument(c.Script, broken, fixed))
		},
	})
}
