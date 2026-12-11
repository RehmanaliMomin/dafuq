package rules

import "strings"

// missingSpaceBeforeSubcommandExecutable is _get_executable: the first
// known executable (longer than one char) the script part starts with.
func missingSpaceBeforeSubcommandExecutable(part string) string {
	for _, e := range Sys.AllExecutables() {
		if len(e) > 1 && strings.HasPrefix(part, e) {
			return e
		}
	}
	return ""
}

func init() {
	Register(Rule{
		Name: "missing_space_before_subcommand",
		Match: func(c *Command) bool {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return false
			}
			return !contains(Sys.AllExecutables(), parts[0]) &&
				missingSpaceBeforeSubcommandExecutable(parts[0]) != ""
		},
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return nil
			}
			e := missingSpaceBeforeSubcommandExecutable(parts[0])
			if e == "" {
				return nil
			}
			return one(strings.Replace(c.Script, e, e+" ", 1))
		},
		Priority: 4000,
	})
}
