package shells

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Fish integration. Fish cannot redirect its own stderr, so there is no
// instant mode; output comes from tmux scrollback or a guarded re-run.
type Fish struct{ Generic }

func (Fish) Name() string               { return "fish" }
func (Fish) And(cmds ...string) string  { return strings.Join(cmds, "; and ") }
func (Fish) Or(cmds ...string) string   { return strings.Join(cmds, "; or ") }
func (Fish) HistoryFile() string        { return home("~/.config/fish/fish_history") }
func (Fish) Aliases() map[string]string { return map[string]string{} }
func (f Fish) FromShell(s string) string {
	return s
}
func (Fish) ScriptFromHistory(line string) string {
	if _, after, ok := strings.Cut(line, "- cmd: "); ok {
		return after
	}
	return ""
}

func (Fish) Alias(o AliasOptions) string {
	hist := ""
	if o.AlterHistory {
		// history merge errors out in private mode (fish --private).
		hist = "    set -q fish_private_mode; or builtin history merge\n"
	}
	return fmt.Sprintf(`function %[1]s -d "Correct your previous console command"
  set -l __dafuq_status $status
  set -l fucked_up_command $history[1]
  env DAFUQ_SHELL=fish DAFUQ_ALIAS=%[1]s DAFUQ_EXIT_STATUS=$__dafuq_status %[2]s fix $argv -- $fucked_up_command | read -l unfucked_command
  if [ "$unfucked_command" != "" ]
    eval $unfucked_command
%[3]s  end
end
`, o.Name, o.Binary, hist)
}

// FishHistoryLine formats an entry for fish_history (fish does not let a
// function push history, so dafuq appends to the file like thefuck does).
func FishHistoryLine(cmd string) string {
	return fmt.Sprintf("- cmd: %s\n  when: %d\n", cmd, time.Now().Unix())
}

// PowerShell integration (experimental: not exercised in CI).
type PowerShell struct{ Generic }

func (PowerShell) Name() string { return "powershell" }
func (PowerShell) And(cmds ...string) string {
	parts := make([]string, len(cmds))
	for i, c := range cmds {
		parts[i] = "(" + c + ")"
	}
	return strings.Join(parts, " -and ")
}
func (PowerShell) Alias(o AliasOptions) string {
	return fmt.Sprintf(`function %[1]s {
    $dafuqStatus = $LASTEXITCODE
    $history = (Get-History -Count 1).CommandLine
    if (-not [string]::IsNullOrWhiteSpace($history)) {
        $env:DAFUQ_SHELL = "powershell"; $env:DAFUQ_ALIAS = "%[1]s"; $env:DAFUQ_EXIT_STATUS = "$dafuqStatus"
        $fixed = $(%[2]s fix $args -- $history)
        if (-not [string]::IsNullOrWhiteSpace($fixed)) { Invoke-Expression "$fixed" }
    }
    [Console]::ResetColor()
}
`, o.Name, o.Binary)
}

// Nu integration (experimental: nushell cannot eval a string in the current
// scope, so the fix is placed in the command line buffer for you to run).
type Nu struct{ Generic }

func (Nu) Name() string { return "nu" }
func (Nu) And(cmds ...string) string {
	return strings.Join(cmds, " and ")
}
func (Nu) Alias(o AliasOptions) string {
	return fmt.Sprintf(`def --env %[1]s [...args] {
  let prev = (history | drop 1 | last 1 | get command.0)
  let fixed = (with-env {DAFUQ_SHELL: nu, DAFUQ_ALIAS: "%[1]s"} { ^%[2]s fix ...$args -- $prev } | str trim)
  if ($fixed | is-not-empty) { commandline edit --replace $fixed }
}
`, o.Name, o.Binary)
}

// AppendFishHistory appends a command to fish's history file.
func AppendFishHistory(cmd string) error {
	f, err := os.OpenFile(Fish{}.HistoryFile(), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(FishHistoryLine(cmd))
	return err
}
