# Contributing to dafuq

## Adding a rule

A rule is one file in `internal/rules/`, named after the rule
(`internal/rules/my_rule.go`), registering itself in `init()`:

```go
package rules

import "strings"

func init() {
	Register(Rule{
		Name: "my_rule",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "did you mean")
		}, "mytool"),
		GetNewCommand: func(c *Command) []string {
			return one(strings.Replace(c.Script, "foo", "bar", 1))
		},
		// Optional: Priority (default 1000, lower wins), OutputOptional
		// (thefuck's requires_output=False), DisabledByDefault,
		// EnabledByDefaultFn, SideEffect.
	})
}
```

Then add a test (`my_rule_test.go`) and run `go test ./internal/rules`.

## Porting a thefuck rule

The original rules live in thefuck's `thefuck/rules/*.py`. Port them
faithfully: same matching logic, same candidate order, same priority. The
parity suite (`TestParity`) replays every call thefuck's own tests made and
compares results, so it tells you exactly when the port diverges:

```sh
go test ./internal/rules -run 'TestParity/git_push$' -v
```

### Python -> Go cheat sheet

| thefuck | dafuq |
|---|---|
| `command.script`, `command.output`, `command.script_parts` | `c.Script`, `c.Output`, `c.ScriptParts()` |
| `command.update(script=x)` | `c.WithScript(x)` |
| `@for_app('a', 'b')` / `@for_app('a', at_least=1)` | `forApp(fn, "a", "b")` / `forAppAtLeast(fn, 1, "a")` (generic: works for match and get_new_command) |
| `@sudo_support` | `sudoMatch(fn)` for match, `sudoNew(fn)` for get_new_command |
| `@git_support` | `gitSupport(fn)` (generic) |
| `is_app(command, 'a')` | `isApp(c, 0, "a")` |
| `replace_argument`, `replace_command`, `get_all_matched_commands` | `replaceArgument`, `replaceCommand`, `getAllMatchedCommands` |
| `get_close_matches(w, l)` / `(w, l, n, cutoff)` | `getCloseMatches(w, l, 0.6)` / `getCloseMatchesN(w, l, n, cutoff)` |
| `get_closest(w, l, cutoff, fallback_to_first)` | `getClosest(w, l, cutoff, fallback)` ("" when none) |
| `which(x)` | `which(x)` (`""` when missing) |
| `get_all_executables()` | `Sys.AllExecutables()` |
| `get_valid_history_without_current(c)` | `Sys.HistoryWithoutCurrent(c)` |
| `Popen([...]).stdout.read()` | `out, errOut, err := Sys.Run(name, args...)` |
| `os.path.isfile/isdir/exists`, `os.access`, `os.listdir`, `os.getcwd`, `os.environ` | `Sys.IsFile/IsDir/Exists/Access/ListDir/Getwd/Getenv` |
| `shell.and_`, `shell.or_`, `shell.quote` | `shells.Current.And/Or/Quote` |
| `settings.num_close_matches` | `Sys.NumCloseMatches` |
| `priority = 900` | `Priority: 900` |
| `requires_output = False` | `OutputOptional: true` |
| `enabled_by_default = False` / `= apt_available` | `DisabledByDefault: true` / `EnabledByDefaultFn: func() bool { return which("apt-get") != "" }` |
| return a string / list | return `one(s)` / `[]string{...}` |

Rules must never touch the OS directly (no `os/exec`, `os.Stat`, ...):
always go through `Sys`, which the tests fake.

Regex gotchas: Go's RE2 has no lookarounds or backreferences, so rewrite
those by hand. `re.match` anchors at the start (`^`), `re.search` does not.
`re.sub` replacement `\1` is `${1}` in Go. `re.findall` with one group
returns the group, with several returns tuples. Python's `str.split()`
without arguments is `strings.Fields`; `str.strip()` is `strings.TrimSpace`.
Python indexing errors are caught by thefuck's rule runner; in Go guard
indices explicitly (the engine also recovers panics, but the parity suite
counts a panic as a failure).

### Reproducing thefuck's mocks

Each recorded case lists the mocks its thefuck test installed. Mocks of the
shared helpers (`which`, `get_all_executables`, `Popen`, `os.path.isfile`,
...) are applied automatically. If a rule's test mocked a rule-private helper
(e.g. `thefuck.rules.apt_get._get_packages`), expose that helper as a
package-level `var` in the rule file and register a hook in the rule's
`_test.go`:

```go
func init() {
	parityHooks["thefuck.rules.apt_get._get_packages"] = func(v any) bool {
		rv, ok := mockReturn(v)
		pkgs, ok2 := mockStrings(rv)
		aptGetPackages = func(string) []string { return pkgs }
		return ok && ok2
	}
}
```

`fakeSystem()` only resets `Sys`, so if you add rule-level vars also register
`parityReset["apt_get"] = func() { aptGetPackages = aptGetPackagesDefault }`
(it runs before mocks are applied). `paritySetup` runs after the mocks. Cases that need files on disk
(e.g. archives) can create them in `paritySetup` (the case runs in a fresh
temp dir). Side-effect calls are verified via `paritySideEffect`.

### Naming

Unexported helpers in a rule file must be prefixed with the rule's Go-cased
name (`gitCheckoutBranches`, `aptGetPackages`) so files never collide.
