package grpccheck

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/redact"
)

// maxReply is how much of a reply a report quotes.
const maxReply = 4000

// CallRequest is the one method the user chose to call. Nothing is called without it: a method's
// name does not say whether it changes data.
type CallRequest struct {
	// Method is package.Service/Method.
	Method string
	// Data is the request as JSON; an empty message when nil.
	Data []byte
	// Named are fields as name=value, in place of Data.
	Named map[string]string
	// ShowReply puts the reply in the report, with credentials masked. Without it the report only
	// says that there was one: a reply may hold data that must not be kept.
	ShowReply bool
}

// ParseMethod splits package.Service/Method.
func ParseMethod(s string) (service, method string, err error) {
	service, method, ok := strings.Cut(strings.TrimPrefix(s, "/"), "/")
	if !ok || service == "" || method == "" || strings.Contains(method, "/") {
		return "", "", fmt.Errorf("%q is not a method: write package.Service/Method", interop.Clean(s))
	}
	return service, method, nil
}

// CheckMetadata says whether the names and values can be sent. It never quotes a value.
func CheckMetadata(md map[string]string) error {
	for name, value := range md {
		if name == "" || strings.HasPrefix(name, "grpc-") || strings.Trim(name, "abcdefghijklmnopqrstuvwxyz0123456789-_.") != "" {
			return fmt.Errorf("%q cannot be a metadata name: use lower-case letters, digits, - _ and ., not starting with grpc-", interop.Clean(name))
		}
		if !strings.HasSuffix(name, "-bin") && strings.IndexFunc(value, func(r rune) bool { return r < 0x20 || r > 0x7e }) >= 0 {
			return fmt.Errorf("the value of %s has characters that cannot be sent", name)
		}
	}
	return nil
}

// outgoing adds the user's metadata to what is sent.
func (r *run) outgoing(ctx context.Context) context.Context {
	if len(r.opts.Metadata) == 0 {
		return ctx
	}
	return metadata.NewOutgoingContext(ctx, metadata.New(r.opts.Metadata))
}

// hide removes the user's own metadata values, which a server may echo, and anything else that
// looks like a credential.
func (r *run) hide(text string) string {
	for _, value := range r.opts.Metadata {
		// "Bearer x" may come back as x alone
		for _, part := range append([]string{value}, strings.Fields(value)...) {
			if len(part) >= 6 {
				text = strings.ReplaceAll(text, part, redact.Mask)
			}
		}
	}
	return redact.Tokens(text)
}

// rawCodec hands over the bytes as they are, so that a reply that cannot be read is told apart
// from a call that failed.
type rawCodec struct{}

func (rawCodec) Marshal(v any) ([]byte, error) {
	b, ok := v.(*[]byte)
	if !ok {
		return nil, errors.New("not bytes")
	}
	return *b, nil
}

func (rawCodec) Unmarshal(data []byte, v any) error {
	b, ok := v.(*[]byte)
	if !ok {
		return errors.New("not bytes")
	}
	*b = append([]byte(nil), data...)
	return nil
}

func (rawCodec) Name() string { return "proto" }

func (r *run) callFailed(id, detail, why, fix string, started time.Time) {
	r.add(interop.Step{Name: StepCall, Status: interop.Failed, CheckID: id, Detail: r.hide(detail), Why: why, Fix: fix}, started)
}

// notSent is a call that could not even be tried.
func (r *run) notSent(detail, fix string, started time.Time) {
	r.callFailed("CS-GRPC-015", detail, "Nothing was sent, so nothing is known about the method.", fix, started)
}

// call calls the chosen method of one of the known services.
func (r *run) call(cfg *tls.Config, known []protoreflect.ServiceDescriptor) {
	started := time.Now()
	wanted := r.opts.Call
	serviceName, methodName, err := ParseMethod(wanted.Method)
	if err != nil {
		r.notSent(err.Error(), "Write the method as package.Service/Method.", started)
		return
	}
	if len(known) == 0 {
		r.notSent("the contract is not known, so the request cannot be written",
			"Give --proto or --descriptor-set; a server that protects its reflection needs --metadata-env.", started)
		return
	}
	var method protoreflect.MethodDescriptor
	for _, s := range known {
		if string(s.FullName()) == serviceName {
			method = s.Methods().ByName(protoreflect.Name(methodName))
		}
	}
	if method == nil {
		r.notSent("the contract has no method "+wanted.Method, "Use a name from the list of services below.", started)
		return
	}
	if method.IsStreamingClient() || method.IsStreamingServer() {
		r.notSent(wanted.Method+" is "+shape(method)+"; only unary methods can be called", "Choose a unary method.", started)
		return
	}

	request := dynamicpb.NewMessage(method.Input())
	data := wanted.Data
	if len(wanted.Named) > 0 {
		data, err = named(wanted.Named, method.Input())
		if err != nil {
			r.notSent(err.Error(), "Correct the values of --arg.", started)
			return
		}
	}
	if len(data) > 0 {
		if err := protojson.Unmarshal(data, request); err != nil {
			r.notSent("the request does not fit "+string(method.Input().FullName())+": "+err.Error(), "Correct the JSON of --data.", started)
			return
		}
	}
	data, err = proto.Marshal(request)
	if err != nil {
		r.notSent(err.Error(), "Correct the JSON of --data.", started)
		return
	}

	conn, err := r.dialGRPC(cfg)
	if err != nil {
		r.notSent(err.Error(), "Check the address.", started)
		return
	}
	defer func() { _ = conn.Close() }()
	ctx, cancel := context.WithTimeout(r.outgoing(r.ctx), r.opts.Timeout)
	defer cancel()

	r.report.Call = &interop.Call{Method: serviceName + "/" + methodName}
	var reply []byte
	err = conn.Invoke(ctx, "/"+serviceName+"/"+methodName, &data, &reply, grpc.ForceCodec(rawCodec{}))
	code := status.Code(err)
	r.report.Call.Status = codeName(int(code))
	if err != nil {
		r.errorStatus(code, status.Convert(err).Message(), started)
		return
	}
	r.reply(method.Output(), reply, started)
}

