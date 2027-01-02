// Package wscheck tests whether an agent's WebSocket endpoint can be opened and behaves as the
// standard (RFC 6455) says. It sends a message only when the caller asks for one.
package wscheck

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/httpcheck"
	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// Verdicts of a report.
const (
	Answers       = "answers-websocket"
	DoesNotAnswer = "failed"
)

// The names of the steps after reach's.
const (
	StepOpen        = "WebSocket"
	StepAccess      = "Access"
	StepOrigin      = "Origin"
	StepSubprotocol = "Subprotocol"
	StepPing        = "Ping"
	StepSend        = "Send"
	StepClose       = "Close"
)

const (
	foreignOrigin = "https://clearsignal-probe.invalid"
	acceptGUID    = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	maxFrame      = 64 << 10
	// maxFrames is how many frames are read while waiting for one kind.
	maxFrames = 20

	opText, opBinary, opClose, opPing, opPong = 0x1, 0x2, 0x8, 0x9, 0xA
)

// SendRequest is a message to send.
type SendRequest struct {
	Text      string
	ShowReply bool
}

// Options says what to check.
type Options struct {
	httpcheck.Options
	// Subprotocol is offered and has to be agreed; empty offers none.
	Subprotocol string
	// Send is the message to send; nil sends nothing.
	Send *SendRequest
}

var reserved = []string{"host", "connection", "upgrade", "content-length", "origin", "sec-websocket-key", "sec-websocket-version", "sec-websocket-protocol", "sec-websocket-accept", "sec-websocket-extensions"}

type run struct {
	*httpcheck.Run
	opts    Options
	client  *http.Client
	limits  lifecheck.Limits
	refused bool
}

// Run checks the address. An error means nothing could be tried.
func Run(ctx context.Context, opts Options) (*interop.Report, error) {
	started := time.Now()
	base, err := httpcheck.New(ctx, opts.Options, "websocket", reserved, []string{"ws", "wss", "http", "https"})
	if err != nil {
		return nil, err
	}
	if opts.Send != nil && opts.Send.Text == "" {
		return nil, fmt.Errorf("give the text of the message")
	}
	if strings.ContainsAny(opts.Subprotocol, " ,\r\n") {
		return nil, fmt.Errorf("give one subprotocol, without spaces or commas")
	}
	r := &run{Run: base, opts: opts}
	r.Report.Verdict = DoesNotAnswer
	r.Report.NotCovered = []string{"sending a message", "what the messages mean: there is no contract to compare with", "large and fragmented messages"}
	if opts.Send != nil {
		r.Report.NotCovered[0] = "whether the reply is right"
	}
	// the upgrade is HTTP/1.1; HTTP/2 has another way that few servers offer
	cfg := r.TLS.Clone()
	cfg.NextProtos = []string{"http/1.1"}
	var protocols http.Protocols
	protocols.SetHTTP1(true)
	transport := &http.Transport{TLSClientConfig: cfg, Protocols: &protocols}
	defer transport.CloseIdleConnections()
	r.client = &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	if r.Reach("CS-WS", "use a ws:// address") {
		r.endpoint()
	}
	names := []string{StepOpen, StepAccess, StepOrigin, StepPing, StepClose, lifecheck.StepName}
	if opts.Send != nil {
		names = append(names, StepSend)
	}
	r.SkipTheRest("CS-WS-016", names...)
	for _, s := range seccheck.Token(r.Headers, time.Now()) {
		r.Add(s, time.Now())
	}
	if step, ok := r.limits.Step(); ok {
		r.Add(step, time.Now())
	}
	r.Report.Words = r.words()
	r.Report.Scope = interop.ScopeLine(started, slices.Collect(maps.Keys(opts.Options.Headers)), opts.Options.TLS.ClientCertFile != "")
	return r.Report, ctx.Err()
}

type socket struct {
	body   io.ReadWriteCloser
	cancel context.CancelFunc
	timer  *time.Timer
}

func (s *socket) close() {
	s.timer.Stop()
	_ = s.body.Close()
	s.cancel()
}

// deadline closes the connection when nothing comes, which ends a read that would wait for ever.
func (s *socket) deadline(d time.Duration) { s.timer.Reset(d) }

type handshake struct {
	status   int
	header   http.Header
	socket   *socket
	problems []string
}

