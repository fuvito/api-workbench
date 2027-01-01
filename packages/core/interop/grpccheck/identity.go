package grpccheck

import (
	"context"
	"crypto/tls"
	"time"

	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	v1 "google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/status"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/seccheck"
)

// identity looks at who gets in, by asking for what reads only: the list of services and the health.
func (r *run) identity(cfg *tls.Config) {
	started := time.Now()
	conn, err := r.dialGRPC(cfg)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	ask := []struct {
		name string
		call func(context.Context) error
	}{
		{"reflection", func(ctx context.Context) error {
			stream, err := v1.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
			if err != nil {
				return err
			}
			// Send reports only that the stream ended; Recv says why
			_ = stream.Send(&v1.ServerReflectionRequest{MessageRequest: &v1.ServerReflectionRequest_ListServices{}})
			_, err = stream.Recv()
			return err
		}},
		{"health", func(ctx context.Context) error {
			_, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
			return err
		}},
	}
	code := func(call func(context.Context) error, md map[string]string) codes.Code {
		ctx, cancel := context.WithTimeout(r.ctx, r.opts.Timeout)
		defer cancel()
		return status.Code(call(metadata.NewOutgoingContext(ctx, metadata.New(md))))
	}
	open := ""
	for _, a := range ask {
		switch code(a.call, nil) {
		case codes.Unauthenticated, codes.PermissionDenied:
			r.add(interop.Step{Name: StepAccess, Status: interop.Passed, Detail: "without a credential " + a.name + " is refused"}, started)
			fake := map[string]string{"authorization": "Bearer " + seccheck.FakeToken}
			for name := range r.opts.Metadata {
				if name != "authorization" {
					fake[name] = seccheck.FakeToken
				}
			}
			switch got := code(a.call, fake); got {
			case codes.OK:
				r.add(seccheck.Invented(true), started)
			case codes.Unauthenticated, codes.PermissionDenied:
				r.add(seccheck.Invented(false), started)
			default:
				r.add(seccheck.Unknown("the answer was "+codeName(int(got))), started)
			}
			return
		case codes.OK:
			open = a.name
		}
	}
	if open != "" {
		r.add(interop.Step{Name: StepAccess, Status: interop.Passed, CheckID: "CS-SEC-009",
			Detail: open + " answers without a credential; whether the methods do was not checked"}, started)
	}
}

func (r *run) token() {
	given := map[string][]string{}
	for name, value := range r.opts.Metadata {
		given[name] = []string{value}
	}
	for _, s := range seccheck.Token(given, time.Now()) {
		r.add(s, time.Now())
	}
}
