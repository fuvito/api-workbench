package grpccheck_test

import (
	"context"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	v1alpha "google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
	"google.golang.org/grpc/status"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

func TestWhoGetsIn(t *testing.T) {
	for name, c := range map[string]struct {
		accepts func(string) bool
		want    string
	}{
		"open":     {func(string) bool { return true }, "CS-SEC-009"},
		"careful":  {func(v string) bool { return v == "Bearer right" }, ""},
		"careless": {func(v string) bool { return v != "" }, "CS-SEC-001"},
	} {
		guard := grpc.UnaryInterceptor(func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			md, _ := metadata.FromIncomingContext(ctx)
			value := ""
			if v := md.Get("authorization"); len(v) > 0 {
				value = v[0]
			}
			if !c.accepts(value) {
				return nil, status.Error(codes.Unauthenticated, "sign in")
			}
			return next(ctx, req)
		})
		l := listen(t)
		s := grpc.NewServer(guard)
		healthpb.RegisterHealthServer(s, health.NewServer())
		go func() { _ = s.Serve(l) }()
		t.Cleanup(s.Stop)
		r := check(t, grpccheck.Options{Address: l.Addr().String(), Plaintext: true})
		var ids []string
		for _, step := range r.Steps {
			if len(step.CheckID) > 6 && step.CheckID[:6] == "CS-SEC" {
				ids = append(ids, step.CheckID)
			}
		}
		got := ""
		if len(ids) > 0 {
			got = ids[0]
		}
		if got != c.want {
			t.Errorf("%s: %v", name, ids)
		}
	}
}

// A server with only the older reflection is asked with it, and broken messages go to it too.
func TestOlderReflectionSaysWhoGetsIn(t *testing.T) {
	guard := grpc.StreamInterceptor(func(srv any, stream grpc.ServerStream, _ *grpc.StreamServerInfo, next grpc.StreamHandler) error {
		md, _ := metadata.FromIncomingContext(stream.Context())
		if v := md.Get("authorization"); len(v) == 0 {
			return status.Error(codes.Unauthenticated, "sign in")
		}
		return next(srv, stream)
	})
	l := listen(t)
	s := grpc.NewServer(guard)
	v1alpha.RegisterServerReflectionServer(s, reflection.NewServer(reflection.ServerOptions{Services: s}))
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)

	r := check(t, grpccheck.Options{Address: l.Addr().String(), Plaintext: true, Metadata: map[string]string{"authorization": "Bearer right"}})
	expect(t, r, grpccheck.StepAccess, interop.Passed, "")
	expect(t, r, "Identity", interop.Failed, "CS-SEC-001")
	if got := step(t, r, "Lifecycle"); strings.Contains(got.Detail, "no health or reflection") {
		t.Errorf("lifecycle: %s", got.Detail)
	}
}

// With nothing to ask, who gets in is listed as not checked rather than left out.
func TestNothingToAskWhoGetsIn(t *testing.T) {
	r := check(t, grpccheck.Options{Address: serveGRPC(t), Plaintext: true})
	expect(t, r, grpccheck.StepAccess, interop.NotChecked, "CS-GRPC-008")
}
