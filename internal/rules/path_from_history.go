package rules

import (
	"regexp"
	"sort"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// Python's non-MULTILINE `$` also matches before a trailing newline.
var pathFromHistoryPatterns = []*regexp.Regexp{
	regexp.MustCompile(`no such file or directory: (.*)\n?$`),
	regexp.MustCompile(`cannot access '(.*)': No such file or directory`),
	regexp.MustCompile(`: (.*): No such file or directory`),
	regexp.MustCompile(`can't cd to (.*)\n?$`),
}

// pathFromHistoryExists is Path(path).expanduser().exists(); a var so tests
// can mock it like thefuck's tests mock Path.
var pathFromHistoryExists = pathFromHistoryExistsDefault

func pathFromHistoryExistsDefault(p string) bool { return Sys.Exists(Sys.ExpandUser(p)) }

func pathFromHistoryDestination(c *Command) string {
	for _, p := range pathFromHistoryPatterns {
		if m := p.FindStringSubmatch(c.Output); m != nil {
			if contains(c.ScriptParts(), m[1]) {
				return m[1]
			}
		}
	}
	return ""
}

// pathFromHistoryAbsolutePaths returns absolute paths used in history, most
// common first (Counter.most_common: ties keep first-seen order).
func pathFromHistoryAbsolutePaths(c *Command) []string {
	counts := map[string]int{}
	var order []string
	for _, line := range Sys.HistoryWithoutCurrent(c) {
		split := shells.Current.SplitCommand(line)
		if len(split) < 2 {
			continue
		}
		for _, param := range split[1:] {
			if strings.HasPrefix(param, "/") || strings.HasPrefix(param, "~") {
				param = strings.TrimSuffix(param, "/")
				if _, seen := counts[param]; !seen {
					order = append(order, param)
				}
				counts[param]++
			}
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return counts[order[i]] > counts[order[j]] })
	return order
}

func init() {
	Register(Rule{
		Name: "path_from_history",
		Match: func(c *Command) bool {
			return pathFromHistoryDestination(c) != ""
		},
		GetNewCommand: func(c *Command) []string {
			dest := pathFromHistoryDestination(c)
			var out []string
			for _, path := range pathFromHistoryAbsolutePaths(c) {
				if strings.HasSuffix(path, dest) && pathFromHistoryExists(path) {
					out = append(out, replaceArgument(c.Script, dest, path))
				}
			}
			return out
		},
		Priority: 800,
	})
}
