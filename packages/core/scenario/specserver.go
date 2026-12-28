package scenario

import (
	"net/url"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/openapi"
)

// specServers are the addresses a scenario's spec describes: the one baseUrl names and those the
// spec declares. It is nil when baseUrl names none, since there is then no telling another server
// apart and every step is compared.
func specServers(spec *openapi.Spec, baseURL string) map[string]bool {
	base := origin(baseURL)
	if base == "" {
		return nil
	}
	out := map[string]bool{base: true}
	for _, s := range spec.ServerURLs("") {
		out[origin(s)] = true
	}
	return out
}

// origin is host and port, with the names of this computer treated as one, or "" for a text that is
// no address. The scheme is left out: http and https of one host are one server.
func origin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "127.0.0.1" || host == "::1" {
		host = "localhost"
	}
	if port := u.Port(); port != "" && port != "80" && port != "443" {
		host += ":" + port
	}
	return host
}
