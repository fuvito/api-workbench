package agentready

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// SafetyClass says, from the method and the words of the operation, what calling it can do. A spec
// does not hold what an application needs to split these further (reversible, irreversible,
// administrative, sensitive), so only four classes are given and the riskier ones ask for a person.
type SafetyClass string

const (
	ReadOnly    SafetyClass = "read-only"
	ChangesData SafetyClass = "changes-data"
	Destructive SafetyClass = "destructive"
	CannotTell  SafetyClass = "cannot-tell"
)

var destructiveWords = regexp.MustCompile(`(?i)\b(delet\w*|remov\w*|purg\w*|reset|wip\w*|destroy\w*|truncat\w*|revok\w*|terminat\w*|drop)\b`)

// readingPost matches the last path segment of a POST that only looks something up.
var readingPost = regexp.MustCompile(`(?i)^(search|query|lookup|find|filter|list|validate|check|preview|calculate|estimate)$`)

func lastSegment(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	return parts[len(parts)-1]
}

func classify(o *op) SafetyClass {
	switch o.method {
	case "GET", "HEAD", "OPTIONS":
		return ReadOnly
	case "DELETE":
		return Destructive
	case "POST", "PUT", "PATCH":
		if destructiveWords.MatchString(lastSegment(o.path)) || destructiveWords.MatchString(o.o.Summary) || destructiveWords.MatchString(o.o.OperationID) {
			return Destructive
		}
		if o.method == "POST" && readingPost.MatchString(lastSegment(o.path)) {
			return CannotTell
		}
		return ChangesData
	}
	return CannotTell
}

// NeedsReview says whether a person should confirm the operation before an agent may call it.
func (c SafetyClass) NeedsReview() bool { return c == Destructive || c == ChangesData }

func responseCodes(o *op) []string {
	if o.o.Responses == nil {
		return nil
	}
	var out []string
	for code := range o.o.Responses.Map() {
		out = append(out, code)
	}
	sort.Strings(out)
	return out
}

func isErrorCode(c string) bool {
	return c == "default" || strings.HasPrefix(c, "4") || strings.HasPrefix(c, "5")
}

func noErrorResponse(o *op) []Finding {
	for _, c := range responseCodes(o) {
		if isErrorCode(c) {
			return nil
		}
	}
	f := finding("CS-AGENT-012", Output, Static)
	f.Where = "responses"
	f.Evidence = o.key + " documents no 4xx, 5xx or default response"
	f.Why = "An agent that gets an error needs to know what it looks like, to see what went wrong and decide whether to retry, change the input or stop. Without a documented error it can only guess."
	f.Fix = "Document the error responses an agent can get, each with a schema that says what went wrong."
	return []Finding{f}
}

// schemaPlaces lists every schema the operation takes or gives, named by where it is.
func schemaPlaces(o *op) []struct {
	where string
	s     *openapi3.Schema
	out   bool
} {
	type place = struct {
		where string
		s     *openapi3.Schema
		out   bool
	}
	var list []place
	for _, p := range o.params {
		if p.Schema != nil && p.Schema.Value != nil {
			list = append(list, place{paramWhere(p), p.Schema.Value, false})
		}
	}
	if rb := o.o.RequestBody; rb != nil && rb.Value != nil {
		for _, name := range sortedKeys(rb.Value.Content) {
			if mt := rb.Value.Content[name]; mt != nil && mt.Schema != nil && mt.Schema.Value != nil {
				list = append(list, place{"request body " + name, mt.Schema.Value, false})
			}
		}
	}
	for _, code := range responseCodes(o) {
		r := o.o.Responses.Map()[code]
		if r == nil || r.Value == nil {
			continue
		}
		for _, name := range sortedKeys(r.Value.Content) {
			if mt := r.Value.Content[name]; mt != nil && mt.Schema != nil && mt.Schema.Value != nil {
				list = append(list, place{"response " + code + " " + name, mt.Schema.Value, true})
			}
		}
	}
	return list
}

// walk calls fn once for a schema and for each schema under it (properties, array items, allOf,
// oneOf, anyOf), with the property path ("" for the schema itself). A schema reached by two routes
// is visited once: real specs share schemas so widely that visiting every route never ends.
func walk(s *openapi3.Schema, path string, seen map[*openapi3.Schema]bool, fn func(s *openapi3.Schema, path string)) {
	if s == nil || seen[s] {
		return
	}
	seen[s] = true
	fn(s, path)
	names := make([]string, 0, len(s.Properties))
	for n := range s.Properties {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if p := s.Properties[n]; p != nil {
			walk(p.Value, strings.TrimPrefix(path+"."+n, "."), seen, fn)
		}
	}
	if s.Items != nil {
		walk(s.Items.Value, path+"[]", seen, fn)
	}
	for _, list := range [][]*openapi3.SchemaRef{s.AllOf, s.OneOf, s.AnyOf} {
		for _, p := range list {
			if p != nil {
				walk(p.Value, path, seen, fn)
			}
		}
	}
}

