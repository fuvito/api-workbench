package openapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const tinySpec = `{"openapi":"3.0.0","info":{"title":"Shop","version":"2.1"},"paths":{"/a":{"get":{},"post":{}},"/b":{"get":{}}}}`

// docsServer plays a server: routes maps a path to its body; anything else is 404.
func docsServer(t *testing.T, routes map[string]string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		if c := r.Header.Get("Cookie") + r.Header.Get("Authorization"); c != "" {
			t.Errorf("the search must send no credentials or cookies, got %q", c)
		}
		body, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func find(t *testing.T, page string) Discovery {
	t.Helper()
	d, err := FindSpecCandidates(context.Background(), nil, page)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func addresses(d Discovery) []string {
	var out []string
	for _, c := range d.Candidates {
		out = append(out, c.Address)
	}
	return out
}

// B-228: Swagger UI names its spec in the setup script the page loads.
func TestFindsTheSpecNamedInSwaggerUIsInitializer(t *testing.T) {
	srv, _ := docsServer(t, map[string]string{
		"/docs/":                       `<html><script src="./swagger-initializer.js"></script></html>`,
		"/docs/swagger-initializer.js": `window.ui = SwaggerUIBundle({ url: "../api/shop.json", dom_id: '#swagger-ui' })`,
		"/api/shop.json":               tinySpec,
	})
	d := find(t, srv.URL+"/docs/")
	if len(d.Candidates) != 1 {
		t.Fatalf("%+v", d)
	}
	c := d.Candidates[0]
	if c.Address != srv.URL+"/api/shop.json" || !c.Checked || c.Title != "Shop" || c.Version != "2.1" || c.Operations != 3 || c.OtherHost || c.Example {
		t.Errorf("%+v", c)
	}
}

func TestFindsTheSpecNamedInsideThePage_UrlsList_AndReDocsSpecUrl(t *testing.T) {
	srv, _ := docsServer(t, map[string]string{
		"/ui":      `<script>SwaggerUIBundle({ urls: [{name:"v1", url: "/v1.json"}, {name:"v2", url: "/v2.json"}] })</script>`,
		"/v1.json": tinySpec, "/v2.json": strings.Replace(tinySpec, "Shop", "Shop v2", 1),
		"/redoc": `<redoc spec-url='/v1.json'></redoc>`,
	})
	if got := addresses(find(t, srv.URL+"/ui")); len(got) != 2 || got[0] != srv.URL+"/v1.json" || got[1] != srv.URL+"/v2.json" {
		t.Errorf("urls list: %v", got)
	}
	if got := addresses(find(t, srv.URL+"/redoc")); len(got) != 1 || got[0] != srv.URL+"/v1.json" {
		t.Errorf("redoc: %v", got)
	}
}

// Springdoc serves the setting as a document of its own.
func TestFollowsTheSettingsAddressOfSpringdoc(t *testing.T) {
	srv, _ := docsServer(t, map[string]string{
		"/swagger-ui/index.html":      `<script>const ui = SwaggerUIBundle({ configUrl: "/v3/api-docs/swagger-config" })</script>`,
		"/v3/api-docs/swagger-config": `{"urls":[{"url":"/v3/api-docs/public","name":"public"}]}`,
		"/v3/api-docs/public":         tinySpec,
	})
	got := addresses(find(t, srv.URL+"/swagger-ui/index.html"))
	if len(got) != 1 || got[0] != srv.URL+"/v3/api-docs/public" {
		t.Errorf("%v", got)
	}
}

// FastAPI's /docs names /openapi.json; a page that names nothing still gets the usual addresses.
func TestTriesTheUsualAddressesWhenThePageNamesNothing(t *testing.T) {
	srv, _ := docsServer(t, map[string]string{
		"/documentation": `<html>an API page</html>`,
		"/openapi.json":  tinySpec,
		"/swagger.json":  `<html>not a spec</html>`,
	})
	d := find(t, srv.URL+"/documentation")
	if got := addresses(d); len(got) != 1 || got[0] != srv.URL+"/openapi.json" {
		t.Errorf("%v", got)
	}
	if d.Candidates[0].From != "a usual address" {
		t.Errorf("%+v", d.Candidates[0])
	}
	var notSpec bool
	for _, a := range d.Tried {
		if strings.HasSuffix(a.Address, "/swagger.json") && strings.Contains(a.Result, "not an OpenAPI or Swagger document") {
			notSpec = true
		}
	}
	if !notSpec {
		t.Errorf("an answer that is not a spec must be said so: %+v", d.Tried)
	}
}

func TestSwagger2IsACandidateToo(t *testing.T) {
	srv, _ := docsServer(t, map[string]string{
		"/": `<html></html>`, "/swagger.json": `{"swagger":"2.0","info":{"title":"Old","version":"1"},"paths":{"/x":{"get":{}}}}`,
	})
	d := find(t, srv.URL+"/")
	if len(d.Candidates) != 1 || d.Candidates[0].Title != "Old" || d.Candidates[0].Operations != 1 {
		t.Errorf("%+v", d)
	}
}

// An untouched Swagger UI points at the Petstore: listed, marked, and never fetched.
func TestAnotherHostIsListedMarkedAndNeverFetched(t *testing.T) {
	srv, n := docsServer(t, map[string]string{
		"/":                       `<script src="/swagger-initializer.js"></script>`,
		"/swagger-initializer.js": `SwaggerUIBundle({ url: "https://petstore.swagger.io/v2/swagger.json" })`,
	})
	d := find(t, srv.URL+"/")
	if len(d.Candidates) != 1 {
		t.Fatalf("%+v", d)
	}
	c := d.Candidates[0]
	if c.Address != "https://petstore.swagger.io/v2/swagger.json" || !c.OtherHost || !c.Example || c.Checked || c.Title != "" {
		t.Errorf("%+v", c)
	}
	for _, a := range d.Tried {
		if strings.Contains(a.Address, "petstore") {
			t.Errorf("another host must not be fetched: %+v", a)
		}
	}
	if n.Load() == 0 {
		t.Error("the page itself was read")
	}
}

func TestNothingFoundSaysWhatWasTried(t *testing.T) {
	srv, _ := docsServer(t, map[string]string{"/": `<html>hello</html>`})
	d := find(t, srv.URL+"/")
	if len(d.Candidates) != 0 {
		t.Fatalf("%+v", d.Candidates)
	}
	if len(d.Tried) != 1+len(usualSpecPaths) || !strings.Contains(d.Tried[1].Result, "404") {
		t.Errorf("%+v", d.Tried)
	}
}

func TestThePageThatDoesNotAnswerGivesAnEmptyResultWithTheReason(t *testing.T) {
	srv, _ := docsServer(t, nil)
	d := find(t, srv.URL+"/missing")
	if len(d.Candidates) != 0 || len(d.Tried) != 1 || !strings.Contains(d.Tried[0].Result, "404") {
		t.Errorf("%+v", d)
	}
}

func TestOnlyWebAddressesAreSearched(t *testing.T) {
	for _, a := range []string{"", "file:///etc/passwd", "ftp://x/y", "not an address", "/docs"} {
		if _, err := FindSpecCandidates(context.Background(), nil, a); err == nil {
			t.Errorf("%q should be refused", a)
		}
	}
}

func TestTheNumberOfRequestsIsLimited(t *testing.T) {
	var scripts strings.Builder
	routes := map[string]string{}
	for i := 0; i < 30; i++ {
		scripts.WriteString(`<script>SwaggerUIBundle({ url: "/s` + string(rune('a'+i%26)) + string(rune('a'+i/26)) + `.json" })</script>`)
	}
	routes["/"] = scripts.String()
	srv, n := docsServer(t, routes)
	d := find(t, srv.URL+"/")
	if int(n.Load()) > discoverMaxRequests || len(d.Tried) > discoverMaxRequests {
		t.Errorf("%d requests, %d tried; the limit is %d", n.Load(), len(d.Tried), discoverMaxRequests)
	}
}

func TestTheBodyIsReadOnlyUpToTheLimit(t *testing.T) {
	srv, _ := docsServer(t, map[string]string{"/": strings.Repeat("a", discoverMaxBytes+10)})
	d := find(t, srv.URL+"/")
	if len(d.Candidates) != 0 || len(d.Tried) != 1 || !strings.Contains(d.Tried[0].Result, "too large") {
		t.Errorf("%+v", d.Tried)
	}
}

func TestAPublicPageCannotMakeTheSearchReachALoopbackAddress(t *testing.T) {
	local, n := docsServer(t, map[string]string{"/openapi.json": tinySpec})
	// the client of a public page refuses every private address, the loopback of the test server included
	client := safeClient(false)
	d, err := FindSpecCandidates(context.Background(), client, local.URL+"/")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Candidates) != 0 || n.Load() != 0 {
		t.Errorf("a private address was reached: %d requests, %+v", n.Load(), d)
	}
	if !allowsPrivate(context.Background(), "127.0.0.1") || !allowsPrivate(context.Background(), "localhost") || allowsPrivate(context.Background(), "93.184.216.34") {
		t.Error("only a page that is itself private may reach a private address")
	}
}

func TestARedirectOffTheHostIsShownAsAnotherHost(t *testing.T) {
	other, _ := docsServer(t, map[string]string{"/real.json": tinySpec})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			_, _ = w.Write([]byte(`<script>SwaggerUIBundle({ url: "/go" })</script>`))
		case "/go":
			http.Redirect(w, r, other.URL+"/real.json", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	d := find(t, srv.URL+"/")
	if len(d.Candidates) != 1 || d.Candidates[0].Address != other.URL+"/real.json" || !d.Candidates[0].OtherHost || !d.Candidates[0].Checked {
		t.Errorf("%+v", d.Candidates)
	}
}

func TestFindSpecCandidatesDoesNotFetchThePageTwice(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		hits++
		_, _ = w.Write([]byte(`<html><script>ui({ url: "/" })</script></html>`))
	}))
	defer srv.Close()
	if _, err := FindSpecCandidates(context.Background(), nil, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	if hits != 1 {
		t.Errorf("the page was fetched %d times", hits)
	}
}
