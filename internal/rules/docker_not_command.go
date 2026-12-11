package rules

import (
	"regexp"
	"strings"
)

// Python's \w is Unicode-aware, hence the explicit classes.
var dockerNotCommandWrongRe = regexp.MustCompile(`docker: '([\p{L}\p{N}_]+)' is not a docker command.`)

// dockerNotCommandParse is thefuck's _parse_commands: skip to the line
// starting with startsWith, then take the following non-blank lines' first
// words.
func dockerNotCommandParse(lines []string, startsWith string) []string {
	i := 0
	for i < len(lines) && !strings.HasPrefix(lines[i], startsWith) {
		i++
	}
	i++ // islice(lines, 1, None)
	out := []string{}
	for ; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			break
		}
		out = append(out, strings.Split(line, " ")[0])
	}
	return out
}

// dockerNotCommandCommands is thefuck's get_docker_commands.
func dockerNotCommandCommands() []string {
	stdout, stderr, _ := Sys.Run("docker")
	// Old docker prints its help to stdout, newer versions to stderr.
	lines := readLines(stdout)
	if len(lines) == 0 {
		lines = readLines(stderr)
	}
	// Only newer versions of docker have management commands in the help.
	var management []string
	if contains(lines, "Management Commands:\n") {
		management = dockerNotCommandParse(lines, "Management Commands:")
	}
	return append(management, dockerNotCommandParse(lines, "Commands:")...)
}

func init() {
	Register(Rule{
		Name: "docker_not_command",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "is not a docker command") ||
				strings.Contains(c.Output, "Usage:\tdocker")
		}, "docker")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			parts := c.ScriptParts()
			if strings.Contains(c.Output, "Usage:") && len(parts) > 1 {
				if len(parts) < 3 {
					return nil // thefuck raises IndexError on script_parts[2]
				}
				sub := dockerNotCommandParse(strings.Split(c.Output, "\n"), "Commands:")
				return replaceCommand(c, parts[2], sub)
			}
			m := dockerNotCommandWrongRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return replaceCommand(c, m[1], dockerNotCommandCommands())
		}),
	})
}
