package rules

import (
	"regexp"
	"strings"
)

var rmDirRe = regexp.MustCompile(`\brm (.*)`)

func init() {
	Register(Rule{
		Name: "rm_dir",
		Match: sudoMatch(func(c *Command) bool {
			return strings.Contains(c.Script, "rm") &&
				strings.Contains(strings.ToLower(c.Output), "is a directory")
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			arguments := "-rf"
			if strings.Contains(c.Script, "hdfs") {
				arguments = "-r"
			}
			return one(rmDirRe.ReplaceAllString(c.Script, "rm "+arguments+" ${1}"))
		}),
	})
}
