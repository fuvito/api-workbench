package openapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/variables"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
)

// BodyGuide is what the spec says about the body of one request, and whether the body fits.
type BodyGuide struct {
	// Found says that the spec has the operation; Method and Path are then the spec's.
	Found        bool
	Method, Path string
	// Declares says that the operation takes a JSON body.
	Declares bool
	// Fields are the top-level fields a client may send, the required ones first.
	Fields []BodyField
	// Shapes is set for a body that may take one of several shapes, which have no one list of fields.
	Shapes bool
	// Unknown are fields in the body that the spec does not name, though it does not forbid them.
	Unknown []string
	// Problems say where the body does not fit. Unfilled are the variables that have no value, with
	// which the body is not checked.
	Problems []string
	Unfilled []string
}

// BodyField is one field of a request body.
type BodyField struct {
	Name, Type string
	Required   bool
}

// unresolvedHost stands for a server that is still a variable: only the path finds the operation.
const unresolvedHost = "http://unresolved"

// GuideBody compares the body of req, with its variables filled in, with what the spec asks for.
func (s *Spec) GuideBody(req *domain.Request) BodyGuide {
	var out BodyGuide
	address := req.URL
	if strings.HasPrefix(address, "{{") {
		if i := strings.Index(address, "}}"); i >= 0 {
			address = unresolvedHost + address[i+2:]
		}
	}
	u, err := url.Parse(address)
	if err != nil || u.Path == "" {
		return out
	}
	method := strings.ToUpper(string(req.Method))
	path, ok := s.MatchedPath(method, u.Path)
	if !ok {
		return out
	}
	item := s.doc.Paths.Value(path)
	if item == nil || item.GetOperation(method) == nil {
		return out
	}
	out.Found, out.Method, out.Path = true, method, path

	body := item.GetOperation(method).RequestBody
	if body == nil || body.Value == nil {
		return out
	}
	types := make([]string, 0, len(body.Value.Content))
	for ct := range body.Value.Content {
		if strings.Contains(ct, "json") {
			types = append(types, ct)
		}
	}
	if len(types) == 0 {
		return out
	}
	sort.Strings(types)
	out.Declares = true

	var schema *openapi3.Schema
	if ref := body.Value.Content[types[0]].Schema; ref != nil {
		schema = ref.Value
	}
	content := ""
	if req.Body != nil && req.Body.Type == domain.BodyJSON {
		content = strings.TrimSpace(req.Body.Content)
	}
	if schema != nil {
		if len(schema.OneOf) > 0 || len(schema.AnyOf) > 0 {
			out.Shapes = true
		} else {
			st := stubFromOpenAPI(schema, 0)
			out.Fields = bodyFields(st)
			if !allowsOthers(schema, 0) {
				out.Unknown = unknownFields(content, st)
			}
		}
	}

	if out.Unfilled = variables.UnresolvedPlaceholders(&domain.Request{Body: req.Body}); len(out.Unfilled) > 0 {
		return out
	}
	if content == "" {
		if body.Value.Required {
			out.Problems = []string{"a body is required"}
		}
		return out
	}
	out.Problems = s.bodyProblems(method, u.Path, types[0], content, req.Headers)
	return out
}

func bodyFields(st *stubSchema) []BodyField {
	var out []BodyField
	for _, name := range st.writable() {
		kind := st.Props[name].Type
		if kind == "" {
			kind = "any"
		}
		out = append(out, BodyField{Name: name, Type: kind, Required: slices.Contains(st.Required, name)})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Required && !out[j].Required })
	return out
}

// allowsOthers says whether the schema speaks about fields it does not name: it then either refuses
// them, which is a problem of its own, or takes them, and neither is a spelling mistake to point at.
func allowsOthers(s *openapi3.Schema, depth int) bool {
	if s.AdditionalProperties.Has != nil || s.AdditionalProperties.Schema != nil {
		return true
	}
	return depth < maxStubDepth && slices.ContainsFunc(s.AllOf, func(m *openapi3.SchemaRef) bool {
		return m != nil && m.Value != nil && allowsOthers(m.Value, depth+1)
	})
}

func unknownFields(content string, st *stubSchema) []string {
	if len(st.Props) == 0 {
		return nil
	}
	var object map[string]json.RawMessage
	if json.Unmarshal([]byte(content), &object) != nil {
		return nil
	}
	var out []string
	for name := range object {
		if _, known := st.Props[name]; !known {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// bodyProblems checks the body alone: a wrong or missing parameter must not hide what is wrong in it.
func (s *Spec) bodyProblems(method, path, contentType, content string, headers []domain.Header) []string {
	router, err := s.pathRouter()
	if err != nil {
		return nil
	}
	httpReq, err := http.NewRequestWithContext(context.Background(), method, unresolvedHost, io.NopCloser(strings.NewReader(content)))
	if err != nil {
		return nil
	}
	httpReq.URL.Path = s.relativePath(path)
	httpReq.ContentLength = int64(len(content))
	httpReq.Header.Set("Content-Type", contentType)
	route, pathParams, err := router.FindRoute(httpReq)
	if err != nil || route.Operation.RequestBody == nil {
		return nil
	}
	input := &openapi3filter.RequestValidationInput{
		Request: httpReq, PathParams: pathParams, Route: route,
		Options: &openapi3filter.Options{MultiError: true},
	}
	err = openapi3filter.ValidateRequestBody(context.Background(), input, route.Operation.RequestBody.Value)
	if err == nil {
		return nil
	}
	violations := []ValidationError{{Message: err.Error()}}
	if re, ok := err.(*openapi3filter.RequestError); ok {
		violations = requestViolations(route, re)
	}
	prefix := route.Method + " " + route.Path + ": the request body does not fit the spec: "
	var out []string
	for _, v := range safeViolations(violations, []byte(content), headers) {
		out = append(out, strings.TrimPrefix(v.Message, prefix))
	}
	return out
}
