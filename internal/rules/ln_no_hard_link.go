package rules

import (
	"regexp"
	"strings"
)

// ln_no_hard_link suggests a symbolic link when a hard link is not allowed:
//
//	> ln barDir barLink
//	ln: ‘barDir’: hard link not allowed for directory
//	--> ln -s barDir barLink
var lnNoHardLinkRe = regexp.MustCompile(`^ln `)

func init() {
	Register(Rule{
		Name: "ln_no_hard_link",
		Match: sudoMatch(func(c *Command) bool {
			parts := c.ScriptParts()
			return strings.HasSuffix(c.Output, "hard link not allowed for directory") &&
				len(parts) > 0 && parts[0] == "ln"
		}),
		GetNewCommand: sudoNew(func(c *Command) []string {
			return one(lnNoHardLinkRe.ReplaceAllLiteralString(c.Script, "ln -s "))
		}),
	})
}
