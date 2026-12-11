package rules

import "strings"

var sudoPatterns = []string{
	"permission denied",
	"eacces",
	"pkg: insufficient privileges",
	"you cannot perform this operation unless you are root",
	"non-root users cannot",
	"operation not permitted",
	"not super-user",
	"superuser privilege",
	"root privilege",
	"this command has to be run under the root user.",
	"this operation requires root.",
	"requested operation requires superuser privilege",
	"must be run as root",
	"must run as root",
	"must be superuser",
	"must be root",
	"need to be root",
	"need root",
	"needs to be run as root",
	"only root can ",
	"you don't have access to the history db.",
	"authentication is required",
	"edspermissionerror",
	"you don't have write permissions",
	"use `sudo`",
	"sudorequirederror",
	"error: insufficient privileges",
	"updatedb: can not open a temporary file",
}

func init() {
	Register(Rule{
		Name: "sudo",
		Match: func(c *Command) bool {
			parts := c.ScriptParts()
			if len(parts) > 0 && !contains(parts, "&&") && parts[0] == "sudo" {
				return false
			}
			return containsAny(strings.ToLower(c.Output), sudoPatterns...)
		},
		GetNewCommand: func(c *Command) []string {
			if strings.Contains(c.Script, "&&") {
				var kept []string
				for _, p := range c.ScriptParts() {
					if p != "sudo" {
						kept = append(kept, p)
					}
				}
				return one(`sudo sh -c "` + strings.Join(kept, " ") + `"`)
			}
			if strings.Contains(c.Script, ">") {
				return one(`sudo sh -c "` + strings.ReplaceAll(c.Script, `"`, `\"`) + `"`)
			}
			return one("sudo " + c.Script)
		},
	})
}
