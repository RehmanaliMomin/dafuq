# dafuq

**Fix your previous console command.** A fast, single-binary Go rebuild of
[thefuck](https://github.com/nvbn/thefuck): all of its 169 rules, a safer way to get
the failed command's output, a local-first AI fallback, and a JSON/MCP mode for coding agents.

![dafuq demo](docs/demo.gif)

```console
$ git psuh
git: 'psuh' is not a git command. See 'git --help'.
$ fuck
git push [enter/↑/↓/ctrl+c]
```

- **Drop-in for thefuck.** Ports all 169 thefuck rules. They pass all **1,606 of 1,606** `match` /
  `get_new_command` calls recorded from thefuck's own test suite, plus 95 of 95 side-effect checks
  ([details](docs/PARITY.md)). It also reads `THEFUCK_*` env vars and `settings.py`.
- **Fast.** Starts in about 4 ms (a static Go binary versus a Python interpreter); a typical fix is
  about 5x faster end to end ([benchmark](#benchmark)).
- **Doesn't blindly re-run your command.** Output comes from an instant-mode stderr log or tmux
  scrollback first. Destructive commands are never re-run ([how](#how-dafuq-gets-the-error-output)).
- **AI fallback that stays on your machine.** If no rule matches, it can ask a local
  [Ollama](https://ollama.com) model. Cloud providers are strictly opt-in.
- **Built for agents.** `dafuq suggest --json` and `dafuq mcp` let Claude Code, Codex and similar
  tools fix their own failed commands.

## Install

```sh
brew install RehmanaliMomin/tap/dafuq
```

Or download a binary for macOS or Linux from [Releases](https://github.com/RehmanaliMomin/dafuq/releases), or use Go:

```sh
go install github.com/RehmanaliMomin/dafuq/cmd/dafuq@latest
```

Then add the shell function:

| shell | add to | line |
|---|---|---|
| zsh | `~/.zshrc` | `eval "$(dafuq alias)"` |
| bash | `~/.bashrc` | `eval "$(dafuq alias)"` |
| fish | `~/.config/fish/config.fish` | `dafuq alias \| source` |
| tcsh | `~/.tcshrc` | ``eval `dafuq alias --shell tcsh` `` |
| PowerShell (experimental) | `$PROFILE` | `iex "$(dafuq alias --shell powershell)"` |
| nushell (experimental) | `config.nu` | `dafuq alias --shell nu \| save -f ~/.dafuq.nu`, then `source ~/.dafuq.nu` |

You don't have to swear: `eval "$(dafuq alias oops)"` names the function `oops`.

Keys: `enter` runs the fix, `↑`/`↓` (or `j`/`k`) cycle through candidates, `ctrl+c` aborts, and `a`
asks the AI. Useful flags: `fuck -y` runs the first fix without asking, `fuck -r` keeps fixing until
the command succeeds, `fuck -d` shows debug output and timings, and `fuck --ai` asks the AI even
when a rule matched.

## Migrating from thefuck

- Swap `eval "$(thefuck --alias)"` for `eval "$(dafuq alias)"`. `dafuq --alias` also works.
- **Environment variables:** every `THEFUCK_*` variable is honoured: `RULES`, `EXCLUDE_RULES`,
  `REQUIRE_CONFIRMATION`, `WAIT_COMMAND`, `WAIT_SLOW_COMMAND`, `SLOW_COMMANDS`, `NO_COLORS`,
  `DEBUG`, `PRIORITY`, `HISTORY_LIMIT`, `ALTER_HISTORY`, `REPEAT`, `INSTANT_MODE`,
  `NUM_CLOSE_MATCHES` and `EXCLUDED_SEARCH_PATH_PREFIXES`. Each one also has a `DAFUQ_*` spelling,
  which wins if both are set.
- **settings.py:** `~/.config/thefuck/settings.py` is read without executing Python. Plain-literal
  assignments are supported (`rules = ['sudo', 'git_push']`, `require_confirmation = False`,
  `priority = {'no_command': 9000}`). Anything computed is skipped with a warning, such as
  `rules = DEFAULT_RULES + [...]` or an import. Put those in TOML instead.
- **Not supported:** custom Python rules in `~/.config/thefuck/rules/*.py` and `thefuck_contrib_*`
  packages. Rules are Go code in dafuq; adding one is a single file (see
  [CONTRIBUTING.md](CONTRIBUTING.md)).
- **Precedence:** defaults, then `settings.py`, then `~/.config/dafuq/config.toml`, then `THEFUCK_*`,
  then `DAFUQ_*`, then flags. Each later source overrides the earlier ones.

## Configuration

`dafuq config init` writes a commented `~/.config/dafuq/config.toml`:

```toml
rules = ["DEFAULT_RULES"]      # or an explicit list
exclude_rules = ["rm_root"]
require_confirmation = true
wait_command = 3               # seconds before a re-run is killed
no_colors = false
history_limit = 0
rerun = "safe"                 # safe | always | never
rerun_deny = ["make deploy"]   # extra prefixes never to re-run

[priority]
no_command = 9000

[ai]
provider = "ollama"            # ollama (local, default) | anthropic | openai | none
model = ""                     # empty = sensible default
auto_on_no_match = true
```

`dafuq rules` lists every rule with its status and priority. `dafuq doctor` reports which shell,
output source and AI provider are in use.

## How dafuq gets the error output

To fix a command, the rules need what it printed. thefuck gets that by **running your command a
second time**. That's fine for `git psuh`, but it's a real hazard for anything with side effects.
dafuq tries these sources in order:

1. **Instant mode** (`eval "$(dafuq alias --instant)"`, zsh and bash). A `preexec` hook tees each
   command's **stderr** into a private log (mode 0600, capped at 256 KB). The hook skips TUIs,
   editors, pagers, ssh and similar programs, and it records the command line, so a stale log is
   never matched to the wrong command. Nothing is re-run.
   - **What breaks:** while a command runs, its stderr is a pipe, not a TTY. Tools that colour or
     animate only on a TTY, like compiler diagnostics or git's progress meter, lose that on stderr.
   - **What doesn't break:** stdout stays a TTY, so pagers, `ls` colours and full-screen apps work.
   - Errors printed to stdout aren't captured. When the log is empty, dafuq falls through to the
     next source.
2. **tmux scrollback.** Inside tmux, dafuq reads the pane (`tmux capture-pane`) and slices out the
   failed command's output. This needs no setup and nothing is re-run. It is a heuristic: it looks
   for the last line ending with the command.
3. **Guarded re-run** (thefuck's approach, with guard rails). The command is run with
   `/bin/sh -c`, stdin closed, `LC_ALL=C`, a timeout (`wait_command`), and its whole process group
   killed on timeout. In the default `rerun = "safe"` mode it is **never re-run** if:
   - it matches the destructive denylist: `rm`, `mv`, `dd`, `mkfs`, `git push --force` /
     `reset --hard` / `clean` / `commit` / `rebase`, `curl … | sh`, `kubectl delete|apply`,
     `terraform apply|destroy`, `helm upgrade`, `docker rm|prune`, cloud `delete`/`terminate`,
     package uninstall/publish, `ssh`, `systemctl restart`, SQL `DROP`/`DELETE` via CLI, output
     redirection to files, `sed -i`, `find -delete`, and more;
   - or the shell reports the command **already succeeded** (exit 0), since re-running it would
     repeat its effects.

   In those cases only rules that don't need output run, plus the AI if enabled. The denylist is a
   heuristic, so it is deliberately conservative. Extend it with `rerun_deny`, or set
   `rerun = "never"` to forbid re-runs entirely.

Some rules also call informational helpers, such as `git branch -a`, `npm run-script` or
`gradle tasks`, exactly like thefuck does. Those calls have a 3-second timeout.

## AI fallback & privacy

When no rule matches (or you press `a`), dafuq can ask a language model.

- **Default: local only.** The default provider is [Ollama](https://ollama.com) on
  `127.0.0.1:11434`. dafuq checks it with a 300 ms probe, so a stopped server costs almost nothing.
  The model is your `ai.model`, or the best installed chat model it finds (it prefers
  `qwen2.5-coder`, `llama3.2`, …). **Nothing leaves your machine by default.**
- **Cloud is opt-in.** You must set `ai.provider = "anthropic"` (default model `claude-haiku-5-5`,
  key from `ANTHROPIC_API_KEY`) or `ai.provider = "openai"` (default model `gpt-6-luna`, Responses
  API, key from `OPENAI_API_KEY`). A key in your environment alone never enables a cloud provider.
- **Before anything is sent:** obvious secrets are redacted (API keys, GitHub/Slack/AWS/Stripe
  tokens, JWTs, private keys, `--password`/`TOKEN=` values, URL credentials), your home directory
  becomes `~`, and the output is capped (`max_output_chars`, default 4000; the tail is kept).
- **AI suggestions are always labelled** `[AI provider/model]` and **always need confirmation**,
  even with `-y`. Pass `--yes-ai` to auto-run them. A suggestion that matches the destructive
  denylist gets a red warning and requires typing `yes`, even with `--yes-ai`.
- **Failures are graceful.** Timeouts (`ai.timeout`, default 20 s), HTTP errors and unparseable
  replies just mean no AI suggestion.

Smaller local models make plainly worse suggestions. In testing, `llama3.2:1b` handles easy typos
but often misses. A 7B coder model is noticeably better.

## Agent mode

Coding agents fail shell commands too. `dafuq suggest` is non-interactive and never executes
anything:

```console
$ dafuq suggest --json --command "git push" --output "$(git push 2>&1)"
{
  "command": "git push",
  "candidates": [
    { "command": "git push --set-upstream origin feat", "rule": "git_push", "rank": 1 },
    { "command": "git push --no-verify", "rule": "git_hook_bypass", "rank": 2 }
  ]
}
```

- **Input:** pass the output with `--output`, read it from stdin with `--output -`, or use
  `--output-file`.
- **Exit status:** 0 when there is at least one candidate, 1 when there are none.
- **AI:** add `--ai` to also ask the configured AI provider.
- **Flags on candidates:** `"destructive"` means the command needs human review. `"side_effect"`
  means the interactive fix would also perform the rule's side effect, which agent mode never runs.

**MCP:** `dafuq mcp` is a stdio MCP server with one read-only tool, `suggest_fix`. For Claude Code:

```sh
claude mcp add dafuq -- dafuq mcp
```

## Benchmark

Apple M4 Pro, median of 50 runs (`tools/bench/bench.py`), output discarded. Reproduce with
`make bench`.

| what | median | min |
|---|---|---|
| `true` (process-spawn baseline) | 2.5 ms | 2.2 ms |
| `dafuq version` (startup) | 6.8 ms | 6.5 ms |
| `python3 -I -c pass` (bare CPython 3.14 startup, lower bound for any Python tool) | 16.4 ms | 16.1 ms |
| **dafuq**: fix `git psuh` (incl. re-running git) | **23.5 ms** | 21.5 ms |
| **thefuck**: fix `git psuh` (incl. re-running git) | **126.6 ms** | 124.1 ms |
| dafuq: `suggest` (output supplied, no re-run) | 8.7 ms | 8.4 ms |

- **Net startup:** about 4 ms for dafuq. The full fix is about 5x faster than thefuck; with instant
  mode, which skips the git re-run, dafuq needs about 9 ms.
- **Which thefuck we measured:** the latest thefuck release on PyPI (3.32, January 2022) fails to
  start on Python 3.12+ (`ModuleNotFoundError: No module named 'imp'`). The numbers above use
  thefuck's master branch (c7e7e1d) running from source on CPython 3.14, in an isolated venv.

## Parity with thefuck

`tools/parity/extract.py` ran thefuck's own `tests/rules` suite (1,628 tests) with a recorder. It
captured every `match` / `get_new_command` / `side_effect` call, the arguments, thefuck's result,
and the mocks each test installed. `go test ./internal/rules -run TestParity` replays all of them
against the Go rules.

**Result: 1,606 / 1,606 rule calls and 95 / 95 side effects match thefuck. No rule is skipped.**
- **Fixture caveat:** a handful of rules rely on fixtures rebuilt by hand. Their thefuck tests
  patch things the recorder can't see.
- **No thefuck tests:** `cargo`, `cpp11` and `test.py` are covered by hand-written Go tests.

The per-rule table and caveats are in [docs/PARITY.md](docs/PARITY.md). A CI ratchet
(`testdata/parity/BASELINE`) fails the build if the number drops.

## How it was built

dafuq was written with heavy AI assistance (Claude) over a short period, directed and reviewed by a
human. Most of the rules were ported by parallel AI agents, so the parity suite above is the main
safety net. It checks each Go rule against what thefuck itself returned under thefuck's own tests,
instead of tests written by the same agent that wrote the port. Other checks:
- **Shell integration:** `test/integration/shells.py` drives real `zsh -f`, `bash --norc` and fish
  sessions on a pseudo-terminal with a throwaway `HOME`. It checks the fix runs in the current
  shell, lands in history, and that instant mode reads output without re-running.
- **AI providers:** tested against mock HTTP servers, including that secrets never reach the
  request body, plus a real smoke test against a local Ollama model.
- **CI:** `go vet`, `golangci-lint` and race tests on Linux and macOS.

Bug reports with a failing command and its output are the most useful contribution.

## Credits

dafuq exists because of **[thefuck](https://github.com/nvbn/thefuck) by Vladimir Iakovlev
([@nvbn](https://github.com/nvbn)) and its contributors**. Every rule here is a port of theirs, the
parity data comes from their test suite, and the UX is theirs. thefuck is MIT-licensed; its notice is
in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). If dafuq is useful to you, go star thefuck too.

## License

MIT, see [LICENSE](LICENSE).
