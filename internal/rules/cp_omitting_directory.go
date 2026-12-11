package rules

import (
	"regexp"
	"strings"
)

var cpOmittingDirectoryRe = regexp.MustCompile(`^cp`)

func init() {
	Register(Rule{
		Name: "cp_omitting_directory",
		Match: sudoMatch(forApp(func(c *Command) bool {
			out := strings.ToLower(c.Output)
			return strings.Contains(out, "omitting directory") || strings.Contains(out, "is a directory")
		}, "cp")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one(cpOmittingDirectoryRe.ReplaceAllLiteralString(c.Script, "cp -a"))
		}),
	})
}
