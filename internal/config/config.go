// Package config loads dafuq settings from (lowest to highest precedence):
// built-in defaults, thefuck's settings.py (simple assignments only),
// ~/.config/dafuq/config.toml, THEFUCK_* env vars, DAFUQ_* env vars, flags.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// AllRules is the marker for "every rule enabled by default" (thefuck's
// DEFAULT_RULES / ALL_ENABLED).
const AllRules = "DEFAULT_RULES"

// AI configures the optional AI fallback.
type AI struct {
	// Enabled turns the AI fallback on. Default true, but only the local
	// provider (ollama) is ever used unless Provider names a cloud provider.
	Enabled bool `toml:"enabled"`
	// Provider: "ollama" (default, local), "anthropic", "openai", or "none".
	// Cloud providers are never auto-selected.
	Provider string `toml:"provider"`
	// Model for the provider; empty picks a sensible default
	// (ollama: first installed chat model; anthropic: claude-haiku-5-5;
	// openai: gpt-5-mini).
	Model string `toml:"model"`
	// OllamaURL is the Ollama API base URL.
	OllamaURL string `toml:"ollama_url"`
	// BaseURL overrides the cloud provider endpoint (proxies, tests).
	BaseURL string `toml:"base_url"`
	// Timeout for one AI request, in seconds.
	Timeout float64 `toml:"timeout"`
	// MaxOutputChars caps how much command output is sent.
	MaxOutputChars int `toml:"max_output_chars"`
	// AutoOnNoMatch asks the AI automatically when no rule matched.
	AutoOnNoMatch bool `toml:"auto_on_no_match"`
}

// Settings mirrors thefuck's settings plus dafuq additions.
type Settings struct {
	Rules                      []string          `toml:"rules"`
	ExcludeRules               []string          `toml:"exclude_rules"`
	WaitCommand                float64           `toml:"wait_command"`
	WaitSlowCommand            float64           `toml:"wait_slow_command"`
	SlowCommands               []string          `toml:"slow_commands"`
	RequireConfirmation        bool              `toml:"require_confirmation"`
	NoColors                   bool              `toml:"no_colors"`
	Debug                      bool              `toml:"debug"`
	Priority                   map[string]int    `toml:"priority"`
	HistoryLimit               int               `toml:"history_limit"`
	AlterHistory               bool              `toml:"alter_history"`
	Repeat                     bool              `toml:"repeat"`
	InstantMode                bool              `toml:"instant_mode"`
	NumCloseMatches            int               `toml:"num_close_matches"`
	Env                        map[string]string `toml:"env"`
	ExcludedSearchPathPrefixes []string          `toml:"excluded_search_path_prefixes"`

	// Rerun controls re-executing the failed command to read its output when
	// it could not be captured: "safe" (default: never for destructive
	// commands or commands that already succeeded), "always", "never".
	Rerun string `toml:"rerun"`
	// RerunDeny adds extra command prefixes that must never be re-run.
	RerunDeny []string `toml:"rerun_deny"`
	// TmuxCapture reads the failed command's output from tmux scrollback.
	TmuxCapture bool `toml:"tmux_capture"`

	AI AI `toml:"ai"`

	// Sources records where settings came from (for `dafuq config`).
	Sources []string `toml:"-"`
}

// Defaults returns thefuck's DEFAULT_SETTINGS plus dafuq defaults.
func Defaults() *Settings {
	return &Settings{
		Rules:               []string{AllRules},
		WaitCommand:         3,
		WaitSlowCommand:     15,
		SlowCommands:        []string{"lein", "react-native", "gradle", "./gradlew", "vagrant"},
		RequireConfirmation: true,
		Priority:            map[string]int{},
		AlterHistory:        true,
		NumCloseMatches:     3,
		Env:                 map[string]string{"LC_ALL": "C", "LANG": "C", "GIT_TRACE": "1"},
		Rerun:               "safe",
		TmuxCapture:         true,
		AI: AI{
			Enabled:        true,
			Provider:       "ollama",
			OllamaURL:      "http://127.0.0.1:11434",
			Timeout:        20,
			MaxOutputChars: 4000,
			AutoOnNoMatch:  true,
		},
	}
}

// Dir returns dafuq's config directory ($XDG_CONFIG_HOME/dafuq).
func Dir() string { return filepath.Join(xdgConfig(), "dafuq") }

// Path returns the TOML config path.
func Path() string {
	if p := os.Getenv("DAFUQ_CONFIG"); p != "" {
		return p
	}
	return filepath.Join(Dir(), "config.toml")
}

func xdgConfig() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return x
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".config")
}

// ThefuckSettingsPath returns thefuck's settings.py location.
func ThefuckSettingsPath() string {
	h, _ := os.UserHomeDir()
	legacy := filepath.Join(h, ".thefuck", "settings.py")
	if st, err := os.Stat(filepath.Dir(legacy)); err == nil && st.IsDir() {
		return legacy
	}
	return filepath.Join(xdgConfig(), "thefuck", "settings.py")
}

