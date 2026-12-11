package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// applySettingsPy reads simple top-level assignments from thefuck's
// settings.py (`name = <python literal>`). Anything that isn't a plain
// literal (expressions, imports, multi-line values) is skipped with a warning:
// dafuq never executes Python.
func (s *Settings) applySettingsPy(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{err.Error()}
	}
	var warns []string
	for i, line := range strings.Split(string(data), "\n") {
		if line == "" || line[0] == '#' || unicode.IsSpace(rune(line[0])) {
			continue
		}
		name, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		val = stripComment(strings.TrimSpace(val))
		v, err := parsePyLiteral(val)
		if err != nil {
			warns = append(warns, fmt.Sprintf("%s:%d: skipping %s (%v)", path, i+1, name, err))
			continue
		}
		if err := s.setPy(name, v); err != nil {
			warns = append(warns, fmt.Sprintf("%s:%d: %v", path, i+1, err))
		}
	}
	return warns
}

func stripComment(v string) string {
	inQ := rune(0)
	for i, r := range v {
		switch {
		case inQ != 0 && r == inQ:
			inQ = 0
		case inQ == 0 && (r == '\'' || r == '"'):
			inQ = r
		case inQ == 0 && r == '#':
			return strings.TrimSpace(v[:i])
		}
	}
	return v
}

func (s *Settings) setPy(name string, v any) error {
	str := func() (string, bool) { x, ok := v.(string); return x, ok }
	list := func() ([]string, bool) {
		arr, ok := v.([]any)
		if !ok {
			return nil, false
		}
		out := make([]string, 0, len(arr))
		for _, a := range arr {
			if x, ok := a.(string); ok {
				out = append(out, x)
			} else if a == pyDefaultRules {
				out = append(out, AllRules)
			} else {
				return nil, false
			}
		}
		return out, true
	}
	num := func() (float64, bool) {
		switch x := v.(type) {
		case int:
			return float64(x), true
		case float64:
			return x, true
		}
		return 0, false
	}
	boolean := func() (bool, bool) { b, ok := v.(bool); return b, ok }
	bad := fmt.Errorf("unsupported value for %s", name)
	switch name {
	case "rules", "exclude_rules", "slow_commands", "excluded_search_path_prefixes":
		if v == pyDefaultRules && name == "rules" {
			s.Rules = []string{AllRules}
			return nil
		}
		l, ok := list()
		if !ok {
			return bad
		}
		switch name {
		case "rules":
			s.Rules = l
		case "exclude_rules":
			s.ExcludeRules = l
		case "slow_commands":
			s.SlowCommands = l
		default:
			s.ExcludedSearchPathPrefixes = l
		}
	case "wait_command", "wait_slow_command", "history_limit", "num_close_matches":
		if v == nil && name == "history_limit" {
			s.HistoryLimit = 0
			return nil
		}
		n, ok := num()
		if !ok {
			return bad
		}
		switch name {
		case "wait_command":
			s.WaitCommand = n
		case "wait_slow_command":
			s.WaitSlowCommand = n
		case "history_limit":
			s.HistoryLimit = int(n)
		default:
			s.NumCloseMatches = int(n)
		}
	case "require_confirmation", "no_colors", "debug", "alter_history", "repeat", "instant_mode":
		b, ok := boolean()
		if !ok {
			return bad
		}
		switch name {
		case "require_confirmation":
			s.RequireConfirmation = b
		case "no_colors":
			s.NoColors = b
		case "debug":
			s.Debug = b
		case "alter_history":
			s.AlterHistory = b
		case "repeat":
			s.Repeat = b
		default:
			s.InstantMode = b
		}
	case "priority", "env":
		m, ok := v.(map[string]any)
		if !ok {
			return bad
		}
		for k, x := range m {
			if name == "priority" {
				if n, ok := x.(int); ok {
					s.Priority[k] = n
				}
			} else if sx, ok := x.(string); ok {
				s.Env[k] = sx
			}
		}
	default:
		if _, ok := str(); ok {
			return nil // unknown string settings (e.g. fixlinecmd) are ignored
		}
	}
	return nil
}

type pyMarker string

const pyDefaultRules pyMarker = "DEFAULT_RULES"

// parsePyLiteral parses a small subset of Python literals: str, int, float,
// True/False/None, lists/tuples and dicts of those, and DEFAULT_RULES.
func parsePyLiteral(src string) (any, error) {
	p := &pyParser{s: []rune(src)}
	v, err := p.value()
	if err != nil {
		return nil, err
	}
	p.ws()
	if p.i != len(p.s) {
		return nil, fmt.Errorf("unexpected %q", string(p.s[p.i:]))
	}
	return v, nil
}

type pyParser struct {
	s []rune
	i int
}

func (p *pyParser) ws() {
	for p.i < len(p.s) && unicode.IsSpace(p.s[p.i]) {
		p.i++
	}
}

func (p *pyParser) value() (any, error) {
	p.ws()
	if p.i >= len(p.s) {
		return nil, fmt.Errorf("unexpected end")
	}
	switch c := p.s[p.i]; {
	case c == '\'' || c == '"':
		return p.str()
	case c == '[' || c == '(':
		return p.list(map[rune]rune{'[': ']', '(': ')'}[c])
	case c == '{':
		return p.dict()
	case c == '-' || unicode.IsDigit(c):
		start := p.i
		p.i++
		for p.i < len(p.s) && (unicode.IsDigit(p.s[p.i]) || p.s[p.i] == '.' || p.s[p.i] == '_') {
			p.i++
		}
		lit := strings.ReplaceAll(string(p.s[start:p.i]), "_", "")
		if n, err := strconv.Atoi(lit); err == nil {
			return n, nil
		}
		return strconv.ParseFloat(lit, 64)
	default:
		start := p.i
		for p.i < len(p.s) && (unicode.IsLetter(p.s[p.i]) || p.s[p.i] == '_') {
			p.i++
		}
		switch string(p.s[start:p.i]) {
		case "True":
			return true, nil
		case "False":
			return false, nil
		case "None":
			return nil, nil
		case "DEFAULT_RULES":
			return pyDefaultRules, nil
		}
		return nil, fmt.Errorf("not a literal")
	}
}

func (p *pyParser) str() (any, error) {
	q := p.s[p.i]
	p.i++
	var b strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		p.i++
		if c == '\\' && p.i < len(p.s) {
			n := p.s[p.i]
			p.i++
			switch n {
			case 'n':
				b.WriteRune('\n')
			case 't':
				b.WriteRune('\t')
			default:
				b.WriteRune(n)
			}
			continue
		}
		if c == q {
			return b.String(), nil
		}
		b.WriteRune(c)
	}
	return nil, fmt.Errorf("unterminated string")
}

func (p *pyParser) list(end rune) (any, error) {
	p.i++
	var out []any
	for {
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == end {
			p.i++
			return out, nil
		}
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.i < len(p.s) && p.s[p.i] == end {
			p.i++
			return out, nil
		}
		return nil, fmt.Errorf("bad list")
	}
}

func (p *pyParser) dict() (any, error) {
	p.i++
	out := map[string]any{}
	for {
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == '}' {
			p.i++
			return out, nil
		}
		k, err := p.value()
		if err != nil {
			return nil, err
		}
		ks, ok := k.(string)
		if !ok {
			return nil, fmt.Errorf("non-string key")
		}
		p.ws()
		if p.i >= len(p.s) || p.s[p.i] != ':' {
			return nil, fmt.Errorf("bad dict")
		}
		p.i++
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		out[ks] = v
		p.ws()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
		}
	}
}
