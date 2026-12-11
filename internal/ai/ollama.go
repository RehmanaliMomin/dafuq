package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Ollama talks to a local Ollama server (default http://127.0.0.1:11434).
type Ollama struct {
	BaseURL string
	Model   string
	Client  *http.Client
}

// ProbeTimeout bounds the availability check so a missing server never
// delays dafuq noticeably.
var ProbeTimeout = 300 * time.Millisecond

type ollamaTags struct {
	Models []struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
	} `json:"models"`
}

// preferred local models, best first (small, instruction-tuned, good at shell).
var ollamaPreferred = []string{"qwen2.5-coder", "qwen3", "llama3.2", "llama3.1", "qwen2.5", "gemma3", "phi4", "phi3", "mistral", "codellama"}

// NewOllama checks the server is up (short timeout) and resolves the model.
func NewOllama(ctx context.Context, baseURL, model string, timeout time.Duration) (*Ollama, error) {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	baseURL = strings.TrimRight(baseURL, "/")
	o := &Ollama{BaseURL: baseURL, Model: model, Client: &http.Client{Timeout: timeout}}
	pctx, cancel := context.WithTimeout(ctx, ProbeTimeout)
	defer cancel()
	req, _ := http.NewRequestWithContext(pctx, http.MethodGet, baseURL+"/api/tags", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: ollama not reachable at %s", ErrUnavailable, baseURL)
	}
	defer resp.Body.Close()
	var tags ollamaTags
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&tags) != nil {
		return nil, fmt.Errorf("%w: unexpected response from ollama", ErrUnavailable)
	}
	if model != "" {
		return o, nil
	}
	var names []string
	size := map[string]int64{}
	for _, m := range tags.Models {
		if strings.Contains(m.Name, "embed") {
			continue
		}
		names = append(names, m.Name)
		size[m.Name] = m.Size
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("%w: no chat model installed in ollama (try: ollama pull llama3.2)", ErrUnavailable)
	}
	for _, p := range ollamaPreferred {
		for _, n := range names {
			if strings.HasPrefix(n, p) {
				o.Model = n
				return o, nil
			}
		}
	}
	sort.Slice(names, func(i, j int) bool { return size[names[i]] < size[names[j]] })
	o.Model = names[0]
	return o, nil
}

func (o *Ollama) Name() string { return "ollama/" + o.Model }

func (o *Ollama) Suggest(ctx context.Context, system, user string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model":  o.Model,
		"stream": false,
		"format": "json",
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"options": map[string]any{"temperature": 0},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama: HTTP %d", resp.StatusCode)
	}
	var out struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("ollama: %w", err)
	}
	return out.Message.Content, nil
}
