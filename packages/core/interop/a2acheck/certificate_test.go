package a2acheck_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/interop/a2acheck"
)

// A card can name any host; that host must not learn who the caller is.
func TestTheClientCertificateStaysWithTheHostGiven(t *testing.T) {
	var certificates [2]atomic.Int32
	serve := func(i int, body func() string) *httptest.Server {
		s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			certificates[i].Add(int32(len(r.TLS.PeerCertificates)))
			_, _ = io.WriteString(w, body())
		}))
		s.TLS = &tls.Config{ClientAuth: tls.RequestClientCert}
		s.StartTLS()
		t.Cleanup(s.Close)
		return s
	}
	other := serve(1, func() string { return `{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"no"}}` })
	given := serve(0, func() string {
		return `{"name":"a","supportedInterfaces":[{"url":"` + other.URL + `/a2a","protocolBinding":"JSONRPC"}]}`
	})

	dir := t.TempDir()
	write := func(name, kind string, der []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "caller"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	private, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	files := executor.TLSFiles{CAFile: write("ca.pem", "CERTIFICATE", given.Certificate().Raw), ClientCertFile: write("cert.pem", "CERTIFICATE", der), ClientKeyFile: write("key.pem", "EC PRIVATE KEY", private)}

	r, err := a2acheck.Run(context.Background(), a2acheck.Options{Address: given.URL, TLS: files, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if certificates[0].Load() == 0 || certificates[1].Load() != 0 {
		t.Errorf("certificates seen: %d by the host given, %d by the other: %+v", certificates[0].Load(), certificates[1].Load(), r.Steps)
	}
}
