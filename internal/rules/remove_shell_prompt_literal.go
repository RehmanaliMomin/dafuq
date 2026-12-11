package rules

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// remove_shell_prompt_literal fixes commands copied from docs together with
// the "$ " prompt (bash: $: command not found...).

// removeShellPromptLiteralIsSpace approximates Python's str-pattern \s
// (str.isspace), which also covers the \x1c-\x1f separators Go omits.
func removeShellPromptLiteralIsSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

// removeShellPromptLiteralHasPrompt is re.search(r"^[\s]*\$ [\S]+", script),
// written by hand because Go's \s is ASCII-only.
func removeShellPromptLiteralHasPrompt(script string) bool {
	s := strings.TrimLeftFunc(script, removeShellPromptLiteralIsSpace)
	if !strings.HasPrefix(s, "$ ") {
		return false
	}
	r, size := utf8.DecodeRuneInString(s[2:])
	return size > 0 && !removeShellPromptLiteralIsSpace(r)
}

func init() {
	Register(Rule{
		Name: "remove_shell_prompt_literal",
		Match: func(c *Command) bool {
			return strings.Contains(c.Output, "$: command not found") &&
				removeShellPromptLiteralHasPrompt(c.Script)
		},
		GetNewCommand: func(c *Command) []string {
			return one(strings.TrimLeft(c.Script, "$ "))
		},
	})
}
