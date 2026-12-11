// Package cli implements dafuq's command-line interface.
package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/RehmanaliMomin/dafuq/internal/ai"
	"github.com/RehmanaliMomin/dafuq/internal/capture"
	"github.com/RehmanaliMomin/dafuq/internal/config"
	"github.com/RehmanaliMomin/dafuq/internal/engine"
	"github.com/RehmanaliMomin/dafuq/internal/rules"
	"github.com/RehmanaliMomin/dafuq/internal/safety"
	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// Version is set at build time via -ldflags.
var Version = "dev"

const usage = `dafuq - fix your previous console command (a modern thefuck).

Usage:
  eval "$(dafuq alias)"            add to ~/.zshrc / ~/.bashrc (fish: dafuq alias | source)
  fuck                             fix the previous command (after setup)

Commands:
  alias [name] [--instant]         print the shell function (default name: fuck)
  fix [-y] [-r] [-d] [--ai] [-- cmd]  fix a command (what the shell function runs)
  suggest --command C [--output O] [--exit-code N] [--json] [--ai]
                                   non-interactive suggestions for scripts and coding agents
  mcp                              run an MCP server (stdio) exposing suggest_fix
  rules [--json]                   list rules and whether they are enabled
  config [path|init|show]          show or create ~/.config/dafuq/config.toml
  doctor                           check shell integration, output capture and AI setup
  version                          print the version
`

// Main runs dafuq and returns the exit code.
func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "fix":
		return runFix(args[1:], stdout, stderr)
	case "alias", "--alias", "-a":
		return runAlias(args[1:], stdout, stderr)
	case "suggest":
		return runSuggest(args[1:], stdin, stdout, stderr)
	case "mcp":
		return runMCP(stdin, stdout, stderr)
	case "rules":
		return runRules(args[1:], stdout)
	case "config":
		return runConfig(args[1:], stdout, stderr)
	case "doctor":
		return runDoctor(stdout)
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, "dafuq", Version)
		return 0
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return 0
	case "_tee":
		if len(args) < 2 {
			return 2
		}
		_ = capture.Tee(args[1], os.Stdin, os.Stdout)
		return 0
	}
	// thefuck-style invocation: `dafuq git psuh` or flags first.
	return runFix(args, stdout, stderr)
}

func runAlias(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("alias", flag.ContinueOnError)
	fs.SetOutput(stderr)
	instant := fs.Bool("instant", false, "instant mode: capture each command's stderr so dafuq never re-runs it (zsh, bash)")
	shellName := fs.String("shell", "", "shell to generate for (default: $SHELL)")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: dafuq alias [name] [--instant] [--shell zsh|bash|fish|tcsh|powershell|nu]")
		fs.PrintDefaults()
	}
	// allow the name before or after flags
	var name string
	var rest []string
	for _, a := range args {
		if !strings.HasPrefix(a, "-") && name == "" {
			name = a
			continue
		}
		rest = append(rest, a)
	}
	if err := fs.Parse(rest); err != nil {
		return 2
	}
	if name == "" {
		name = firstEnv("DAFUQ_ALIAS", "TF_ALIAS")
	}
	if name == "" {
		name = "fuck"
	}
	sh := shells.Detect()
	if *shellName != "" {
		sh = shells.ByName(*shellName)
	}
	s, _ := config.Load()
	bin := "dafuq"
	if exe, err := os.Executable(); err == nil && os.Getenv("DAFUQ_ALIAS_ABSOLUTE") != "" {
		bin = exe
	}
	fmt.Fprint(stdout, sh.Alias(shells.AliasOptions{
		Name: name, Binary: bin, AlterHistory: s.AlterHistory, Instant: *instant || s.InstantMode,
	}))
	return 0
}

// SuggestResult is the JSON shape of `dafuq suggest --json` and the MCP tool.
type SuggestResult struct {
	Command    string       `json:"command"`
	Candidates []Suggestion `json:"candidates"`
}

// Suggestion is one ranked candidate.
type Suggestion struct {
	Command     string `json:"command"`
	Rule        string `json:"rule"`
	Rank        int    `json:"rank"`
	SideEffect  bool   `json:"side_effect,omitempty"`
	AI          bool   `json:"ai,omitempty"`
	Provider    string `json:"provider,omitempty"`
	Destructive string `json:"destructive,omitempty"`
}

// Suggest is the non-interactive core shared by `suggest` and `mcp`. It never
// executes the command: output must be supplied.
func Suggest(ctx context.Context, command, output string, exitCode int, shell string, useAI bool) SuggestResult {
	s, _ := config.Load()
	setupRuntime(s, "fuck")
	if shell != "" {
		shells.Current = shells.ByName(shell)
	}
	// Agents' failures have nothing to do with the human's shell history;
	// keep agent mode deterministic.
	rules.Sys.HistoryWithoutCurrent = func(*rules.Command) []string { return nil }
	cmd := &rules.Command{Script: command, Output: output}
	cands := engine.Correct(cmd, engine.EnabledRules(s), nil)
	if useAI && s.AI.Enabled {
		if p, err := ai.Select(ctx, s.AI); err == nil {
			tctx, cancel := context.WithTimeout(ctx, time.Duration(s.AI.Timeout*float64(time.Second)))
			sugg, err := ai.Suggest(tctx, p, ai.Request{Script: command, Output: output, ExitStatus: exitCode, Shell: shells.Current.Name()}, s.AI.MaxOutputChars)
			cancel()
			if err == nil {
				for _, sg := range sugg {
					cands = append(cands, engine.Candidate{Script: sg.Command, Rule: "ai", AI: true, Provider: sg.Provider})
				}
			}
		}
	}
	res := SuggestResult{Command: command, Candidates: []Suggestion{}}
	seen := map[string]bool{}
	for _, c := range cands {
		if seen[c.Script] {
			continue
		}
		seen[c.Script] = true
		sg := Suggestion{Command: c.Script, Rule: c.Rule, Rank: len(res.Candidates) + 1, SideEffect: c.HasSideEffect, AI: c.AI, Provider: c.Provider}
		if v := safety.Check(c.Script); v.Destructive {
			sg.Destructive = v.Reason
		}
		res.Candidates = append(res.Candidates, sg)
	}
	return res
}

