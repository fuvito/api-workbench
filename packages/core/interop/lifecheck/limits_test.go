package lifecheck_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/a2acheck"
	"github.com/fuvito/api-workbench/packages/core/interop/httpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/mcpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/restcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/wscheck"
)

func TestALimitAnswerIsReportedWhenOneArrives(t *testing.T) {
	ctx := context.Background()
	for _, wait := range []string{"", "30"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if wait != "" {
				w.Header().Set("Retry-After", wait)
			}
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		t.Cleanup(server.Close)
		for name, run := range map[string]func() (*interop.Report, error){
			"rest": func() (*interop.Report, error) {
				return restcheck.Run(ctx, httpcheck.Options{Address: server.URL})
			},
			"mcp": func() (*interop.Report, error) {
				return mcpcheck.Run(ctx, mcpcheck.Options{URL: server.URL})
			},
			"a2a": func() (*interop.Report, error) {
				return a2acheck.Run(ctx, a2acheck.Options{Address: server.URL})
			},
			"websocket": func() (*interop.Report, error) {
				return wscheck.Run(ctx, wscheck.Options{Options: httpcheck.Options{Address: "ws" + strings.TrimPrefix(server.URL, "http")}})
			},
		} {
			report, err := run()
			if err != nil {
				t.Fatal(err)
			}
			var found []interop.Step
			for _, s := range report.Steps {
				if strings.Contains(s.Detail, "429 (too many requests)") {
					found = append(found, s)
				}
			}
			if len(found) != 1 || (found[0].CheckID == "CS-LIFE-014") != (wait == "") {
				t.Errorf("%s with Retry-After %q: %+v", name, wait, found)
			}
		}
	}
}

// A server that reads a token's form and never verifies it refuses a made-up word and lets a
// forged JWT in.
func TestAServerThatDoesNotVerifyATokenIsCaught(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Count(r.Header.Get("Authorization"), ".") != 2 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)
	report, err := restcheck.Run(context.Background(), httpcheck.Options{Address: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range report.Steps {
		if s.CheckID == "CS-SEC-001" && s.Status == interop.Failed {
			return
		}
	}
	t.Errorf("%+v", report.Steps)
}
