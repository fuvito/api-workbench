package restcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

const maxReply = 4000

// calls makes the calls the user named, and no other. The path of an operation is added to the base
// the spec declares, or to the address without a spec; the host is always the one the user gave.
func (r *run) calls(wanted []agentfile.Call) {
	for _, call := range wanted {
		if r.Ctx.Err() != nil {
			return
		}
		r.one(call)
	}
}

// request is the call as it is sent: path values in the path, the rest in the query for a call
// that only reads or where the spec says so, and otherwise in the body.
func (r *run) build(call agentfile.Call, input map[string]any) (method string, u *url.URL, body []byte, err error) {
	method, path := call.Method()
	rest := maps.Clone(input)
	if rest == nil {
		rest = map[string]any{}
	}
	for name, value := range input {
		if at := "{" + name + "}"; strings.Contains(path, at) {
			path = strings.ReplaceAll(path, at, url.PathEscape(fmt.Sprint(value)))
			delete(rest, name)
		}
	}
	if strings.Contains(path, "{") {
		return "", nil, nil, fmt.Errorf("the input gives no value for %s", path[strings.Index(path, "{"):])
	}
	base := r.URL.EscapedPath()
	if len(r.document) > 0 {
		base = r.base
	}
	u, err = url.Parse(r.URL.Scheme + "://" + r.URL.Host + strings.TrimSuffix(base, "/") + path)
	if err != nil {
		return "", nil, nil, err
	}
	query := url.Values{}
	inQuery := r.queryNames(call)
	for name, value := range rest {
		if call.Reads() || method == http.MethodDelete || inQuery[name] {
			query.Set(name, fmt.Sprint(value))
			delete(rest, name)
		}
	}
	u.RawQuery = query.Encode()
	if !call.Reads() && method != http.MethodDelete {
		var payload any = rest
		// a body that is not an object is given under this name
		if only, ok := rest["body"]; ok && len(rest) == 1 {
			payload = only
		}
		body, err = json.Marshal(payload)
	}
	return method, u, body, err
}

func (r *run) operation(call agentfile.Call) (*openapi3.T, *openapi3.Operation) {
	if len(r.document) == 0 {
		return nil, nil
	}
	doc, err := openapi3.NewLoader().LoadFromData(r.document)
	if err != nil || doc.Paths == nil {
		return nil, nil
	}
	method, path := call.Method()
	item := doc.Paths.Value(path)
	if item == nil {
		return doc, nil
	}
	return doc, item.GetOperation(method)
}

func (r *run) queryNames(call agentfile.Call) map[string]bool {
	out := map[string]bool{}
	if _, op := r.operation(call); op != nil {
		for _, p := range op.Parameters {
			if p.Value != nil && p.Value.In == openapi3.ParameterInQuery {
				out[p.Value.Name] = true
			}
		}
	}
	return out
}

func (r *run) do(method string, u *url.URL, body []byte) (answer, error) {
	ctx, cancel := context.WithTimeout(r.Ctx, r.Opts.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return answer{}, err
	}
	req.Header = r.Headers.Clone()
	req.Header.Set("Accept", "application/json, */*;q=0.5")
	req.Header.Set("User-Agent", "clrsig")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := r.client.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return answer{}, fmt.Errorf("no reply within %s", r.Opts.Timeout)
		}
		return answer{}, err
	}
	defer func() { _ = res.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(res.Body, maxBody))
	return answer{status: res.StatusCode, header: res.Header, body: data}, nil
}

// fits says how a reply breaks the schema the spec declares for its status, if it declares one.
func (r *run) fits(call agentfile.Call, a answer) string {
	_, op := r.operation(call)
	if op == nil || op.Responses == nil {
		return ""
	}
	ref := op.Responses.Status(a.status)
	if ref == nil || ref.Value == nil {
		return ""
	}
	media := ref.Value.Content.Get("application/json")
	if media == nil || media.Schema == nil || media.Schema.Value == nil {
		return ""
	}
	var value any
	if json.Unmarshal(a.body, &value) != nil {
		return "the spec says the reply is JSON, and it is not"
	}
	var wrong *openapi3.SchemaError
	if err := media.Schema.Value.VisitJSON(value); errors.As(err, &wrong) {
		// the reason only: the reply may hold anything
		return fmt.Sprintf("the reply does not fit the spec at /%s: the rule %q is broken", strings.Join(wrong.JSONPointer(), "/"), wrong.SchemaField)
	}
	return ""
}

