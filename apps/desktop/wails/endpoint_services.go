package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/httpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/restcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/wscheck"
)

// EndpointInput is what the REST and WebSocket screens send. REST reads none of the last three.
type EndpointInput struct {
	Address        string        `json:"address"`
	CAFile         string        `json:"caFile"`
	ClientCertFile string        `json:"clientCertFile"`
	ClientKeyFile  string        `json:"clientKeyFile"`
	TimeoutSeconds int           `json:"timeoutSeconds"`
	Headers        []McpHeaderIO `json:"headers"`
	// HeaderVars are headers of a saved agent, read from environment variables of the app.
	HeaderVars  []AgentHeaderIO `json:"headerVars"`
	Subprotocol string          `json:"subprotocol"`
	// Message is sent only when it is given: the page has its own button for that.
	Message   string `json:"message"`
	ShowReply bool   `json:"showReply"`
}

type EndpointOutput struct {
	Report *interop.Report `json:"report,omitempty"`
	Error  string          `json:"error,omitempty"`
}

// endpointService is what the two screens share; each has its own run and report.
type endpointService struct {
	ctx context.Context
	ws  *WorkspaceService
	// the file dialog; replaced in tests
	pick func() ([]string, error)
	runs interopRuns
}

func (s *endpointService) dialog() ([]string, error) {
	p, err := runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{Title: "Choose a PEM file"})
	return []string{p}, err
}

func (s *endpointService) options(in EndpointInput) (httpcheck.Options, error) {
	var opts httpcheck.Options
	for _, p := range []string{in.CAFile, in.ClientCertFile, in.ClientKeyFile} {
		if err := s.runs.allowed(s.ws.workspacePath, p); err != nil {
			return opts, err
		}
	}
	opts = httpcheck.Options{
		Address: strings.TrimSpace(in.Address),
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
	return opts, nil
}

func (s *endpointService) check(in EndpointInput, run func(context.Context, httpcheck.Options) (*interop.Report, error)) EndpointOutput {
	ctx, done, err := s.runs.start(s.ctx)
	if err != nil {
		return EndpointOutput{Error: appText(err.Error())}
	}
	defer done()
	opts, err := s.options(in)
	if err != nil {
		return EndpointOutput{Error: appText(err.Error())}
	}
	opts.Doing = s.runs.doing
	report, err := run(ctx, opts)
	if ctx.Err() != nil {
		return EndpointOutput{Error: "the check was cancelled"}
	}
	if err != nil {
		return EndpointOutput{Error: appText(err.Error())}
	}
	s.runs.keep(report)
	return EndpointOutput{Report: report}
}

func (s *RestService) setContext(ctx context.Context) {
	s.ctx = ctx
	s.runs.emit = progress(ctx, "rest")
}

// RestService backs Agent Interoperability, Protocols, REST. A thin wrapper over restcheck.
type RestService struct{ endpointService }

func NewRestService(ws *WorkspaceService) *RestService {
	s := &RestService{endpointService{ctx: context.Background(), ws: ws}}
	s.pick = s.dialog
	return s
}

// PickRestFiles lets the user choose a PEM file. No paths and no error means the user cancelled.
func (s *RestService) PickRestFiles() GrpcPickOutput { return s.runs.choose(s.pick()) }

// CheckRest runs the check; it sends GET and OPTIONS only.
func (s *RestService) CheckRest(in EndpointInput) EndpointOutput {
	return s.check(in, restcheck.Run)
}

// CancelRest stops the check that is running, if one is.
func (s *RestService) CancelRest() { s.runs.stop() }

// ExportRestReport renders the report on screen, the same as clrsig rest check --format.
func (s *RestService) ExportRestReport(format string) RunReportIO { return s.runs.export(format) }

func (s *WsService) setContext(ctx context.Context) {
	s.ctx = ctx
	s.runs.emit = progress(ctx, "ws")
}

// WsService backs Agent Interoperability, Protocols, WebSocket. A thin wrapper over wscheck.
type WsService struct{ endpointService }

func NewWsService(ws *WorkspaceService) *WsService {
	s := &WsService{endpointService{ctx: context.Background(), ws: ws}}
	s.pick = s.dialog
	return s
}

// PickWsFiles lets the user choose a PEM file. No paths and no error means the user cancelled.
func (s *WsService) PickWsFiles() GrpcPickOutput { return s.runs.choose(s.pick()) }

// CheckWs runs the check, and sends the message when one is given.
func (s *WsService) CheckWs(in EndpointInput) EndpointOutput {
	return s.check(in, func(ctx context.Context, common httpcheck.Options) (*interop.Report, error) {
		opts := wscheck.Options{Options: common, Subprotocol: strings.TrimSpace(in.Subprotocol)}
		if in.Message != "" {
			opts.Send = &wscheck.SendRequest{Text: in.Message, ShowReply: in.ShowReply}
		}
		return wscheck.Run(ctx, opts)
	})
}

// CancelWs stops the check that is running, if one is.
func (s *WsService) CancelWs() { s.runs.stop() }

// ExportWsReport renders the report on screen, the same as clrsig ws check --format.
func (s *WsService) ExportWsReport(format string) RunReportIO { return s.runs.export(format) }
