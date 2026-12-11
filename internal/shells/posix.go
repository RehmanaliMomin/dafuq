package shells

import (
	"fmt"
	"os"
	"strings"
)

// interactiveSkip lists programs whose stderr must stay a real TTY, so instant
// mode never wraps them (editors, pagers, REPL-ish and remote sessions).
const interactiveSkip = "vi|vim|nvim|nano|emacs|less|more|most|man|top|htop|btop|watch|ssh|mosh|tmux|screen|fzf|sudo|su|python|python3|ipython|node|irb|psql|mysql|sqlite3|lazygit|tig"

// Zsh integration.
type Zsh struct{ Generic }

func (Zsh) Name() string { return "zsh" }
func (Zsh) Aliases() map[string]string {
	return parseAliases(os.Getenv("DAFUQ_SHELL_ALIASES"), false)
}
func (z Zsh) FromShell(script string) string { return expandAliases(z.Aliases(), script) }
func (Zsh) HistoryFile() string {
	if v := os.Getenv("HISTFILE"); v != "" {
		return v
	}
	return home("~/.zsh_history")
}
func (Zsh) ScriptFromHistory(line string) string {
	if _, after, ok := strings.Cut(line, ";"); ok {
		return after
	}
	return ""
}

func (Zsh) Alias(o AliasOptions) string {
	hist := ""
	if o.AlterHistory {
		hist = `  print -s -- "$__dafuq_fixed"` + "\n"
	}
	fn := fmt.Sprintf(`%[1]s() {
  local __dafuq_status=$? __dafuq_fixed
  __dafuq_fixed=$(DAFUQ_SHELL=zsh DAFUQ_ALIAS=%[1]s DAFUQ_EXIT_STATUS=$__dafuq_status \
    DAFUQ_SHELL_ALIASES="$(alias)" DAFUQ_HISTORY="$(fc -ln -10)" \
    command %[2]s fix "$@") || return
  [[ -n "$__dafuq_fixed" ]] || return
  eval "$__dafuq_fixed"
%[3]s}
`, o.Name, o.Binary, hist)
	if !o.Instant {
		return fn
	}
	return fn + fmt.Sprintf(`
# dafuq instant mode: tee *stderr only* of each command into a private log so
# dafuq never has to re-run the command. stdout stays a TTY.
typeset -g __dafuq_log="${TMPDIR:-/tmp}/dafuq-${UID}-$$.log"
export DAFUQ_OUTPUT_LOG="$__dafuq_log"
__dafuq_preexec() {
  local __w=${${(z)1}[1]}
  case "${__w:t}" in (%[1]s|%[3]s) return;; esac
  ( umask 077; print -rn -- "$1" >| "$__dafuq_log.cmd"; : >| "$__dafuq_log" )
  exec {__dafuq_fd}>&2
  exec 2> >(command %[2]s _tee "$__dafuq_log" >&$__dafuq_fd)
  typeset -g __dafuq_capturing=1
}
__dafuq_precmd() {
  [[ -n $__dafuq_capturing ]] || return 0
  exec 2>&$__dafuq_fd {__dafuq_fd}>&-
  unset __dafuq_capturing
}
__dafuq_zshexit() { command rm -f -- "$__dafuq_log" "$__dafuq_log.cmd" }
autoload -Uz add-zsh-hook
add-zsh-hook preexec __dafuq_preexec
add-zsh-hook precmd __dafuq_precmd
add-zsh-hook zshexit __dafuq_zshexit
`, o.Name, o.Binary, interactiveSkip)
}

// Bash integration.
type Bash struct{ Generic }

func (Bash) Name() string { return "bash" }
func (Bash) Aliases() map[string]string {
	return parseAliases(os.Getenv("DAFUQ_SHELL_ALIASES"), true)
}
func (b Bash) FromShell(script string) string { return expandAliases(b.Aliases(), script) }
func (Bash) HistoryFile() string {
	if v := os.Getenv("HISTFILE"); v != "" {
		return v
	}
	return home("~/.bash_history")
}

func (Bash) Alias(o AliasOptions) string {
	hist := ""
	if o.AlterHistory {
		hist = `  history -s "$__dafuq_fixed"` + "\n"
	}
	fn := fmt.Sprintf(`%[1]s() {
  local __dafuq_status=$? __dafuq_fixed
  __dafuq_fixed=$(DAFUQ_SHELL=bash DAFUQ_ALIAS=%[1]s DAFUQ_EXIT_STATUS=$__dafuq_status \
    DAFUQ_SHELL_ALIASES="$(alias)" DAFUQ_HISTORY="$(fc -ln -10)" \
    command %[2]s fix "$@") || return
  [ -n "$__dafuq_fixed" ] || return
  eval "$__dafuq_fixed"
%[3]s}
`, o.Name, o.Binary, hist)
	if !o.Instant {
		return fn
	}
	return fn + fmt.Sprintf(`
# dafuq instant mode: tee *stderr only* of each command into a private log so
# dafuq never has to re-run the command. stdout stays a TTY.
__dafuq_log="${TMPDIR:-/tmp}/dafuq-${UID}-$$.log"
export DAFUQ_OUTPUT_LOG="$__dafuq_log"
__dafuq_preexec() {
  # Snapshot first: bash >= 4 rebinds BASH_COMMAND inside subshells.
  local __c="$BASH_COMMAND"
  [ -n "$COMP_LINE" ] && return
  [ -n "$__dafuq_armed" ] || return
  __dafuq_armed=
  local __w="${__c%%%% *}"
  case "${__w##*/}" in %[1]s|%[3]s|__dafuq_*) return;; esac
  ( umask 077; printf '%%s' "$__c" >| "$__dafuq_log.cmd"; : >| "$__dafuq_log" )
  exec 19>&2
  exec 2> >(command %[2]s _tee "$__dafuq_log" >&19)
  __dafuq_capturing=1
}
__dafuq_precmd() {
  if [ -n "$__dafuq_capturing" ]; then exec 2>&19 19>&-; __dafuq_capturing=; fi
  __dafuq_armed=1
}
trap '__dafuq_preexec' DEBUG
trap 'command rm -f -- "$__dafuq_log" "$__dafuq_log.cmd"' EXIT
PROMPT_COMMAND="${PROMPT_COMMAND:+$PROMPT_COMMAND;}__dafuq_precmd"
`, o.Name, o.Binary, interactiveSkip)
}

// Tcsh integration (no instant mode).
type Tcsh struct{ Generic }

func (Tcsh) Name() string { return "tcsh" }
func (Tcsh) HistoryFile() string {
	if v := os.Getenv("HISTFILE"); v != "" {
		return v
	}
	return home("~/.history")
}
func (Tcsh) Alias(o AliasOptions) string {
	return fmt.Sprintf("alias %[1]s 'setenv DAFUQ_SHELL tcsh && setenv DAFUQ_ALIAS %[1]s && "+
		"set fucked_cmd=`history -h 2 | head -n 1` && "+
		"eval `%[2]s fix -- ${fucked_cmd}`'", o.Name, o.Binary)
}
