package openapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
)

// Limits of the search for the spec behind a documentation page. The search sends requests nobody typed,
// so it is kept small: a page and a few of its scripts, a handful of usual addresses, one deadline.
const (
	discoverMaxRequests = 12
	discoverMaxBytes    = 2 << 20
	discoverMaxScripts  = 3
	discoverMaxRedirect = 5
	discoverTimeout     = 30 * time.Second
)

// Candidate is a place where a spec may be. A candidate on the page's own host is fetched and checked, so
// it carries what the document says about itself. One on another host is listed, never fetched: the
// person decides.
type Candidate struct {
	// Address is the direct address of the spec.
	Address string
	// From says how it was found: "the page's settings", "the settings address" or "a usual address".
	From string
	// Title, Version and Operations come from the document; empty and 0 for a candidate that was not fetched.
	Title, Version string
	Operations     int
	// Checked is true when the address was fetched and is an OpenAPI or Swagger document.
	Checked bool
	// OtherHost is true when the address is not on the page's host. It was not fetched.
	OtherHost bool
	// Example is true for the Petstore that an untouched Swagger UI points at: not the API of the page.
	Example bool
}

// Attempt is one request of the search and how it ended, for the message when nothing is found.
type Attempt struct {
	Address string
	Result  string
}

// Discovery is what the search for a spec behind a page found.
type Discovery struct {
	Candidates []Candidate
	// Tried lists every request that was sent, in order.
	Tried []Attempt
}

// ErrNoPageAddress is returned for an address that is not an http or https address.
var ErrNoPageAddress = errors.New("a documentation page needs an http or https address")

var (
	reSwaggerURL  = regexp.MustCompile(`(?s)\burl\s*:\s*["']([^"'\s]+)["']`)
	reSwaggerURLs = regexp.MustCompile(`(?s)\burls\s*:\s*\[(.*?)\]`)
	reConfigURL   = regexp.MustCompile(`\bconfigUrl\s*:\s*["']([^"'\s]+)["']`)
	reRedocURL    = regexp.MustCompile(`(?i)\bspec-url\s*=\s*["']([^"'\s]+)["']`)
	reScriptSrc   = regexp.MustCompile(`(?i)<script[^>]*\bsrc\s*=\s*["']([^"']+)["']`)
)

// usualSpecPaths are where the common servers publish the spec, on the page's own host.
var usualSpecPaths = []string{
	"/openapi.json", "/openapi.yaml", "/v3/api-docs", "/v2/api-docs", "/swagger.json",
	"/swagger/v1/swagger.json", "/api-docs",
}

// FindSpecCandidates looks for the spec file behind a documentation page (Swagger UI, ReDoc, FastAPI's
// /docs and the like). It reads the known settings of the page and of the scripts it loads from its own
// host, then the address such a page names for its settings, then a short list of usual addresses, and
// accepts a candidate only when it is an OpenAPI or Swagger document. It never picks one: the caller lists
// the candidates and the person chooses. client may be nil.
//
// It sends GET requests only, with no credentials or cookies. It never fetches an address on another host,
// and a page on a public host cannot make it reach a private or loopback address.
func FindSpecCandidates(ctx context.Context, client *http.Client, pageAddress string) (Discovery, error) {
	page, err := url.Parse(strings.TrimSpace(pageAddress))
	if err != nil || (page.Scheme != "http" && page.Scheme != "https") || page.Host == "" {
		return Discovery{}, ErrNoPageAddress
	}
	ctx, cancel := context.WithTimeout(ctx, discoverTimeout)
	defer cancel()

	f := &finder{ctx: ctx, host: page.Host}
	if client == nil {
		client = safeClient(allowsPrivate(ctx, page.Hostname()))
	}
	f.client = client

	body, final, ok := f.get(page.String())
	if !ok {
		return f.result(), nil
	}
	f.host = final.Host
	// A script that names the page itself must not have it fetched again.
	f.seen = map[string]bool{page.String(): true, final.String(): true}
	pageText := string(body)

	var named []string // addresses the page or its scripts name, in the order read
	named = append(named, specAddressesIn(pageText, final)...)
	var configs []string
	configs = append(configs, configAddressesIn(pageText, final)...)
	for _, src := range scriptAddresses(pageText, final) {
		if script, scriptFinal, ok := f.get(src); ok {
			named = append(named, specAddressesIn(string(script), scriptFinal)...)
			configs = append(configs, configAddressesIn(string(script), scriptFinal)...)
		}
	}
	for _, c := range configs {
		if cfg, cfgFinal, ok := f.get(c); ok {
			named = append(named, specAddressesInConfig(cfg, cfgFinal)...)
		}
	}
	for _, a := range named {
		f.consider(a, "the page's settings")
	}
	origin := &url.URL{Scheme: final.Scheme, Host: final.Host}
	for _, p := range usualSpecPaths {
		f.consider(origin.ResolveReference(&url.URL{Path: p}).String(), "a usual address")
	}
	return f.result(), nil
}

