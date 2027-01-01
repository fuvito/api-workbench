package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
)

// McpService backs Agent Interoperability, Protocols, MCP. It is a thin wrapper over mcpcheck,
// which clrsig mcp check uses too.
type McpService struct {
	ctx context.Context
	ws  *WorkspaceService
	// the file dialog; replaced in tests
	pick func(kind string) ([]string, error)
	runs interopRuns
	// tools is the list of the last check, when it was read to its end; guarded by runs.mu.
	tools []mcpcheck.ToolDef
}

func NewMcpService(ws *WorkspaceService) *McpService {
	s := &McpService{ctx: context.Background(), ws: ws}
	s.pick = s.openDialog
	return s
}

// McpHeaderIO is one header to send. It is used for this run and never saved.
type McpHeaderIO struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type McpInput struct {
	URL            string        `json:"url"`
	CAFile         string        `json:"caFile"`
	ClientCertFile string        `json:"clientCertFile"`
	ClientKeyFile  string        `json:"clientKeyFile"`
	TimeoutSeconds int           `json:"timeoutSeconds"`
	Headers        []McpHeaderIO `json:"headers"`
	// HeaderVars are headers of a saved agent, read from environment variables of the app.
	HeaderVars []AgentHeaderIO `json:"headerVars"`
	// ExpectFile is a saved tool list to compare with.
	ExpectFile string `json:"expectFile"`
	// Tool is called only when it is given: the page has its own button for that.
	Tool      string `json:"tool"`
	Arguments string `json:"arguments"`
	ShowReply bool   `json:"showReply"`
}

type McpOutput struct {
	Report *interop.Report `json:"report,omitempty"`
	// ToolListRead says that the whole tool list was read and can be saved.
	ToolListRead bool   `json:"toolListRead"`
	Error        string `json:"error,omitempty"`
}

func (s *McpService) setContext(ctx context.Context) {
	s.ctx = ctx
	s.runs.emit = progress(ctx, "mcp")
}

// PickMcpFiles lets the user choose a file. kind is toollist or pem. No paths and no error means
// the user cancelled.
func (s *McpService) PickMcpFiles(kind string) GrpcPickOutput { return s.runs.choose(s.pick(kind)) }

func (s *McpService) openDialog(kind string) ([]string, error) {
	title := "Choose a saved tool list"
	if kind == "pem" {
		title = "Choose a PEM file"
	}
	p, err := runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{Title: title})
	return []string{p}, err
}

func (s *McpService) options(in McpInput) (mcpcheck.Options, error) {
	var opts mcpcheck.Options
	for _, p := range []string{in.CAFile, in.ClientCertFile, in.ClientKeyFile, in.ExpectFile} {
		if err := s.runs.allowed(s.ws.workspacePath, p); err != nil {
			return opts, err
		}
	}
	opts = mcpcheck.Options{
		URL:     strings.TrimSpace(in.URL),
		TLS:     executor.TLSFiles{CAFile: in.CAFile, ClientCertFile: in.ClientCertFile, ClientKeyFile: in.ClientKeyFile},
		Timeout: time.Duration(in.TimeoutSeconds) * time.Second,
		Headers: map[string]string{},
	}
	for _, h := range in.Headers {
		name := strings.ToLower(strings.TrimSpace(h.Name))
		if name == "" && h.Value == "" {
			continue
		}
		if _, twice := opts.Headers[name]; twice {
			return opts, fmt.Errorf("header %s is given twice", name)
		}
		opts.Headers[name] = h.Value
	}
	if err := addHeaderVars(opts.Headers, in.HeaderVars); err != nil {
		return opts, err
	}
	if in.ExpectFile != "" {
		data, err := os.ReadFile(in.ExpectFile)
		if err != nil {
			return opts, err
		}
		if opts.Expect, err = mcpcheck.ParseList(data); err != nil {
			return opts, err
		}
	}
	if tool := strings.TrimSpace(in.Tool); tool != "" {
		opts.Call = &mcpcheck.CallRequest{Tool: tool, Arguments: []byte(strings.TrimSpace(in.Arguments)), ShowReply: in.ShowReply}
	}
	return opts, nil
}

// CheckMcp runs the check, and calls the tool when one is given.
func (s *McpService) CheckMcp(in McpInput) McpOutput {
	ctx, done, err := s.runs.start(s.ctx)
	if err != nil {
		return McpOutput{Error: appText(err.Error())}
	}
	defer done()
	s.setTools(nil)

	opts, err := s.options(in)
	if err != nil {
		return McpOutput{Error: appText(err.Error())}
	}
	var tools []mcpcheck.ToolDef
	opts.Listed = func(list []mcpcheck.ToolDef) { tools = append([]mcpcheck.ToolDef{}, list...) }
	opts.Doing = s.runs.doing
	report, err := mcpcheck.Run(ctx, opts)
	if ctx.Err() != nil {
		return McpOutput{Error: "the check was cancelled"}
	}
	if err != nil {
		return McpOutput{Error: appText(err.Error())}
	}
	s.runs.keep(report)
	s.setTools(tools)
	return McpOutput{Report: report, ToolListRead: tools != nil}
}

func (s *McpService) setTools(tools []mcpcheck.ToolDef) {
	s.runs.mu.Lock()
	defer s.runs.mu.Unlock()
	s.tools = tools
}

// CancelMcp stops the check that is running, if one is.
func (s *McpService) CancelMcp() { s.runs.stop() }

// ExportMcpReport renders the report on screen, the same as clrsig mcp check --format.
func (s *McpService) ExportMcpReport(format string) RunReportIO { return s.runs.export(format) }

// ExportMcpToolList is the tool list of the last check, the same as --save-list writes.
func (s *McpService) ExportMcpToolList() RunReportIO {
	s.runs.mu.Lock()
	tools := s.tools
	s.runs.mu.Unlock()
	if tools == nil {
		return RunReportIO{Error: "no complete tool list was read: run a check first"}
	}
	data, err := mcpcheck.MarshalList(tools)
	if err != nil {
		return RunReportIO{Error: err.Error()}
	}
	return RunReportIO{Content: string(data)}
}
