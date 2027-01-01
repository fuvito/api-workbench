package restcheck_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/restcheck"
)

const token = "Bearer test-token-value"

func server(t *testing.T, h http.HandlerFunc) string {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return s.URL
}

func check(t *testing.T, o restcheck.Options) *interop.Report {
	t.Helper()
	o.Timeout = 2 * time.Second
	r, err := restcheck.Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func ids(r *interop.Report) string {
	var out []string
	for _, s := range r.Steps {
		if s.CheckID != "" {
			out = append(out, s.CheckID)
		}
	}
	return strings.Join(out, " ")
}

func good(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodOptions {
		w.WriteHeader(http.StatusTeapot)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/openapi.json":
		_, _ = io.WriteString(w, `{"openapi":"3.0.3","info":{"title":"t","version":"1"},"paths":{"/":{"get":{"responses":{"200":{"description":"ok"}}}}}}`)
	case "/":
		_, _ = io.WriteString(w, `{"ok":true}`)
	default:
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"title":"not found"}`)
	}
}

func TestAGoodEndpoint(t *testing.T) {
	r := check(t, restcheck.Options{Address: server(t, good)})
	if r.Verdict != restcheck.AnswersREST || !restcheck.HasSpec(r) || r.Words != "answers over HTTP, with JSON and an OpenAPI spec" {
		t.Errorf("%s: %s %+v", r.Words, ids(r), r.Steps)
	}
	// only that it is not encrypted, and open
	if ids(r) != "CS-REST-007 CS-REST-009" {
		t.Errorf("%s", ids(r))
	}
}

func TestWhatIsWrongWithAnEndpoint(t *testing.T) {
	url := server(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Server", "demo/1.2.3")
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<html>always here</html>")
	})
	r := check(t, restcheck.Options{Address: url})
	for _, want := range []string{"CS-REST-012", "CS-REST-014", "CS-REST-015"} {
		if !strings.Contains(ids(r), want) {
			t.Errorf("no %s in %s", want, ids(r))
		}
	}
	if r.Verdict != restcheck.AnswersHTTP {
		t.Errorf("%s", r.Verdict)
	}
	url = server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})
	r = check(t, restcheck.Options{Address: url})
	if !strings.Contains(ids(r), "CS-REST-010") || !strings.Contains(ids(r), "CS-REST-013") || !restcheck.Refused(r) {
		t.Errorf("%s %s", r.Words, ids(r))
	}
}

func TestACredentialIsUsedAndNeverWritten(t *testing.T) {
	url := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != token {
			w.Header().Set("WWW-Authenticate", "Bearer")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("X-Powered-By", "echo "+r.Header.Get("Authorization"))
		good(w, r)
	})
	r := check(t, restcheck.Options{Address: url + "/?key=secret-query", Headers: map[string]string{"Authorization": token}})
	all := r.Markdown()
	if !strings.Contains(ids(r), "CS-REST-008") || strings.Contains(all, "test-token-value") || strings.Contains(all, "secret-query") {
		t.Errorf("%s\n%s", ids(r), all)
	}
	r = check(t, restcheck.Options{Address: url, Headers: map[string]string{"Authorization": "Bearer wrong-token-value"}})
	if !strings.Contains(ids(r), "CS-REST-011") || !restcheck.Refused(r) {
		t.Errorf("%s %s", r.Words, ids(r))
	}
}

func TestNothingThere(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	url := s.URL
	s.Close()
	r := check(t, restcheck.Options{Address: url})
	if r.Verdict != restcheck.DoesNotAnswer || !strings.Contains(ids(r), "CS-REST-002") || !strings.Contains(ids(r), "CS-REST-016") {
		t.Errorf("%s", ids(r))
	}
	for _, address := range []string{"x.test:1", "ftp://x", "http://u:p@x.test"} {
		if _, err := restcheck.Run(context.Background(), restcheck.Options{Address: address}); err == nil {
			t.Errorf("%s was accepted", address)
		}
	}
}

func TestTheOperationsOfTheSpecAreRead(t *testing.T) {
	url := server(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/openapi.json" {
			_, _ = io.WriteString(w, `{"openapi":"3.0.3","info":{"title":"t","version":"1"},"paths":{"/orders":{"post":{
				"parameters":[{"name":"createdAt","in":"query","schema":{"type":"string"}}],
				"requestBody":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Order"}}}},
				"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"$ref":"#/components/schemas/Order"}}}}}}}},
				"components":{"schemas":{"Order":{"type":"object","required":["n"],"properties":{"n":{"type":"integer","default":"one"}}}}}}`)
			return
		}
		good(w, r)
	})
	r := check(t, restcheck.Options{Address: url})
	if len(r.Shapes) != 2 || r.Shapes[0].Name != "POST /orders" || len(r.Shapes[0].Fields) != 2 || !r.Shapes[0].Fields[1].Required {
		t.Errorf("%+v", r.Shapes)
	}
	if !strings.Contains(ids(r), "CS-SCHEMA-001") || !strings.Contains(ids(r), "CS-SCHEMA-005") {
		t.Errorf("%s", ids(r))
	}
}

func TestASpecUnderThePathIsFound(t *testing.T) {
	url := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/openapi.json" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, `{"openapi":"3.0.3","info":{"title":"t","version":"1"},"paths":{}}`)
	})
	if r := check(t, restcheck.Options{Address: url + "/api/v3"}); !restcheck.HasSpec(r) {
		t.Errorf("%+v", r.Steps)
	}
}

func TestAMadeUpToken(t *testing.T) {
	for _, careless := range []bool{true, false} {
		url := server(t, func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get("Authorization")
			if got == "" || (!careless && got != "Bearer right-token") {
				w.Header().Set("WWW-Authenticate", "Bearer")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			good(w, r)
		})
		r := check(t, restcheck.Options{Address: url, Headers: map[string]string{"Authorization": "Bearer right-token"}})
		if strings.Contains(ids(r), "CS-SEC-001") != careless {
			t.Errorf("careless %v: %+v", careless, r.Steps)
		}
	}
}
