package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// Minimal MCP server over stdio (newline-delimited JSON-RPC 2.0) exposing a
// single read-only tool, suggest_fix. It never executes commands.

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResp struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcErr         `json:"error,omitempty"`
}

var suggestTool = map[string]any{
	"name": "suggest_fix",
	"description": "Suggest corrected shell commands for a command that failed, using dafuq's ~170 thefuck-compatible rules " +
		"(optionally a local AI). Pass the exact command and its error output. Returns ranked candidates; " +
		"candidates flagged 'destructive' need human review. Never runs anything.",
	"inputSchema": map[string]any{
		"type": "object",
		"properties": map[string]any{
			"command":   map[string]any{"type": "string", "description": "The command that failed, exactly as run."},
			"output":    map[string]any{"type": "string", "description": "Its stdout+stderr (the error message)."},
			"exit_code": map[string]any{"type": "integer", "description": "Exit status, if known."},
			"use_ai":    map[string]any{"type": "boolean", "description": "Also ask the user's configured AI provider (local Ollama by default). Default false."},
		},
		"required": []string{"command"},
	},
	"annotations": map[string]any{"readOnlyHint": true, "openWorldHint": false},
}

func runMCP(stdin io.Reader, stdout, stderr io.Writer) int {
	sc := bufio.NewScanner(stdin)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	enc := json.NewEncoder(stdout)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var req rpcReq
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(rpcResp{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcErr{-32700, "parse error"}})
			continue
		}
		if len(req.ID) == 0 {
			continue // notification (e.g. notifications/initialized)
		}
		res, rerr := handleMCP(req)
		resp := rpcResp{JSONRPC: "2.0", ID: req.ID, Result: res, Error: rerr}
		if err := enc.Encode(resp); err != nil {
			fmt.Fprintln(stderr, "dafuq mcp:", err)
			return 1
		}
	}
	return 0
}

func handleMCP(req rpcReq) (any, *rpcErr) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &p)
		if p.ProtocolVersion == "" {
			p.ProtocolVersion = "2025-06-18"
		}
		return map[string]any{
			"protocolVersion": p.ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "dafuq", "version": Version},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": []any{suggestTool}}, nil
	case "tools/call":
		var p struct {
			Name      string `json:"name"`
			Arguments struct {
				Command  string `json:"command"`
				Output   string `json:"output"`
				ExitCode *int   `json:"exit_code"`
				UseAI    bool   `json:"use_ai"`
			} `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcErr{-32602, "invalid params"}
		}
		if p.Name != "suggest_fix" {
			return nil, &rpcErr{-32602, "unknown tool " + p.Name}
		}
		if p.Arguments.Command == "" {
			return map[string]any{"isError": true, "content": []any{map[string]any{"type": "text", "text": "command is required"}}}, nil
		}
		exit := -1
		if p.Arguments.ExitCode != nil {
			exit = *p.Arguments.ExitCode
		}
		res := Suggest(context.Background(), p.Arguments.Command, p.Arguments.Output, exit, "", p.Arguments.UseAI)
		b, _ := json.Marshal(res)
		return map[string]any{
			"content":           []any{map[string]any{"type": "text", "text": string(b)}},
			"structuredContent": res,
		}, nil
	}
	return nil, &rpcErr{-32601, "method not found: " + req.Method}
}
