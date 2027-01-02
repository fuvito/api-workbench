package seccheck_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
)

func said(steps []interop.Step) string {
	var out []string
	for _, s := range steps {
		out = append(out, s.CheckID+" "+s.Detail)
	}
	return strings.Join(out, "\n")
}

func TestYourToken(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	jwt := func(head, claims string) map[string][]string {
		enc := base64.RawURLEncoding.EncodeToString
		return map[string][]string{"Authorization": {"Bearer " + enc([]byte(head)) + "." + enc([]byte(claims)) + ".c2ln"}}
	}
	for _, tt := range []struct {
		head, claims string
		want         []string
	}{
		{`{"alg":"none"}`, `{"exp":1000100,"aud":"a"}`, []string{"CS-SEC-005"}},
		{`{"alg":"RS256"}`, `{"exp":999000,"aud":"a"}`, []string{"CS-SEC-006"}},
		{`{"alg":"RS256"}`, `{}`, []string{"CS-SEC-007", "never expires", "no audience"}},
		{`{"alg":"RS256"}`, `{"iat":1000000,"exp":2000000,"aud":"a"}`, []string{"CS-SEC-007", "longer than a day"}},
		{`{"alg":"RS256"}`, `{"iat":1000000,"exp":1000600,"aud":["a"],"sub":"secret-subject"}`, []string{"was not verified"}},
	} {
		got := said(seccheck.Token(jwt(tt.head, tt.claims), now))
		for _, want := range tt.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s %s: no %s in %s", tt.head, tt.claims, want, got)
			}
		}
		if strings.Contains(got, "secret-subject") {
			t.Error("a claim is written out")
		}
	}
	if got := said(seccheck.Token(map[string][]string{"Authorization": {"Bearer opaque"}}, now)); !strings.Contains(got, "CS-SEC-008") {
		t.Error(got)
	}
	if got := seccheck.Token(map[string][]string{"X-Key": {"abc"}}, now); got != nil {
		t.Error(got)
	}
}

func TestSignInInformation(t *testing.T) {
	var base, pkce, resource string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("a header was sent")
		}
		switch r.URL.Path {
		case "/meta":
			_, _ = fmt.Fprintf(w, `{"resource":%q,"authorization_servers":[%q]}`, resource, base)
		case "/.well-known/oauth-authorization-server":
			_, _ = fmt.Fprintf(w, `{"code_challenge_methods_supported":[%s]}`, pkce)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	base = s.URL
	target, err := url.Parse(base + "/mcp")
	if err != nil {
		t.Fatal(err)
	}
	read := func(at string) string {
		return said(seccheck.SignIn(context.Background(), s.Client(), 5*time.Second, at, target))
	}
	resource, pkce = base+"/mcp", `"S256"`
	if got := read(base + "/meta"); !strings.Contains(got, "can be used") {
		t.Error(got)
	}
	pkce = `"plain"`
	if got := read(base + "/meta"); !strings.Contains(got, "CS-SEC-003") {
		t.Error(got)
	}
	resource = "https://other.test"
	for _, at := range []string{base + "/meta", base + "/missing", "http://example.com/meta"} {
		if got := read(at); !strings.Contains(got, "CS-SEC-002") {
			t.Error(at, got)
		}
	}
	if got := seccheck.MetadataURL(`Bearer realm="x", resource_metadata="https://a/b"`); got != "https://a/b" {
		t.Error(got)
	}
}

func TestOnlyARefusalRefusesAMadeUpToken(t *testing.T) {
	for _, tt := range []struct {
		accepted bool
		status   int
		want     interop.Status
	}{
		{true, 200, interop.Failed},
		{false, 401, interop.Passed},
		{false, 403, interop.Passed},
		{false, 500, interop.NotChecked},
		{false, 400, interop.NotChecked},
		{false, 200, interop.NotChecked},
	} {
		if got := seccheck.Tried(tt.accepted, tt.status, "that"); got.Status != tt.want {
			t.Errorf("%v %d: %s", tt.accepted, tt.status, got.Status)
		}
	}
}

func TestEveryMadeUpTokenMustBeRefused(t *testing.T) {
	tried := 0
	step := seccheck.Each(func(token string) interop.Step {
		tried++
		return seccheck.Invented(token == seccheck.FakeJWT)
	})
	if tried != 2 || step.CheckID != "CS-SEC-001" || !strings.Contains(step.Detail, "shaped like a JWT") {
		t.Fatalf("%d %+v", tried, step)
	}
	step = seccheck.Each(func(token string) interop.Step {
		if token == seccheck.FakeJWT {
			return seccheck.Unknown("HTTP 500")
		}
		return seccheck.Invented(false)
	})
	if step.Status != interop.NotChecked {
		t.Errorf("one that could not be told is not a refusal: %+v", step)
	}
}
