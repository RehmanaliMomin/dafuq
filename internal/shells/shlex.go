package shells

import (
	"errors"
	"regexp"
	"strings"
)

// ErrNoClosingQuotation and ErrNoEscapedChar mirror the ValueErrors raised by
// Python's shlex.split, which thefuck relies on to fall back to a naive split.
var (
	ErrNoClosingQuotation = errors.New("no closing quotation")
	ErrNoEscapedChar      = errors.New("no escaped character")
)

// ShlexSplit is a faithful port of Python's shlex.split(s) (posix=True,
// whitespace_split=True, no comments).
func ShlexSplit(s string) ([]string, error) {
	const (
		stNone = iota
		stWord
		stSingle
		stDouble
	)
	var (
		tokens []string
		token  strings.Builder
		state  = stNone
		quoted bool
	)
	rs := []rune(s)
	isSpace := func(r rune) bool { return r == ' ' || r == '\t' || r == '\r' || r == '\n' }
	flush := func() {
		if token.Len() > 0 || quoted {
			tokens = append(tokens, token.String())
		}
		token.Reset()
		quoted = false
	}
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch state {
		case stNone, stWord:
			switch {
			case isSpace(c):
				if state == stWord {
					flush()
					state = stNone
				}
			case c == '\\':
				if i+1 >= len(rs) {
					return nil, ErrNoEscapedChar
				}
				i++
				token.WriteRune(rs[i])
				state = stWord
			case c == '\'':
				quoted = true
				state = stSingle
			case c == '"':
				quoted = true
				state = stDouble
			default:
				token.WriteRune(c)
				state = stWord
			}
		case stSingle:
			if c == '\'' {
				state = stWord
			} else {
				token.WriteRune(c)
			}
		case stDouble:
			switch c {
			case '"':
				state = stWord
			case '\\':
				if i+1 >= len(rs) {
					return nil, ErrNoClosingQuotation
				}
				n := rs[i+1]
				if n != '"' && n != '\\' {
					token.WriteRune('\\')
				}
				token.WriteRune(n)
				i++
			default:
				token.WriteRune(c)
			}
		}
	}
	if state == stSingle || state == stDouble {
		return nil, ErrNoClosingQuotation
	}
	if state == stWord {
		flush()
	}
	return tokens, nil
}

// SplitCommand mirrors thefuck's Generic.split_command: shlex split with
// escaped spaces preserved, falling back to splitting on single spaces.
func SplitCommand(command string) []string {
	parts, err := ShlexSplit(strings.ReplaceAll(command, `\ `, "??"))
	if err != nil {
		return strings.Split(command, " ")
	}
	for i, p := range parts {
		parts[i] = strings.ReplaceAll(p, "??", `\ `)
	}
	return parts
}

var unsafeChars = regexp.MustCompile(`[^\w@%+=:,./-]`)

// Quote is a port of Python's shlex.quote.
func Quote(s string) string {
	if s == "" {
		return "''"
	}
	if !unsafeChars.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}
