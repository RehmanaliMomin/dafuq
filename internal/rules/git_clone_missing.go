package rules

import (
	"strings"
)

// gitCloneMissingSchemeChars is urllib.parse.scheme_chars.
const gitCloneMissingSchemeChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+-."

// gitCloneMissingURLSplit mirrors the scheme/netloc part of Python's
// urllib.parse.urlsplit(url, scheme=defScheme). ok is false where Python
// raises ValueError (unbalanced IPv6 brackets).
func gitCloneMissingURLSplit(url, defScheme string) (scheme, netloc string, ok bool) {
	url = strings.TrimLeftFunc(url, func(r rune) bool { return r <= ' ' })
	for _, b := range []string{"\t", "\r", "\n"} {
		url = strings.ReplaceAll(url, b, "")
	}
	scheme = defScheme
	if i := strings.Index(url, ":"); i > 0 {
		c0 := url[0]
		if (c0 >= 'a' && c0 <= 'z') || (c0 >= 'A' && c0 <= 'Z') {
			valid := true
			for _, r := range url[:i] {
				if !strings.ContainsRune(gitCloneMissingSchemeChars, r) {
					valid = false
					break
				}
			}
			if valid {
				scheme, url = strings.ToLower(url[:i]), url[i+1:]
			}
		}
	}
	if strings.HasPrefix(url, "//") {
		delim := len(url)
		for _, c := range "/?#" {
			if w := strings.IndexRune(url[2:], c); w >= 0 && w+2 < delim {
				delim = w + 2
			}
		}
		netloc = url[2:delim]
		open, closed := strings.Contains(netloc, "["), strings.Contains(netloc, "]")
		if open != closed {
			return scheme, netloc, false
		}
	}
	return scheme, netloc, true
}

func init() {
	Register(Rule{
		Name: "git_clone_missing",
		Match: func(c *Command) bool {
			parts := c.ScriptParts()
			// We want it to be a URL by itself
			if len(parts) != 1 {
				return false
			}
			// Ensure we got the error we expected
			if which(parts[0]) != "" || !containsAny(c.Output,
				"No such file or directory", "not found", "is not recognised as") {
				return false
			}
			scheme, netloc, ok := gitCloneMissingURLSplit(c.Script, "ssh")
			if !ok {
				return false
			}
			// HTTP URLs need a network address
			if netloc == "" && scheme != "ssh" {
				return false
			}
			// SSH needs a username and a splitter between the path
			if scheme == "ssh" && !(strings.Contains(c.Script, "@") && strings.Contains(c.Script, ":")) {
				return false
			}
			return scheme == "http" || scheme == "https" || scheme == "ssh"
		},
		GetNewCommand: func(c *Command) []string {
			return one("git clone " + c.Script)
		},
	})
}
