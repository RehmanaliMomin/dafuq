package rules

import "strings"

// npmWrongCommandWrong is _get_wrong_command: the first non-option argument.
func npmWrongCommandWrong(parts []string) string {
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts[1:] {
		if !strings.HasPrefix(p, "-") {
			return p
		}
	}
	return ""
}

// npmWrongCommandAvailable is _get_available_commands.
func npmWrongCommandAvailable(stdout string) []string {
	var cmds []string
	listing := false
	for _, line := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(line, "where <command> is one of:") {
			listing = true
		} else if listing {
			if line == "" {
				break
			}
			for _, cmd := range strings.Split(line, ", ") {
				if s := strings.TrimSpace(cmd); s != "" {
					cmds = append(cmds, s)
				}
			}
		}
	}
	return cmds
}

func init() {
	Register(Rule{
		Name: "npm_wrong_command",
		Match: sudoMatch(forApp(func(c *Command) bool {
			parts := c.ScriptParts()
			return parts[0] == "npm" &&
				strings.Contains(c.Output, "where <command> is one of:") &&
				npmWrongCommandWrong(parts) != ""
		}, "npm")),
		GetNewCommand: func(c *Command) []string {
			cmds := npmWrongCommandAvailable(c.Output)
			wrong := npmWrongCommandWrong(c.ScriptParts())
			if len(cmds) == 0 {
				return nil // IndexError in thefuck's get_closest
			}
			fixed := getClosest(wrong, cmds, 0.6, true)
			return one(replaceArgument(c.Script, wrong, fixed))
		},
		EnabledByDefaultFn: npmAvailable,
	})
}
