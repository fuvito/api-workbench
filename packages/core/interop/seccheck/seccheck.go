// Package seccheck is what the protocol checks share about identity: a token that cannot be valid,
// what the caller's own token says about itself, and what a server publishes about signing in.
package seccheck

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/reach"
)

// StepIdentity is the name of the steps.
const StepIdentity = "Identity"

// FakeToken cannot be a real token, and says so to whoever reads the server's log.
const FakeToken = "clearsignal-invalid-token"

// FakeJWT has the form of a signed token and a signature that cannot be valid, for a server that
// reads a token's claims without verifying it. It expires in 2100, so only the signature and the
// issuer are wrong.
const FakeJWT = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJjbGVhcnNpZ25hbCIsInN1YiI6ImNsZWFyc2lnbmFsLWludmFsaWQiLCJleHAiOjQxMDI0NDQ4MDB9.Y2xlYXJzaWduYWwtaW52YWxpZC1zaWduYXR1cmU"

// Made are the made-up tokens that are tried, one after the other.
var Made = []string{FakeToken, FakeJWT}

const (
	maxDocument = 256 << 10
	maxServers  = 3
	longLived   = 24 * time.Hour
)

// Fake gives headers that claim an identity and cannot have one: the caller's header names with
// made-up values, and token as a bearer token. token is one of Made.
func Fake(given http.Header, token string) http.Header {
	out := http.Header{}
	for name := range given {
		out.Set(name, token)
	}
	out.Set("Authorization", "Bearer "+token)
	return out
}

// Each tries every made-up token and keeps what says most: an accepted one, or else one that could
// not be told, so that "refused" is said only when all were.
func Each(try func(token string) interop.Step) interop.Step {
	var out interop.Step
	for i, token := range Made {
		step := try(token)
		if step.Status == interop.Failed {
			if token == FakeJWT {
				step.Detail += " (shaped like a JWT, with a signature that is not valid)"
			}
			return step
		}
		if i == 0 || step.Status != interop.Passed {
			out = step
		}
	}
	return out
}

// Invented is the result of sending them to a server that refuses a caller without a credential.
func Invented(accepted bool) interop.Step {
	if accepted {
		return interop.Step{Name: StepIdentity, Status: interop.Failed, CheckID: "CS-SEC-001",
			Detail: "a made-up token is accepted, although a request without one is refused",
			Why:    "Anyone who sends any token gets in.", Fix: "Verify the token: its signature, issuer, audience and expiry."}
	}
	return interop.Step{Name: StepIdentity, Status: interop.Passed, Detail: "a made-up token is refused"}
}

// Tried reads what became of the made-up token. Only 401 and 403 say that it was refused: a crash
// or any other answer says nothing about who gets in.
func Tried(accepted bool, status int, answered string) interop.Step {
	switch {
	case accepted:
		return Invented(true)
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return Invented(false)
	}
	return Unknown("it was answered with " + answered)
}

// Unknown says that the made-up token could not be tried.
func Unknown(why string) interop.Step {
	return interop.Step{Name: StepIdentity, Status: interop.NotChecked, CheckID: "CS-SEC-008", Detail: "whether a made-up token is accepted could not be told: " + why}
}

// Token reads the bearer token among the headers given, on this computer only. Nothing it claims
// is written out.
func Token(given map[string][]string, now time.Time) []interop.Step {
	token := ""
	for _, values := range given {
		for _, v := range values {
			if kind, rest, ok := strings.Cut(v, " "); ok && strings.EqualFold(kind, "bearer") {
				token = strings.TrimSpace(rest)
			}
		}
	}
	if token == "" {
		return nil
	}
	var head struct {
		Alg string `json:"alg"`
	}
	var claims struct {
		Exp float64 `json:"exp"`
		Iat float64 `json:"iat"`
		Aud any     `json:"aud"`
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 || !decode(parts[0], &head) || head.Alg == "" || !decode(parts[1], &claims) {
		return []interop.Step{{Name: StepIdentity, Status: interop.NotChecked, CheckID: "CS-SEC-008", Detail: "your token is not a JWT, so nothing can be read from it"}}
	}
	var out []interop.Step
	if strings.EqualFold(head.Alg, "none") {
		out = append(out, interop.Step{Name: StepIdentity, Status: interop.Failed, CheckID: "CS-SEC-005", Detail: "your token is not signed (alg: none)",
			Why: "Anyone can write such a token.", Fix: "Issue signed tokens, and refuse unsigned ones."})
	}
	expires := time.Unix(int64(claims.Exp), 0)
	var weak []string
	switch {
	case claims.Exp == 0:
		weak = append(weak, "it never expires")
	case now.After(expires):
		out = append(out, interop.Step{Name: StepIdentity, Status: interop.Failed, CheckID: "CS-SEC-006", Detail: "your token expired on " + expires.UTC().Format("2006-01-02 15:04 UTC"),
			Why: "A server that checks it refuses every request.", Fix: "Get a new token. If the server still accepts this one, it does not check the expiry."})
	case claims.Iat > 0 && expires.Sub(time.Unix(int64(claims.Iat), 0)) > longLived:
		weak = append(weak, "it lives longer than a day")
	}
	if claims.Aud == nil {
		weak = append(weak, "it names no audience, so another service may accept it too")
	}
	if len(weak) > 0 {
		out = append(out, interop.Step{Name: StepIdentity, Status: interop.Passed, CheckID: "CS-SEC-007", Detail: "your token is weak: " + strings.Join(weak, "; ")})
	}
	if len(out) == 0 {
		out = []interop.Step{{Name: StepIdentity, Status: interop.Passed, Detail: "your token is signed, expires and names its audience (the signature was not verified)"}}
	}
	return out
}

func decode(part string, into any) bool {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(part, "="))
	return err == nil && json.Unmarshal(raw, into) == nil
}

