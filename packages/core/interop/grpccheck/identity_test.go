package grpccheck_test

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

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
