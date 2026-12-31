package main

import (
	"encoding/json"
	"slices"
)

// MCP has two ways to start. Versions from 2026-07-28 have no handshake: every request says its
// version in _meta. Older clients send initialize first. Both are served, so no client has to change.
const (
	mcpModernVersion = "2026-07-28"
	mcpVersionKey    = "io.modelcontextprotocol/protocolVersion"
	mcpClientKey     = "io.modelcontextprotocol/clientCapabilities"
	mcpServerKey     = "io.modelcontextprotocol/serverInfo"
	mcpListTTL       = 60 * 60 * 1000 // milliseconds; the tool list is fixed for one server process
)

// The handshake versions served, newest first. 2025-03-26 is left out: it requires batches.
var mcpHandshakeVersions = []string{"2025-11-25", "2025-06-18", "2024-11-05"}

// handshakeVersion answers initialize: the version asked for when it is served, else the newest.
func handshakeVersion(params json.RawMessage) string {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(params, &p)
	if slices.Contains(mcpHandshakeVersions, p.ProtocolVersion) {
		return p.ProtocolVersion
	}
	return mcpHandshakeVersions[0]
}

// modernRequest says whether the request is of the form without a handshake.
func modernRequest(req rpcRequest) (meta map[string]json.RawMessage, modern bool) {
	var p struct {
		Meta map[string]json.RawMessage `json:"_meta"`
	}
	_ = json.Unmarshal(req.Params, &p)
	_, versioned := p.Meta[mcpVersionKey]
	return p.Meta, versioned || req.Method == "server/discover"
}

func (s *mcpServer) dispatchModern(req rpcRequest, meta map[string]json.RawMessage) rpcResponse {
	var requested string
	_ = json.Unmarshal(meta[mcpVersionKey], &requested)
	fail := func(code int, message string, data any) rpcResponse {
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: code, Message: message, Data: data}}
	}
	if requested == "" || meta[mcpClientKey] == nil {
		return fail(-32602, "invalid params: _meta needs "+mcpVersionKey+" and "+mcpClientKey, nil)
	}
	if requested != mcpModernVersion {
		return fail(-32022, "Unsupported protocol version", map[string]any{"supported": []string{mcpModernVersion}, "requested": requested})
	}

	result := map[string]any{}
	switch req.Method {
	case "server/discover":
		result["supportedVersions"] = []string{mcpModernVersion}
		result["capabilities"] = map[string]any{"tools": map[string]any{}}
		result["ttlMs"], result["cacheScope"] = mcpListTTL, "private"
	case "tools/list":
		result["tools"] = mcpToolList()
		result["ttlMs"], result["cacheScope"] = mcpListTTL, "private"
	case "tools/call":
		res := s.toolCall(req)
		if res.Error != nil {
			return res
		}
		result = res.Result.(map[string]any)
	default:
		return fail(-32601, "method not found: "+req.Method, nil)
	}
	result["resultType"] = "complete"
	result["_meta"] = map[string]any{mcpServerKey: map[string]any{"name": "clrsig", "version": version}}
	return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: result}
}