type finder struct {
	ctx      context.Context
	client   *http.Client
	host     string
	requests int
	seen     map[string]bool
	cands    []Candidate
	tried    []Attempt
}

func (f *finder) result() Discovery { return Discovery{Candidates: f.cands, Tried: f.tried} }

// get fetches one address within the limits. ok is false when nothing usable came back.
func (f *finder) get(address string) (body []byte, final *url.URL, ok bool) {
	if f.requests >= discoverMaxRequests {
		return nil, nil, false
	}
	f.requests++
	req, err := http.NewRequestWithContext(f.ctx, http.MethodGet, address, nil)
	if err != nil {
		f.tried = append(f.tried, Attempt{address, "not an address"})
		return nil, nil, false
	}
	req.Header.Set("Accept", "application/json, application/yaml, text/yaml, text/html;q=0.5, */*;q=0.1")
	req.Header.Set("User-Agent", "clrsig")
	resp, err := f.client.Do(req)
	if err != nil {
		f.tried = append(f.tried, Attempt{address, "no answer: " + shortErr(err)})
		return nil, nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		f.tried = append(f.tried, Attempt{address, fmt.Sprintf("the server answered %d", resp.StatusCode)})
		return nil, nil, false
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, discoverMaxBytes+1))
	if err != nil || len(data) > discoverMaxBytes {
		f.tried = append(f.tried, Attempt{address, "too large or unreadable"})
		return nil, nil, false
	}
	f.tried = append(f.tried, Attempt{address, "read"})
	return data, resp.Request.URL, true
}

// consider adds a candidate. One on another host is listed without being fetched; one on the page's host
// is fetched and kept only when it is a spec.
func (f *finder) consider(address, from string) {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return
	}
	u.Fragment = ""
	key := u.String()
	if f.seen == nil {
		f.seen = map[string]bool{}
	}
	if f.seen[key] {
		return
	}
	f.seen[key] = true
	example := isExampleHost(u.Hostname())
	if u.Host != f.host {
		f.cands = append(f.cands, Candidate{Address: key, From: from, OtherHost: true, Example: example})
		return
	}
	data, final, ok := f.get(key)
	if !ok {
		return
	}
	info, isSpec := describeSpec(data)
	if !isSpec {
		f.tried[len(f.tried)-1].Result = "read, but not an OpenAPI or Swagger document"
		return
	}
	f.cands = append(f.cands, Candidate{
		Address: final.String(), From: from, Title: info.title, Version: info.version, Operations: info.operations,
		Checked: true, OtherHost: final.Host != f.host, Example: example,
	})
}

type specInfo struct {
	title, version string
	operations     int
}

// describeSpec reports whether data is an OpenAPI 3 or Swagger 2 document (JSON or YAML) and what it says
// about itself. It is lenient on purpose: a spec with faults is still the spec the person is looking for.
func describeSpec(data []byte) (specInfo, bool) {
	var doc struct {
		OpenAPI string `yaml:"openapi"`
		Swagger string `yaml:"swagger"`
		Info    struct {
			Title   string `yaml:"title"`
			Version string `yaml:"version"`
		} `yaml:"info"`
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return specInfo{}, false
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.") && !strings.HasPrefix(doc.Swagger, "2.") {
		return specInfo{}, false
	}
	n := 0
	for _, item := range doc.Paths {
		for method := range item {
			switch strings.ToLower(method) {
			case "get", "put", "post", "delete", "options", "head", "patch", "trace":
				n++
			}
		}
	}
	return specInfo{title: doc.Info.Title, version: doc.Info.Version, operations: n}, true
}

