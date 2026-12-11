// Package ui renders the interactive selector on the controlling terminal
// (never stdout, which the shell function evals).
package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/RehmanaliMomin/dafuq/internal/engine"
)

// Colors holds ANSI codes; empty when colors are disabled.
type Colors struct{ Bold, Green, Red, Blue, Yellow, Magenta, Dim, Reset string }

// NewColors returns ANSI colors unless disabled (no_colors or NO_COLOR).
func NewColors(disabled bool) Colors {
	if disabled || os.Getenv("NO_COLOR") != "" {
		return Colors{}
	}
	return Colors{"\033[1m", "\033[32m", "\033[31m", "\033[34m", "\033[33m", "\033[35m", "\033[2m", "\033[0m"}
}

// Action is the result of a selection.
type Action int

const (
	Select Action = iota
	Abort
	AskAI
)

// Terminal is where the UI draws and reads keys.
type Terminal struct {
	In  *os.File
	Out io.Writer
	C   Colors
	// AIKey enables the "a" key to ask the AI for more suggestions.
	AIKey bool
}

// Open returns a Terminal on /dev/tty, falling back to stdin/stderr.
func Open(c Colors) (*Terminal, func()) {
	if tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		return &Terminal{In: tty, Out: tty, C: c}, func() { tty.Close() }
	}
	return &Terminal{In: os.Stdin, Out: os.Stderr, C: c}, func() {}
}

// Label renders a candidate, marking side effects and AI provenance.
func (t *Terminal) Label(cand engine.Candidate) string {
	c := t.C
	s := c.Bold + cand.Script + c.Reset
	if cand.HasSideEffect {
		s += " (+side effect)"
	}
	if cand.AI {
		s = c.Magenta + "[AI " + cand.Provider + "]" + c.Reset + " " + s
		if cand.Destructive != "" {
			s += " " + c.Red + c.Bold + "[DESTRUCTIVE: " + cand.Destructive + "]" + c.Reset
		}
	}
	return s
}

func (t *Terminal) prompt(cand engine.Candidate, idx, n int) {
	c := t.C
	keys := fmt.Sprintf("[%senter%s/%s↑%s/%s↓%s/%sctrl+c%s", c.Green, c.Reset, c.Blue, c.Reset, c.Blue, c.Reset, c.Red, c.Reset)
	if t.AIKey {
		keys += fmt.Sprintf("/%sa%s=ask AI", c.Magenta, c.Reset)
	}
	keys += "]"
	pos := ""
	if n > 1 {
		pos = fmt.Sprintf(" %s(%d/%d)%s", c.Dim, idx+1, n, c.Reset)
	}
	fmt.Fprintf(t.Out, "\033[1K\r%s%s %s", t.Label(cand), pos, keys)
}

// Choose shows candidates one at a time (thefuck style) and returns the
// chosen index and action.
func (t *Terminal) Choose(cands []engine.Candidate) (int, Action) {
	if len(cands) == 0 {
		return -1, Abort
	}
	fd := int(t.In.Fd())
	if !term.IsTerminal(fd) {
		return t.chooseLine(cands)
	}
	old, err := term.MakeRaw(fd)
	if err != nil {
		return t.chooseLine(cands)
	}
	defer func() { _ = term.Restore(fd, old) }()
	idx := 0
	t.prompt(cands[idx], idx, len(cands))
	r := bufio.NewReader(t.In)
	for {
		b, err := r.ReadByte()
		if err != nil {
			fmt.Fprint(t.Out, "\r\n")
			return -1, Abort
		}
		switch b {
		case '\r', '\n':
			fmt.Fprint(t.Out, "\r\n")
			return idx, Select
		case 3, 'q', 4: // ctrl+c, q, ctrl+d
			fmt.Fprintf(t.Out, "\r\n%sAborted%s\r\n", t.C.Red, t.C.Reset)
			return -1, Abort
		case 'k', 'e', 16: // up (k, colemak e, ctrl+p)
			idx = (idx - 1 + len(cands)) % len(cands)
		case 'j', 'n', 14: // down (j, colemak n, ctrl+n)
			idx = (idx + 1) % len(cands)
		case 'a':
			if t.AIKey {
				fmt.Fprint(t.Out, "\r\n")
				return idx, AskAI
			}
		case 27: // escape sequence
			b2, _ := r.ReadByte()
			if b2 != '[' && b2 != 'O' {
				continue
			}
			b3, _ := r.ReadByte()
			switch b3 {
			case 'A':
				idx = (idx - 1 + len(cands)) % len(cands)
			case 'B':
				idx = (idx + 1) % len(cands)
			}
		}
		t.prompt(cands[idx], idx, len(cands))
	}
}

// chooseLine is a non-raw fallback: numbered list, read a line.
func (t *Terminal) chooseLine(cands []engine.Candidate) (int, Action) {
	for i, c := range cands {
		fmt.Fprintf(t.Out, "%d) %s\n", i+1, t.Label(c))
	}
	fmt.Fprint(t.Out, "choose [1]: ")
	line, err := bufio.NewReader(t.In).ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil && line == "" {
		return -1, Abort
	}
	if line == "" {
		return 0, Select
	}
	if line == "a" && t.AIKey {
		return 0, AskAI
	}
	var n int
	if _, err := fmt.Sscanf(line, "%d", &n); err != nil || n < 1 || n > len(cands) {
		return -1, Abort
	}
	return n - 1, Select
}

// ConfirmDestructive asks the user to type "yes" before running a flagged
// AI suggestion.
func (t *Terminal) ConfirmDestructive(cand engine.Candidate) bool {
	fmt.Fprintf(t.Out, "%s%sWARNING:%s the AI suggested a potentially destructive command (%s):\n  %s\nType 'yes' to run it: ",
		t.C.Red, t.C.Bold, t.C.Reset, cand.Destructive, cand.Script)
	line, _ := bufio.NewReader(t.In).ReadString('\n')
	return strings.TrimSpace(line) == "yes"
}

// Show prints a non-interactive "running" line.
func (t *Terminal) Show(cand engine.Candidate) {
	fmt.Fprintln(t.Out, t.Label(cand))
}
