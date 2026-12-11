package config

import (
	"os"
	"path/filepath"
	"testing"
)

func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("DAFUQ_CONFIG", "")
	for _, k := range envKeys {
		os.Unsetenv("THEFUCK_" + k)
		os.Unsetenv("DAFUQ_" + k)
	}
	return home
}

func TestPrecedence(t *testing.T) {
	home := isolate(t)
	tf := filepath.Join(home, ".config", "thefuck")
	os.MkdirAll(tf, 0o755)
	os.WriteFile(filepath.Join(tf, "settings.py"), []byte(`# thefuck settings
rules = ['sudo', 'git_push']
exclude_rules = ["no_command"]
require_confirmation = False
wait_command = 10  # comment
priority = {'sudo': 100, "git_push": 5}
no_colors = True
history_limit = None
fancy = some_function()
`), 0o644)
	dq := filepath.Join(home, ".config", "dafuq")
	os.MkdirAll(dq, 0o755)
	os.WriteFile(filepath.Join(dq, "config.toml"), []byte("wait_command = 4\n[ai]\nprovider = \"none\"\n"), 0o644)
	t.Setenv("THEFUCK_NUM_CLOSE_MATCHES", "5")
	t.Setenv("DAFUQ_WAIT_COMMAND", "7")

	s, warns := Load()
	if len(warns) != 1 { // `fancy = some_function()` is skipped with a warning
		t.Errorf("warnings: %v", warns)
	}
	if len(s.Rules) != 2 || s.Rules[0] != "sudo" || s.ExcludeRules[0] != "no_command" {
		t.Errorf("rules %v %v", s.Rules, s.ExcludeRules)
	}
	if s.RequireConfirmation || !s.NoColors || s.Priority["git_push"] != 5 {
		t.Errorf("settings.py not applied: %+v", s)
	}
	if s.WaitCommand != 7 || s.NumCloseMatches != 5 || s.AI.Provider != "none" {
		t.Errorf("precedence wrong: wait=%v n=%d ai=%s", s.WaitCommand, s.NumCloseMatches, s.AI.Provider)
	}
	if !s.RuleEnabled("sudo", true) || s.RuleEnabled("cd_parent", true) || s.RuleEnabled("no_command", true) {
		t.Error("RuleEnabled")
	}
}

func TestEnvRulesDefault(t *testing.T) {
	isolate(t)
	t.Setenv("THEFUCK_RULES", "DEFAULT_RULES:rm_root")
	t.Setenv("THEFUCK_PRIORITY", "no_command=9999:bad")
	t.Setenv("THEFUCK_REQUIRE_CONFIRMATION", "false")
	s, _ := Load()
	if !s.RuleEnabled("git_push", true) || !s.RuleEnabled("rm_root", false) || s.RuleEnabled("x", false) {
		t.Error("DEFAULT_RULES handling")
	}
	if s.Priority["no_command"] != 9999 || s.RequireConfirmation {
		t.Error("env parse")
	}
}

func TestDefaultsAreLocalOnly(t *testing.T) {
	isolate(t)
	s, _ := Load()
	if s.AI.Provider != "ollama" {
		t.Fatalf("default AI provider must be local, got %q", s.AI.Provider)
	}
}
