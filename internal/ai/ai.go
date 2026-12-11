// Package ai is dafuq's optional AI fallback. It is local-first: the default
// provider is a local Ollama server; cloud providers (Anthropic, OpenAI) are
// used only when explicitly configured and a key is present. Command and
// output are redacted and size-capped before anything is sent.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/RehmanaliMomin/dafuq/internal/config"
)

// Request is what the AI is asked to fix.
type Request struct {
	Script     string
	Output     string
	ExitStatus int
	Shell      string
}

// Suggestion is one AI-proposed command.
type Suggestion struct {
	Command  string
	Provider string // e.g. "ollama/llama3.2:1b"
}

// Provider produces suggestions.
type Provider interface {
	Name() string
	Suggest(ctx context.Context, system, user string) (string, error)
}

// ErrDisabled / ErrUnavailable explain why no AI ran.
var (
	ErrDisabled    = errors.New("AI fallback disabled")
	ErrUnavailable = errors.New("AI provider unavailable")
)

// SystemPrompt instructs the model.
const SystemPrompt = `You fix failed shell commands. You get the command the user ran, its exit status and output, the shell and OS.
Reply with ONLY a JSON object: {"commands": ["<corrected command>", ...]} containing at most 3 corrected commands, best first.
Each entry must be a single complete shell command line the user can run as-is. No explanations, no markdown.
Never suggest commands that delete data, force-push, or change system state unless the original command clearly intended that.
If you cannot tell what the user meant, reply {"commands": []}.
Example: command "gti status" with output "zsh: command not found: gti" -> {"commands": ["git status"]}`

// BuildUserPrompt renders the (already redacted) request.
func BuildUserPrompt(r Request, maxOutput int) string {
	out := r.Output
	if maxOutput > 0 && len(out) > maxOutput {
		// keep the tail: errors are usually at the end
		out = "...[truncated]...\n" + out[len(out)-maxOutput:]
	}
	status := "unknown"
	if r.ExitStatus >= 0 {
		status = fmt.Sprint(r.ExitStatus)
	}
	return fmt.Sprintf("Shell: %s\nOS: %s\nCommand: %s\nExit status: %s\nOutput:\n%s\n",
		r.Shell, runtime.GOOS, r.Script, status, out)
}

// Select returns the configured provider, or an error explaining why none
// is usable. Cloud providers are only returned when explicitly configured.
func Select(ctx context.Context, s config.AI) (Provider, error) {
	if !s.Enabled {
		return nil, ErrDisabled
	}
	timeout := time.Duration(s.Timeout * float64(time.Second))
	switch strings.ToLower(s.Provider) {
	case "", "ollama":
		o, err := NewOllama(ctx, s.OllamaURL, s.Model, timeout)
		if err != nil {
			return nil, err
		}
		return o, nil
	case "anthropic", "claude":
		key := os.Getenv("ANTHROPIC_API_KEY")
		if key == "" {
			return nil, fmt.Errorf("%w: ai.provider = anthropic but ANTHROPIC_API_KEY is not set", ErrUnavailable)
		}
		return NewAnthropic(key, s.Model, s.BaseURL, timeout), nil
	case "openai":
		key := os.Getenv("OPENAI_API_KEY")
		if key == "" {
			return nil, fmt.Errorf("%w: ai.provider = openai but OPENAI_API_KEY is not set", ErrUnavailable)
		}
		return NewOpenAI(key, s.Model, s.BaseURL, timeout), nil
	case "none", "off":
		return nil, ErrDisabled
	}
	return nil, fmt.Errorf("unknown ai.provider %q", s.Provider)
}

// Suggest redacts the request, asks the provider and parses its answer.
func Suggest(ctx context.Context, p Provider, r Request, maxOutput int) ([]Suggestion, error) {
	r.Script = Redact(r.Script)
	r.Output = Redact(r.Output)
	raw, err := p.Suggest(ctx, SystemPrompt, BuildUserPrompt(r, maxOutput))
	if err != nil {
		return nil, err
	}
	var out []Suggestion
	seen := map[string]bool{strings.TrimSpace(r.Script): true}
	for _, c := range ParseCommands(raw) {
		c = strings.TrimSpace(c)
		if c == "" || seen[c] || strings.Contains(c, "[REDACTED") {
			continue
		}
		seen[c] = true
		out = append(out, Suggestion{Command: c, Provider: p.Name()})
		if len(out) == 3 {
			break
		}
	}
	return out, nil
}

var fenceRe = regexp.MustCompile("(?s)```[a-zA-Z]*\\n(.*?)```")

// ParseCommands extracts commands from a model reply: the JSON object we
// asked for, or (for weaker local models) a fenced block / plain lines.
func ParseCommands(raw string) []string {
	raw = strings.TrimSpace(raw)
	if i := strings.Index(raw, "{"); i >= 0 {
		if j := strings.LastIndex(raw, "}"); j > i {
			var obj struct {
				Commands []string `json:"commands"`
				Command  string   `json:"command"`
			}
			if json.Unmarshal([]byte(raw[i:j+1]), &obj) == nil {
				if obj.Command != "" {
					obj.Commands = append([]string{obj.Command}, obj.Commands...)
				}
				return obj.Commands
			}
		}
	}
	if m := fenceRe.FindStringSubmatch(raw); m != nil {
		raw = m[1]
	}
	var out []string
	for _, l := range strings.Split(raw, "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "$ "))
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "```") {
			continue
		}
		out = append(out, l)
	}
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}
