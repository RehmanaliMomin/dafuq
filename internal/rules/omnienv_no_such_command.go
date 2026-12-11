package rules

import (
	"regexp"
	"strings"
)

var (
	omnienvNoSuchCommandApps = []string{"goenv", "nodenv", "pyenv", "rbenv"}
	omnienvNoSuchCommandRe   = regexp.MustCompile("env: no such command ['`]([^']*)'")
	// COMMON_TYPOS
	omnienvNoSuchCommandTypos = map[string][]string{
		"list":   {"versions", "install --list"},
		"remove": {"uninstall"},
	}
)

// omnienvNoSuchCommandAppCommands is get_app_commands.
func omnienvNoSuchCommandAppCommands(app string) []string {
	out, _, _ := Sys.Run(app, "commands")
	var cmds []string
	for _, line := range readLines(out) {
		cmds = append(cmds, strings.TrimSpace(line))
	}
	return cmds
}

func init() {
	Register(Rule{
		Name: "omnienv_no_such_command",
		Match: forAppAtLeast(func(c *Command) bool {
			return strings.Contains(c.Output, "env: no such command ")
		}, 1, omnienvNoSuchCommandApps...),
		GetNewCommand: func(c *Command) []string {
			m := omnienvNoSuchCommandRe.FindStringSubmatch(c.Output)
			parts := c.ScriptParts()
			if m == nil || len(parts) == 0 {
				return nil
			}
			broken := m[1]
			var matched []string
			for _, typo := range omnienvNoSuchCommandTypos[broken] {
				matched = append(matched, replaceArgument(c.Script, broken, typo))
			}
			cmds := omnienvNoSuchCommandAppCommands(parts[0])
			return append(matched, replaceCommand(c, broken, cmds)...)
		},
		EnabledByDefaultFn: func() bool {
			for _, a := range omnienvNoSuchCommandApps {
				if which(a) != "" {
					return true
				}
			}
			return false
		},
	})
}
