package ai

import (
	"os"
	"regexp"
	"strings"
)

type redaction struct {
	re   *regexp.Regexp
	repl string
}

// redactions remove obvious secrets before anything leaves dafuq. They are
// deliberately aggressive: a false positive only costs suggestion quality.
var redactions = []redaction{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY( BLOCK)?-----.*?(-----END [A-Z0-9 ]*PRIVATE KEY( BLOCK)?-----|$)`), "[REDACTED PRIVATE KEY]"},
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{5,}\.eyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}`), "[REDACTED JWT]"},
	{regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{10,}`), "[REDACTED ANTHROPIC KEY]"},
	{regexp.MustCompile(`\bsk-(proj-|svcacct-|admin-)?[A-Za-z0-9_-]{20,}`), "[REDACTED API KEY]"},
	{regexp.MustCompile(`\b(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}|\bgithub_pat_[A-Za-z0-9_]{20,}`), "[REDACTED GITHUB TOKEN]"},
	{regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{16,}`), "[REDACTED GITLAB TOKEN]"},
	{regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`), "[REDACTED SLACK TOKEN]"},
	{regexp.MustCompile(`\b(AKIA|ASIA|AGPA|AIDA|AROA|ANPA)[0-9A-Z]{16}\b`), "[REDACTED AWS KEY]"},
	{regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`), "[REDACTED GOOGLE KEY]"},
	{regexp.MustCompile(`\b(sk|rk|pk)_(live|test)_[0-9A-Za-z]{10,}`), "[REDACTED STRIPE KEY]"},
	{regexp.MustCompile(`\bnpm_[A-Za-z0-9]{30,}`), "[REDACTED NPM TOKEN]"},
	{regexp.MustCompile(`\bhf_[A-Za-z0-9]{30,}`), "[REDACTED HF TOKEN]"},
	{regexp.MustCompile(`(?i)\b(bearer|basic|token)\s+[A-Za-z0-9._~+/=-]{12,}`), "$1 [REDACTED]"},
	// scheme://user:password@host
	{regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://[^/\s:@]+):[^@\s/]+@`), "$1:[REDACTED]@"},
	// --password=x, --token x, -p'x' style flags
	{regexp.MustCompile(`(?i)(--?[a-z0-9-]*(password|passwd|secret|token|api-?key|apikey|access-?key|auth|credentials?)[a-z0-9-]*)(=|\s+)("[^"]*"|'[^']*'|\S+)`), "$1$3[REDACTED]"},
	// KEY=value / key: value assignments with sensitive names
	{regexp.MustCompile(`(?i)\b([A-Z0-9_.-]*(password|passwd|pwd|secret|token|api_?key|apikey|access_?key|private_?key|client_?secret|credentials?|auth)[A-Z0-9_.-]*)(\s*[=:]\s*)("[^"]*"|'[^']*'|\S+)`), "$1$3[REDACTED]"},
	// mysql -pSECRET
	{regexp.MustCompile(`(\bmysql\S*\s(?:.*\s)?-p)(\S+)`), "$1[REDACTED]"},
	// long hex/base64 blobs that look like secrets
	{regexp.MustCompile(`\b[A-Fa-f0-9]{48,}\b`), "[REDACTED HEX]"},
}

// Redact removes likely secrets and the user's home directory path.
func Redact(s string) string {
	for _, r := range redactions {
		s = r.re.ReplaceAllString(s, r.repl)
	}
	if h, err := os.UserHomeDir(); err == nil && len(h) > 1 {
		s = strings.ReplaceAll(s, h, "~")
	}
	return s
}
