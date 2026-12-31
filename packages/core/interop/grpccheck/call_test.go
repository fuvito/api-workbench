package grpccheck_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/bufbuild/protocompile"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	v1 "google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

const token = "s3cretTOKENvalue"

// findServer serves shop.v1.Shop/Find. behave gets the request's text and the reply to fill.
func findServer(t *testing.T, behave func(ctx context.Context, text string, reply *dynamicpb.Message) (any, error), needToken bool) string {
	t.Helper()
	compiler := protocompile.Compiler{Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{
		Accessor: protocompile.SourceAccessorFromMap(map[string]string{"shop.proto": shop}),
	})}
	files, err := compiler.Compile(context.Background(), "shop.proto")
	if err != nil {
		t.Fatal(err)
	}
	registry := &protoregistry.Files{}
	if err := registry.RegisterFile(files[0]); err != nil {
		t.Fatal(err)
	}
	find := files[0].Services().Get(0).Methods().ByName("Find")

	allowed := func(ctx context.Context) error {
		md, _ := metadata.FromIncomingContext(ctx)
		if needToken && strings.Join(md.Get("authorization"), "") != "Bearer "+token {
			// a careless server that repeats what it was given
			return status.Errorf(codes.Unauthenticated, "wrong token: %v", md.Get("authorization"))
		}
		return nil
	}
	s := grpc.NewServer(grpc.StreamInterceptor(func(srv any, stream grpc.ServerStream, _ *grpc.StreamServerInfo, next grpc.StreamHandler) error {
		if err := allowed(stream.Context()); err != nil {
			return err
		}
		return next(srv, stream)
	}))
	s.RegisterService(&grpc.ServiceDesc{
		ServiceName: "shop.v1.Shop", HandlerType: (*any)(nil), Metadata: "shop.proto",
		Methods: []grpc.MethodDesc{{MethodName: "Find", Handler: func(_ any, ctx context.Context, decode func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
			if err := allowed(ctx); err != nil {
				return nil, err
			}
			request := dynamicpb.NewMessage(find.Input())
			if err := decode(request); err != nil {
				return nil, err
			}
			text := request.Get(find.Input().Fields().ByName("text")).String()
			return behave(ctx, text, dynamicpb.NewMessage(find.Output()))
		}}},
	}, struct{}{})
	v1.RegisterServerReflectionServer(s, reflection.NewServerV1(reflection.ServerOptions{Services: s, DescriptorResolver: registry}))
	l := listen(t)
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	return l.Addr().String()
}

// echoName answers with the request's text as the item's name.
func echoName(_ context.Context, text string, reply *dynamicpb.Message) (any, error) {
	reply.Set(reply.Descriptor().Fields().ByName("name"), protoreflect.ValueOfString(text))
	return reply, nil
}

func call(t *testing.T, address, method, data string, md map[string]string) *interop.Report {
	t.Helper()
	return check(t, grpccheck.Options{
		Address: address, Plaintext: true, Metadata: md, Timeout: 2 * time.Second,
		Contract: contract(t, grpccheck.ContractFiles{Protos: []string{protoFile(t, shop)}}),
		Call:     &grpccheck.CallRequest{Method: method, Data: []byte(data), ShowReply: true},
	})
}

func TestCallThatWorks(t *testing.T) {
	address := findServer(t, echoName, false)
	r := call(t, address, "shop.v1.Shop/Find", `{"text":"lamp"}`, nil)
	expect(t, r, grpccheck.StepCall, interop.Passed, "")
	if r.Call == nil || r.Call.Status != "OK" || !strings.Contains(r.Call.Reply, `"lamp"`) || r.Fails(checks.Warning) {
		t.Fatalf("%+v", r.Call)
	}
	// without ShowReply the report only says that there was one
	r = check(t, grpccheck.Options{Address: address, Plaintext: true,
		Contract: contract(t, grpccheck.ContractFiles{Protos: []string{protoFile(t, shop)}}),
		Call:     &grpccheck.CallRequest{Method: "shop.v1.Shop/Find", Data: []byte(`{"text":"lamp"}`)}})
	if r.Call.Reply != "" || strings.Contains(step(t, r, grpccheck.StepCall).Detail, "lamp") {
		t.Errorf("%+v", r)
	}
}