// specAddressesIn reads the spec addresses a page or a script names: Swagger UI's url and urls, ReDoc's
// spec-url. Relative addresses are resolved against where the text was read.
func specAddressesIn(text string, base *url.URL) []string {
	var out []string
	add := func(ref string) {
		if abs := resolve(base, ref); abs != "" {
			out = append(out, abs)
		}
	}
	for _, m := range reSwaggerURLs.FindAllStringSubmatch(text, -1) {
		for _, u := range reSwaggerURL.FindAllStringSubmatch(m[1], -1) {
			add(u[1])
		}
	}
	// a single url that is not inside a urls list
	stripped := reSwaggerURLs.ReplaceAllString(text, "")
	for _, m := range reSwaggerURL.FindAllStringSubmatch(stripped, -1) {
		add(m[1])
	}
	for _, m := range reRedocURL.FindAllStringSubmatch(text, -1) {
		add(m[1])
	}
	return out
}

// configAddressesIn reads the address Swagger UI is told to load its settings from (configUrl).
func configAddressesIn(text string, base *url.URL) []string {
	var out []string
	for _, m := range reConfigURL.FindAllStringSubmatch(text, -1) {
		if abs := resolve(base, m[1]); abs != "" {
			out = append(out, abs)
		}
	}
	return out
}

// specAddressesInConfig reads the settings document a server such as Springdoc publishes: a url, or urls
// with a url each.
func specAddressesInConfig(data []byte, base *url.URL) []string {
	var cfg struct {
		URL  string `yaml:"url"`
		URLs []struct {
			URL string `yaml:"url"`
		} `yaml:"urls"`
	}
	if yaml.Unmarshal(data, &cfg) != nil {
		return nil
	}
	var out []string
	if abs := resolve(base, cfg.URL); abs != "" {
		out = append(out, abs)
	}
	for _, u := range cfg.URLs {
		if abs := resolve(base, u.URL); abs != "" {
			out = append(out, abs)
		}
	}
	return out
}

// scriptAddresses are the scripts a page loads from its own host, the ones that most often hold the
// settings first, up to the limit.
func scriptAddresses(page string, base *url.URL) []string {
	var first, rest []string
	for _, m := range reScriptSrc.FindAllStringSubmatch(page, -1) {
		abs := resolve(base, m[1])
		if abs == "" {
			continue
		}
		if u, err := url.Parse(abs); err != nil || u.Host != base.Host {
			continue
		}
		name := strings.ToLower(abs)
		if strings.Contains(name, "initializer") || strings.Contains(name, "config") || strings.Contains(name, "swagger-ui-init") {
			first = append(first, abs)
		} else {
			rest = append(rest, abs)
		}
	}
	all := append(first, rest...)
	if len(all) > discoverMaxScripts {
		all = all[:discoverMaxScripts]
	}
	return all
}

func resolve(base *url.URL, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	abs := base.ResolveReference(u)
	if abs.Scheme != "http" && abs.Scheme != "https" {
		return ""
	}
	return abs.String()
}

// isExampleHost is true for Swagger's own example server, which an untouched Swagger UI points at.
func isExampleHost(host string) bool {
	host = strings.ToLower(host)
	return host == "petstore.swagger.io" || host == "petstore3.swagger.io"
}

func shortErr(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	msg := err.Error()
	if len(msg) > 100 {
		msg = msg[:100] + "…"
	}
	return msg
}

// safeClient is a client that follows a few redirects and, unless the page is itself on a private or
// loopback address, refuses to connect to one: a public page must not be able to make the app reach the
// local network. It sends no cookies.
func safeClient(allowPrivate bool) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	if !allowPrivate {
		dialer.Control = func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(host); ip != nil && isPrivateIP(ip) {
				return errors.New("a public page may not make this reach a private address")
			}
			return nil
		}
	}
	return &http.Client{
		Transport: &http.Transport{DialContext: dialer.DialContext, Proxy: http.ProxyFromEnvironment},
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= discoverMaxRedirect {
				return errors.New("too many redirects")
			}
			return nil
		},
	}
}

// allowsPrivate is true when the page is on this machine or a private network: then its own address
// is a private one and that is what the person is working with.
func allowsPrivate(ctx context.Context, host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return isPrivateIP(ip)
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return false
	}
	for _, ip := range ips {
		if !isPrivateIP(ip.IP) {
			return false
		}
	}
	return true
}

func isPrivateIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified()
}
