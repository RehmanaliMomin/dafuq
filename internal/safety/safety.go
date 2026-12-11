// Package safety classifies shell commands that must never be re-executed
// automatically (to capture output) and that need an extra warning before an
// AI suggestion is run. It is a heuristic denylist: conservative by design.
package safety

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// Verdict explains why a command was classified as destructive.
type Verdict struct {
	Destructive bool
	Reason      string
}

func yes(reason string) Verdict { return Verdict{true, reason} }

// wrappers are prefixes that run another command; we look through them.
var wrappers = map[string]bool{
	"sudo": true, "doas": true, "env": true, "nohup": true, "time": true, "command": true,
	"builtin": true, "exec": true, "nice": true, "ionice": true, "caffeinate": true,
	"timeout": true, "gtimeout": true, "xargs": true, "watch": true, "stdbuf": true, "chronic": true,
}

// alwaysDangerous programs are never re-run regardless of arguments.
var alwaysDangerous = map[string]string{
	"rm": "deletes files", "rmdir": "deletes directories", "unlink": "deletes files",
	"shred": "destroys files", "srm": "destroys files", "dd": "raw disk writes",
	"mv": "moves/overwrites files", "truncate": "truncates files",
	"fdisk": "partitions disks", "sfdisk": "partitions disks", "gdisk": "partitions disks",
	"parted": "partitions disks", "wipefs": "wipes disks", "mkswap": "formats disks",
	"reboot": "reboots", "shutdown": "shuts down", "halt": "halts", "poweroff": "powers off",
	"kill": "kills processes", "killall": "kills processes", "pkill": "kills processes",
	"ssh": "runs remote commands", "scp": "copies over the network", "sftp": "remote file ops",
	"rsync": "syncs/deletes files", "mosh": "remote session",
	"crontab": "edits cron", "passwd": "changes passwords", "chpasswd": "changes passwords",
	"useradd": "edits users", "userdel": "edits users", "usermod": "edits users",
	"iptables": "edits firewall", "nft": "edits firewall", "ufw": "edits firewall",
	"launchctl": "manages services", "osascript": "runs scripts",
	"eval": "evaluates arbitrary code", "source": "evaluates arbitrary code", ".": "evaluates arbitrary code",
}

