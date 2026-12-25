package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/openapi"
)

func pageServer(t *testing.T, routes map[string]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// B-228: a command given a documentation page lists the spec files behind it and stops. It never picks one.
func TestAPageAddressListsTheCandidatesAndStops(t *testing.T) {
	srv := pageServer(t, map[string]string{
		"/docs":      `<html><script>SwaggerUIBundle({ url: "/shop.json" })</script></html>`,
		"/shop.json": `{"openapi":"3.0.0","info":{"title":"Shop","version":"2"},"paths":{"/a":{"get":{}}}}`,
	})
	data, _, err := fetchSpec(srv.URL + "/docs")
	if err == nil || data != nil {
		t.Fatalf("a page must not be read as a spec: %v", err)
	}
	if !errors.Is(err, openapi.ErrWebPage) {
		t.Errorf("must stay an ErrWebPage: %v", err)
	}
	for _, want := range []string{srv.URL + "/shop.json", "Shop 2, 1 operations", "does not choose", "run the command again"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
}

func TestAPageWithNoSpecBehindItSaysWhatWasTried(t *testing.T) {
	srv := pageServer(t, map[string]string{"/docs": `<html>hello</html>`})
	_, _, err := fetchSpec(srv.URL + "/docs")
	if err == nil || !errors.Is(err, openapi.ErrWebPage) {
		t.Fatalf("%v", err)
	}
	for _, want := range []string{"No spec was found behind that page", srv.URL + "/openapi.json: the server answered 404", "Network tab"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
}

func TestAnotherHostAndThePetstoreAreMarkedNotRead(t *testing.T) {
	srv := pageServer(t, map[string]string{
		"/docs": `<!DOCTYPE html><script>SwaggerUIBundle({ url: "https://petstore.swagger.io/v2/swagger.json" })</script>`,
	})
	_, _, err := fetchSpec(srv.URL + "/docs")
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"https://petstore.swagger.io/v2/swagger.json", "not read: on another host", "the Petstore"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
}

func TestAGitHubPageAddressIsAnsweredWithTheFilesAddressAndNoSearch(t *testing.T) {
	err := pageSpecError("https://github.com/o/r/blob/main/api.yaml")
	if !errors.Is(err, openapi.ErrWebPage) || !strings.Contains(err.Error(), "https://raw.githubusercontent.com/o/r/main/api.yaml") {
		t.Errorf("%v", err)
	}
}

func TestASpecAddressIsReadAsBefore(t *testing.T) {
	srv := pageServer(t, map[string]string{"/api.json": `{"openapi":"3.0.0","info":{"title":"T","version":"1"},"paths":{}}`})
	data, format, err := fetchSpec(srv.URL + "/api.json")
	if err != nil || format != "json" || len(data) == 0 {
		t.Errorf("%v %q", err, format)
	}
}
