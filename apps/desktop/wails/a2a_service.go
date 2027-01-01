package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/a2acheck"
)

// A2aService backs Agent Interoperability, Protocols, A2A. It is a thin wrapper over a2acheck,
// which clrsig a2a check uses too.
type A2aService struct {
	ctx context.Context
	ws  *WorkspaceService
	// the file dialog; replaced in tests
	pick func() ([]string, error)
	runs interopRuns
}

func NewA2aService(ws *WorkspaceService) *A2aService {
	s := &A2aService{ctx: context.Background(), ws: ws}
	s.pick = s.openDialog
	return s
}

type A2aInput struct {
	Address        string        `json:"address"`
	CAFile         string        `json:"caFile"`
	ClientCertFile string        `json:"clientCertFile"`
	ClientKeyFile  string        `json:"clientKeyFile"`
	TimeoutSeconds int           `json:"timeoutSeconds"`
	Headers        []McpHeaderIO `json:"headers"`
	// HeaderVars are headers of a saved agent, read from environment variables of the app.
	HeaderVars []AgentHeaderIO `json:"headerVars"`
	// Message is sent only when it is given: the page has its own button for that.
	Message   string `json:"message"`
	ShowReply bool   `json:"showReply"`
	AllowHost bool   `json:"allowHost"`
}

type A2aOutput struct {
	Report *interop.Report `json:"report,omitempty"`
	Error  string          `json:"error,omitempty"`
}

func (s *A2aService) setContext(ctx context.Context) {
	s.ctx = ctx
	s.runs.emit = progress(ctx, "a2a")
}

// PickA2aFiles lets the user choose a PEM file. No paths and no error means the user cancelled.
func (s *A2aService) PickA2aFiles() GrpcPickOutput { return s.runs.choose(s.pick()) }

func (s *A2aService) openDialog() ([]string, error) {
	p, err := runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{Title: "Choose a PEM file"})
	return []string{p}, err
}

func (s *A2aService) options(in A2aInput) (a2acheck.Options, error) {
	var opts a2acheck.Options
	for _, p := range []string{in.CAFile, in.ClientCertFile, in.ClientKeyFile} {
		if err := s.runs.allowed(s.ws.workspacePath, p); err != nil {
			return opts, err
		}
	}
	opts = a2acheck.Options{
		Address:        strings.TrimSpace(in.Address),
		TLS:            executor.TLSFiles{CAFile: in.CAFile, ClientCertFile: in.ClientCertFile, ClientKeyFile: in.ClientKeyFile},
		Timeout:        time.Duration(in.TimeoutSeconds) * time.Second,
		Headers:        map[string]string{},
		AllowOtherHost: in.AllowHost,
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
	if in.Message != "" {
		opts.Send = &a2acheck.SendRequest{Text: in.Message, ShowReply: in.ShowReply}
	}
	return opts, nil
}

// CheckA2a runs the check, and sends the message when one is given.
func (s *A2aService) CheckA2a(in A2aInput) A2aOutput {
	ctx, done, err := s.runs.start(s.ctx)
	if err != nil {
		return A2aOutput{Error: appText(err.Error())}
	}
	defer done()
	opts, err := s.options(in)
	if err != nil {
		return A2aOutput{Error: appText(err.Error())}
	}
	opts.Doing = s.runs.doing
	report, err := a2acheck.Run(ctx, opts)
	if ctx.Err() != nil {
		return A2aOutput{Error: "the check was cancelled"}
	}
	if err != nil {
		return A2aOutput{Error: appText(err.Error())}
	}
	s.runs.keep(report)
	return A2aOutput{Report: report}
}

// CancelA2a stops the check that is running, if one is.
func (s *A2aService) CancelA2a() { s.runs.stop() }

// ExportA2aReport renders the report on screen, the same as clrsig a2a check --format.
func (s *A2aService) ExportA2aReport(format string) RunReportIO { return s.runs.export(format) }