var pointer = "resource_metadata="

// MetadataURL is the address a WWW-Authenticate header points to, or "".
func MetadataURL(header string) string {
	i := strings.Index(header, pointer)
	if i < 0 {
		return ""
	}
	rest := header[i+len(pointer):]
	if quoted, ok := strings.CutPrefix(rest, `"`); ok {
		value, _, _ := strings.Cut(quoted, `"`)
		return value
	}
	value, _, _ := strings.Cut(rest, ",")
	return strings.TrimSpace(value)
}

// SignIn reads what the server publishes about signing in (RFC 9728 and RFC 8414). It sends no
// header of the caller's. An address without HTTPS is read only when the server checked is on this
// computer.
func SignIn(ctx context.Context, client *http.Client, timeout time.Duration, metadata string, target *url.URL) []interop.Step {
	local := reach.Loopback(target.Hostname())
	unusable := func(detail string) interop.Step {
		return interop.Step{Name: StepIdentity, Status: interop.Warned, CheckID: "CS-SEC-002", Detail: "the sign-in information cannot be used: " + detail,
			Why: "Another agent cannot find out how to get a token.", Fix: "Publish the metadata as RFC 9728 and RFC 8414 say."}
	}
	get := func(address string) (map[string]any, string) {
		u, err := url.Parse(address)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && (u.Scheme != "http" || !local || !reach.Loopback(u.Hostname()))) {
			return nil, fmt.Sprintf("%q is not an https address", interop.Clean(address))
		}
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, err.Error()
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "clrsig")
		res, err := client.Do(req)
		if err != nil {
			return nil, err.Error()
		}
		defer func() { _ = res.Body.Close() }()
		var doc map[string]any
		body, _ := io.ReadAll(io.LimitReader(res.Body, maxDocument))
		if res.StatusCode != http.StatusOK || json.Unmarshal(body, &doc) != nil {
			return nil, fmt.Sprintf("%s answers %d without a JSON document", u.Redacted(), res.StatusCode)
		}
		return doc, ""
	}
	doc, problem := get(metadata)
	if problem != "" {
		return []interop.Step{unusable(problem)}
	}
	resource, _ := doc["resource"].(string)
	if u, err := url.Parse(resource); err != nil || u.Scheme != target.Scheme || u.Host != target.Host || !strings.HasPrefix(target.Path+"/", strings.TrimSuffix(u.Path, "/")+"/") {
		return []interop.Step{unusable(fmt.Sprintf("it names the resource %q, not this one", interop.Clean(resource)))}
	}
	servers, _ := doc["authorization_servers"].([]any)
	if len(servers) == 0 {
		return []interop.Step{unusable("it names no authorization server")}
	}
	var out []interop.Step
	for _, s := range servers[:min(len(servers), maxServers)] {
		issuer, _ := s.(string)
		u, err := url.Parse(issuer)
		if err != nil {
			out = append(out, unusable(fmt.Sprintf("%q is not an address", interop.Clean(issuer))))
			continue
		}
		var found map[string]any
		path := strings.Trim(u.Path, "/")
		// the places RFC 8414 and OpenID Connect Discovery put it
		for _, where := range []string{"/.well-known/oauth-authorization-server/" + path, "/.well-known/openid-configuration/" + path, "/" + path + "/.well-known/openid-configuration"} {
			at := *u
			at.Path, at.RawPath = strings.TrimSuffix(strings.ReplaceAll(where, "//", "/"), "/"), ""
			if found, problem = get(at.String()); found != nil {
				break
			}
		}
		if found == nil {
			out = append(out, unusable("no metadata for the authorization server: "+problem))
			continue
		}
		methods, _ := found["code_challenge_methods_supported"].([]any)
		if !slices.Contains(methods, any("S256")) {
			out = append(out, interop.Step{Name: StepIdentity, Status: interop.Warned, CheckID: "CS-SEC-003", Detail: "the authorization server does not offer PKCE with S256: " + interop.Clean(issuer),
				Why: "A stolen authorization code can be used, and MCP clients refuse to sign in.", Fix: `Support PKCE and list "S256" in code_challenge_methods_supported.`})
		}
	}
	if len(out) == 0 {
		out = []interop.Step{{Name: StepIdentity, Status: interop.Passed, Detail: "the published sign-in information can be used"}}
	}
	return out
}
