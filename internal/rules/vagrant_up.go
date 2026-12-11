package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "vagrant_up",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(strings.ToLower(c.Output), "run `vagrant up`")
		}, "vagrant"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			startAll := shells.Current.And("vagrant up", c.Script)
			if len(parts) < 3 {
				return one(startAll)
			}
			return []string{shells.Current.And("vagrant up "+parts[2], c.Script), startAll}
		},
	})
}
