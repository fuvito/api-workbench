package a2acheck

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

const (
	// StepClaims compares what the card says the agent can do with what answers.
	StepClaims = "Claims"
	// StepUsable says what another agent is missing to use this one.
	StepUsable = "Skill details"
)

// The A2A errors that settle a claim, as JSON-RPC code and as the reason of the HTTP+JSON form.
var errorNames = map[int]string{
	taskNotFound: "TASK_NOT_FOUND", -32003: "PUSH_NOTIFICATION_NOT_SUPPORTED", -32004: "UNSUPPORTED_OPERATION",
	-32007: "EXTENDED_AGENT_CARD_NOT_CONFIGURED", -32601: "METHOD_NOT_FOUND",
}

// said is the A2A error of an answer, "result" when it gave one, or "" when it cannot be told.
func said(e endpoint, a reply) string {
	body := a.body
	// a stream that refuses says so in its first event
	if strings.HasPrefix(a.header.Get("Content-Type"), "text/event-stream") {
		_, data, ok := strings.Cut(string(body), "data:")
		if !ok {
			return ""
		}
		data, _, _ = strings.Cut(data, "\n")
		body = []byte(strings.TrimSpace(data))
	}
	if e.binding == bindingRPC {
		var m struct {
			JSONRPC string          `json:"jsonrpc"`
			Result  json.RawMessage `json:"result"`
			Error   *struct {
				Code int `json:"code"`
			} `json:"error"`
		}
		switch {
		case json.Unmarshal(body, &m) != nil || m.JSONRPC != "2.0":
			return ""
		case m.Error != nil:
			return errorNames[m.Error.Code]
		case m.Result != nil:
			return "result"
		}
		return ""
	}
	for _, name := range errorNames {
		if strings.Contains(string(body), name) {
			return name
		}
	}
	if a.status == http.StatusOK && json.Valid(body) {
		return "result"
	}
	return ""
}

type claimProbe struct {
	name, method, oldMethod, verb, path string
	params                              map[string]any
	// holds and fails are the answers that support or contradict the claim.
	holds, fails []string
}

var claimProbes = []claimProbe{
	{name: "streaming", method: "SubscribeToTask", oldMethod: "tasks/resubscribe", verb: http.MethodPost, path: "/tasks/" + noSuchTask + ":subscribe",
		params: map[string]any{"id": noSuchTask}, holds: []string{"TASK_NOT_FOUND"}, fails: []string{"UNSUPPORTED_OPERATION", "METHOD_NOT_FOUND"}},
	{name: "pushNotifications", method: "GetTaskPushNotificationConfig", oldMethod: "tasks/pushNotificationConfig/get", verb: http.MethodGet,
		path: "/tasks/" + noSuchTask + "/pushNotificationConfigs/none", params: map[string]any{"id": "none", "taskId": noSuchTask},
		holds: []string{"TASK_NOT_FOUND"}, fails: []string{"PUSH_NOTIFICATION_NOT_SUPPORTED", "UNSUPPORTED_OPERATION", "METHOD_NOT_FOUND"}},
	{name: "extendedAgentCard", method: "GetExtendedAgentCard", oldMethod: "agent/getAuthenticatedExtendedCard", verb: http.MethodGet, path: "/extendedAgentCard",
		params: map[string]any{}, holds: []string{"result"}, fails: []string{"EXTENDED_AGENT_CARD_NOT_CONFIGURED", "UNSUPPORTED_OPERATION", "METHOD_NOT_FOUND"}},
}

// claims tries what the card says the agent can do, with requests that run nothing and read nothing
// of another caller: each asks about a task that does not exist, or for the agent's own card.
func (r *run) claims(c *agentCard, e endpoint) {
	var declared struct {
		Streaming         bool `json:"streaming"`
		PushNotifications bool `json:"pushNotifications"`
		ExtendedAgentCard bool `json:"extendedAgentCard"`
	}
	_ = json.Unmarshal(c.fields["capabilities"], &declared)
	if c.old && strings.TrimSpace(string(c.fields["supportsAuthenticatedExtendedCard"])) == "true" {
		declared.ExtendedAgentCard = true
	}
	claimed := map[string]bool{"streaming": declared.Streaming, "pushNotifications": declared.PushNotifications, "extendedAgentCard": declared.ExtendedAgentCard}

	headers := http.Header{}
	if e.same {
		headers = r.headers
	}
	var false_ []string
	for _, p := range claimProbes {
		claim := interop.Claim{Capability: p.name, Claimed: claimed[p.name], Answers: interop.ClaimUnknown}
		if claim.Claimed {
			r.doing("trying the claim " + p.name)
			method := p.method
			if c.old {
				method = p.oldMethod
			}
			params := map[string]any{}
			for k, v := range p.params {
				params[k] = v
			}
			if a, err := r.ask(c, e, headers, method, params, p.verb, p.path); err == nil && !refused(a) {
				switch answer := said(e, a); {
				case slices.Contains(p.holds, answer):
					claim.Answers = interop.ClaimHolds
					if p.name == "extendedAgentCard" {
						r.extendedCardAccess(c, e, headers, method, p)
					}
				case slices.Contains(p.fails, answer):
					claim.Answers, claim.Detail = interop.ClaimFails, "answered "+answer
					false_ = append(false_, p.name)
				}
			}
		}
		r.report.Claims = append(r.report.Claims, claim)
	}
	if len(false_) > 0 {
		r.add(interop.Step{Name: StepClaims, Status: interop.Failed, CheckID: "CS-DISC-001",
			Detail: fmt.Sprintf("the card claims %s, and the agent answers that it has no such thing", strings.Join(false_, ", ")),
			Why:    "Another agent will rely on what the card says.", Fix: "Offer what the card claims, or take the claim out of the card."}, time.Now())
	}
}

