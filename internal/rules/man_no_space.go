package rules

import "strings"

func init() {
	Register(Rule{
		Name: "man_no_space",
		Match: func(c *Command) bool {
			return strings.HasPrefix(c.Script, "man") &&
				strings.Contains(strings.ToLower(c.Output), "command not found")
		},
		GetNewCommand: func(c *Command) []string {
			// u'man {}'.format(command.script[3:]) (code points)
			r := []rune(c.Script)
			rest := ""
			if len(r) > 3 {
				rest = string(r[3:])
			}
			return one("man " + rest)
		},
		Priority: 2000,
	})
}