func (r *run) one(call agentfile.Call) {
	c := interop.NewCall(r.Report, "rest", call.Operation, call.Expect, func(text string) string { return redact.Excerpt(r.Hide(text), maxReply) })
	defer c.Done()
	method, u, body, err := r.build(call, call.Input)
	if err != nil {
		c.Add(interop.Failed, "CS-CALL-001", err.Error(), "Nothing was sent.", "Correct the input.")
		return
	}
	r.Doing("waiting for " + interop.Clean(call.Operation))
	plain := r.Headers
	defer func() { r.Headers = plain }()
	if call.IdempotencyKey {
		r.Headers = plain.Clone()
		r.Headers.Set(interop.IdempotencyHeader, interop.IdempotencyKey())
	}
	a, err := r.do(method, u, body)
	if err != nil {
		c.Unsuccessful(err.Error())
		return
	}
	c.Result.Reply = interop.CleanLong(r.Hide(redact.Excerpt(string(a.body), maxReply)))
	said := fmt.Sprintf("HTTP %d", a.status)
	if c.Refusal(a.status >= 400 && a.status < 500, said) {
		return
	}
	if a.status < 200 || a.status >= 300 {
		c.Unsuccessful(said)
	} else {
		if problem := r.fits(call, a); problem != "" {
			c.Add(interop.Failed, "CS-CALL-002", problem, "A client built from the spec misreads the reply.", "Make the reply and the spec agree.")
		}
		c.Lacks(string(a.body), call.Contains)
		if call.Again {
			c.Repeated(string(a.body), r.again(call, method, u, body), call.Same)
		}
		c.Answered()
	}
	// wrong input is other work than the call, so it does not carry its key
	r.Headers = plain
	r.wrongInput(call, c)
}

func (r *run) again(call agentfile.Call, method string, u *url.URL, body []byte) interop.Second {
	r.Doing("sending " + interop.Clean(call.Operation) + " again")
	a, err := r.do(method, u, body)
	if err != nil {
		return interop.Second{Fault: true, Said: err.Error()}
	}
	return interop.Second{Answered: a.status >= 200 && a.status < 300, Fault: a.status >= 500, Said: fmt.Sprintf("HTTP %d", a.status), Reply: string(a.body)}
}

// spoil breaks the input in one way. A value in the path or the query is text on the way, so only
// one that is declared as something else can be of a wrong type there.
func (r *run) spoil(call agentfile.Call) (out map[string]any, field, what string) {
	_, path := call.Method()
	var fields []interop.Field
	for _, s := range r.Report.Shapes {
		if s.Direction == interop.ShapeInput && s.Name == call.Operation {
			fields = s.Fields
		}
	}
	out = maps.Clone(call.Input)
	for _, f := range fields {
		if _, ok := out[f.Name]; ok && f.Required && !strings.Contains(path, "{"+f.Name+"}") {
			delete(out, f.Name)
			return out, f.Name, "without " + f.Name
		}
	}
	inBody := !call.Reads() && !strings.HasPrefix(call.Operation, http.MethodDelete)
	inQuery := r.queryNames(call)
	for _, f := range fields {
		kind, _, _ := strings.Cut(f.Type, " ")
		var wrong any
		switch {
		case kind == "integer" || kind == "number" || kind == "boolean":
			wrong = "not-a-" + kind
		case kind == "string" && inBody && !inQuery[f.Name] && !strings.Contains(path, "{"+f.Name+"}"):
			wrong = 12345
		default:
			continue
		}
		if out == nil {
			out = map[string]any{}
		}
		out[f.Name] = wrong
		return out, f.Name, f.Name + " of the wrong type"
	}
	return nil, "", ""
}

func (r *run) wrongInput(call agentfile.Call, c *interop.CallRecorder) {
	if !slices.Contains([]string{"GET", "HEAD"}, strings.Fields(strings.ToUpper(call.Operation))[0]) && !call.WrongInput {
		c.NotTried("the call changes data; tick it on the call if wrong input is safe")
		return
	}
	bad, field, what := r.spoil(call)
	if bad == nil {
		c.NotTried("the spec gives nothing to break")
		return
	}
	method, u, body, err := r.build(call, bad)
	if err != nil {
		c.NotTried(err.Error())
		return
	}
	a, err := r.do(method, u, body)
	if err != nil {
		c.WrongInput(what, field, err.Error(), false, true)
		return
	}
	c.WrongInput(what, field, fmt.Sprintf("HTTP %d %s", a.status, a.body), a.status >= 200 && a.status < 300, a.status >= 500)
}
