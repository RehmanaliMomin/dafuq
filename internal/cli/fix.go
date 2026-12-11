package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/RehmanaliMomin/dafuq/internal/ai"
	"github.com/RehmanaliMomin/dafuq/internal/capture"
	"github.com/RehmanaliMomin/dafuq/internal/config"
	"github.com/RehmanaliMomin/dafuq/internal/engine"
	"github.com/RehmanaliMomin/dafuq/internal/rules"
	"github.com/RehmanaliMomin/dafuq/internal/safety"
	"github.com/RehmanaliMomin/dafuq/internal/shells"
	"github.com/RehmanaliMomin/dafuq/internal/ui"
)

type fixFlags struct {
	yes, repeat, debug, yesAI, askAI, noAI bool
	forceCommand                           string
}

func runFix(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fix", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var f fixFlags
	fs.BoolVar(&f.yes, "y", false, "run the first suggestion without confirmation")
	fs.BoolVar(&f.yes, "yes", false, "run the first suggestion without confirmation")
	fs.BoolVar(&f.yes, "yeah", false, "alias of --yes (thefuck compat)")
	fs.BoolVar(&f.yes, "hard", false, "alias of --yes (thefuck compat)")
	fs.BoolVar(&f.repeat, "r", false, "repeat on failure")
	fs.BoolVar(&f.repeat, "repeat", false, "repeat on failure")
	fs.BoolVar(&f.debug, "d", false, "debug output")
	fs.BoolVar(&f.debug, "debug", false, "debug output")
	fs.BoolVar(&f.yesAI, "yes-ai", false, "also run AI suggestions without confirmation (never destructive ones)")
	fs.BoolVar(&f.askAI, "ai", false, "ask the AI even if rules matched")
	fs.BoolVar(&f.noAI, "no-ai", false, "never ask the AI")
	fs.StringVar(&f.forceCommand, "force-command", "", "fix this command instead of the previous one")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if f.yes && f.repeat {
		fmt.Fprintln(stderr, "dafuq: --yes and --repeat can't be used together")
		return 2
	}

	s, warns := config.Load()
	if f.yes {
		s.RequireConfirmation = false
	}
	if f.repeat {
		s.Repeat = true
	}
	if f.debug {
		s.Debug = true
	}
	if f.noAI {
		s.AI.Enabled = false
	}
	c := ui.NewColors(s.NoColors)
	dbg := func(format string, a ...any) {
		if s.Debug {
			fmt.Fprintf(stderr, "%s%sDEBUG:%s %s\n", c.Blue, c.Bold, c.Reset, fmt.Sprintf(format, a...))
		}
	}
	for _, w := range warns {
		fmt.Fprintf(stderr, "%s[WARN] %s%s\n", c.Yellow, w, c.Reset)
	}
	start := time.Now()
	defer func() { dbg("total: %s", time.Since(start)) }()

	alias := firstEnv("DAFUQ_ALIAS", "TF_ALIAS")
	if alias == "" {
		alias = "fuck"
	}
	setupRuntime(s, alias)

	script := strings.TrimLeft(rawCommand(f.forceCommand, fs.Args(), alias), " ")
	if script == "" {
		dbg("empty command, nothing to do")
		fmt.Fprintf(stderr, "%sNothing to fix: no previous command found%s\n", c.Red, c.Reset)
		return 1
	}
	expanded := shells.Current.FromShell(script)
	exit := -1
	if v, err := strconv.Atoi(os.Getenv("DAFUQ_EXIT_STATUS")); err == nil {
		exit = v
	}
	dbg("shell=%s command=%q expanded=%q exit=%d", shells.Current.Name(), script, expanded, exit)

	cap := capture.Get(capture.Request{Script: script, Expanded: expanded, ExitStatus: exit, Alias: alias, Settings: s, Debugf: dbg})
	dbg("output source: %s", cap.Source)
	if cap.Skipped != "" {
		dbg("output unavailable: %s", cap.Skipped)
	}
	cmd := &rules.Command{Script: expanded, Output: cap.Output, NoOutput: !cap.Known}

	cands := engine.Correct(cmd, engine.EnabledRules(s), dbg)
	dbg("%d rule candidates", len(cands))

	ctx := context.Background()
	aiReq := ai.Request{Script: expanded, Output: cap.Output, ExitStatus: exit, Shell: shells.Current.Name()}
	if s.AI.Enabled && (f.askAI || (len(cands) == 0 && s.AI.AutoOnNoMatch)) {
		cands = append(cands, askAI(ctx, s, aiReq, cands, stderr, c, dbg)...)
	}
	if len(cands) == 0 {
		msg := "Nothing found"
		if alias == "fuck" {
			msg = "No fucks given"
		}
		if !cap.Known && cap.Skipped != "" {
			msg += fmt.Sprintf(" (output not captured: %s; try instant mode, see `dafuq alias --help`)", cap.Skipped)
		}
		fmt.Fprintf(stderr, "%s%s%s\n", c.Red, msg, c.Reset)
		return 1
	}

	chosen, ok := choose(ctx, s, f, cands, aiReq, stderr, c, dbg)
	if !ok {
		return 1
	}
	if chosen.SideEffect != nil {
		if err := chosen.SideEffect(cmd, chosen.Script); err != nil {
			fmt.Fprintf(stderr, "%sside effect failed: %v%s\n", c.Red, err, c.Reset)
		}
	}
	if s.AlterHistory {
		if _, isFish := shells.Current.(shells.Fish); isFish {
			_ = shells.AppendFishHistory(chosen.Script)
		}
	}
	out := chosen.Script
	if s.Repeat {
		dflag := ""
		if s.Debug {
			dflag = "--debug "
		}
		out = shells.Current.Or(chosen.Script,
			fmt.Sprintf("%s --repeat %s--force-command %s", alias, dflag, shells.Current.Quote(chosen.Script)))
	}
	fmt.Fprint(stdout, out)
	return 0
}