// subcommand rules: program -> regexp over the remaining args.
var dangerousArgs = map[string]*regexp.Regexp{
	"git":            regexp.MustCompile(`(^|\s)(push\b.*(\s(-f|--force|--force-with-lease|--mirror|--delete|-d)\b|\s\+|\s:)|reset\b.*--hard|clean\b|checkout\b.*(\s--\s|\s\.(\s|$)|\s-f\b)|restore\b|branch\b.*\s-(D|d|-delete)\b|stash\s+(drop|clear)|filter-branch|filter-repo|gc\b.*--prune|reflog\s+(expire|delete)|update-ref\s+-d|rm\b|tag\b.*\s-d\b|remote\s+(remove|rm)|worktree\s+remove|rebase\b|merge\b|cherry-pick|revert\b|commit\b|am\b|apply\b|pull\b|lfs\s+prune)`),
	"kubectl":        regexp.MustCompile(`(^|\s)(delete|drain|cordon|apply|replace|patch|scale|edit|create|rollout|annotate|label|taint|exec|cp|set)\b`),
	"oc":             regexp.MustCompile(`(^|\s)(delete|apply|replace|patch|scale|edit|create|rollout|exec)\b`),
	"helm":           regexp.MustCompile(`(^|\s)(install|upgrade|uninstall|delete|rollback)\b`),
	"terraform":      regexp.MustCompile(`(^|\s)(apply|destroy|import|taint|untaint|state|force-unlock|workspace\s+delete)\b`),
	"tofu":           regexp.MustCompile(`(^|\s)(apply|destroy|import|taint|state)\b`),
	"pulumi":         regexp.MustCompile(`(^|\s)(up|destroy|refresh|import|state|stack\s+rm)\b`),
	"docker":         regexp.MustCompile(`(^|\s)(rm|rmi|kill|stop|prune|down|push|volume\s+rm|network\s+rm|system\s+prune|image\s+prune|container\s+prune|compose\s+down|swarm\s+leave)\b`),
	"podman":         regexp.MustCompile(`(^|\s)(rm|rmi|kill|stop|prune|push|system\s+prune)\b`),
	"docker-compose": regexp.MustCompile(`(^|\s)(down|rm|kill|stop)\b`),
	"aws":            regexp.MustCompile(`(^|\s)(delete|terminate|remove|rm|rb|purge|deregister|destroy|stop|put|create|update|invoke|s3\s+(rm|rb|mv|sync|cp))`),
	"gcloud":         regexp.MustCompile(`(^|\s)(delete|remove|reset|stop|deploy|create|update)\b`),
	"az":             regexp.MustCompile(`(^|\s)(delete|purge|remove|stop|deallocate|create|update)\b`),
	"gsutil":         regexp.MustCompile(`(^|\s)(rm|rb|mv|rsync|cp)\b`),
	"heroku":         regexp.MustCompile(`(^|\s)(destroy|delete|apps:destroy|pg:reset|run)\b`),
	"gh":             regexp.MustCompile(`(^|\s)(repo\s+(delete|archive|rename|edit)|release\s+delete|pr\s+(merge|close)|issue\s+(close|delete))\b`),
	"npm":            regexp.MustCompile(`(^|\s)(publish|unpublish|deprecate|uninstall|un|remove|rm|r|prune|dist-tag)\b`),
	"yarn":           regexp.MustCompile(`(^|\s)(publish|remove|unpublish)\b`),
	"pnpm":           regexp.MustCompile(`(^|\s)(publish|remove|rm|uninstall|prune)\b`),
	"cargo":          regexp.MustCompile(`(^|\s)(publish|yank|uninstall|owner)\b`),
	"gem":            regexp.MustCompile(`(^|\s)(push|yank|uninstall|cleanup)\b`),
	"pip":            regexp.MustCompile(`(^|\s)(uninstall)\b`),
	"pip3":           regexp.MustCompile(`(^|\s)(uninstall)\b`),
	"brew":           regexp.MustCompile(`(^|\s)(uninstall|remove|rm|cleanup|autoremove|untap|services\s+stop)\b`),
	"apt":            regexp.MustCompile(`(^|\s)(remove|purge|autoremove|full-upgrade|dist-upgrade)\b`),
	"apt-get":        regexp.MustCompile(`(^|\s)(remove|purge|autoremove|dist-upgrade)\b`),
	"dnf":            regexp.MustCompile(`(^|\s)(remove|erase|autoremove)\b`),
	"yum":            regexp.MustCompile(`(^|\s)(remove|erase|autoremove)\b`),
	"pacman":         regexp.MustCompile(`(^|\s)-R`),
	"systemctl":      regexp.MustCompile(`(^|\s)(stop|restart|disable|mask|kill|reboot|poweroff|halt|isolate|reload)\b`),
	"service":        regexp.MustCompile(`(^|\s)(stop|restart)\b`),
	"diskutil":       regexp.MustCompile(`(^|\s)(erase|partition|unmount|eject|reformat|zero|secureErase)`),
	"find":           regexp.MustCompile(`(^|\s)(-delete|-exec|-execdir|-ok)\b`),
	"chmod":          regexp.MustCompile(`(^|\s)-R\b`),
	"chown":          regexp.MustCompile(`(^|\s)-R\b`),
	"chgrp":          regexp.MustCompile(`(^|\s)-R\b`),
	"redis-cli":      regexp.MustCompile(`(?i)(flushall|flushdb|del\s|shutdown)`),
	"psql":           regexp.MustCompile(`(?i)(drop|delete|truncate|update|insert|alter)\s`),
	"mysql":          regexp.MustCompile(`(?i)(drop|delete|truncate|update|insert|alter)\s`),
	"sqlite3":        regexp.MustCompile(`(?i)(drop|delete|truncate|update|insert|alter)\s`),
	"mongosh":        regexp.MustCompile(`(?i)(drop|delete|remove)`),
	"sed":            regexp.MustCompile(`(^|\s)(-i|--in-place)`),
	"perl":           regexp.MustCompile(`(^|\s)-[a-zA-Z]*i`),
	"cp":             regexp.MustCompile(`.`), // overwrites destinations
	"ln":             regexp.MustCompile(`(^|\s)-[a-zA-Z]*f`),
	"tee":            regexp.MustCompile(`.`),
	"make":           regexp.MustCompile(`(^|\s)(install|uninstall|clean|deploy|release|publish|distclean)\b`),
	"vagrant":        regexp.MustCompile(`(^|\s)(destroy|halt)\b`),
	"fly":            regexp.MustCompile(`(^|\s)(deploy|destroy|apps\s+destroy)\b`),
	"vercel":         regexp.MustCompile(`(^|\s)(--prod|rm|remove)\b`),
}

