package rules

import (
	"regexp"
	"strings"
)

var npmMissingScriptRe = regexp.MustCompile(`.*missing script: (.*)\n`)

// npmMissingScriptRunPart reports any(part.startswith('ru') for part in parts).
func npmMissingScriptRunPart(c *Command) bool {
	for _, p := range c.ScriptParts() {
		if strings.HasPrefix(p, "ru") {
			return true
		}
	}
	return false
}

func init() {
	Register(Rule{
		Name: "npm_missing_script",
		Match: forApp(func(c *Command) bool {
			return npmMissingScriptRunPart(c) &&
				strings.Contains(c.Output, "npm ERR! missing script: ")
		}, "npm"),
		GetNewCommand: func(c *Command) []string {
			m := npmMissingScriptRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return replaceCommand(c, m[1], npmGetScripts())
		},
		EnabledByDefaultFn: npmAvailable,
	})
}
