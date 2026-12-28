package executor

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestFetchErrorSaysWhatHappenedFirst(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	address := srv.URL + "/openapi.yaml"
	srv.Close()
	_, err := http.Get(address)
	if err == nil {
		t.Fatal("a closed server answered")
	}
	got := FetchError(address, err)
	host := strings.TrimPrefix(srv.URL, "http://")
	if !strings.HasPrefix(got.Error(), "the server at "+host+" did not answer: check that it is running (") {
		t.Errorf("%q", got)
	}
	var cause *url.Error
	if !errors.As(got, &cause) || !strings.Contains(got.Error(), err.Error()) {
		t.Errorf("the original error is lost: %q", got)
	}
	other := errors.New("unexpected EOF")
	if FetchError(address, other) != other {
		t.Error("an error it does not know is returned as it is")
	}
}
