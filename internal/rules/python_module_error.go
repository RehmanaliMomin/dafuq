package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var pythonModuleErrorRe = regexp.MustCompile(`ModuleNotFoundError: No module named '([^']+)'`)

func init() {
	Register(Rule{
		Name: "python_module_error",
		Match: func(c *Command) bool {
			return strings.Contains(c.Output, "ModuleNotFoundError: No module named '")
		},
		GetNewCommand: func(c *Command) []string {
			m := pythonModuleErrorRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return one(shells.Current.And("pip install "+m[1], c.Script))
		},
	})
}
