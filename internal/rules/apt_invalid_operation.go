package rules

import "strings"

// aptInvalidOperationParseApt is _parse_apt_operations (output of `apt --help`).
func aptInvalidOperationParseApt(lines []string) []string {
	var ops []string
	isCommandsList := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if isCommandsList && line != "" {
			ops = append(ops, strings.Fields(line)[0])
		} else if strings.HasPrefix(line, "Basic commands:") ||
			strings.HasPrefix(line, "Most used commands:") {
			isCommandsList = true
		}
	}
	return ops
}

// aptInvalidOperationParseAptGetAndCache is
// _parse_apt_get_and_cache_operations (`apt-get --help`, `apt-cache --help`).
func aptInvalidOperationParseAptGetAndCache(lines []string) []string {
	var ops []string
	isCommandsList := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if isCommandsList {
			if line == "" {
				return ops
			}
			ops = append(ops, strings.Fields(line)[0])
		} else if strings.HasPrefix(line, "Commands:") ||
			strings.HasPrefix(line, "Most used commands:") {
			isCommandsList = true
		}
	}
	return ops
}

func aptInvalidOperationGetOperations(app string) []string {
	out, _, _ := Sys.Run(app, "--help")
	lines := readLines(out)
	if app == "apt" {
		return aptInvalidOperationParseApt(lines)
	}
	return aptInvalidOperationParseAptGetAndCache(lines)
}

func init() {
	Register(Rule{
		Name: "apt_invalid_operation",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "E: Invalid operation")
		}, "apt", "apt-get", "apt-cache")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			fields := strings.Fields(c.Output)
			if len(fields) == 0 {
				return nil
			}
			invalid := fields[len(fields)-1]
			if invalid == "uninstall" {
				return []string{strings.ReplaceAll(c.Script, "uninstall", "remove")}
			}
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return nil
			}
			return replaceCommand(c, invalid, aptInvalidOperationGetOperations(parts[0]))
		}),
		EnabledByDefaultFn: aptAvailable,
	})
}