// timeName matches "date", "created_at", "createdAt", "end_date", and not "format" or "update".
var timeName = regexp.MustCompile(`(^(?i:date|time|timestamp|datetime)$|(_|-)(?i:at|date|time|timestamp)$|[a-z0-9](At|Date|Time|Timestamp)$)`)

func dateWithoutFormat(o *op) []Finding {
	var out []Finding
	reported := map[string]bool{}
	for _, pl := range schemaPlaces(o) {
		if !pl.out {
			continue
		}
		walk(pl.s, "", map[*openapi3.Schema]bool{}, func(s *openapi3.Schema, path string) {
			names := make([]string, 0, len(s.Properties))
			for n := range s.Properties {
				names = append(names, n)
			}
			sort.Strings(names)
			for _, n := range names {
				p := s.Properties[n]
				if p == nil || p.Value == nil || !timeName.MatchString(n) {
					continue
				}
				v := p.Value
				if v.Type == nil || !v.Type.Is("string") || v.Format != "" || v.Pattern != "" || len(v.Enum) > 0 {
					continue
				}
				// the same name nested in many places is one finding, or a big spec drowns in it
				where := pl.where + " property " + n
				if path != "" {
					where = pl.where + " property " + strings.TrimPrefix(path+"."+n, ".")
				}
				if reported[pl.where+" "+n] {
					continue
				}
				reported[pl.where+" "+n] = true
				f := finding("CS-AGENT-013", Output, Heuristic)
				f.Where = where
				f.Evidence = where + " is a string named like a date or time, with no format"
				f.Why = "An agent reads a date from text. Without a format (date, date-time) it cannot tell the pattern, the zone or whether a time is included."
				f.Fix = "Give the property a format such as date-time, or a pattern."
				f.same = fmt.Sprintf("%p", p.Value)
				out = append(out, f)
			}
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Where < out[j].Where })
	return out
}

var pagingNames = map[string]bool{
	"limit": true, "page": true, "pagesize": true, "perpage": true, "size": true, "cursor": true, "offset": true,
	"after": true, "before": true, "next": true, "nexttoken": true, "pagetoken": true, "top": true, "take": true,
	"skip": true, "startingafter": true, "endingbefore": true, "maxresults": true, "count": true, "pagenumber": true,
}

func returnsList(o *op) bool {
	if o.o.Responses == nil {
		return false
	}
	for _, code := range responseCodes(o) {
		if !strings.HasPrefix(code, "2") {
			continue
		}
		r := o.o.Responses.Map()[code]
		if r == nil || r.Value == nil {
			continue
		}
		for _, mt := range r.Value.Content {
			if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
				continue
			}
			s := mt.Schema.Value
			if s.Type != nil && s.Type.Is("array") {
				return true
			}
		}
	}
	return false
}

func listWithoutPaging(o *op) []Finding {
	if o.method != "GET" || !returnsList(o) || strings.HasSuffix(strings.TrimRight(o.path, "/"), "}") {
		return nil
	}
	for _, p := range o.params {
		if pagingNames[nonLetters.ReplaceAllString(strings.ToLower(p.Name), "")] {
			return nil
		}
	}
	f := finding("CS-AGENT-014", Output, Heuristic)
	f.Where = "responses"
	f.Evidence = o.key + " returns an array and has no limit, page or cursor parameter"
	f.Why = "A call that returns a whole collection can give a result too large for an agent to read or to pay for, and the agent cannot ask for the next part."
	f.Fix = "Add a limit and a page or cursor parameter, and say in the description how to get the next part."
	return []Finding{f}
}

// secured says whether the operation needs credentials: its own security requirement, or the
// document's. An empty list on the operation is a statement that it is public on purpose.
func (o *op) secured() (secured, explicitlyPublic bool) {
	if o.o.Security != nil {
		return len(*o.o.Security) > 0, len(*o.o.Security) == 0
	}
	return o.globalSecurity, false
}