func TestCallThatCannotBeMade(t *testing.T) {
	address := findServer(t, func(context.Context, string, *dynamicpb.Message) (any, error) {
		t.Error("nothing may be sent")
		return &emptypb.Empty{}, nil
	}, false)
	for name, c := range map[string]struct{ method, data, says string }{
		"no such method": {"shop.v1.Shop/Lose", "", "no method"},
		"streaming":      {"shop.v1.Shop/Watch", "", "server streaming"},
		"wrong field":    {"shop.v1.Shop/Find", `{"txt":"a"}`, "does not fit"},
		"wrong type":     {"shop.v1.Shop/Find", `{"text":5}`, "does not fit"},
		"not a method":   {"Find", "", "package.Service/Method"},
	} {
		r := call(t, address, c.method, c.data, nil)
		if s := expect(t, r, grpccheck.StepCall, interop.Failed, "CS-GRPC-015"); !strings.Contains(s.Detail, c.says) || r.Call != nil {
			t.Errorf("%s: %s", name, s.Detail)
		}
	}
}

func TestCallErrorStatus(t *testing.T) {
	address := findServer(t, func(context.Context, string, *dynamicpb.Message) (any, error) {
		return nil, status.Error(codes.NotFound, "no such lamp")
	}, false)
	r := call(t, address, "shop.v1.Shop/Find", "", nil)
	if s := expect(t, r, grpccheck.StepCall, interop.Failed, "CS-GRPC-016"); !strings.Contains(s.Detail, "NOT_FOUND: no such lamp") || r.Call.Status != "NOT_FOUND" {
		t.Errorf("%s", s.Detail)
	}
}

func TestCallWithCredentials(t *testing.T) {
	address := findServer(t, echoName, true)
	options := func(value string) *interop.Report {
		// no files: the contract comes from the reflection, which is protected too
		return check(t, grpccheck.Options{Address: address, Plaintext: true,
			Metadata: map[string]string{"authorization": value},
			Call:     &grpccheck.CallRequest{Method: "shop.v1.Shop/Find", Data: []byte(`{"text":"` + token + `"}`), ShowReply: true}})
	}
	r := options("Bearer " + token)
	expect(t, r, grpccheck.StepReflection, interop.Passed, "")
	expect(t, r, grpccheck.StepCall, interop.Passed, "")
	if strings.Contains(r.Call.Reply, token) {
		t.Errorf("the token is in the reply: %s", r.Call.Reply)
	}

	r = options("Bearer wr0ngTOKENvalue")
	for _, s := range r.Steps {
		if strings.Contains(s.Detail, "wr0ngTOKENvalue") {
			t.Errorf("%s repeats the token: %s", s.Name, s.Detail)
		}
	}
	if s := expect(t, r, grpccheck.StepReflection, interop.NotChecked, "CS-GRPC-009"); !strings.Contains(s.Detail, "--metadata-env") {
		t.Errorf("%s", s.Detail)
	}
	expect(t, r, grpccheck.StepCall, interop.Failed, "CS-GRPC-015")
}

func TestCallDeadline(t *testing.T) {
	address := findServer(t, func(ctx context.Context, _ string, _ *dynamicpb.Message) (any, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}, false)
	r := call(t, address, "shop.v1.Shop/Find", "", nil)
	expect(t, r, grpccheck.StepCall, interop.Failed, "CS-GRPC-017")
}

// raw is a reply made of exactly these bytes.
func raw(data ...byte) func(context.Context, string, *dynamicpb.Message) (any, error) {
	return func(context.Context, string, *dynamicpb.Message) (any, error) {
		m := &emptypb.Empty{}
		m.ProtoReflect().SetUnknown(data)
		return m, nil
	}
}

func TestCallReplyThatDoesNotFit(t *testing.T) {
	// field 1, a string, with bytes that are not UTF-8
	r := call(t, findServer(t, raw(0x0a, 0x02, 0xff, 0xfe), false), "shop.v1.Shop/Find", "", nil)
	expect(t, r, grpccheck.StepCall, interop.Failed, "CS-GRPC-018")
}

func TestCallReplyWithUnknownFields(t *testing.T) {
	// field 99, which Item does not have, and part (4) holding the same
	r := call(t, findServer(t, raw(0x98, 0x06, 0x01, 0x22, 0x03, 0x98, 0x06, 0x01), false), "shop.v1.Shop/Find", "", nil)
	s := expect(t, r, grpccheck.StepCall, interop.Warned, "CS-GRPC-019")
	if !strings.Contains(s.Detail, "the reply itself, part") || r.Fails(checks.Failure) {
		t.Errorf("%s", s.Detail)
	}
}

func TestMetadataThatCannotBeSent(t *testing.T) {
	for _, md := range []map[string]string{{"grpc-timeout": "1"}, {"Bad Name": "x"}, {"x": "line\nbreak"}} {
		_, err := grpccheck.Run(context.Background(), grpccheck.Options{Address: "127.0.0.1:1", Metadata: md})
		if err == nil || strings.Contains(err.Error(), "break") {
			t.Errorf("%v: %v", md, err)
		}
	}
}
