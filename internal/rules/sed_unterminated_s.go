package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

func init() {
	Register(Rule{
		Name: "sed_unterminated_s",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "unterminated `s' command")
		}, "sed"),
		GetNewCommand: func(c *Command) []string {
			script, err := shells.ShlexSplit(c.Script)
			if err != nil {
				return nil
			}
			for i, e := range script {
				if (strings.HasPrefix(e, "s/") || strings.HasPrefix(e, "-es/")) && !strings.HasSuffix(e, "/") {
					script[i] += "/"
				}
			}
			quoted := make([]string, len(script))
			for i, e := range script {
				quoted[i] = shells.Current.Quote(e)
			}
			return one(strings.Join(quoted, " "))
		},
	})
}
