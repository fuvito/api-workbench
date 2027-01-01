package grpccheck

import (
	"context"
	"crypto/tls"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	v1 "google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/status"

	"github.com/fuvito/api-workbench/packages/core/interop/lifecheck"
)

// raw sends bytes as they are, which is how a message that cannot be read is made.
type raw struct{}

func (raw) Marshal(v any) ([]byte, error) { return v.([]byte), nil }
func (raw) Unmarshal([]byte, any) error   { return nil }
func (raw) Name() string                  { return "proto" }

// broken is a tag that never ends.
var broken = []byte{0xff, 0xff, 0xff}

// lifecycle sends a message that cannot be read to a service that only reads, the health or the
// reflection service, and asks the same service again.
func (r *run) lifecycle(cfg *tls.Config) {
	started := time.Now()
	conn, err := r.dialGRPC(cfg)
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()
	r.doing("sending a broken message")
	deadline := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(r.outgoing(r.ctx), r.opts.Timeout)
	}
	health := func() error {
		ctx, cancel := deadline()
		defer cancel()
		_, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
		return err
	}
	list := func() error {
		ctx, cancel := deadline()
		defer cancel()
		stream, err := v1.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
		if err != nil {
			return err
		}
		_ = stream.Send(&v1.ServerReflectionRequest{MessageRequest: &v1.ServerReflectionRequest_ListServices{}})
		_, err = stream.Recv()
		return err
	}
	ask, send := health, func() {
		ctx, cancel := deadline()
		defer cancel()
		_ = conn.Invoke(ctx, healthpb.Health_Check_FullMethodName, broken, nil, grpc.ForceCodec(raw{}))
	}
	if ask() != nil {
		ask, send = list, func() {
			ctx, cancel := deadline()
			defer cancel()
			stream, err := conn.NewStream(ctx, &grpc.StreamDesc{ClientStreams: true, ServerStreams: true},
				v1.ServerReflection_ServerReflectionInfo_FullMethodName, grpc.ForceCodec(raw{}))
			if err == nil {
				_ = stream.SendMsg(broken)
				_ = stream.RecvMsg(nil)
			}
		}
		if ask() != nil {
			r.add(lifecheck.Absent("no health or reflection service answers, so no broken message was sent"), started)
			return
		}
	}
	send()
	err = ask()
	said := "it is answered"
	if code := status.Code(err); code != codes.OK {
		said = "the answer was " + codeName(int(code))
	}
	r.add(lifecheck.After(err == nil, said), started)
}
