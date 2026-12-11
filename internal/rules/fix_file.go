package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// fixFilePatterns: order is important, only the first match is considered.
var fixFilePatterns = []string{
	// js, node:
	`^    at {file}:{line}:{col}`,
	// cargo:
	`^   {file}:{line}:{col}`,
	// python, thefuck:
	`^  File "{file}", line {line}`,
	// awk:
	`^awk: {file}:{line}:`,
	// git
	`^fatal: bad config file line {line} in {file}`,
	// llc:
	`^llc: {file}:{line}:{col}:`,
	// lua:
	`^lua: {file}:{line}:`,
	// fish:
	`^{file} \(line {line}\):`,
	// bash, sh, ssh:
	`^{file}: line {line}: `,
	// cargo, clang, gcc, go, pep8, rustc:
	`^{file}:{line}:{col}`,
	// ghc, make, ruby, zsh:
	`^{file}:{line}:`,
	// perl:
	`at {file} line {line}`,
}

var fixFileRes = func() []*regexp.Regexp {
	out := make([]*regexp.Regexp, len(fixFilePatterns))
	for i, p := range fixFilePatterns {
		p = strings.NewReplacer(
			"{file}", `(?P<file>[^:\n]+)`,
			"{line}", `(?P<line>[0-9]+)`,
			"{col}", `(?P<col>[0-9]+)`).Replace(p)
		out[i] = regexp.MustCompile(`(?m)` + p)
	}
	return out
}()

// fixFileSearch returns the named groups of the first pattern whose first
// match names an existing file.
func fixFileSearch(output string) map[string]string {
	for _, re := range fixFileRes {
		m := re.FindStringSubmatch(output)
		if m == nil {
			continue
		}
		groups := map[string]string{}
		for i, name := range re.SubexpNames() {
			if name != "" {
				groups[name] = m[i]
			}
		}
		if Sys.IsFile(groups["file"]) {
			return groups
		}
	}
	return nil
}

// fixFileFormat is a minimal str.format for {name} fields.
func fixFileFormat(tmpl string, fields map[string]string) string {
	var b strings.Builder
	for i := 0; i < len(tmpl); i++ {
		ch := tmpl[i]
		if ch == '{' && i+1 < len(tmpl) && tmpl[i+1] == '{' {
			b.WriteByte('{')
			i++
			continue
		}
		if ch == '}' && i+1 < len(tmpl) && tmpl[i+1] == '}' {
			b.WriteByte('}')
			i++
			continue
		}
		if ch == '{' {
			if end := strings.IndexByte(tmpl[i:], '}'); end > 0 {
				if v, ok := fields[tmpl[i+1:i+end]]; ok {
					b.WriteString(v)
					i += end
					continue
				}
			}
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func init() {
	Register(Rule{
		Name: "fix_file",
		Match: func(c *Command) bool {
			if Sys.Getenv("EDITOR") == "" {
				return false
			}
			return fixFileSearch(c.Output) != nil
		},
		GetNewCommand: func(c *Command) []string {
			m := fixFileSearch(c.Output)
			if m == nil {
				return nil
			}
			editor := Sys.Getenv("EDITOR")
			// Note: there does not seem to be a standard for columns, so
			// they are just ignored by default.
			var call string
			if col, hasCol := m["col"]; Sys.Settings["fixcolcmd"] != "" && hasCol {
				call = fixFileFormat(Sys.Settings["fixcolcmd"], map[string]string{
					"editor": editor, "file": m["file"], "line": m["line"], "col": col})
			} else {
				tmpl := Sys.Settings["fixlinecmd"]
				if tmpl == "" {
					tmpl = "{editor} {file} +{line}"
				}
				call = fixFileFormat(tmpl, map[string]string{
					"editor": editor, "file": m["file"], "line": m["line"]})
			}
			return one(shells.Current.And(call, c.Script))
		},
	})
}