func askAI(ctx context.Context, s *config.Settings, req ai.Request, existing []engine.Candidate, stderr io.Writer, c ui.Colors, dbg func(string, ...any)) []engine.Candidate {
	p, err := ai.Select(ctx, s.AI)
	if err != nil {
		dbg("AI: %v", err)
		return nil
	}
	fmt.Fprintf(stderr, "%sasking %s...%s", c.Dim, p.Name(), c.Reset)
	tctx, cancel := context.WithTimeout(ctx, time.Duration(s.AI.Timeout*float64(time.Second)))
	defer cancel()
	sugg, err := ai.Suggest(tctx, p, req, s.AI.MaxOutputChars)
	fmt.Fprint(stderr, "\033[1K\r")
	if err != nil {
		fmt.Fprintf(stderr, "%sAI fallback failed: %v%s\n", c.Yellow, err, c.Reset)
		return nil
	}
	seen := map[string]bool{}
	for _, e := range existing {
		seen[e.Script] = true
	}
	var out []engine.Candidate
	for _, sg := range sugg {
		if seen[sg.Command] {
			continue
		}
		cand := engine.Candidate{Script: sg.Command, Rule: "ai", AI: true, Provider: sg.Provider, Priority: 1 << 30}
		if v := safety.Check(sg.Command); v.Destructive {
			cand.Destructive = v.Reason
		}
		out = append(out, cand)
	}
	return out
}

func choose(ctx context.Context, s *config.Settings, f fixFlags, cands []engine.Candidate, aiReq ai.Request, stderr io.Writer, c ui.Colors, dbg func(string, ...any)) (engine.Candidate, bool) {
	first := cands[0]
	autoOK := !s.RequireConfirmation && (!first.AI || (f.yesAI && first.Destructive == ""))
	if f.yesAI && !first.AI && first.Script != "" {
		autoOK = true
	}
	term, closeTerm := ui.Open(c)
	defer closeTerm()
	if autoOK {
		term.Show(first)
		return first, true
	}
	aiAsked := false
	for _, x := range cands {
		aiAsked = aiAsked || x.AI
	}
	term.AIKey = s.AI.Enabled && !aiAsked
	for {
		idx, act := term.Choose(cands)
		switch act {
		case ui.Abort:
			return engine.Candidate{}, false
		case ui.AskAI:
			more := askAI(ctx, s, aiReq, cands, stderr, c, dbg)
			term.AIKey = false
			if len(more) == 0 {
				fmt.Fprintf(stderr, "%sthe AI had no new suggestions%s\n", c.Dim, c.Reset)
				continue
			}
			// show AI suggestions first now that the user asked for them
			cands = append(more, cands...)
			continue
		case ui.Select:
			chosen := cands[idx]
			if chosen.AI && chosen.Destructive != "" && !term.ConfirmDestructive(chosen) {
				fmt.Fprintf(stderr, "%sAborted%s\n", c.Red, c.Reset)
				return engine.Candidate{}, false
			}
			return chosen, true
		}
	}
}

// setupRuntime points the rules at the real shell and settings.
func setupRuntime(s *config.Settings, alias string) {
	shells.Current = shells.Detect()
	rules.Sys.NumCloseMatches = s.NumCloseMatches
	rules.Sys.ExcludedSearchPathPrefixes = s.ExcludedSearchPathPrefixes
	rules.Sys.Alias = alias
	rules.Sys.HistoryLimit = s.HistoryLimit
}

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return ""
}

// rawCommand is thefuck's _get_raw_command: --force-command, positional
// args, or the most recent history entry that isn't the alias itself.
func rawCommand(force string, args []string, alias string) string {
	if force != "" {
		return force
	}
	hist := firstEnv("DAFUQ_HISTORY", "TF_HISTORY")
	if hist == "" {
		return strings.Join(args, " ")
	}
	lines := strings.Split(hist, "\n")
	execs := map[string]bool{}
	loaded := false
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if rules.SimilarityRatio(alias, line) < 0.5 {
			return line
		}
		if !loaded {
			for _, e := range rules.Sys.AllExecutables() {
				execs[e] = true
			}
			loaded = true
		}
		if execs[line] {
			return line
		}
	}
	return ""
}
