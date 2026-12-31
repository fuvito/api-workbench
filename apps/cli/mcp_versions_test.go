package main

import (
	"fmt"
	"testing"
)

func modernLine(method, version, extra string) string {
	return fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":%q,"params":{"_meta":{"io.modelcontextprotocol/protocolVersion":%q,"io.modelcontextprotocol/clientCapabilities":{}}%s}}`, method, version, extra)
}

func TestMCPServesTheVersionWithoutAHandshake(t *testing.T) {
	for _, c := range []struct{ method, extra, key string }{
		{"server/discover", "", "supportedVersions"},
		{"tools/list", "", "tools"},
		{"tools/call", `,"name":"coverage","arguments":{}`, "content"},
	} {
		replies := rpcExchange(t, modernLine(c.method, "2026-07-28", c.extra))
		result, ok := replies[0]["result"].(map[string]any)
		if !ok || result["resultType"] != "complete" || result[c.key] == nil || result["_meta"] == nil {
			t.Errorf("%s: %v", c.method, replies[0])
			continue
		}
		if cached := result["ttlMs"] != nil && result["cacheScope"] != nil; cached != (c.method != "tools/call") {
			t.Errorf("%s: cache fields: %v", c.method, result)
		}
	}
}

func TestMCPRefusesWhatItDoesNotServe(t *testing.T) {
	for line, code := range map[string]float64{
		modernLine("tools/list", "1900-01-01", ""):            -32022,
		modernLine("ping", "2026-07-28", ""):                  -32601,
		`{"jsonrpc":"2.0","id":1,"method":"server/discover"}`: -32602,
	} {
		failure, _ := rpcExchange(t, line)[0]["error"].(map[string]any)
		if failure == nil || failure["code"] != code {
			t.Errorf("%s: %v", line, failure)
		}
	}
}

func TestMCPHandshakeVersion(t *testing.T) {
	for asked, want := range map[string]string{"2025-11-25": "2025-11-25", "2024-11-05": "2024-11-05", "2025-03-26": "2025-11-25", "": "2025-11-25"} {
		replies := rpcExchange(t, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":%q}}`, asked))
		if got := replies[0]["result"].(map[string]any)["protocolVersion"]; got != want {
			t.Errorf("asked %q: got %v, want %s", asked, got, want)
		}
	}
}