func (r *run) dial(headers http.Header, origin string) (handshake, error) {
	u := *r.URL
	switch u.Scheme {
	case "ws":
		u.Scheme = "http"
	case "wss":
		u.Scheme = "https"
	}
	ctx, cancel := context.WithCancel(r.Ctx)
	timer := time.AfterFunc(r.Opts.Timeout, cancel)
	fail := func(err error) (handshake, error) {
		timer.Stop()
		cancel()
		return handshake{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fail(err)
	}
	key := make([]byte, 16)
	if _, err := rand.Read(key); err != nil {
		return fail(err)
	}
	nonce := base64.StdEncoding.EncodeToString(key)
	req.Header = headers.Clone()
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", nonce)
	req.Header.Set("User-Agent", "clrsig")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if r.opts.Subprotocol != "" {
		req.Header.Set("Sec-WebSocket-Protocol", r.opts.Subprotocol)
	}
	res, err := r.client.Do(req)
	if err != nil {
		return fail(err)
	}
	r.limits.Note(res)
	h := handshake{status: res.StatusCode, header: res.Header}
	body, ok := res.Body.(io.ReadWriteCloser)
	if res.StatusCode != http.StatusSwitchingProtocols || !ok {
		_ = res.Body.Close()
		timer.Stop()
		cancel()
		return h, nil
	}
	// cancelling the request does not end a read on an upgraded connection: closing it does
	timer.Stop()
	h.socket = &socket{body: body, cancel: cancel, timer: time.AfterFunc(r.Opts.Timeout, func() { _ = body.Close() })}
	// the standard fixes this answer to the key, so that no other server can give it by accident
	sum := sha1.Sum([]byte(nonce + acceptGUID))
	if res.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(sum[:]) {
		h.problems = append(h.problems, "Sec-WebSocket-Accept does not answer the key")
	}
	if !strings.EqualFold(res.Header.Get("Upgrade"), "websocket") {
		h.problems = append(h.problems, "no Upgrade: websocket header")
	}
	if agreed := res.Header.Get("Sec-WebSocket-Protocol"); agreed != "" && agreed != r.opts.Subprotocol {
		h.problems = append(h.problems, "it agreed on a subprotocol that was not offered: "+agreed)
	}
	return h, nil
}

func denied(status int) bool {
	return status == http.StatusUnauthorized || status == http.StatusForbidden
}

func (r *run) endpoint() {
	started := time.Now()
	r.Doing("opening the WebSocket")
	h, err := r.dial(r.Headers, "")
	switch {
	case err != nil:
		r.Add(interop.Step{Name: StepOpen, Status: interop.Failed, CheckID: "CS-WS-004", Detail: err.Error(),
			Why: "The port is open, and no answer to the opening request came.", Fix: "Check the port and the path."}, started)
		return
	case denied(h.status):
		r.refused = true
		r.Add(interop.Step{Name: StepAccess, Status: interop.Failed, CheckID: "CS-WS-011", Detail: fmt.Sprintf("the opening request is refused with %d", h.status),
			Why: "Without access nothing else can be checked.", Fix: "Give the credential with --header-env, or check what it is allowed to do."}, started)
		if len(r.Headers) == 0 {
			r.invented()
		}
		return
	case h.socket == nil:
		r.Add(interop.Step{Name: StepOpen, Status: interop.Failed, CheckID: "CS-WS-004", Detail: fmt.Sprintf("answered HTTP %d and did not switch to WebSocket", h.status),
			Why: "A WebSocket client cannot connect.", Fix: "Check the path, and that a proxy in front passes the Upgrade header through."}, started)
		return
	}
	s := h.socket
	defer s.close()
	if len(h.problems) > 0 {
		r.Add(interop.Step{Name: StepOpen, Status: interop.Failed, CheckID: "CS-WS-005", Detail: strings.Join(h.problems, "; "),
			Why: "A client that follows the standard drops the connection.", Fix: "Use a WebSocket library for the opening handshake."}, started)
		return
	}
	r.Report.Verdict = Answers
	r.Add(interop.Step{Name: StepOpen, Status: interop.Passed, Detail: "the opening handshake is answered as RFC 6455 says"}, started)
	r.access()
	r.origin()
	r.subprotocol(h)
	r.talk(s)
	r.broken()
}

func (r *run) access() {
	started := time.Now()
	open := func() {
		r.Add(interop.Step{Name: StepAccess, Status: interop.Passed, CheckID: "CS-WS-009", Detail: "it opens without a credential: anyone who can reach it can use it"}, started)
	}
	if len(r.Headers) == 0 {
		open()
		return
	}
	h, err := r.dial(http.Header{}, "")
	if h.socket != nil {
		h.socket.close()
		open()
		return
	}
	if err != nil || !denied(h.status) {
		r.Add(interop.Step{Name: StepAccess, Status: interop.NotChecked, CheckID: "CS-WS-016", Detail: "what happens without the headers could not be told"}, started)
		return
	}
	r.Add(interop.Step{Name: StepAccess, Status: interop.Passed, CheckID: "CS-WS-008", Detail: fmt.Sprintf("without a credential it is refused with %d", h.status)}, started)
	r.invented()
}

// invented opens with a token that cannot be valid.
func (r *run) invented() {
	started := time.Now()
	r.Doing("trying a made-up token")
	r.Add(seccheck.Each(func(token string) interop.Step {
		h, err := r.dial(seccheck.Fake(r.Headers, token), "")
		if h.socket != nil {
			h.socket.close()
		}
		if err != nil && h.socket == nil {
			return seccheck.Unknown(err.Error())
		}
		return seccheck.Tried(h.socket != nil, h.status, fmt.Sprintf("HTTP %d", h.status))
	}), started)
}

func (r *run) origin() {
	started := time.Now()
	r.Doing("trying a foreign web page")
	h, err := r.dial(r.Headers, foreignOrigin)
	switch {
	case h.socket != nil:
		h.socket.close()
		r.Add(interop.Step{Name: StepOrigin, Status: interop.Warned, CheckID: "CS-WS-010", Detail: "a connection from a foreign web page is accepted",
			Why: "A page in a user's browser can open it and, with cookies, act as that user.", Fix: "Check the Origin header and refuse what you do not expect."}, started)
	case err != nil:
		r.Add(interop.Step{Name: StepOrigin, Status: interop.NotChecked, CheckID: "CS-WS-016", Detail: err.Error()}, started)
	default:
		r.Add(interop.Step{Name: StepOrigin, Status: interop.Passed, Detail: fmt.Sprintf("a connection from a foreign web page is refused with %d", h.status)}, started)
	}
}

func (r *run) subprotocol(h handshake) {
	if r.opts.Subprotocol == "" {
		return
	}
	started := time.Now()
	if h.header.Get("Sec-WebSocket-Protocol") != r.opts.Subprotocol {
		r.Add(interop.Step{Name: StepSubprotocol, Status: interop.Failed, CheckID: "CS-WS-014", Detail: r.opts.Subprotocol + " was offered and not agreed",
			Why: "The two sides do not know they speak the same thing.", Fix: "Answer with Sec-WebSocket-Protocol naming it."}, started)
		return
	}
	r.Add(interop.Step{Name: StepSubprotocol, Status: interop.Passed, Detail: r.opts.Subprotocol + " is agreed"}, started)
}

// talk pings, sends the message when one was asked for, and closes.
func (r *run) talk(s *socket) {
	started := time.Now()
	r.Doing("sending a ping")
	s.deadline(r.Opts.Timeout)
	err := writeFrame(s.body, opPing, []byte("clrsig"))
	if err == nil {
		_, _, err = wait(s.body, opPong)
	}
	if err != nil {
		r.Add(interop.Step{Name: StepPing, Status: interop.Warned, CheckID: "CS-WS-012", Detail: "a ping was not answered: " + err.Error(),
			Why: "A client cannot tell a quiet connection from a dead one.", Fix: "Answer a ping with a pong."}, started)
		return
	}
	r.Add(interop.Step{Name: StepPing, Status: interop.Passed, Detail: "a ping is answered"}, started)

	if r.opts.Send != nil {
		r.send(s)
	}

	started = time.Now()
	r.Doing("closing")
	s.deadline(r.Opts.Timeout)
	// 1000 is a normal close
	err = writeFrame(s.body, opClose, binary.BigEndian.AppendUint16(nil, 1000))
	if err == nil {
		_, _, err = wait(s.body, opClose)
	}
	if err != nil {
		r.Add(interop.Step{Name: StepClose, Status: interop.Warned, CheckID: "CS-WS-013", Detail: "a close was not answered: " + err.Error(),
			Why: "Both sides should know the connection ended.", Fix: "Answer a close frame with a close frame."}, started)
		return
	}
	r.Add(interop.Step{Name: StepClose, Status: interop.Passed, Detail: "a close is answered"}, started)
}

func (r *run) send(s *socket) {
	started := time.Now()
	r.Doing("sending the message")
	s.deadline(r.Opts.Timeout)
	err := writeFrame(s.body, opText, []byte(r.opts.Send.Text))
	var reply []byte
	var kind byte
	if err == nil {
		kind, reply, err = wait(s.body, opText, opBinary)
	}
	if err != nil {
		r.Add(interop.Step{Name: StepSend, Status: interop.Warned, CheckID: "CS-WS-015", Detail: "no reply to the message: " + err.Error(),
			Why: "Not every endpoint replies; if this one should, a caller would wait in vain.", Fix: "Check that the message is one it answers."}, started)
		return
	}
	call := &interop.Call{Method: "message", Status: fmt.Sprintf("a reply of %d bytes", len(reply))}
	if r.opts.Send.ShowReply && kind == opText && utf8.Valid(reply) {
		call.Reply = interop.CleanLong(r.Hide(redact.Credentials(string(reply))))
	}
	r.Report.Call = call
	r.Add(interop.Step{Name: StepSend, Status: interop.Passed, Detail: "the message got " + call.Status}, started)
}

// writeFrame sends one final frame. A client masks what it sends.
func writeFrame(w io.Writer, op byte, payload []byte) error {
	frame := []byte{0x80 | op}
	switch n := len(payload); {
	case n < 126:
		frame = append(frame, 0x80|byte(n))
	case n <= 0xFFFF:
		frame = binary.BigEndian.AppendUint16(append(frame, 0x80|126), uint16(n))
	default:
		return errors.New("the message is longer than 65535 bytes")
	}
	var mask [4]byte
	if _, err := rand.Read(mask[:]); err != nil {
		return err
	}
	frame = append(frame, mask[:]...)
	for i, b := range payload {
		frame = append(frame, b^mask[i%4])
	}
	_, err := w.Write(frame)
	return err
}

func readFrame(rd io.Reader) (op byte, payload []byte, err error) {
	var head [2]byte
	if _, err = io.ReadFull(rd, head[:]); err != nil {
		return 0, nil, err
	}
	op = head[0] & 0x0F
	if head[1]&0x80 != 0 {
		return 0, nil, errors.New("the server masked a frame, which the standard forbids")
	}
	n := uint64(head[1] & 0x7F)
	switch n {
	case 126:
		var size [2]byte
		if _, err = io.ReadFull(rd, size[:]); err != nil {
			return 0, nil, err
		}
		n = uint64(binary.BigEndian.Uint16(size[:]))
	case 127:
		var size [8]byte
		if _, err = io.ReadFull(rd, size[:]); err != nil {
			return 0, nil, err
		}
		n = binary.BigEndian.Uint64(size[:])
	}
	if n > maxFrame {
		return 0, nil, fmt.Errorf("a frame of more than %d bytes", maxFrame)
	}
	payload = make([]byte, n)
	_, err = io.ReadFull(rd, payload)
	return op, payload, err
}

// wait reads until a frame of one of the kinds comes; a server may speak first.
func wait(rw io.ReadWriter, kinds ...byte) (byte, []byte, error) {
	for range maxFrames {
		op, payload, err := readFrame(rw)
		if err != nil {
			return 0, nil, errors.New("nothing came")
		}
		for _, k := range kinds {
			if op == k {
				return op, payload, nil
			}
		}
		switch op {
		case opPing:
			if err := writeFrame(rw, opPong, payload); err != nil {
				return 0, nil, err
			}
		case opClose:
			return 0, nil, errors.New("the server closed the connection")
		}
	}
	return 0, nil, fmt.Errorf("%d other frames came first", maxFrames)
}

func (r *run) words() string {
	switch {
	case r.Report.Verdict == Answers:
		return "answers as WebSocket"
	case r.refused:
		return "refused access, so WebSocket could not be checked"
	}
	return "did not answer as WebSocket"
}