var publicByNature = regexp.MustCompile(`(?i)(login|logon|signin|sign-in|signup|sign-up|register|token|oauth|authorize|authenticate|password|webhook|callback|health|ping)`)

func changeWithoutSecurity(o *op) []Finding {
	if o.method == "GET" || o.method == "HEAD" || o.method == "OPTIONS" || publicByNature.MatchString(o.path) {
		return nil
	}
	if secured, public := o.secured(); secured || public {
		return nil
	}
	f := finding("CS-AGENT-015", Safety, Static)
	f.Where = "security"
	f.Evidence = o.key + " changes data and has no security requirement, and the document has none"
	f.Why = "An agent that can call this operation can change data without proving who it acts for. Nothing in the spec shows that anyone checks."
	f.Fix = "Add a security requirement to the operation or the document, or write security: [] to say the operation is public on purpose."
	return []Finding{f}
}

// bodyTakesInput is false for a body that is declared but empty (an object that allows no
// property), which some specs write on every GET and which sends nothing.
func bodyTakesInput(rb *openapi3.RequestBody) bool {
	if rb == nil {
		return false
	}
	for _, mt := range rb.Content {
		if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
			return true
		}
		s := mt.Schema.Value
		if len(s.Properties) > 0 || len(s.OneOf)+len(s.AnyOf)+len(s.AllOf) > 0 || s.AdditionalProperties.Schema != nil || s.Type == nil || !s.Type.Is("object") {
			return true
		}
		if h := s.AdditionalProperties.Has; h == nil || *h {
			return true
		}
	}
	return false
}

func methodMeaning(o *op) []Finding {
	var out []Finding
	if (o.method == "GET" || o.method == "HEAD") && o.o.RequestBody != nil && bodyTakesInput(o.o.RequestBody.Value) {
		f := finding("CS-AGENT-016", Safety, Static)
		f.Where = "request body"
		f.Evidence = o.key + " declares a request body"
		f.Why = "A GET or HEAD is taken to change nothing and many servers, proxies and tools drop its body. An agent may call it freely and the body may never arrive."
		f.Fix = "Use POST for an operation that needs a body, or move the input into query parameters."
		out = append(out, f)
	}
	if o.method == "DELETE" {
		for _, c := range responseCodes(o) {
			if c == "201" {
				f := finding("CS-AGENT-016", Safety, Static)
				f.Where = "response 201"
				f.Evidence = o.key + " is a DELETE that answers 201 Created"
				f.Why = "An agent reads the method and the status to know what happened. A DELETE that creates something contradicts both, and the agent cannot tell what state it left behind."
				f.Fix = "Answer a DELETE with 200, 202 or 204, or use another method if the operation creates something."
				out = append(out, f)
			}
		}
	}
	return out
}

var effectWords = regexp.MustCompile(`(?i)\b(permanent\w*|irreversibl\w*|cannot be undone|can't be undone|undo\w*|restor\w*|soft|archiv\w*|recover\w*|cascad\w*|also (delet|remov)\w*|together with|along with)\b`)

func destructiveWithoutEffect(o *op) []Finding {
	if classify(o) != Destructive {
		return nil
	}
	desc := strings.TrimSpace(o.o.Description)
	if desc != "" && effectWords.MatchString(desc) {
		return nil
	}
	f := finding("CS-AGENT-017", Safety, Heuristic)
	f.Where = "description"
	f.Evidence = o.key + " looks destructive and its description does not say what is lost or whether it can be undone"
	f.Why = "An agent decides whether to call an operation, and whether to ask a person first, from what the description says it does. For one that deletes or resets, it needs to know what goes and whether it comes back."
	f.Fix = "Say what the operation removes, whether it is permanent, and what else is affected."
	return []Finding{f}
}

var addressName = regexp.MustCompile(`(?i)^(url|uri|callback_?url|webhook_?url|redirect_?uri|redirect_?url)$`)

func addressInput(o *op) []Finding {
	var out []Finding
	for _, pl := range schemaPlaces(o) {
		if pl.out {
			continue
		}
		walk(pl.s, "", map[*openapi3.Schema]bool{}, func(s *openapi3.Schema, path string) {
			if s.Type != nil && s.Type.Is("string") && (s.Format == "uri" || s.Format == "url" || s.Format == "uri-reference") {
				where := pl.where
				if path != "" {
					where += " at " + path
				}
				f := finding("CS-AGENT-018", Safety, Static)
				f.Where = where
				f.Evidence = where + " takes an address (format " + s.Format + ")"
				f.Why = "An input that takes an address lets whoever fills it in, an agent steered by untrusted text included, make the server fetch or call any address it can reach."
				f.Fix = "Say which addresses are accepted: a pattern, an allowed list, or a description of what the server will refuse."
				out = append(out, f)
			}
		})
	}
	return out
}

