package main

import (
	"context"
	"strings"
	"testing"
)

// Open on Overview hands a saved agent's variables to a protocol screen.
func TestProtocolScreensReadHeadersFromVariables(t *testing.T) {
	t.Setenv("AGENT_TOKEN", "Bearer from-the-environment")
	ws := NewWorkspaceService()
	vars := []AgentHeaderIO{{Name: "Authorization", Env: "AGENT_TOKEN"}}
	typed := []McpHeaderIO{{Name: "authorization", Value: "typed"}}

	sent := map[string]func([]AgentHeaderIO, []McpHeaderIO) (map[string]string, error){
		"mcp": func(v []AgentHeaderIO, h []McpHeaderIO) (map[string]string, error) {
			o, err := NewMcpService(ws).options(McpInput{URL: "https://x.test", Headers: h, HeaderVars: v})
			return o.Headers, err
		},
		"a2a": func(v []AgentHeaderIO, h []McpHeaderIO) (map[string]string, error) {
			o, err := NewA2aService(ws).options(A2aInput{Address: "https://x.test", Headers: h, HeaderVars: v})
			return o.Headers, err
		},
		"rest and websocket": func(v []AgentHeaderIO, h []McpHeaderIO) (map[string]string, error) {
			o, err := NewRestService(ws).options(EndpointInput{Address: "https://x.test", Headers: h, HeaderVars: v})
			return o.Headers, err
		},
		"grpc": func(v []AgentHeaderIO, h []McpHeaderIO) (map[string]string, error) {
			var metadata []GrpcMetadataIO
			for _, m := range h {
				metadata = append(metadata, GrpcMetadataIO{m.Name, m.Value})
			}
			o, err := NewGrpcService(ws).options(context.Background(), GrpcInput{Address: "x.test:443", Metadata: metadata, HeaderVars: v})
			return o.Metadata, err
		},
	}
	for name, options := range sent {
		got, err := options(vars, nil)
		if err != nil || got["authorization"] != "Bearer from-the-environment" {
			t.Errorf("%s: %v %v", name, got, err)
		}
		if got, err = options(vars, typed); err != nil || len(got) != 1 || got["authorization"] != "typed" {
			t.Errorf("%s: a typed value stands in for its variable: %v %v", name, got, err)
		}
		if _, err = options([]AgentHeaderIO{{Name: "Authorization", Env: "NOT_SET_HERE"}}, nil); err == nil || !strings.Contains(err.Error(), "NOT_SET_HERE") {
			t.Errorf("%s: a variable that is not set: %v", name, err)
		}
	}
}
