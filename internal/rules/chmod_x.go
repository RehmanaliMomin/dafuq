package rules

import (
	"strings"

	"golang.org/x/sys/unix"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "chmod_x",
		Match: func(c *Command) bool {
			if !strings.HasPrefix(c.Script, "./") ||
				!strings.Contains(strings.ToLower(c.Output), "permission denied") {
				return false
			}
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return false
			}
			return Sys.Exists(parts[0]) && !Sys.Access(parts[0], unix.X_OK)
		},
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return nil
			}
			file := parts[0]
			if len(file) >= 2 {
				file = file[2:]
			} else {
				file = ""
			}
			return one(shells.Current.And("chmod +x "+file, c.Script))
		},
	})
}
