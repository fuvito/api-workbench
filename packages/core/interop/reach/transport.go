package reach

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
)

// Transport shows the client certificate only to the scheme and host the user gave. An agent can
// name any other host, and one that asks for a certificate would learn who the caller is.
type Transport struct {
	own, others *http.Transport
	origin      string
	// Limits is what the given host said when it limited the caller.
	Limits lifecheck.Limits
}

// NewTransport is base for the host of given, and base without the certificate for every other.
func NewTransport(base *http.Transport, given *url.URL) *Transport {
	others := base.Clone()
	if others.TLSClientConfig == nil {
		others.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	others.TLSClientConfig.Certificates, others.TLSClientConfig.GetClientCertificate = nil, nil
	return &Transport{own: base, others: others, origin: origin(given)}
}

func origin(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	return strings.ToLower(u.Scheme + "://" + net.JoinHostPort(u.Hostname(), port))
}

// RoundTrip implements http.RoundTripper.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if origin(req.URL) == t.origin {
		res, err := t.own.RoundTrip(req)
		t.Limits.Note(res)
		return res, err
	}
	return t.others.RoundTrip(req)
}

// CloseIdleConnections closes those of both.
func (t *Transport) CloseIdleConnections() {
	t.own.CloseIdleConnections()
	t.others.CloseIdleConnections()
}
