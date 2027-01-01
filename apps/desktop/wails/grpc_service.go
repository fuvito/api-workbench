package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

// GrpcService backs Agent Interoperability, Protocols, gRPC. It is a thin wrapper over grpccheck,
// which clrsig grpc uses too.
type GrpcService struct {
	ctx context.Context
	ws  *WorkspaceService
	// the file dialog and the folder dialog; replaced in tests
	pick func(kind string) ([]string, error)

	runs interopRuns
}

func NewGrpcService(ws *WorkspaceService) *GrpcService {
	s := &GrpcService{ctx: context.Background(), ws: ws}
	s.pick = s.openDialog
	return s
}

// GrpcMetadataIO is one name and value to send. It is used for this run and never saved.
type GrpcMetadataIO struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type GrpcInput struct {
	Address        string   `json:"address"`
	Plaintext      bool     `json:"plaintext"`
	CAFile         string   `json:"caFile"`
	ClientCertFile string   `json:"clientCertFile"`
	ClientKeyFile  string   `json:"clientKeyFile"`
	TimeoutSeconds int      `json:"timeoutSeconds"`
	Protos         []string `json:"protos"`
	ImportPaths    []string `json:"importPaths"`
	DescriptorSet  string   `json:"descriptorSet"`
	// Method is called only when it is given: the page has its own button for that.
	Method    string           `json:"method"`
	Data      string           `json:"data"`
	ShowReply bool             `json:"showReply"`
	Metadata  []GrpcMetadataIO `json:"metadata"`
	// HeaderVars are headers of a saved agent, read from environment variables of the app.
	HeaderVars []AgentHeaderIO `json:"headerVars"`
}

type GrpcOutput struct {
	Report *interop.Report `json:"report,omitempty"`
	Error  string          `json:"error,omitempty"`
}

type GrpcPickOutput struct {
	Paths []string `json:"paths"`
	Error string   `json:"error,omitempty"`
}

func (s *GrpcService) setContext(ctx context.Context) {
	s.ctx = ctx
	s.runs.emit = progress(ctx, "grpc")
}

// PickGrpcFiles lets the user choose files or a folder. kind is proto, folder, descriptor or pem.
// No paths and no error means the user cancelled.
func (s *GrpcService) PickGrpcFiles(kind string) GrpcPickOutput { return s.runs.choose(s.pick(kind)) }

func (s *GrpcService) openDialog(kind string) ([]string, error) {
	switch kind {
	case "folder":
		p, err := runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{Title: "Choose a folder that imports are read from"})
		return []string{p}, err
	case "proto":
		return runtime.OpenMultipleFilesDialog(s.ctx, runtime.OpenDialogOptions{
			Title:   "Choose the .proto files of the contract",
			Filters: []runtime.FileFilter{{DisplayName: "Protocol Buffers (*.proto)", Pattern: "*.proto"}},
		})
	}
	title := "Choose a descriptor set"
	if kind == "pem" {
		title = "Choose a PEM file"
	}
	p, err := runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{Title: title})
	return []string{p}, err
}

func (s *GrpcService) options(ctx context.Context, in GrpcInput) (grpccheck.Options, error) {
	var opts grpccheck.Options
	paths := append([]string{in.CAFile, in.ClientCertFile, in.ClientKeyFile, in.DescriptorSet}, in.Protos...)
	for _, p := range append(paths, in.ImportPaths...) {
		if err := s.runs.allowed(s.ws.workspacePath, p); err != nil {
			return opts, err
		}
	}
	contract, err := grpccheck.LoadContract(ctx, grpccheck.ContractFiles{Protos: in.Protos, ImportPaths: in.ImportPaths, DescriptorSet: in.DescriptorSet})
	if err != nil {
		return opts, err
	}
	opts = grpccheck.Options{
		Address:   strings.TrimSpace(in.Address),
		Plaintext: in.Plaintext,
		TLS:       executor.TLSFiles{CAFile: in.CAFile, ClientCertFile: in.ClientCertFile, ClientKeyFile: in.ClientKeyFile},
		Timeout:   time.Duration(in.TimeoutSeconds) * time.Second,
		Contract:  contract,
		Metadata:  map[string]string{},
	}
	for _, m := range in.Metadata {
		name := strings.ToLower(strings.TrimSpace(m.Name))
		if name == "" && m.Value == "" {
			continue
		}
		if _, twice := opts.Metadata[name]; twice {
			return opts, fmt.Errorf("metadata %s is given twice", name)
		}
		opts.Metadata[name] = m.Value
	}
	if err := addHeaderVars(opts.Metadata, in.HeaderVars); err != nil {
		return opts, err
	}
	if method := strings.TrimSpace(in.Method); method != "" {
		if _, _, err := grpccheck.ParseMethod(method); err != nil {
			return opts, err
		}
		if strings.TrimSpace(in.Data) != "" && !json.Valid([]byte(in.Data)) {
			return opts, errors.New("the request is not JSON")
		}
		opts.Call = &grpccheck.CallRequest{Method: method, Data: []byte(strings.TrimSpace(in.Data)), ShowReply: in.ShowReply}
	}
	return opts, nil
}

// CheckGrpc runs the check, and calls the method when one is given.
func (s *GrpcService) CheckGrpc(in GrpcInput) GrpcOutput {
	ctx, done, err := s.runs.start(s.ctx)
	if err != nil {
		return GrpcOutput{Error: appText(err.Error())}
	}
	defer done()

	opts, err := s.options(ctx, in)
	if err != nil {
		return GrpcOutput{Error: appText(err.Error())}
	}
	opts.Doing = s.runs.doing
	report, err := grpccheck.Run(ctx, opts)
	if ctx.Err() != nil {
		return GrpcOutput{Error: "the check was cancelled"}
	}
	if err != nil {
		return GrpcOutput{Error: appText(err.Error())}
	}
	s.runs.keep(report)
	return GrpcOutput{Report: report}
}

// CancelGrpc stops the check that is running, if one is.
func (s *GrpcService) CancelGrpc() { s.runs.stop() }

// ExportGrpcReport renders the report on screen, the same as clrsig grpc --format.
func (s *GrpcService) ExportGrpcReport(format string) RunReportIO { return s.runs.export(format) }
