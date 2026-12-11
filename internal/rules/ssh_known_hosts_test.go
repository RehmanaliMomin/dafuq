package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var sshKnownHostsRecordedPathRe = regexp.MustCompile(`\S*/known_hosts`)

const sshKnownHostsFixture = "123.234.567.890 asdjkasjdakjsd\n" +
	"98.765.432.321 ejioweojwejrosj\n" +
	"111.222.333.444 qwepoiwqepoiss\n"

func init() {
	// thefuck's ssh_error fixture writes tmpdir/known_hosts.
	paritySetup["ssh_known_hosts"] = func(t *testing.T, c *parityCase) string {
		if err := os.WriteFile("known_hosts", []byte(sshKnownHostsFixture), 0o644); err != nil {
			return err.Error()
		}
		return ""
	}
	paritySideEffect["ssh_known_hosts"] = func(t *testing.T, c *parityCase) error {
		if c.Output == nil {
			return fmt.Errorf("no recorded output")
		}
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		path := filepath.Join(wd, "known_hosts")
		// The recorded error message names the recording machine's tmpdir.
		out := sshKnownHostsRecordedPathRe.ReplaceAllLiteralString(*c.Output, path)
		if err := Get("ssh_known_hosts").SideEffect(NewCommand(c.Script, out), c.Script); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		got := readLines(string(data))
		want := []string{"123.234.567.890 asdjkasjdakjsd\n", "111.222.333.444 qwepoiwqepoiss\n"}
		if !slices.Equal(got, want) {
			return fmt.Errorf("known_hosts = %q, want %q", strings.Join(got, ""), strings.Join(want, ""))
		}
		return nil
	}
}
