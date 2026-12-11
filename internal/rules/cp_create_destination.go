package rules

import (
	"strings"
	"unicode"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "cp_create_destination",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "No such file or directory") ||
				strings.HasPrefix(c.Output, "cp: directory") &&
					strings.HasSuffix(strings.TrimRightFunc(c.Output, unicode.IsSpace), "does not exist")
		}, "cp", "mv"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return nil
			}
			return one(shells.Current.And("mkdir -p "+parts[len(parts)-1], c.Script))
		},
	})
}
