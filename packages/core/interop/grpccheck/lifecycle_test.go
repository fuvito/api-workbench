package grpccheck_test

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
)

func TestLifecycle(t *testing.T) {
	for name, c := range map[string]struct {
		dies bool
		want interop.Status
	}{
		"answers after":    {false, interop.Passed},
		"dies when broken": {true, interop.Failed},
	} {
		var broken atomic.Bool
		// the health service, noticing a request it cannot read
		desc := healthpb.Health_ServiceDesc
		desc.Methods = slices.Clone(desc.Methods)
		for i := range desc.Methods {
			next := desc.Methods[i].Handler
			desc.Methods[i].Handler = func(srv any, ctx context.Context, dec func(any) error, in grpc.UnaryServerInterceptor) (any, error) {
				if c.dies && broken.Load() {
					return nil, status.Error(codes.Internal, "gone")
				}
				return next(srv, ctx, func(v any) error {
					err := dec(v)
					if err != nil {
						broken.Store(true)
					}
					return err
				}, in)
			}
		}
		l := listen(t)
		s := grpc.NewServer()
		s.RegisterService(&desc, health.NewServer())
		go func() { _ = s.Serve(l) }()
		t.Cleanup(s.Stop)
		got := step(t, check(t, grpccheck.Options{Address: l.Addr().String(), Plaintext: true}), lifecheck.StepName)
		if got.Status != c.want || !broken.Load() {
			t.Errorf("%s: %+v, sent %v", name, got, broken.Load())
		}
	}
}
