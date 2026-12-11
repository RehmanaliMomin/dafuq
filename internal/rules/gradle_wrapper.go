package rules

import "strings"

func init() {
	Register(Rule{
		Name: "gradle_wrapper",
		Match: forApp(func(c *Command) bool {
			return which(c.ScriptParts()[0]) == "" &&
				strings.Contains(c.Output, "not found") &&
				Sys.IsFile("gradlew")
		}, "gradle"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return one("./gradlew ")
			}
			return one("./gradlew " + strings.Join(parts[1:], " "))
		},
	})
}
