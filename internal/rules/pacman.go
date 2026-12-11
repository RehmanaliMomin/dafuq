package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "pacman",
		Match: func(c *Command) bool {
			return strings.Contains(c.Output, "not found") && len(archlinuxGetPkgfile(c.Script)) > 0
		},
		GetNewCommand: func(c *Command) []string {
			_, pacman := archlinuxEnv()
			if pacman == "" {
				// thefuck formats its module-level `pacman = None` as "None".
				pacman = "None"
			}
			var out []string
			for _, pkg := range archlinuxGetPkgfile(c.Script) {
				out = append(out, shells.Current.And(pacman+" -S "+pkg, c.Script))
			}
			return out
		},
		EnabledByDefaultFn: func() bool {
			enabled, _ := archlinuxEnv()
			return enabled
		},
	})
}
