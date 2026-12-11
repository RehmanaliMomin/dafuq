package rules

import "strings"

// yumInvalidOperationOperations is _get_operations: the command list printed
// by a bare `yum` after "List of Commands:" (skipping that header and the
// blank line after it, up to the next blank line).
func yumInvalidOperationOperations() []string {
	out, _, _ := Sys.Run("yum")
	lines := readLines(out)
	i := 0
	for i < len(lines) && !strings.HasPrefix(lines[i], "List of Commands:") {
		i++
	}
	i += 2
	var ops []string
	for ; i < len(lines) && strings.TrimSpace(lines[i]) != ""; i++ {
		ops = append(ops, strings.Split(strings.TrimSpace(lines[i]), " ")[0])
	}
	return ops
}

func init() {
	Register(Rule{
		Name: "yum_invalid_operation",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "No such command: ")
		}, "yum")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) < 2 {
				return nil
			}
			invalid := parts[1]
			if invalid == "uninstall" {
				return []string{strings.ReplaceAll(c.Script, "uninstall", "remove")}
			}
			return replaceCommand(c, invalid, yumInvalidOperationOperations())
		}),
		EnabledByDefaultFn: yumAvailable,
	})
}
