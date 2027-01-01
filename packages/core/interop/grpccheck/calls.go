package grpccheck

import (
	"crypto/tls"
	"encoding/json"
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
	// the call's own step is replaced by the judgement of it
	before, single := len(r.report.Steps), r.opts.Call
	r.opts.Call = &CallRequest{Method: wanted.Operation, Data: data, ShowReply: true}
	r.call(cfg.Clone(), known)
	r.opts.Call = single
	made := slices.Clone(r.report.Steps[before:])
	r.report.Steps = r.report.Steps[:before]
	call := r.report.Call
	r.report.Call = nil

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
	refused := !answered && !slices.Contains([]string{"UNAVAILABLE", "DEADLINE_EXCEEDED", "UNIMPLEMENTED"}, call.Status)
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
	c.Lacks(call.Reply, wanted.Contains)
	c.Answered()
	c.NotTried("gRPC messages are typed, and a field left out is a default value")
}
