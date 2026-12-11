package rules

import "strings"

// thefuck's regexes use lookaheads, which RE2 lacks, so they are matched by
// hand:
//
//	warning_regex = r'Warning: (?:.(?!is ))+ is already installed and up-to-date'
//	message_regex = r'To reinstall (?:(?!, ).)+, run `brew reinstall [^`]+`'

const (
	brewReinstallWarnPrefix = "Warning: "
	brewReinstallWarnSuffix = " is already installed and up-to-date"
	brewReinstallMsgPrefix  = "To reinstall "
	brewReinstallMsgSuffix  = ", run `brew reinstall "
)

// brewReinstallWarning reports warning_regex.search(output).
func brewReinstallWarning(output string) bool {
	for i := 0; ; {
		idx := strings.Index(output[i:], brewReinstallWarnPrefix)
		if idx < 0 {
			return false
		}
		start := i + idx + len(brewReinstallWarnPrefix)
		i = i + idx + 1
		// (?:.(?!is ))+ consumes at least one non-newline char; no "is "
		// may begin after the first consumed char. Any longer span would
		// contain the suffix's own "is ", so only the first suffix counts.
		if start >= len(output) {
			continue
		}
		e := strings.Index(output[start+1:], brewReinstallWarnSuffix)
		if e < 0 {
			continue
		}
		end := start + 1 + e
		span := output[start:end]
		if strings.Contains(span, "\n") || strings.Contains(output[start+1:end], "is ") {
			continue
		}
		return true
	}
}

// brewReinstallMessage reports message_regex.search(output).
func brewReinstallMessage(output string) bool {
	for i := 0; ; {
		idx := strings.Index(output[i:], brewReinstallMsgPrefix)
		if idx < 0 {
			return false
		}
		start := i + idx + len(brewReinstallMsgPrefix)
		i = i + idx + 1
		// (?:(?!, ).)+ : at least one non-newline char, none starting ", ".
		// The span must end at the first ", " after start.
		if strings.HasPrefix(output[start:], ", ") || start >= len(output) {
			continue
		}
		e := strings.Index(output[start+1:], ", ")
		if e < 0 {
			continue
		}
		end := start + 1 + e
		if strings.Contains(output[start:end], "\n") ||
			!strings.HasPrefix(output[end:], brewReinstallMsgSuffix) {
			continue
		}
		rest := output[end+len(brewReinstallMsgSuffix):]
		// [^`]+`
		if rest == "" || rest[0] == '`' || !strings.Contains(rest, "`") {
			continue
		}
		return true
	}
}

func init() {
	Register(Rule{
		Name: "brew_reinstall",
		Match: forAppAtLeast(func(c *Command) bool {
			return strings.Contains(c.Script, "install") &&
				brewReinstallWarning(c.Output) &&
				brewReinstallMessage(c.Output)
		}, 2, "brew"),
		GetNewCommand: func(c *Command) []string {
			return one(strings.ReplaceAll(c.Script, "install", "reinstall"))
		},
	})
}
