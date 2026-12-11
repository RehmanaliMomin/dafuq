// Package shells knows how each supported shell quotes, chains and records
// commands, and generates the shell function that wires dafuq into it.
package shells

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Shell abstracts the shell-specific bits rules and the engine need.
type Shell interface {
	Name() string
	// And joins commands so each runs only if the previous succeeded.
	And(cmds ...string) string
	// Or joins commands so each runs only if the previous failed.
	Or(cmds ...string) string
	// Quote shell-escapes a single argument.
	Quote(s string) string
	// SplitCommand splits a command line into argv-like parts.
	SplitCommand(cmd string) []string
	// Aliases returns the user's shell aliases (name -> expansion), as exported
	// by the shell function in DAFUQ_SHELL_ALIASES.
	Aliases() map[string]string
	// FromShell prepares a command typed in the shell for analysis (alias expansion).
	FromShell(script string) string
	// HistoryFile returns the shell history path, or "".
	HistoryFile() string
	// ScriptFromHistory extracts the command from one history-file line.
	ScriptFromHistory(line string) string
	// Alias returns the shell function that invokes dafuq.
	Alias(opts AliasOptions) string
	// BuiltinCommands lists shell builtins (used to validate history entries).
	BuiltinCommands() []string
}

// AliasOptions configure the generated shell function.
type AliasOptions struct {
	Name         string // function name, e.g. "fuck"
	Binary       string // path/name of the dafuq binary
	AlterHistory bool   // push the fixed command into shell history
	Instant      bool   // enable instant mode (stderr capture, no re-run)
}

// Generic implements thefuck's Generic shell; it is also what thefuck's test
// suite runs rules against, so parity tests use it too.
type Generic struct{}

func (Generic) Name() string                     { return "generic" }
func (Generic) And(cmds ...string) string        { return strings.Join(cmds, " && ") }
func (Generic) Or(cmds ...string) string         { return strings.Join(cmds, " || ") }
func (Generic) Quote(s string) string            { return Quote(s) }
func (Generic) SplitCommand(cmd string) []string { return SplitCommand(cmd) }
func (Generic) Aliases() map[string]string       { return map[string]string{} }
func (Generic) HistoryFile() string              { return "" }
func (Generic) ScriptFromHistory(l string) string {
	return l
}
func (g Generic) FromShell(script string) string { return expandAliases(g.Aliases(), script) }
func (Generic) Alias(o AliasOptions) string {
	return "alias " + o.Name + `='eval "$(DAFUQ_ALIAS=` + o.Name + " " + o.Binary + ` fix -- "$(fc -ln -1)")"'`
}
func (Generic) BuiltinCommands() []string { return builtins }

var builtins = []string{"alias", "bg", "bind", "break", "builtin", "case", "cd",
	"command", "compgen", "complete", "continue", "declare",
	"dirs", "disown", "echo", "enable", "eval", "exec", "exit",
	"export", "fc", "fg", "getopts", "hash", "help", "history",
	"if", "jobs", "kill", "let", "local", "logout", "popd",
	"printf", "pushd", "pwd", "read", "readonly", "return", "set",
	"shift", "shopt", "source", "suspend", "test", "times", "trap",
	"type", "typeset", "ulimit", "umask", "unalias", "unset",
	"until", "wait", "while"}

func expandAliases(aliases map[string]string, script string) string {
	binary := strings.SplitN(script, " ", 2)[0]
	if v, ok := aliases[binary]; ok {
		return strings.Replace(script, binary, v, 1)
	}
	return script
}

// parseAliases parses `alias` output lines (bash: "alias ll='ls -l'",
// zsh: "ll='ls -l'").
func parseAliases(raw string, stripPrefix bool) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		if line == "" || !strings.Contains(line, "=") {
			continue
		}
		if stripPrefix {
			line = strings.Replace(line, "alias ", "", 1)
		}
		name, value, _ := strings.Cut(line, "=")
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		out[name] = value
	}
	return out
}

// Current is the shell rules run against. Tests keep it Generic (like thefuck's
// test suite); the CLI swaps in the real shell from DAFUQ_SHELL.
var Current Shell = Generic{}

// ByName returns the shell implementation for a shell name.
func ByName(name string) Shell {
	switch strings.ToLower(filepath.Base(name)) {
	case "zsh":
		return Zsh{}
	case "bash", "sh":
		return Bash{}
	case "fish":
		return Fish{}
	case "pwsh", "powershell", "powershell.exe":
		return PowerShell{}
	case "nu", "nushell":
		return Nu{}
	case "tcsh", "csh":
		return Tcsh{}
	}
	return Generic{}
}

// Detect picks the shell from DAFUQ_SHELL / TF_SHELL, then the nearest shell
// among our ancestor processes, then $SHELL. $SHELL alone is the *login*
// shell, which is wrong when e.g. fish is started from zsh.
func Detect() Shell {
	for _, k := range []string{"DAFUQ_SHELL", "TF_SHELL"} {
		if v := os.Getenv(k); v != "" {
			return ByName(v)
		}
	}
	if name := ParentShell(os.Getppid(), procInfo); name != "" {
		return ByName(name)
	}
	return ByName(os.Getenv("SHELL"))
}

// knownShells are process names ParentShell recognises. "sh" is left out on
// purpose: it is usually a wrapper (`sh -c`), not the user's shell.
var knownShells = map[string]bool{
	"zsh": true, "bash": true, "fish": true, "tcsh": true, "csh": true,
	"nu": true, "pwsh": true, "powershell": true,
}

// ParentShell walks up to 4 ancestors starting at pid and returns the first
// known shell name, or "" if none is found or process info is unavailable.
func ParentShell(pid int, info func(int) (ppid int, comm string, ok bool)) string {
	for i := 0; i < 4 && pid > 1; i++ {
		ppid, comm, ok := info(pid)
		if !ok {
			return ""
		}
		name := strings.TrimPrefix(filepath.Base(comm), "-") // login shells: "-zsh"
		name = strings.TrimSuffix(strings.ToLower(name), ".exe")
		if knownShells[name] {
			return name
		}
		pid = ppid
	}
	return ""
}

// procInfo asks ps(1) for a process's parent pid and command name. It works on
// macOS, Linux and the BSDs; elsewhere it reports ok=false.
func procInfo(pid int) (int, string, bool) {
	out, err := exec.Command("ps", "-o", "ppid=,comm=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return 0, "", false
	}
	fields := strings.Fields(strings.TrimSpace(string(out)))
	if len(fields) < 2 {
		return 0, "", false
	}
	ppid, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, "", false
	}
	return ppid, strings.Join(fields[1:], " "), true
}

func home(p string) string {
	if strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[2:])
		}
	}
	return p
}
