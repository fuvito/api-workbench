package wscheck_test

import (
	"context"
	"crypto/sha1"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/httpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
	"github.com/fuvito/api-workbench/packages/core/interop/wscheck"
)

const token = "Bearer test-token-value"

type fault struct {
	token, anyOrigin, noPong, badAccept, anyFrame bool
}

// echo is a small WebSocket server: it answers pings and closes, and says a message back.
func echo(t *testing.T, f fault) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case f.token && r.Header.Get("Authorization") != token:
			w.WriteHeader(http.StatusUnauthorized)
			return
		case r.Header.Get("Origin") != "" && !f.anyOrigin:
			w.WriteHeader(http.StatusForbidden)
			return
		}
		conn, rw, err := w.(http.Hijacker).Hijack()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		sum := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		accept := base64.StdEncoding.EncodeToString(sum[:])
		if f.badAccept {
			accept = "nonsense"
		}
		answer := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n"
		if p := r.Header.Get("Sec-WebSocket-Protocol"); p == "agent.v1" {
			answer += "Sec-WebSocket-Protocol: " + p + "\r\n"
		}
		_, _ = rw.WriteString(answer + "\r\n")
		_ = rw.Flush()
		for {
			op, payload, err := read(rw)
			if err != nil {
				return
			}
			switch {
			case op == 0x3:
				// a frame of no defined type ends the connection
				if f.anyFrame {
					continue
				}
				return
			case op == 0x9 && f.noPong:
				continue
			case op == 0x9:
				op = 0xA
			}
			_, _ = rw.Write(append([]byte{0x80 | op, byte(len(payload))}, payload...))
			_ = rw.Flush()
			if op == 0x8 {
				return
			}
		}
	}))
	t.Cleanup(s.Close)
	return "ws" + strings.TrimPrefix(s.URL, "http")
}

// read reads one small masked frame, as a client sends it.
func read(r io.Reader) (byte, []byte, error) {
	var head [6]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return 0, nil, err
	}
	n := int(head[1] & 0x7F)
	if n == 126 {
		return 0, nil, io.ErrShortBuffer
	}
	payload := make([]byte, n)
	_, err := io.ReadFull(r, payload)
	for i := range payload {
		payload[i] ^= head[2+i%4]
	}
	return head[0] & 0x0F, payload, err
}

func check(t *testing.T, o wscheck.Options) *interop.Report {
	t.Helper()
	o.Timeout = time.Second
	r, err := wscheck.Run(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func ids(r *interop.Report) string {
	var out []string
	for _, s := range r.Steps {
		if s.CheckID != "" {
			out = append(out, s.CheckID)
		}
	}
	return strings.Join(out, " ")
}

func at(address string) httpcheck.Options { return httpcheck.Options{Address: address} }

func TestAGoodEndpoint(t *testing.T) {
	url := echo(t, fault{})
	r := check(t, wscheck.Options{Options: at(url)})
	if r.Verdict != wscheck.Answers || ids(r) != "CS-WS-007 CS-WS-009" || r.Call != nil {
		t.Errorf("%s: %s %+v", r.Words, ids(r), r.Steps)
	}
	r = check(t, wscheck.Options{Options: at(url), Subprotocol: "agent.v1", Send: &wscheck.SendRequest{Text: "hello", ShowReply: true}})
	if r.Call == nil || r.Call.Reply != "hello" || ids(r) != "CS-WS-007 CS-WS-009" {
		t.Errorf("%+v %s", r.Call, ids(r))
	}
}

func TestWhatIsWrongWithAnEndpoint(t *testing.T) {
	for name, c := range map[string]struct {
		f    fault
		sub  string
		want string
	}{
		"origin":      {fault{anyOrigin: true}, "", "CS-WS-010"},
		"pong":        {fault{noPong: true}, "", "CS-WS-012"},
		"accept":      {fault{badAccept: true}, "", "CS-WS-005"},
		"subprotocol": {fault{}, "other.v1", "CS-WS-014"},
		"refused":     {fault{token: true}, "", "CS-WS-011"},
	} {
		r := check(t, wscheck.Options{Options: at(echo(t, c.f)), Subprotocol: c.sub})
		if !strings.Contains(ids(r), c.want) {
			t.Errorf("%s: no %s in %s", name, c.want, ids(r))
		}
	}
	plain := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(plain.Close)
	if r := check(t, wscheck.Options{Options: at(plain.URL)}); r.Verdict != wscheck.DoesNotAnswer || !strings.Contains(ids(r), "CS-WS-004") {
		t.Errorf("%s", ids(r))
	}
}

func TestACredentialIsUsedAndNeverWritten(t *testing.T) {
	o := wscheck.Options{Options: at(echo(t, fault{token: true}))}
	o.Headers = map[string]string{"Authorization": token}
	o.Send = &wscheck.SendRequest{Text: "I hold " + token, ShowReply: true}
	r := check(t, o)
	if !strings.Contains(ids(r), "CS-WS-008") || r.Call == nil || strings.Contains(r.Markdown(), "test-token-value") {
		t.Errorf("%s\n%s", ids(r), r.Markdown())
	}
}

func TestLifecycle(t *testing.T) {
	for name, c := range map[string]struct {
		f    fault
		want string
	}{
		"ends on a broken frame": {fault{}, ""},
		"passes it over":         {fault{anyFrame: true}, "CS-LIFE-004"},
	} {
		var got []string
		for _, s := range check(t, wscheck.Options{Options: at(echo(t, c.f))}).Steps {
			if s.Name == lifecheck.StepName && s.CheckID != "" {
				got = append(got, s.CheckID)
			}
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: %v, want %q", name, got, c.want)
		}
	}
}
