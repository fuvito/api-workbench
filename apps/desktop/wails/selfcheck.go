package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/history"
)

// version is set at build time: wails build -ldflags "-X main.version=v1.2.3".
var version = "dev"

// selfCheckFlag starts a check that needs no window: the post-release smoke test runs the installed
// program with it. `clear-signal --self-check [file]` writes the result to the file as well as to
// standard output, because a Windows program built without a console has no standard output a
// script can always read.
const selfCheckFlag = "--self-check"

// selfCheckRequested says whether the program was started to check itself; main exits with code.
func selfCheckRequested(args []string) bool {
	return len(args) >= 2 && args[1] == selfCheckFlag
}

// bestEffort never reports a failed write: without a console, standard output is not a usable
// handle on Windows, and io.MultiWriter would stop at it before the file is written.
type bestEffort struct{ w io.Writer }

func (b bestEffort) Write(p []byte) (int, error) {
	_, _ = b.w.Write(p)
	return len(p), nil
}

func runSelfCheckCommand(args []string, stdout io.Writer) int {
	var sinks []io.Writer
	sinks = append(sinks, bestEffort{stdout})
	if len(args) >= 3 {
		f, err := os.Create(args[2])
		if err != nil {
			fmt.Fprintf(stdout, "self-check failed: cannot write %s: %v\n", args[2], err)
			return 1
		}
		defer f.Close()
		sinks = append(sinks, f)
	}
	out := io.MultiWriter(sinks...)
	if err := selfCheck(); err != nil {
		fmt.Fprintf(out, "self-check failed: %v\n", err)
		return 1
	}
	fmt.Fprintf(out, "self-check ok %s\n", version)
	return 0
}

// selfCheck proves that what a user installed holds together without opening a window: the user
// interface is inside the program, the HTTP engine sends a request and reads the answer, and the
// history database can be created. Nothing is read from or written to the user's own folders, and
// the one listener it opens (127.0.0.1, a random port) is closed before it returns.
func selfCheck() error {
	index, err := fs.ReadFile(assets, "frontend/dist/index.html")
	if err != nil || !strings.Contains(string(index), "<div id=\"root\"") {
		return fmt.Errorf("the user interface is not part of the program (frontend/dist/index.html: %v)", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("cannot open a local test listener: %w", err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"selfCheck":"ok"}`)
	})}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp, err := buildExecutor(nil).Execute(ctx, &domain.Request{Method: domain.HTTPMethod("GET"), URL: "http://" + ln.Addr().String() + "/"})
	if err != nil {
		return fmt.Errorf("the HTTP engine could not send a request: %w", err)
	}
	if resp.StatusCode != 200 || !strings.Contains(string(resp.Body), `"selfCheck":"ok"`) {
		return fmt.Errorf("the HTTP engine read an unexpected answer: %d %s", resp.StatusCode, resp.Body)
	}

	dir, err := os.MkdirTemp("", "clear-signal-self-check-")
	if err != nil {
		return fmt.Errorf("no temporary folder: %w", err)
	}
	defer os.RemoveAll(dir)
	store, err := history.Open(filepath.Join(dir, "history.db"))
	if err != nil {
		return fmt.Errorf("the history database cannot be created: %w", err)
	}
	return store.Close()
}
