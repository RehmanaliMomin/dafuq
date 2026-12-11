package rules

import (
	"strings"
	"testing"
)

func init() {
	// thefuck's tests use monkeypatch.setenv('EDITOR', ...) and set
	// settings.fixcolcmd, neither of which is recorded as a mock.
	paritySetup["fix_file"] = func(t *testing.T, c *parityCase) string {
		if !strings.HasPrefix(c.Test, "test_no_editor") {
			Sys.Getenv = func(k string) string {
				if k == "EDITOR" {
					return "dummy_editor"
				}
				return ""
			}
		}
		if strings.HasPrefix(c.Test, "test_get_new_command_with_settings") {
			Sys.Settings = map[string]string{"fixcolcmd": "{editor} {file} +{line}:{col}"}
		}
		return ""
	}
}
