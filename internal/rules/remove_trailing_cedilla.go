package rules

import (
	"strings"
	"unicode/utf8"
)

const removeTrailingCedillaChar = "ç"

func init() {
	Register(Rule{
		Name: "remove_trailing_cedilla",
		Match: func(c *Command) bool {
			return strings.HasSuffix(c.Script, removeTrailingCedillaChar)
		},
		GetNewCommand: func(c *Command) []string {
			// command.script[:-1] (drop the last code point)
			_, size := utf8.DecodeLastRuneInString(c.Script)
			return one(c.Script[:len(c.Script)-size])
		},
	})
}