// named writes the request from name=value pairs; protobuf's JSON reads numbers given as text.
func named(values map[string]string, message protoreflect.MessageDescriptor) ([]byte, error) {
	out := map[string]any{}
	for name, value := range values {
		field := message.Fields().ByName(protoreflect.Name(name))
		if field == nil {
			field = message.Fields().ByJSONName(name)
		}
		text := field == nil || !field.IsList() && !field.IsMap() && field.Kind() != protoreflect.BoolKind && field.Message() == nil
		out[name] = interop.Named(value, text)
	}
	return json.Marshal(out)
}

func (r *run) errorStatus(code codes.Code, message string, started time.Time) {
	detail := codeName(int(code))
	if message != "" {
		detail += ": " + message
	}
	if code == codes.DeadlineExceeded {
		r.callFailed("CS-GRPC-017", detail, "A caller with this deadline gets no result, and cannot tell whether the call ran.",
			"Give it longer with --timeout, or look at why the method is slow.", started)
		return
	}
	fix := "Read the message; check the request and the server's log."
	switch code {
	case codes.Unauthenticated, codes.PermissionDenied:
		fix = "Give credentials the server accepts with --metadata-env, for example authorization=TOKEN_VARIABLE."
	case codes.InvalidArgument, codes.FailedPrecondition, codes.OutOfRange, codes.NotFound, codes.AlreadyExists:
		fix = "The server refused this request: check the values in --data."
	case codes.Unimplemented:
		fix = "The server does not have this method: compare it with your contract."
	}
	r.callFailed("CS-GRPC-016", detail, "The call did not do what was asked.", fix, started)
}

func (r *run) reply(want protoreflect.MessageDescriptor, data []byte, started time.Time) {
	reply := dynamicpb.NewMessage(want)
	if err := proto.Unmarshal(data, reply); err != nil {
		r.callFailed("CS-GRPC-018", "OK, but the reply cannot be read as "+string(want.FullName())+": "+err.Error(),
			"A client built from the contract fails here, although the call succeeded.",
			"Compare the server's version of the message with the contract.", started)
		return
	}
	step := interop.Step{Name: StepCall, Status: interop.Passed,
		Detail: fmt.Sprintf("OK: a %s of %d bytes", want.FullName(), len(data))}
	if unknown := unknownFields(reply, ""); len(unknown) > 0 {
		step.Status, step.CheckID = interop.Warned, "CS-GRPC-019"
		step.Detail += "; with data the contract does not describe in " + strings.Join(unknown, ", ")
		step.Why = "A client built from the contract drops it, or reads a field of another type as missing."
		step.Fix = "Use one version of the contract on both sides."
	}
	if r.opts.Call.ShowReply {
		text, err := protojson.MarshalOptions{}.Marshal(reply)
		r.report.Call.Full = interop.Plain(text)
		if err != nil {
			r.report.Call.Reply = "(it cannot be written as JSON)"
		} else {
			r.report.Call.Reply = interop.CleanLong(r.hide(redact.Excerpt(string(text), maxReply)))
		}
	}
	r.add(step, started)
}

// unknownFields names the messages of m that carry data their description has no place for.
func unknownFields(m protoreflect.Message, path string) []string {
	var out []string
	if len(m.GetUnknown()) > 0 {
		name := path
		if name == "" {
			name = "the reply itself"
		}
		out = append(out, name)
	}
	m.Range(func(f protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		at := strings.TrimPrefix(path+"."+string(f.Name()), ".")
		switch {
		case f.IsMap():
			if f.MapValue().Message() != nil {
				v.Map().Range(func(_ protoreflect.MapKey, item protoreflect.Value) bool {
					out = append(out, unknownFields(item.Message(), at)...)
					return len(out) < 5
				})
			}
		case f.Message() == nil:
		case f.IsList():
			for i := 0; i < v.List().Len() && len(out) < 5; i++ {
				out = append(out, unknownFields(v.List().Get(i).Message(), at)...)
			}
		default:
			out = append(out, unknownFields(v.Message(), at)...)
		}
		return len(out) < 5
	})
	return out
}
