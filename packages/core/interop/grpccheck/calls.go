package grpccheck

import (
	"crypto/tls"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// calls makes the calls the user named, each as a single call is made and judged against what was
// expected.
func (r *run) calls(cfg *tls.Config, known []protoreflect.ServiceDescriptor) {
	for _, wanted := range r.opts.Calls {
		if r.ctx.Err() != nil {
			return
		}
		r.one(cfg, known, wanted)
	}
}

func (r *run) one(cfg *tls.Config, known []protoreflect.ServiceDescriptor, wanted agentfile.Call) {
	c := interop.NewCall(r.report, "grpc", wanted.Operation, wanted.Expect, func(text string) string { return redact.Excerpt(r.hide(text), maxReply) })
	defer c.Done()
	data := []byte(nil)
	if len(wanted.Input) > 0 {
		data, _ = json.Marshal(wanted.Input)
	}
	plain := r.opts.Metadata
	defer func() { r.opts.Metadata = plain }()
	if wanted.IdempotencyKey {
		r.opts.Metadata = maps.Clone(plain)
		if r.opts.Metadata == nil {
			r.opts.Metadata = map[string]string{}
		}
		r.opts.Metadata[strings.ToLower(interop.IdempotencyHeader)] = interop.IdempotencyKey()
	}
	made, call := r.attempt(cfg, known, wanted.Operation, data)

	said := "nothing"
	if len(made) > 0 {
		said = made[0].Detail
	}
	if call == nil {
		c.Add(interop.Failed, "CS-CALL-001", said, "Nothing was sent.", made[0].Fix)
		return
	}
	c.Result.Reply = call.Reply
	answered := call.Status == "OK"
	// UNIMPLEMENTED is a method that is not there, which refuses nothing
	refused := !answered && !fault(call.Status) && call.Status != "UNIMPLEMENTED"
	if c.Refusal(refused, said) {
		return
	}
	if !answered {
		c.Unsuccessful(said)
		return
	}
	for _, step := range made {
		if step.CheckID == "CS-GRPC-018" || step.CheckID == "CS-GRPC-019" {
			c.Add(step.Status, "CS-CALL-002", strings.TrimPrefix(step.Detail, "OK, but "), step.Why, step.Fix)
		}
	}
	c.Lacks(call.Full, wanted.Contains)
	if wanted.Again {
		c.Repeated(call.Full, r.again(cfg, known, wanted.Operation, data), wanted.Same)
	}
	c.Answered()
	c.NotTried("gRPC messages are typed, and a field left out is a default value")
}

// attempt calls the method once and takes the call's own step and result out of the report.
func (r *run) attempt(cfg *tls.Config, known []protoreflect.ServiceDescriptor, method string, data []byte) ([]interop.Step, *interop.Call) {
	before, single := len(r.report.Steps), r.opts.Call
	r.opts.Call = &CallRequest{Method: method, Data: data, ShowReply: true}
	r.call(cfg.Clone(), known)
	r.opts.Call = single
	made := slices.Clone(r.report.Steps[before:])
	r.report.Steps = r.report.Steps[:before]
	call := r.report.Call
	r.report.Call = nil
	return made, call
}

func (r *run) again(cfg *tls.Config, known []protoreflect.ServiceDescriptor, method string, data []byte) interop.Second {
	made, call := r.attempt(cfg, known, method, data)
	said := ""
	if len(made) > 0 {
		said = made[0].Detail
	}
	if call == nil {
		return interop.Second{Fault: true, Said: said}
	}
	return interop.Second{Answered: call.Status == "OK", Fault: fault(call.Status), Said: said, Reply: call.Full}
}

// fault says that the status is a failure of the server, not its decision.
func fault(status string) bool {
	return slices.Contains([]string{"INTERNAL", "UNKNOWN", "UNAVAILABLE", "DEADLINE_EXCEEDED", "DATA_LOSS"}, status)
}
