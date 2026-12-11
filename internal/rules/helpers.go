package rules

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// isApp is thefuck's is_app(command, *app_names, at_least=0).
func isApp(c *Command, atLeast int, apps ...string) bool {
	parts := c.ScriptParts()
	if len(parts) > atLeast {
		base := filepath.Base(parts[0])
		for _, a := range apps {
			if base == a {
				return true
			}
		}
	}
	return false
}

// forApp is thefuck's @for_app(*apps): fn only runs for those apps; otherwise
// the zero value (false / nil) is returned.
func forApp[T any](fn func(*Command) T, apps ...string) func(*Command) T {
	return forAppAtLeast(fn, 0, apps...)
}

// forAppAtLeast is @for_app(*apps, at_least=n).
func forAppAtLeast[T any](fn func(*Command) T, atLeast int, apps ...string) func(*Command) T {
	return func(c *Command) T {
		if isApp(c, atLeast, apps...) {
			return fn(c)
		}
		var zero T
		return zero
	}
}

// sudoMatch is @sudo_support for match functions.
func sudoMatch(fn func(*Command) bool) func(*Command) bool {
	return func(c *Command) bool {
		if !strings.HasPrefix(c.Script, "sudo ") {
			return fn(c)
		}
		return fn(c.WithScript(c.Script[5:]))
	}
}

// sudoNew is @sudo_support for get_new_command functions.
func sudoNew(fn func(*Command) []string) func(*Command) []string {
	return func(c *Command) []string {
		if !strings.HasPrefix(c.Script, "sudo ") {
			return fn(c)
		}
		res := fn(c.WithScript(c.Script[5:]))
		out := make([]string, len(res))
		for i, r := range res {
			out[i] = "sudo " + r
		}
		return out
	}
}

var gitAliasRe = regexp.MustCompile(`trace: alias expansion: ([^ ]*) => ([^\n]*)`)

// gitSupport is thefuck's @git_support: only runs for git/hub and expands
// git aliases reported by GIT_TRACE=1 output.
func gitSupport[T any](fn func(*Command) T) func(*Command) T {
	return func(c *Command) T {
		if !isApp(c, 0, "git", "hub") {
			var zero T
			return zero
		}
		if c.Output != "" && strings.Contains(c.Output, "trace: alias expansion:") {
			if m := gitAliasRe.FindStringSubmatch(c.Output); m != nil {
				alias := m[1]
				parts := shells.Current.SplitCommand(m[2])
				quoted := make([]string, len(parts))
				for i, p := range parts {
					quoted[i] = shells.Current.Quote(p)
				}
				expansion := strings.Join(quoted, " ")
				re, err := regexp.Compile(`\b` + regexp.QuoteMeta(alias) + `\b`)
				if err == nil {
					c = c.WithScript(re.ReplaceAllLiteralString(c.Script, expansion))
				}
			}
		}
		return fn(c)
	}
}

// replaceArgument is thefuck's replace_argument(script, from_, to).
func replaceArgument(script, from, to string) string {
	if strings.HasSuffix(script, " "+from) {
		return script[:len(script)-len(from)-1] + " " + to
	}
	if strings.HasSuffix(script, " "+from+"\n") {
		return script[:len(script)-len(from)-2] + " " + to + "\n"
	}
	return strings.Replace(script, " "+from+" ", " "+to+" ", 1)
}

// getAllMatchedCommands is thefuck's get_all_matched_commands: the stripped,
// non-empty lines that follow any of the separators.
func getAllMatchedCommands(output string, separators ...string) []string {
	if len(separators) == 0 {
		separators = []string{"Did you mean"}
	}
	var out []string
	should := false
	for _, line := range strings.Split(output, "\n") {
		hit := false
		for _, sep := range separators {
			if strings.Contains(line, sep) {
				should, hit = true, true
				break
			}
		}
		if !hit && should && line != "" {
			out = append(out, strings.TrimSpace(line))
		}
	}
	return out
}

// getCloseMatches is thefuck's get_close_matches with n = settings.num_close_matches.
func getCloseMatches(word string, possibilities []string, cutoff float64) []string {
	return DifflibCloseMatches(word, possibilities, Sys.NumCloseMatches, cutoff)
}

// getCloseMatchesN is get_close_matches with an explicit n.
func getCloseMatchesN(word string, possibilities []string, n int, cutoff float64) []string {
	return DifflibCloseMatches(word, possibilities, n, cutoff)
}

// getClosest is thefuck's get_closest. Returns "" when nothing matches and
// fallbackToFirst is false (or possibilities is empty).
func getClosest(word string, possibilities []string, cutoff float64, fallbackToFirst bool) string {
	if m := DifflibCloseMatches(word, possibilities, 1, cutoff); len(m) > 0 {
		return m[0]
	}
	if fallbackToFirst && len(possibilities) > 0 {
		return possibilities[0]
	}
	return ""
}

// replaceCommand is thefuck's replace_command helper for *_no_command rules.
func replaceCommand(c *Command, broken string, matched []string) []string {
	news := getCloseMatches(broken, matched, 0.1)
	out := make([]string, 0, len(news))
	for _, n := range news {
		out = append(out, replaceArgument(c.Script, broken, strings.TrimSpace(n)))
	}
	return out
}

// which is thefuck's utils.which.
func which(name string) string { return Sys.Which(name) }

// lines splits like Python's str.splitlines() for \n-terminated text.
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

// readLines mimics iterating proc.stdout.readlines(): lines keep their "\n".
func readLines(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.SplitAfter(s, "\n")
	if parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

// pyStrip is Python's str.strip() (whitespace).
func pyStrip(s string) string { return strings.TrimSpace(s) }

// contains reports whether list contains s (Python's `s in list`).
func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
