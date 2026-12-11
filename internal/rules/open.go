package rules

import (
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// open opens URLs in the default web browser:
//
//	> open github.com
//	The file ~/github.com does not exist.
//	Perhaps you meant 'http://github.com'?
func openIsArgURL(c *Command) bool {
	return containsAny(c.Script, ".com", ".edu", ".info", ".io", ".ly", ".me",
		".net", ".org", ".se", "www.")
}

func openFileMissing(output string) bool {
	out := strings.TrimSpace(output)
	return strings.HasPrefix(out, "The file ") && strings.HasSuffix(out, " does not exist.")
}

func init() {
	Register(Rule{
		Name: "open",
		Match: forApp(func(c *Command) bool {
			return openIsArgURL(c) || openFileMissing(c.Output)
		}, "open", "xdg-open", "gnome-open", "kde-open"),
		GetNewCommand: func(c *Command) []string {
			if openIsArgURL(c) {
				return one(strings.ReplaceAll(c.Script, "open ", "open http://"))
			}
			if openFileMissing(c.Output) {
				_, arg, ok := strings.Cut(c.Script, " ")
				if !ok {
					return nil
				}
				var out []string
				for _, option := range []string{"touch", "mkdir"} {
					out = append(out, shells.Current.And(option+" "+arg, c.Script))
				}
				return out
			}
			return nil
		},
	})
}
