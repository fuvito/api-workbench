package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/overview"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// OverviewService backs Agent Interoperability, Overview. It is a thin wrapper over overview,
// which clrsig interop uses too.
type OverviewService struct {
	ctx context.Context
	ws  *WorkspaceService
	// specs reads the OpenAPI spec under the rules of the spec pages.
	specs *ConformanceService
	// the file dialog; replaced in tests
	pick func(kind string) ([]string, error)
	runs interopRuns
	mu   sync.Mutex
	last *overview.Report
	// lastAgent is the file of the saved agent the last report is of, if it is of one.
	lastAgent string
}

func NewOverviewService(ws *WorkspaceService, specs *ConformanceService) *OverviewService {
	s := &OverviewService{ctx: context.Background(), ws: ws, specs: specs}
	s.pick = s.openDialog
	return s
}

type OverviewInput struct {
	Address string `json:"address"`
	// Token is sent as Authorization: Bearer. It is used for this run and never saved.
	Token           string `json:"token"`
	ExpectMcp       bool   `json:"expectMcp"`
	ExpectGrpc      bool   `json:"expectGrpc"`
	ExpectA2a       bool   `json:"expectA2a"`
	ExpectRest      bool   `json:"expectRest"`
	ExpectWebSocket bool   `json:"expectWebSocket"`
	// Spec is an OpenAPI address or file, for Agent readiness.
	Spec           string   `json:"spec"`
	CAFile         string   `json:"caFile"`
	ClientCertFile string   `json:"clientCertFile"`
	ClientKeyFile  string   `json:"clientKeyFile"`
	Protos         []string `json:"protos"`
	ExpectFile     string   `json:"expectFile"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
	// HeaderVars are headers read from environment variables of the app.
	HeaderVars []AgentHeaderIO `json:"headerVars"`
	// AgentPath and AgentName are of the saved agent that was opened, if one was.
	AgentPath string `json:"agentPath"`
	AgentName string `json:"agentName"`
}

type OverviewOutput struct {
	Report *overview.Report `json:"report,omitempty"`
	Error  string           `json:"error,omitempty"`
	// Saved says that the run was of a saved agent, so a baseline can be recorded.
	Saved bool `json:"saved,omitempty"`
}

func (s *OverviewService) setContext(ctx context.Context) {
	s.ctx = ctx
	s.runs.emit = progress(ctx, "overview")
}

// PickOverviewFiles lets the user choose files. kind is proto, toollist or pem.
func (s *OverviewService) PickOverviewFiles(kind string) GrpcPickOutput {
	return s.runs.choose(s.pick(kind))
}

func (s *OverviewService) openDialog(kind string) ([]string, error) {
	if kind == "proto" {
		return runtime.OpenMultipleFilesDialog(s.ctx, runtime.OpenDialogOptions{
			Title:   "Choose the .proto files of the contract",
			Filters: []runtime.FileFilter{{DisplayName: "Protocol Buffers (*.proto)", Pattern: "*.proto"}},
		})
	}
	title := "Choose a saved tool list"
	if kind == "pem" {
		title = "Choose a PEM file"
	}
	p, err := runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{Title: title})
	return []string{p}, err
}

func (s *OverviewService) options(ctx context.Context, in OverviewInput) (overview.Options, error) {
	var opts overview.Options
	for _, p := range append([]string{in.CAFile, in.ClientCertFile, in.ClientKeyFile, in.ExpectFile}, in.Protos...) {
		if err := s.runs.allowed(s.ws.workspacePath, p); err != nil {
			return opts, err
		}
	}
	opts = overview.Options{
		Address:       strings.TrimSpace(in.Address),
		TLS:           executor.TLSFiles{CAFile: in.CAFile, ClientCertFile: in.ClientCertFile, ClientKeyFile: in.ClientKeyFile},
		Timeout:       time.Duration(in.TimeoutSeconds) * time.Second,
		ClrsigVersion: version,
		Headers:       map[string]string{},
	}
	if in.ExpectRest {
		opts.Expect = append(opts.Expect, overview.REST)
	}
	if in.ExpectWebSocket {
		opts.Expect = append(opts.Expect, overview.WebSocket)
	}
	if in.ExpectMcp {
		opts.Expect = append(opts.Expect, overview.MCP)
	}
	if in.ExpectA2a {
		opts.Expect = append(opts.Expect, overview.A2A)
	}
	if in.ExpectGrpc {
		opts.Expect = append(opts.Expect, overview.GRPC)
	}
	if token := strings.TrimSpace(in.Token); token != "" {
		if !strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = "Bearer " + token
		}
		opts.Headers["Authorization"] = token
	}
	for _, h := range in.HeaderVars {
		name, env := strings.TrimSpace(h.Name), strings.TrimSpace(h.Env)
		if name == "" && env == "" {
			continue
		}
		// a typed token stands in for the variable of Authorization
		if strings.EqualFold(name, "Authorization") && strings.TrimSpace(in.Token) != "" {
			continue
		}
		value := os.Getenv(env)
		if name == "" || value == "" {
			return opts, fmt.Errorf("header %s: the variable %s is not set for this app; set it and start the app again, or type the token above", name, env)
		}
		opts.Headers[name] = value
	}
	var err error
	if opts.Contract, err = grpccheck.LoadContract(ctx, grpccheck.ContractFiles{Protos: in.Protos}); err != nil {
		return opts, err
	}
	if in.ExpectFile != "" {
		data, err := os.ReadFile(in.ExpectFile)
		if err != nil {
			return opts, err
		}
		if opts.Tools, err = mcpcheck.ParseList(data); err != nil {
			return opts, err
		}
	}
	if spec := strings.TrimSpace(in.Spec); spec != "" {
		if opts.SpecName, opts.Spec, opts.SpecFormat, err = s.specs.readSource(SpecSourceIO{SpecPath: spec}); err != nil {
			return opts, err
		}
	}
	return opts, nil
}

// CheckOverview runs every check that applies. Nothing is called.
func (s *OverviewService) CheckOverview(in OverviewInput) OverviewOutput {
	ctx, done, err := s.runs.start(s.ctx)
	if err != nil {
		return OverviewOutput{Error: appText(err.Error())}
	}
	defer done()
	s.keep(nil)

	opts, err := s.options(ctx, in)
	if err != nil {
		return OverviewOutput{Error: appText(redact.Credentials(err.Error()))}
	}
	opts.Doing = s.runs.doing
	report, err := overview.Run(ctx, opts)
	if ctx.Err() != nil {
		return OverviewOutput{Error: "the check was cancelled"}
	}
	if err != nil {
		return OverviewOutput{Error: appText(redact.Credentials(err.Error()))}
	}
	agent, err := s.compare(in, report)
	if err != nil {
		return OverviewOutput{Error: appText(redact.Credentials(err.Error()))}
	}
	appOverview(report)
	for i := range report.Changes {
		report.Changes[i].Text = appText(report.Changes[i].Text)
	}
	s.keep(report)
	s.mu.Lock()
	s.lastAgent = agent
	s.mu.Unlock()
	return OverviewOutput{Report: report, Saved: agent != ""}
}

func (s *OverviewService) keep(report *overview.Report) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last, s.lastAgent = report, ""
}

// CancelOverview stops the checks that are running.
func (s *OverviewService) CancelOverview() { s.runs.stop() }

// ExportOverviewReport renders the report on screen, the same as clrsig interop --format.
func (s *OverviewService) ExportOverviewReport(format string) RunReportIO {
	s.mu.Lock()
	report := s.last
	s.mu.Unlock()
	if report == nil {
		return RunReportIO{Error: "run the checks first"}
	}
	switch format {
	case "markdown":
		return RunReportIO{Content: report.Markdown()}
	case "json":
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return RunReportIO{Error: err.Error()}
		}
		return RunReportIO{Content: string(data) + "\n"}
	}
	return RunReportIO{Error: "unknown report format " + format}
}
