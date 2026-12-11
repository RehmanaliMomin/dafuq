package rules

import (
	"regexp"
	"strings"
)

const (
	brewUnknownCommandCmdPath = "/Homebrew/Library/Homebrew/cmd"
	brewUnknownCommandTapPath = "/Homebrew/Library/Taps"
)

var brewUnknownCommandRe = regexp.MustCompile(`Error: Unknown command: ([a-z]+)`)

// brewUnknownCommandBrewCommands is _get_brew_commands.
func brewUnknownCommandBrewCommands(prefix string) ([]string, error) {
	names, err := Sys.ListDir(prefix + brewUnknownCommandCmdPath)
	if err != nil {
		return nil, err
	}
	var cmds []string
	for _, n := range names {
		if strings.HasSuffix(n, ".rb") || strings.HasSuffix(n, ".sh") {
			cmds = append(cmds, n[:len(n)-3])
		}
	}
	return cmds, nil
}

// brewUnknownCommandDirNames is _get_directory_names_only.
func brewUnknownCommandDirNames(path string) ([]string, error) {
	names, err := Sys.ListDir(path)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, d := range names {
		if Sys.IsDir(path + "/" + d) {
			dirs = append(dirs, d)
		}
	}
	return dirs, nil
}

// brewUnknownCommandTapCommands is _get_brew_tap_specific_commands.
func brewUnknownCommandTapCommands(prefix string) ([]string, error) {
	var cmds []string
	tapsPath := prefix + brewUnknownCommandTapPath
	users, err := brewUnknownCommandDirNames(tapsPath)
	if err != nil {
		return nil, err
	}
	for _, user := range users {
		taps, err := brewUnknownCommandDirNames(tapsPath + "/" + user)
		if err != nil {
			return nil, err
		}
		for _, tap := range taps {
			if !strings.HasPrefix(tap, "homebrew-") {
				continue
			}
			tapCmdPath := tapsPath + "/" + user + "/" + tap + "/cmd"
			if !Sys.IsDir(tapCmdPath) {
				continue
			}
			names, err := Sys.ListDir(tapCmdPath)
			if err != nil {
				return nil, err
			}
			for _, n := range names {
				if strings.HasPrefix(n, "brew-") && strings.HasSuffix(n, ".rb") {
					n = strings.ReplaceAll(n, "brew-", "")
					cmds = append(cmds, strings.ReplaceAll(n, ".rb", ""))
				}
			}
		}
	}
	return cmds, nil
}

// brewUnknownCommandCommands is _brew_commands.
func brewUnknownCommandCommands() []string {
	if prefix := brewPathPrefix(); prefix != "" {
		cmds, err := brewUnknownCommandBrewCommands(prefix)
		if err == nil {
			var taps []string
			taps, err = brewUnknownCommandTapCommands(prefix)
			if err == nil {
				return append(cmds, taps...)
			}
		}
		// OSError: fall back below.
	}
	// Fallback commands for testing (Based on Homebrew 0.9.5)
	return []string{"info", "home", "options", "install", "uninstall",
		"search", "list", "update", "upgrade", "pin", "unpin",
		"doctor", "create", "edit", "cask"}
}

func init() {
	Register(Rule{
		Name: "brew_unknown_command",
		Match: func(c *Command) bool {
			if !strings.Contains(c.Script, "brew") || !strings.Contains(c.Output, "Unknown command") {
				return false
			}
			m := brewUnknownCommandRe.FindStringSubmatch(c.Output)
			if m == nil {
				return false
			}
			return getClosest(m[1], brewUnknownCommandCommands(), 0.6, true) != ""
		},
		GetNewCommand: func(c *Command) []string {
			m := brewUnknownCommandRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return replaceCommand(c, m[1], brewUnknownCommandCommands())
		},
		EnabledByDefaultFn: brewAvailable,
	})
}
