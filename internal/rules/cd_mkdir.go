package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var cdMkdirRe = regexp.MustCompile(`^cd (.*)`)

func init() {
	Register(Rule{
		Name: "cd_mkdir",
		Match: sudoMatch(forApp(func(c *Command) bool {
			out := strings.ToLower(c.Output)
			return strings.HasPrefix(c.Script, "cd ") && containsAny(out,
				"no such file or directory", "cd: can't cd to", "does not exist")
		}, "cd")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			repl := shells.Current.And("mkdir -p ${1}", "cd ${1}")
			return one(cdMkdirRe.ReplaceAllString(c.Script, repl))
		}),
	})
}
