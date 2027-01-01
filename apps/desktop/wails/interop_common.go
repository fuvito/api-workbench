package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// interopRuns is what the services of Agent Interoperability share: one check at a time that can be
// cancelled, the report on screen, and which files may be read.
type interopRuns struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	// picked are the files and folders chosen in a dialog, which may be read although they are
	// outside the workspace.
	picked map[string]bool
	last   *interop.Report
	// emit tells the screen what the check is waiting for; nil outside the app.
	emit func(what string)
}

// doing is what a check is given to say what it is about to wait for.
func (r *interopRuns) doing(what string) {
	if r.emit != nil {
		r.emit(what)
	}
}

// progress sends what a check is waiting for to the screen of one kind, as "interop:doing:<kind>".
func progress(ctx context.Context, kind string) func(string) {
	return func(what string) { runtime.EventsEmit(ctx, "interop:doing:"+kind, what) }
}

// start begins a check; done ends it. It fails while another is running.
func (r *interopRuns) start(parent context.Context) (ctx context.Context, done func(), err error) {
	ctx, cancel := context.WithCancel(parent)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		cancel()
		return nil, nil, fmt.Errorf("a check is already running")
	}
	r.cancel, r.last = cancel, nil
	return ctx, func() {
		cancel()
		r.mu.Lock()
		defer r.mu.Unlock()
		r.cancel = nil
	}, nil
}

func (r *interopRuns) stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
}

func (r *interopRuns) keep(report *interop.Report) {
	appReport(report)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.last = report
}

// choose remembers the paths a dialog returned.
func (r *interopRuns) choose(paths []string, err error) GrpcPickOutput {
	if err != nil {
		return GrpcPickOutput{Paths: []string{}, Error: err.Error()}
	}
	out := []string{}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.picked == nil {
		r.picked = map[string]bool{}
	}
	for _, p := range paths {
		if p != "" {
			r.picked[p] = true
			out = append(out, p)
		}
	}
	return GrpcPickOutput{Paths: out}
}

// allowed refuses a path that was not chosen in a dialog and is not inside the workspace.
func (r *interopRuns) allowed(workspace, path string) error {
	if path == "" {
		return nil
	}
	r.mu.Lock()
	picked := r.picked[path]
	r.mu.Unlock()
	if picked {
		return nil
	}
	if workspace != "" {
		rel, err := filepath.Rel(workspace, path)
		if err == nil && filepath.IsAbs(path) && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil
		}
	}
	return fmt.Errorf("choose %s with the Browse button, or keep it in the workspace", path)
}

// export renders the report on screen, the same as --format of the command line.
func (r *interopRuns) export(format string) RunReportIO {
	r.mu.Lock()
	report := r.last
	r.mu.Unlock()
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
