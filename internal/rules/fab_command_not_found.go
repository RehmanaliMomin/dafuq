package rules

import "strings"

// fabCommandNotFoundBetween is thefuck's _get_between: first words of the
// non-empty lines after the line containing start, up to the line
// containing end (if given).
func fabCommandNotFoundBetween(content, start, end string) []string {
	var out []string
	should := false
	for _, line := range strings.Split(content, "\n") {
		if strings.Contains(line, start) {
			should = true
			continue
		}
		if end != "" && strings.Contains(line, end) {
			return out
		}
		if should && line != "" {
			out = append(out, strings.Split(strings.TrimSpace(line), " ")[0])
		}
	}
	return out
}

func init() {
	Register(Rule{
		Name: "fab_command_not_found",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "Warning: Command(s) not found:")
		}, "fab"),
		GetNewCommand: func(c *Command) []string {
			notFound := fabCommandNotFoundBetween(c.Output,
				"Warning: Command(s) not found:", "Available commands:")
			possible := fabCommandNotFoundBetween(c.Output, "Available commands:", "")
			script := c.Script
			for _, nf := range notFound {
				fix := getClosest(nf, possible, 0.6, true)
				if fix == "" {
					return nil // thefuck raises IndexError on an empty list
				}
				script = strings.ReplaceAll(script, " "+nf, " "+fix)
			}
			return one(script)
		},
	})
}
