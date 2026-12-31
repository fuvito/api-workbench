package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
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

	mu     sync.Mutex
	cancel context.CancelFunc
	// picked are the files and folders chosen in a dialog, which may be read although they are
	// outside the workspace.
	picked map[string]bool
	last   *interop.Report
}

func NewGrpcService(ws *WorkspaceService) *GrpcService {
	s := &GrpcService{ctx: context.Background(), ws: ws, picked: map[string]bool{}}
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
}

type GrpcOutput struct {
	Report *interop.Report `json:"report,omitempty"`
	Error  string          `json:"error,omitempty"`
}

type GrpcPickOutput struct {
	Paths []string `json:"paths"`
	Error string   `json:"error,omitempty"`
}

func (s *GrpcService) setContext(ctx context.Context) { s.ctx = ctx }

// PickGrpcFiles lets the user choose files or a folder. kind is proto, folder, descriptor or pem.
// No paths and no error means the user cancelled.
func (s *GrpcService) PickGrpcFiles(kind string) GrpcPickOutput {
	paths, err := s.pick(kind)
	if err != nil {
		return GrpcPickOutput{Paths: []string{}, Error: err.Error()}
	}
	out := []string{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range paths {
		if p != "" {
			s.picked[p] = true
			out = append(out, p)
		}
	}
	return GrpcPickOutput{Paths: out}
}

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

// allowed refuses a path that was not chosen in a dialog and is not inside the workspace.
func (s *GrpcService) allowed(path string) error {
	if path == "" {
		return nil
	}
	s.mu.Lock()
	picked := s.picked[path]
	s.mu.Unlock()
	if picked {
		return nil
	}
	if root := s.ws.workspacePath; root != "" {
		rel, err := filepath.Rel(root, path)
		if err == nil && filepath.IsAbs(path) && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil
		}
	}
	return fmt.Errorf("choose %s with the Browse button, or keep it in the workspace", path)
}

func (s *GrpcService) options(ctx context.Context, in GrpcInput) (grpccheck.Options, error) {
	var opts grpccheck.Options
	paths := append([]string{in.CAFile, in.ClientCertFile, in.ClientKeyFile, in.DescriptorSet}, in.Protos...)
	for _, p := range append(paths, in.ImportPaths...) {
		if err := s.allowed(p); err != nil {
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
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()
	s.mu.Lock()
	if s.cancel != nil {
		s.mu.Unlock()
		return GrpcOutput{Error: "a check is already running"}
	}
	s.cancel, s.last = cancel, nil
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.cancel = nil
		s.mu.Unlock()
	}()

	opts, err := s.options(ctx, in)
	if err != nil {
		return GrpcOutput{Error: err.Error()}
	}
	report, err := grpccheck.Run(ctx, opts)
	if ctx.Err() != nil {
		return GrpcOutput{Error: "the check was cancelled"}
	}
	if err != nil {
		return GrpcOutput{Error: err.Error()}
	}
	s.mu.Lock()
	s.last = report
	s.mu.Unlock()
	return GrpcOutput{Report: report}
}

// CancelGrpc stops the check that is running, if one is.
func (s *GrpcService) CancelGrpc() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

// ExportGrpcReport renders the report on screen, the same as clrsig grpc --format.
func (s *GrpcService) ExportGrpcReport(format string) RunReportIO {
	s.mu.Lock()
	report := s.last
	s.mu.Unlock()
	if report == nil {
		return RunReportIO{Error: "run a check first"}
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