var (
	mkfsRe       = regexp.MustCompile(`^mkfs(\..*)?$|^mke2fs$|^newfs`)
	pipeShellRe  = regexp.MustCompile(`\|\s*(sudo\s+)?(sh|bash|zsh|fish|dash|ksh|python3?|perl|ruby|node)\b`)
	redirectRe   = regexp.MustCompile(`(^|[^0-9&>])>{1,2}\s*([^&\s][^\s]*)`)
	forkBombRe   = regexp.MustCompile(`:\s*\(\s*\)\s*\{`)
	substRe      = regexp.MustCompile("\\$\\(|`")
	devicePathRe = regexp.MustCompile(`/dev/(sd|nvme|disk|hd|mmcblk|rdisk)`)
)

// Check classifies a full command line. extraDeny are user-configured
// prefixes (e.g. "make deploy") that are always treated as destructive.
func Check(script string, extraDeny ...string) Verdict {
	s := strings.TrimSpace(script)
	if s == "" {
		return Verdict{}
	}
	for _, p := range extraDeny {
		if p != "" && strings.HasPrefix(s, p) {
			return yes("matches rerun_deny entry " + p)
		}
	}
	if forkBombRe.MatchString(s) {
		return yes("fork bomb")
	}
	if pipeShellRe.MatchString(s) {
		return yes("pipes into an interpreter")
	}
	if m := redirectRe.FindStringSubmatch(s); m != nil && m[2] != "/dev/null" && !strings.HasPrefix(m[2], "/dev/std") {
		return yes("writes to a file via redirection")
	}
	if devicePathRe.MatchString(s) {
		return yes("touches a raw device")
	}
	if substRe.MatchString(s) {
		// Nested commands can do anything; inspect their text too.
		inner := substRe.ReplaceAllString(s, " ; ")
		inner = strings.NewReplacer(")", " ", "`", " ").Replace(inner)
		if v := checkSegments(inner); v.Destructive {
			return v
		}
	}
	return checkSegments(s)
}

func checkSegments(s string) Verdict {
	for _, seg := range splitSegments(s) {
		if v := checkSimple(seg); v.Destructive {
			return v
		}
	}
	return Verdict{}
}

// splitSegments splits on ; && || | & and newlines (outside quotes).
func splitSegments(s string) []string {
	var segs []string
	var cur strings.Builder
	var q rune
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		if q != 0 {
			if c == q {
				q = 0
			}
			cur.WriteRune(c)
			continue
		}
		switch c {
		case '\'', '"':
			q = c
			cur.WriteRune(c)
		case ';', '|', '&', '\n':
			segs = append(segs, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(c)
		}
	}
	segs = append(segs, cur.String())
	return segs
}

func checkSimple(seg string) Verdict {
	parts := shells.SplitCommand(strings.TrimSpace(seg))
	// drop env assignments and wrapper programs (and their flags)
	for len(parts) > 0 {
		p := parts[0]
		if strings.Contains(p, "=") && !strings.HasPrefix(p, "-") && !strings.HasPrefix(p, "/") {
			parts = parts[1:]
			continue
		}
		if wrappers[filepath.Base(p)] {
			parts = parts[1:]
			for len(parts) > 0 && strings.HasPrefix(parts[0], "-") {
				parts = parts[1:]
			}
			// timeout takes a duration argument
			if len(parts) > 0 && isDuration(parts[0]) {
				parts = parts[1:]
			}
			continue
		}
		break
	}
	if len(parts) == 0 {
		return Verdict{}
	}
	prog := filepath.Base(parts[0])
	rest := strings.Join(parts[1:], " ")
	if r, ok := alwaysDangerous[prog]; ok {
		return yes(prog + " " + r)
	}
	if mkfsRe.MatchString(prog) {
		return yes(prog + " formats disks")
	}
	if re, ok := dangerousArgs[prog]; ok && re.MatchString(" "+rest) {
		return yes(prog + " " + firstWord(rest) + " has side effects")
	}
	if (prog == "sh" || prog == "bash" || prog == "zsh" || prog == "fish") && strings.Contains(rest, "-c") {
		if len(parts) > 2 {
			return checkSegments(parts[len(parts)-1])
		}
	}
	return Verdict{}
}

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

func isDuration(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if r >= '0' && r <= '9' || r == '.' {
			continue
		}
		return i == len(s)-1 && strings.ContainsRune("smhd", r)
	}
	return true
}