func runSuggest(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("suggest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	command := fs.String("command", "", "the failed command (required)")
	output := fs.String("output", "", "its output (stdout+stderr); '-' reads stdin")
	outputFile := fs.String("output-file", "", "read the output from a file")
	exitCode := fs.Int("exit-code", -1, "its exit status, if known")
	shell := fs.String("shell", "", "shell syntax for suggestions (default: generic POSIX)")
	asJSON := fs.Bool("json", false, "print JSON")
	useAI := fs.Bool("ai", false, "also ask the configured AI provider (local Ollama by default)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *command == "" {
		fmt.Fprintln(stderr, "dafuq suggest: --command is required")
		return 2
	}
	out := *output
	if out == "-" {
		b, _ := io.ReadAll(io.LimitReader(stdin, capture.MaxOutput))
		out = string(b)
	} else if *outputFile != "" {
		b, err := os.ReadFile(*outputFile)
		if err != nil {
			fmt.Fprintln(stderr, "dafuq suggest:", err)
			return 2
		}
		out = string(b)
	}
	res := Suggest(context.Background(), *command, capture.StripANSI(out), *exitCode, *shell, *useAI)
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	} else {
		for _, c := range res.Candidates {
			fmt.Fprintln(stdout, c.Command)
		}
	}
	if len(res.Candidates) == 0 {
		return 1
	}
	return 0
}

func runRules(args []string, stdout io.Writer) int {
	s, _ := config.Load()
	asJSON := len(args) > 0 && args[0] == "--json"
	type row struct {
		Name           string `json:"name"`
		Enabled        bool   `json:"enabled"`
		Priority       int    `json:"priority"`
		RequiresOutput bool   `json:"requires_output"`
		SideEffect     bool   `json:"side_effect"`
	}
	var rows []row
	for _, r := range rules.All() {
		rows = append(rows, row{r.Name, s.RuleEnabled(r.Name, r.EnabledByDefault()), s.PriorityFor(r.Name, r.Priority), r.RequiresOutput(), r.SideEffect != nil})
	}
	if asJSON {
		_ = json.NewEncoder(stdout).Encode(rows)
		return 0
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	on := 0
	for _, r := range rows {
		mark := " "
		if r.Enabled {
			mark = "*"
			on++
		}
		fmt.Fprintf(stdout, "%s %-40s %5d\n", mark, r.Name, r.Priority)
	}
	fmt.Fprintf(stdout, "\n%d rules, %d enabled (* = enabled; number = priority, lower wins)\n", len(rows), on)
	return 0
}

func runConfig(args []string, stdout, stderr io.Writer) int {
	sub := "show"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "path":
		fmt.Fprintln(stdout, config.Path())
	case "init":
		p := config.Path()
		if _, err := os.Stat(p); err == nil {
			fmt.Fprintln(stderr, "already exists:", p)
			return 1
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := os.WriteFile(p, []byte(config.Template), 0o644); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, "wrote", p)
	case "show":
		s, warns := config.Load()
		for _, w := range warns {
			fmt.Fprintln(stderr, "warning:", w)
		}
		b, _ := json.MarshalIndent(s, "", "  ")
		fmt.Fprintln(stdout, string(b))
		fmt.Fprintln(stdout, "sources:", strings.Join(append([]string{"defaults"}, s.Sources...), ", "))
	default:
		fmt.Fprintln(stderr, "usage: dafuq config [path|init|show]")
		return 2
	}
	return 0
}

func runDoctor(stdout io.Writer) int {
	s, warns := config.Load()
	sh := shells.Detect()
	p := func(k, v string) { fmt.Fprintf(stdout, "%-18s %s\n", k+":", v) }
	p("version", Version)
	p("shell", sh.Name())
	p("config", config.Path()+exists(config.Path()))
	p("thefuck settings", config.ThefuckSettingsPath()+exists(config.ThefuckSettingsPath()))
	for _, w := range warns {
		p("warning", w)
	}
	p("rules", fmt.Sprintf("%d registered, %d enabled", len(rules.All()), len(engine.EnabledRules(s))))
	if os.Getenv("DAFUQ_OUTPUT_LOG") != "" {
		p("output capture", "instant mode (stderr log "+os.Getenv("DAFUQ_OUTPUT_LOG")+")")
	} else if os.Getenv("TMUX") != "" && s.TmuxCapture {
		p("output capture", "tmux scrollback, then guarded re-run")
	} else {
		p("output capture", "guarded re-run (rerun="+s.Rerun+"); enable instant mode with `dafuq alias --instant`")
	}
	if pr, err := ai.Select(context.Background(), s.AI); err != nil {
		p("AI fallback", err.Error())
	} else {
		local := "local"
		if !strings.HasPrefix(pr.Name(), "ollama/") {
			local = "CLOUD: command and redacted output leave this machine"
		}
		p("AI fallback", pr.Name()+" ("+local+")")
	}
	return 0
}

func exists(p string) string {
	if _, err := os.Stat(p); err == nil {
		return " (found)"
	}
	return " (not present)"
}
