package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var touchPathRe = regexp.MustCompile(`touch: (?:cannot touch ')?(.+)/.+'?:`)

func init() {
	Register(Rule{
		Name: "touch",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "No such file or directory")
		}, "touch"),
		GetNewCommand: func(c *Command) []string {
			m := touchPathRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return one(shells.Current.And("mkdir -p "+m[1], c.Script))
		},
	})
}
