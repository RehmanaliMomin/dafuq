package rules

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var sshKnownHostsPatterns = []*regexp.Regexp{
	regexp.MustCompile(`WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!`),
	regexp.MustCompile(`WARNING: POSSIBLE DNS SPOOFING DETECTED!`),
	regexp.MustCompile(`Warning: the \S+ host key for '([^']+)' differs from the key for the IP address '([^']+)'`),
}

var sshKnownHostsOffendingRe = regexp.MustCompile(
	`(?m)(?:Offending (?:key for IP|\S+ key)|Matching host key) in ([^:]+):(\d+)`)

func init() {
	Register(Rule{
		Name: "ssh_known_hosts",
		Match: forApp(func(c *Command) bool {
			if c.Script == "" {
				return false
			}
			if !strings.HasPrefix(c.Script, "ssh") && !strings.HasPrefix(c.Script, "scp") {
				return false
			}
			for _, p := range sshKnownHostsPatterns {
				if p.MatchString(c.Output) {
					return true
				}
			}
			return false
		}, "ssh", "scp"),
		GetNewCommand: func(c *Command) []string { return one(c.Script) },
		// Removes the offending lines from the known_hosts files.
		SideEffect: func(old *Command, _ string) error {
			for _, m := range sshKnownHostsOffendingRe.FindAllStringSubmatch(old.Output, -1) {
				path := m[1]
				lineno, err := strconv.Atoi(m[2])
				if err != nil {
					return err
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				lines := readLines(string(data))
				if lineno < 1 || lineno > len(lines) {
					return fmt.Errorf("ssh_known_hosts: %s has no line %d", path, lineno)
				}
				lines = append(lines[:lineno-1], lines[lineno:]...)
				if err := os.WriteFile(path, []byte(strings.Join(lines, "")), 0o600); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
