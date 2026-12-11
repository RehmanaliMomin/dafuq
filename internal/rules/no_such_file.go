package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var noSuchFilePatterns = []*regexp.Regexp{
	regexp.MustCompile(`mv: cannot move '[^']*' to '([^']*)': No such file or directory`),
	regexp.MustCompile(`mv: cannot move '[^']*' to '([^']*)': Not a directory`),
	regexp.MustCompile(`cp: cannot create regular file '([^']*)': No such file or directory`),
	regexp.MustCompile(`cp: cannot create regular file '([^']*)': Not a directory`),
}

func init() {
	Register(Rule{
		Name: "no_such_file",
		Match: func(c *Command) bool {
			for _, p := range noSuchFilePatterns {
				if p.MatchString(c.Output) {
					return true
				}
			}
			return false
		},
		GetNewCommand: func(c *Command) []string {
			for _, p := range noSuchFilePatterns {
				m := p.FindStringSubmatch(c.Output)
				if m == nil {
					continue
				}
				file := m[1]
				// file[0:file.rfind('/')]: rfind returns -1 when there is
				// no slash, which drops the last character in Python.
				end := strings.LastIndex(file, "/")
				if end < 0 {
					end = max(len(file)-1, 0)
				}
				dir := file[:end]
				return one(shells.Current.And("mkdir -p "+dir, c.Script))
			}
			return nil
		},
	})
}
