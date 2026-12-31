package mcpcheck

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

// maxBody is the most that is read of one answer.
const maxBody = 8 << 20

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	// Data may be any JSON value.
	Data json.RawMessage `json:"data"`
}

// supported is the list of versions an UnsupportedProtocolVersion error carries.
func (e *rpcError) supported() []string {
	var data struct {
		Supported []string `json:"supported"`
	}
	_ = json.Unmarshal(e.Data, &data)
	return data.Supported
}

// answer is what one POST gave back, as it was sent.
type answer struct {
	status int
	header http.Header
	// message is the JSON-RPC response to the request; nil when there was none.
	message *struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id"`
		Result  json.RawMessage `json:"result"`
		Error   *rpcError       `json:"error"`
	}
}

// what describes the answer for a report line.
func (a answer) what() string {
	switch {
	case a.message != nil && a.message.Error != nil:
		return fmt.Sprintf("HTTP %d with JSON-RPC error %d: %s", a.status, a.message.Error.Code, a.message.Error.Message)
	case a.message != nil:
		return fmt.Sprintf("HTTP %d with a JSON-RPC result", a.status)
	}
	return fmt.Sprintf("HTTP %d with Content-Type %q and no JSON-RPC answer", a.status, a.header.Get("Content-Type"))
}

// post sends one message. The answer is JSON or an event stream; both are read until the response
// to id arrives. A message without an id is a notification.
func (r *run) post(ctx context.Context, id any, method string, params map[string]any, headers http.Header) (answer, error) {
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if id != nil {
		msg["id"] = id
	}
	if params != nil {
		msg["params"] = params
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return answer{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url.String(), bytes.NewReader(body))
	if err != nil {
		return answer{}, err
	}
	for name, values := range headers {
		req.Header[name] = values
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("User-Agent", "clrsig")
	res, err := r.client.Do(req)
	if err != nil {
		return answer{}, err
	}
	defer func() { _ = res.Body.Close() }()

	a := answer{status: res.StatusCode, header: res.Header}
	if id == nil {
		return a, nil
	}
	want, _ := json.Marshal(id)
	read := func(data []byte) bool {
		var m = a.message
		if json.Unmarshal(data, &m) != nil || m == nil || m.JSONRPC != "2.0" || (m.Result == nil && m.Error == nil) {
			return false
		}
		// an error about a message that could not be read carries no id
		if string(m.ID) != string(want) && !(m.Error != nil && (len(m.ID) == 0 || string(m.ID) == "null")) {
			return false
		}
		a.message = m
		return true
	}
	limited := io.LimitReader(res.Body, maxBody)
	if kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type")); kind == "text/event-stream" {
		lines := bufio.NewScanner(limited)
		lines.Buffer(make([]byte, 64<<10), maxBody)
		var data strings.Builder
		for lines.Scan() {
			line := lines.Text()
			if rest, ok := strings.CutPrefix(line, "data:"); ok {
				data.WriteString(strings.TrimPrefix(rest, " "))
			} else if line == "" {
				if read([]byte(data.String())) {
					return a, nil
				}
				data.Reset()
			}
		}
		read([]byte(data.String()))
		return a, nil
	}
	data, err := io.ReadAll(limited)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return a, err
	}
	read(data)
	return a, nil
}

// oldTransport says whether the URL is a server of the deprecated HTTP+SSE transport: a GET opens
// a stream whose first event is named endpoint.
func (r *run) oldTransport(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.url.String(), nil)
	if err != nil {
		return false
	}
	for name, values := range r.headers {
		req.Header[name] = values
	}
	req.Header.Set("Accept", "text/event-stream")
	res, err := r.client.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		return false
	}
	lines := bufio.NewScanner(io.LimitReader(res.Body, maxBody))
	for lines.Scan() {
		if name, ok := strings.CutPrefix(lines.Text(), "event:"); ok {
			return strings.TrimSpace(name) == "endpoint"
		}
		if lines.Text() == "" {
			break
		}
	}
	return false
}
