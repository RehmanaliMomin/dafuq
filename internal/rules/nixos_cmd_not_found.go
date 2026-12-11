package rules

import (
	"regexp"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var nixosCmdNotFoundRe = regexp.MustCompile(`nix-env -iA ([^\s]*)`)

func init() {
	Register(Rule{
		Name: "nixos_cmd_not_found",
		Match: func(c *Command) bool {
			return nixosCmdNotFoundRe.MatchString(c.Output)
		},
		GetNewCommand: func(c *Command) []string {
			m := nixosCmdNotFoundRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return one(shells.Current.And("nix-env -iA "+m[1], c.Script))
		},
		EnabledByDefaultFn: nixAvailable,
	})
}