// extendedCardAccess asks whether the card for signed-in callers is also given to one with no
// credential, which the specification forbids. headers are those the card was just given for.
func (r *run) extendedCardAccess(c *agentCard, e endpoint, headers http.Header, method string, p claimProbe) {
	// the connection to the given host presents the certificate, so nothing there can be asked without it
	if e.same && r.opts.TLS.ClientCertFile != "" {
		return
	}
	if len(headers) > 0 {
		a, err := r.ask(c, e, http.Header{}, method, map[string]any{}, p.verb, p.path)
		if err != nil || refused(a) || !slices.Contains(p.holds, said(e, a)) {
			return
		}
	}
	r.add(interop.Step{Name: StepAccess, Status: interop.Warned, CheckID: "CS-A2A-027", Detail: "the extended agent card is given to a caller with no credential",
		Why: "It is meant for signed-in callers, and can name skills and addresses that are not public.", Fix: "Require authentication for the extended agent card, as the A2A specification says."}, time.Now())
}

// usable looks for what another agent needs to choose a skill and to call it.
func (r *run) usable(c *agentCard) {
	var bare []string
	var card struct {
		DefaultInputModes []string `json:"defaultInputModes"`
		Skills            []struct {
			ID         string   `json:"id"`
			Name       string   `json:"name"`
			Tags       []string `json:"tags"`
			Examples   []string `json:"examples"`
			InputModes []string `json:"inputModes"`
		} `json:"skills"`
	}
	raw, err := json.Marshal(c.fields)
	if err != nil || json.Unmarshal(raw, &card) != nil {
		return
	}
	typed := len(card.DefaultInputModes) > 0
	for _, s := range card.Skills {
		typed = typed || len(s.InputModes) > 0
		if len(s.Tags) == 0 || len(s.Examples) == 0 {
			name := s.Name
			if name == "" {
				name = s.ID
			}
			bare = append(bare, name)
		}
	}
	r.mediaTypes(c)
	r.schemes(c)
	if len(bare) > 0 {
		r.add(interop.Step{Name: StepUsable, Status: interop.Passed, CheckID: "CS-DISC-004",
			Detail: fmt.Sprintf("without examples or tags (%d): %s", len(bare), strings.Join(bare, ", "))}, time.Now())
	}
	// an empty list: a missing one is already a required field that is missing
	if string(c.fields["defaultInputModes"]) != "" && !typed {
		r.add(interop.Step{Name: StepUsable, Status: interop.Warned, CheckID: "CS-DISC-005", Detail: "the card says no input type a caller can send",
			Why: "Another agent cannot know what to send.", Fix: "List media types in defaultInputModes, such as text/plain."}, time.Now())
	}
}

// the types nearly every caller can send or read
var commonTypes = []string{"text/plain", "application/json", "text", "data"}

// mediaTypes names the skills that take or give only what few callers handle.
func (r *run) mediaTypes(c *agentCard) {
	var card struct {
		In     []string `json:"defaultInputModes"`
		Out    []string `json:"defaultOutputModes"`
		Skills []struct {
			Name string   `json:"name"`
			In   []string `json:"inputModes"`
			Out  []string `json:"outputModes"`
		} `json:"skills"`
	}
	raw, err := json.Marshal(c.fields)
	if err != nil || json.Unmarshal(raw, &card) != nil {
		return
	}
	uncommon := func(own, fallback []string) bool {
		if len(own) == 0 {
			own = fallback
		}
		return len(own) > 0 && !slices.ContainsFunc(own, func(t string) bool { return slices.Contains(commonTypes, strings.ToLower(t)) })
	}
	var odd []string
	for _, s := range card.Skills {
		if uncommon(s.In, card.In) || uncommon(s.Out, card.Out) {
			odd = append(odd, s.Name)
		}
	}
	if len(odd) > 0 {
		r.add(interop.Step{Name: StepUsable, Status: interop.Passed, CheckID: "CS-SCHEMA-007",
			Detail: fmt.Sprintf("takes or gives neither plain text nor JSON (%d): %s", len(odd), strings.Join(odd, ", "))}, time.Now())
	}
}
