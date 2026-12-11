package rules

import "strings"

// goUnknownCommandGolangCommands is get_golang_commands: the subcommands
// listed after "The commands are:" in `go`'s usage (printed on stderr).
func goUnknownCommandGolangCommands() []string {
	_, stderr, _ := Sys.Run("go")
	lines := splitLines(stderr)
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	// dropwhile(line != "The commands are:"), then islice(2, None).
	start := len(lines)
	for i, line := range lines {
		if line == "The commands are:" {
			start = i + 2
			break
		}
	}
	var cmds []string
	for i := start; i < len(lines) && lines[i] != ""; i++ {
		cmds = append(cmds, strings.Split(lines[i], " ")[0])
	}
	return cmds
}

func init() {
	Register(Rule{
		Name: "go_unknown_command",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "unknown command")
		}, "go"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) < 2 {
				return nil
			}
			cmds := goUnknownCommandGolangCommands()
			if len(cmds) == 0 {
				// get_closest(..., fallback_to_first=True) raises on an empty list.
				return nil
			}
			closest := getClosest(parts[1], cmds, 0.6, true)
			return one(replaceArgument(c.Script, parts[1], closest))
		},
	})
}
