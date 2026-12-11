package rules

import "strings"

func init() {
	Register(Rule{
		Name: "pacman_not_found",
		Match: func(c *Command) bool {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return false
			}
			isPacman := parts[0] == "pacman" || parts[0] == "yay" || parts[0] == "pikaur" ||
				parts[0] == "yaourt" || (len(parts) >= 2 && parts[0] == "sudo" && parts[1] == "pacman")
			return isPacman && strings.Contains(c.Output, "error: target not found:")
		},
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return nil
			}
			pgr := parts[len(parts)-1]
			return replaceCommand(c, pgr, archlinuxGetPkgfile(pgr))
		},
		EnabledByDefaultFn: func() bool {
			enabled, _ := archlinuxEnv()
			return enabled
		},
	})
}
