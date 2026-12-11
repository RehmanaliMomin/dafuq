package rules

import "strings"

// java fixes `java foo.java` (Error: Could not find or load main class foo.java).
func init() {
	Register(Rule{
		Name: "java",
		Match: forApp(func(c *Command) bool {
			return strings.HasSuffix(c.Script, ".java")
		}, "java"),
		GetNewCommand: func(c *Command) []string {
			// command.script[:-5] (code points)
			r := []rune(c.Script)
			if len(r) < 5 {
				return one("")
			}
			return one(string(r[:len(r)-5]))
		},
	})
}
