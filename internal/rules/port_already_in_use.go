package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var portAlreadyInUsePatterns = []*regexp.Regexp{
	regexp.MustCompile(`bind on address \('.*', (?P<port>\d+)\)`),
	regexp.MustCompile(`Unable to bind [^ ]*:(?P<port>\d+)`),
	regexp.MustCompile(`can't listen on port (?P<port>\d+)`),
	regexp.MustCompile(`listen EADDRINUSE [^ ]*:(?P<port>\d+)`),
}

// portAlreadyInUsePidByPort is _get_pid_by_port: the PID column of the
// first process line of `lsof -i :<port>`, or "".
func portAlreadyInUsePidByPort(port string) string {
	out, _, _ := Sys.Run("lsof", "-i", ":"+port)
	lines := strings.Split(out, "\n")
	if len(lines) > 1 {
		if f := strings.Fields(lines[1]); len(f) > 1 {
			return f[1]
		}
	}
	return ""
}

// portAlreadyInUseUsedPort is _get_used_port.
func portAlreadyInUseUsedPort(output string) string {
	for _, re := range portAlreadyInUsePatterns {
		if m := re.FindStringSubmatch(output); m != nil {
			return m[re.SubexpIndex("port")]
		}
	}
	return ""
}

func init() {
	Register(Rule{
		Name: "port_already_in_use",
		Match: func(c *Command) bool {
			port := portAlreadyInUseUsedPort(c.Output)
			return port != "" && portAlreadyInUsePidByPort(port) != ""
		},
		GetNewCommand: func(c *Command) []string {
			port := portAlreadyInUseUsedPort(c.Output)
			pid := portAlreadyInUsePidByPort(port)
			return one(shells.Current.And("kill "+pid, c.Script))
		},
		EnabledByDefaultFn: func() bool { return which("lsof") != "" },
	})
}