func fileTransfer(o *op) []Finding {
	var where []string
	if rb := o.o.RequestBody; rb != nil && rb.Value != nil {
		for _, name := range sortedKeys(rb.Value.Content) {
			if strings.HasPrefix(name, "multipart/") || name == "application/octet-stream" {
				where = append(where, "request body "+name)
			}
		}
	}
	for _, pl := range schemaPlaces(o) {
		walk(pl.s, "", map[*openapi3.Schema]bool{}, func(s *openapi3.Schema, path string) {
			if s.Type != nil && s.Type.Is("string") && (s.Format == "binary" || s.Format == "byte") && !slicesContains(where, pl.where) {
				where = append(where, pl.where)
			}
		})
	}
	var out []Finding
	for _, w := range where {
		f := finding("CS-AGENT-019", Safety, Static)
		f.Where = w
		f.Evidence = w + " carries a file or binary data"
		f.Why = "Many tool-calling setups cannot pass or receive files, and a file can be large or hold sensitive data. A person should decide whether an agent may use this operation."
		f.Fix = "Say in the description what files are accepted or returned, their size limit and what they may hold."
		out = append(out, f)
	}
	return out
}

func slicesContains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

var bulkWord = regexp.MustCompile(`(?i)(bulk|batch|mass|all)`)

func bulkOperation(o *op) []Finding {
	if o.method == "GET" || o.method == "HEAD" || o.method == "OPTIONS" {
		return nil
	}
	var why string
	if bulkWord.MatchString(lastSegment(o.path)) && !strings.HasPrefix(lastSegment(o.path), "{") {
		why = "the path ends in " + strconv.Quote(lastSegment(o.path))
	} else if rb := o.o.RequestBody; rb != nil && rb.Value != nil {
		for _, name := range sortedKeys(rb.Value.Content) {
			if mt := rb.Value.Content[name]; mt != nil && mt.Schema != nil && mt.Schema.Value != nil {
				if s := mt.Schema.Value; s.Type != nil && s.Type.Is("array") {
					why = "the request body " + name + " is an array"
				}
			}
		}
	}
	if why == "" {
		return nil
	}
	f := finding("CS-AGENT-020", Safety, Heuristic)
	f.Where = "request"
	f.Evidence = o.key + " looks like a bulk operation: " + why
	f.Why = "One call that changes many records multiplies a mistake. An agent should not run it unattended, and a person should confirm it, but nothing in the spec says how many records one call may touch."
	f.Fix = "State the largest number of records one call may change, and what happens when some of them fail."
	return []Finding{f}
}

func postWithoutIdempotency(o *op) []Finding {
	if o.method != "POST" || classify(o) != ChangesData || publicByNature.MatchString(o.path) {
		return nil
	}
	for _, p := range o.params {
		if strings.Contains(strings.ToLower(p.Name), "idempotency") {
			return nil
		}
	}
	if strings.Contains(strings.ToLower(o.o.Description), "idempoten") {
		return nil
	}
	f := finding("CS-AGENT-021", Safety, Heuristic)
	f.Where = "request"
	f.Evidence = o.key + " is a POST with no Idempotency-Key parameter, and its description does not say whether repeating it is safe"
	f.Why = "An agent retries a call that timed out. If repeating the call creates a second record or a second charge, the retry does harm; the spec should say whether it is safe."
	f.Fix = "Accept an Idempotency-Key header, or say in the description what a repeated call does."
	return []Finding{f}
}

func asyncWithoutStatus(o *op) []Finding {
	if o.o.Responses == nil {
		return nil
	}
	r := o.o.Responses.Map()["202"]
	if r == nil || r.Value == nil || len(r.Value.Links) > 0 || r.Value.Headers["Location"] != nil || len(o.o.Callbacks) > 0 {
		return nil
	}
	f := finding("CS-AGENT-022", Safety, Heuristic)
	f.Where = "response 202"
	f.Evidence = fmt.Sprintf("%s answers 202 Accepted and names no way to see the outcome (no Location header, link or callback)", o.key)
	f.Why = "A 202 means the work is not done. An agent that cannot find out how it ended cannot tell success from failure, and may repeat the call."
	f.Fix = "Return a Location header or a link to a status operation, and document that operation."
	return []Finding{f}
}