// Load builds the effective settings. Errors in optional sources are
// returned as warnings, never fatal.
func Load() (*Settings, []string) {
	s := Defaults()
	var warns []string
	if p := ThefuckSettingsPath(); fileExists(p) {
		if w := s.applySettingsPy(p); len(w) > 0 {
			warns = append(warns, w...)
		}
		s.Sources = append(s.Sources, p)
	}
	if p := Path(); fileExists(p) {
		if _, err := toml.DecodeFile(p, s); err != nil {
			warns = append(warns, fmt.Sprintf("config %s: %v", p, err))
		} else {
			s.Sources = append(s.Sources, p)
		}
	}
	warns = append(warns, s.applyEnv("THEFUCK_")...)
	warns = append(warns, s.applyEnv("DAFUQ_")...)
	return s, warns
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// envKeys maps thefuck's env var suffixes to setters.
var envKeys = []string{"RULES", "EXCLUDE_RULES", "WAIT_COMMAND", "REQUIRE_CONFIRMATION",
	"NO_COLORS", "DEBUG", "PRIORITY", "HISTORY_LIMIT", "ALTER_HISTORY",
	"WAIT_SLOW_COMMAND", "SLOW_COMMANDS", "REPEAT", "INSTANT_MODE",
	"NUM_CLOSE_MATCHES", "EXCLUDED_SEARCH_PATH_PREFIXES"}

func (s *Settings) applyEnv(prefix string) []string {
	var warns []string
	for _, k := range envKeys {
		v, ok := os.LookupEnv(prefix + k)
		if !ok {
			continue
		}
		if err := s.set(strings.ToLower(k), v); err != nil {
			warns = append(warns, fmt.Sprintf("%s%s: %v", prefix, k, err))
		}
	}
	if prefix == "DAFUQ_" {
		for env, key := range map[string]string{"DAFUQ_AI_PROVIDER": "ai.provider", "DAFUQ_AI_MODEL": "ai.model", "DAFUQ_AI": "ai.enabled", "DAFUQ_RERUN": "rerun"} {
			if v, ok := os.LookupEnv(env); ok {
				if err := s.set(key, v); err != nil {
					warns = append(warns, fmt.Sprintf("%s: %v", env, err))
				}
			}
		}
	}
	return warns
}

func parseBoolPy(v string) bool { return strings.EqualFold(v, "true") }

// set applies one env-style string value, using thefuck's env parsing rules.
func (s *Settings) set(key, v string) error {
	switch key {
	case "rules", "exclude_rules":
		parts := strings.Split(v, ":")
		if key == "rules" {
			s.Rules = parts
		} else {
			s.ExcludeRules = parts
		}
	case "priority":
		for _, part := range strings.Split(v, ":") {
			name, p, ok := strings.Cut(part, "=")
			if n, err := strconv.Atoi(p); ok && err == nil {
				s.Priority[name] = n
			}
		}
	case "wait_command", "wait_slow_command":
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return err
		}
		if key == "wait_command" {
			s.WaitCommand = f
		} else {
			s.WaitSlowCommand = f
		}
	case "history_limit", "num_close_matches":
		n, err := strconv.Atoi(v)
		if err != nil {
			return err
		}
		if key == "history_limit" {
			s.HistoryLimit = n
		} else {
			s.NumCloseMatches = n
		}
	case "require_confirmation":
		s.RequireConfirmation = parseBoolPy(v)
	case "no_colors":
		s.NoColors = parseBoolPy(v)
	case "debug":
		s.Debug = parseBoolPy(v)
	case "alter_history":
		s.AlterHistory = parseBoolPy(v)
	case "repeat":
		s.Repeat = parseBoolPy(v)
	case "instant_mode":
		s.InstantMode = parseBoolPy(v)
	case "slow_commands":
		s.SlowCommands = strings.Split(v, ":")
	case "excluded_search_path_prefixes":
		s.ExcludedSearchPathPrefixes = strings.Split(v, ":")
	case "rerun":
		s.Rerun = v
	case "ai.provider":
		s.AI.Provider = v
	case "ai.model":
		s.AI.Model = v
	case "ai.enabled":
		s.AI.Enabled = parseBoolPy(v) || v == "1"
	default:
		return fmt.Errorf("unknown setting %q", key)
	}
	return nil
}

// WaitFor returns the re-run timeout for a command's first word.
func (s *Settings) WaitFor(firstWord string) time.Duration {
	for _, c := range s.SlowCommands {
		if c == firstWord {
			return time.Duration(s.WaitSlowCommand * float64(time.Second))
		}
	}
	return time.Duration(s.WaitCommand * float64(time.Second))
}

// RuleEnabled implements thefuck's Rule.is_enabled plus exclude_rules.
func (s *Settings) RuleEnabled(name string, enabledByDefault bool) bool {
	for _, x := range s.ExcludeRules {
		if x == name {
			return false
		}
	}
	all := false
	for _, r := range s.Rules {
		if r == name {
			return true
		}
		if r == AllRules || r == "ALL" {
			all = true
		}
	}
	return all && enabledByDefault
}

// PriorityFor returns the configured priority override, if any.
func (s *Settings) PriorityFor(name string, def int) int {
	if p, ok := s.Priority[name]; ok {
		return p
	}
	return def
}

// Template is written by `dafuq config init`.
const Template = `# dafuq configuration. Every key is optional; defaults shown.
# thefuck's THEFUCK_* environment variables and ~/.config/thefuck/settings.py
# are honoured too (this file wins over settings.py, env vars win over both).

# rules = ["DEFAULT_RULES"]          # or an explicit list of rule names
# exclude_rules = []
# require_confirmation = true
# wait_command = 3                    # seconds before a re-run is killed
# wait_slow_command = 15
# slow_commands = ["lein", "react-native", "gradle", "./gradlew", "vagrant"]
# no_colors = false
# history_limit = 0                   # 0 = no limit
# alter_history = true
# num_close_matches = 3
# excluded_search_path_prefixes = []
# rerun = "safe"                      # safe | always | never
# rerun_deny = []                     # extra command prefixes never to re-run
# tmux_capture = true                 # read output from tmux scrollback

# [priority]
# no_command = 9999

# [ai]
# enabled = true
# provider = "ollama"                 # ollama (local) | anthropic | openai | none
# model = ""                          # empty = provider default
# ollama_url = "http://127.0.0.1:11434"
# timeout = 20
# max_output_chars = 4000
# auto_on_no_match = true             # ask the AI when no rule matches
`
