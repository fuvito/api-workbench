package a2acheck

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// maxCard is the most that is read of a card.
const maxCard = 1 << 20

type skill struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type iface struct {
	URL             string `json:"url"`
	ProtocolBinding string `json:"protocolBinding"`
	ProtocolVersion string `json:"protocolVersion"`
	Tenant          string `json:"tenant"`
	// Transport is the 0.3 name of the binding.
	Transport string `json:"transport"`
}

type agentCard struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Version     string  `json:"version"`
	Skills      []skill `json:"skills"`
	// 1.0
	SupportedInterfaces  []iface           `json:"supportedInterfaces"`
	SecurityRequirements []json.RawMessage `json:"securityRequirements"`
	// 0.3
	URL                  string            `json:"url"`
	ProtocolVersion      string            `json:"protocolVersion"`
	PreferredTransport   string            `json:"preferredTransport"`
	AdditionalInterfaces []iface           `json:"additionalInterfaces"`
	Security             []json.RawMessage `json:"security"`

	Signatures []json.RawMessage `json:"signatures"`

	fields map[string]json.RawMessage
	// old is the generation before 1.0.
	old bool
}

// needsSignIn says that the card asks every caller for a credential.
func (c *agentCard) needsSignIn() bool { return len(c.SecurityRequirements)+len(c.Security) > 0 }

// places are where the card of an address may be, the most likely first.
func places(u *url.URL) []string {
	if strings.HasSuffix(u.Path, ".json") {
		return []string{u.String()}
	}
	var out []string
	origin := u.Scheme + "://" + u.Host
	bases := []string{origin}
	if path := strings.TrimSuffix(u.Path, "/"); path != "" {
		bases = []string{origin + path, origin}
	}
	for _, name := range []string{"agent-card.json", "agent.json"} {
		for _, base := range bases {
			out = append(out, base+"/.well-known/"+name)
		}
	}
	return out
}

func (r *run) card() *agentCard {
	started := time.Now()
	r.doing("reading the agent card")
	fail := func(id, detail, why, fix string) *agentCard {
		r.add(interop.Step{Name: StepCard, Status: interop.Failed, CheckID: id, Detail: detail, Why: why, Fix: fix}, started)
		return nil
	}
	saw := ""
	for _, place := range places(r.url) {
		ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
		res, body, err := r.request(ctx, http.MethodGet, place, nil, r.headers, maxCard+1)
		cancel()
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				return fail("CS-A2A-004", fmt.Sprintf("no answer within %s", r.opts.Timeout), "No client can find out what the agent is.", "Check that the agent is running, or give it longer with --timeout.")
			}
			return fail("CS-A2A-004", err.Error(), "No client can find out what the agent is.", "Check that the agent is running.")
		}
		switch {
		case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
			return fail("CS-A2A-016", fmt.Sprintf("HTTP %d for the card", res.StatusCode), "The agent refused the request, so nothing about it could be checked.", "Give a credential it accepts with --header-env.")
		case res.StatusCode >= 300 && res.StatusCode < 400:
			return fail("CS-A2A-004", fmt.Sprintf("redirected (HTTP %d) to %s", res.StatusCode, res.Header.Get("Location")), "A redirect is not followed, so a credential goes only where you said.", "Give that address if you trust it.")
		case res.StatusCode != http.StatusOK:
			saw = fmt.Sprintf("HTTP %d at %s", res.StatusCode, place)
			continue
		}
		c := &agentCard{}
		if len(body) > maxCard || json.Unmarshal(body, &c.fields) != nil || json.Unmarshal(body, c) != nil {
			return fail("CS-A2A-005", "what is at "+place+" is not a JSON agent card", "A client cannot read it.", "Serve the card as a JSON object of at most 1 MB.")
		}
		c.old = len(c.SupportedInterfaces) == 0
		generation := "1.0 form"
		if c.old {
			generation = "0.3 or earlier form"
			if c.ProtocolVersion != "" {
				generation += " (" + c.ProtocolVersion + ")"
			}
		}
		step := interop.Step{Name: StepCard, Status: interop.Passed, Detail: fmt.Sprintf("%s: %q, %s", place[len(r.url.Scheme)+3:], c.Name, generation)}
		if strings.HasSuffix(place, "/agent.json") {
			step.Status, step.CheckID = interop.Warned, "CS-A2A-009"
			step.Why = "Clients of 0.3 and later look for agent-card.json and do not find the agent."
			step.Fix = "Serve the card at /.well-known/agent-card.json."
		}
		r.add(step, started)
		return c
	}
	return fail("CS-A2A-004", "no agent card: "+saw, "No client can find out what the agent is or how to talk to it.", "Give the agent's address, or the URL of its card; serve it at /.well-known/agent-card.json.")
}

