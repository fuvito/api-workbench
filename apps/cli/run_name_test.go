package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nameFolder(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	for file, title := range map[string]string{"login-user": "User signs in", "login-admin": "Admin signs in", "orders": "Order list"} {
		body := "schemaVersion: \"1\"\ntitle: " + title + "\nsteps:\n  - label: a\n    request: {method: GET, url: \"" + srv.URL + "\"}\n"
		if err := os.WriteFile(filepath.Join(dir, file+".yaml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestRunNameSelectsByFileOrTitle(t *testing.T) {
	dir := nameFolder(t)
	for _, c := range []struct {
		args []string
		note string
	}{
		{[]string{"--name", "login*"}, "2 of 3 scenarios selected by --name"},
		{[]string{"--name", "order list"}, "1 of 3 scenarios selected by --name"},
		{[]string{"--name", "orders", "--name", "admin*", "--fail-fast"}, "2 of 3 scenarios selected by --name"},
	} {
		out, code := runGuide(t, append([]string{"run", dir}, c.args...)...)
		if code != 0 || !strings.Contains(out, c.note) {
			t.Errorf("%v: code %d\n%s", c.args, code, out)
		}
	}
}

func TestRunNameThatMatchesNothingFails(t *testing.T) {
	dir := nameFolder(t)
	for _, target := range []string{dir, filepath.Join(dir, "orders.yaml")} {
		out, code := runGuide(t, "run", target, "--name", "logni*")
		if code != 2 || !strings.Contains(out, `no scenario matches --name "logni*"`) {
			t.Errorf("%s: code %d\n%s", target, code, out)
		}
	}
}