// contents looks for what the form of the card requires.
func (r *run) contents(c *agentCard) {
	started := time.Now()
	required := []string{"name", "description", "version", "capabilities", "defaultInputModes", "defaultOutputModes", "skills", "supportedInterfaces"}
	if c.old {
		required[len(required)-1] = "url"
	}
	var missing []string
	for _, name := range required {
		if v := strings.TrimSpace(string(c.fields[name])); v == "" || v == "null" || v == `""` {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		r.add(interop.Step{Name: StepContents, Status: interop.Failed, CheckID: "CS-A2A-008", Detail: "required and missing: " + strings.Join(missing, ", "),
			Why: "A client that checks the card refuses it, or does not know how to use the agent.", Fix: "Add the fields to the card."}, started)
		return
	}
	r.add(interop.Step{Name: StepContents, Status: interop.Passed, Detail: "has the required fields"}, started)
}

func (r *run) skills(c *agentCard) {
	started := time.Now()
	r.report.Offer = &interop.Offer{Tools: []interop.Tool{}, Resources: []string{}, Prompts: []string{}}
	var bare []string
	for _, s := range c.Skills {
		name := s.Name
		if name == "" {
			name = s.ID
		}
		line := interop.Clean(r.hide(name))
		if strings.TrimSpace(s.Description) == "" {
			bare = append(bare, line)
		} else {
			line += " — " + interop.Clean(r.hide(s.Description))
		}
		if len(r.report.Offer.Skills) < 200 {
			r.report.Offer.Skills = append(r.report.Offer.Skills, line)
		}
	}
	step := interop.Step{Name: StepSkills, Status: interop.Passed, Detail: fmt.Sprintf("%d in the card", len(c.Skills))}
	switch {
	case len(c.Skills) == 0:
		step = interop.Step{Name: StepSkills, Status: interop.Warned, CheckID: "CS-A2A-010", Detail: "the card names no skill"}
	case len(bare) > 0:
		step = interop.Step{Name: StepSkills, Status: interop.Warned, CheckID: "CS-A2A-010", Detail: fmt.Sprintf("no description (%d): %s", len(bare), strings.Join(bare, ", "))}
	}
	if step.Status == interop.Warned {
		step.Why = "Another agent chooses this one by what its skills say."
		step.Fix = "Name each skill and say what it does."
	}
	r.add(step, started)
}

func (r *run) signature(c *agentCard) {
	if len(c.Signatures) > 0 {
		r.add(interop.Step{Name: StepSignature, Status: interop.Passed, Detail: fmt.Sprintf("the card is signed (%d); the signature is not verified", len(c.Signatures))}, time.Now())
		return
	}
	r.add(interop.Step{Name: StepSignature, Status: interop.Passed, CheckID: "CS-A2A-020", Detail: "the card is not signed"}, time.Now())
}

// request sends one request and reads at most limit bytes of the answer.
func (r *run) request(ctx context.Context, method, address string, body io.Reader, headers http.Header, limit int64) (*http.Response, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return nil, nil, err
	}
	for name, values := range headers {
		req.Header[name] = values
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	req.Header.Set("User-Agent", "clrsig")
	res, err := r.client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(res.Body, limit))
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return res, nil, err
	}
	return res, data, nil
}
