package grpccheck_test

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	channelz "google.golang.org/grpc/channelz/service"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

func TestHealthService(t *testing.T) {
	for name, c := range map[string]struct {
		register func(*grpc.Server)
		status   interop.Status
		id       string
	}{
		"serving": {func(s *grpc.Server) { healthpb.RegisterHealthServer(s, health.NewServer()) }, interop.Passed, ""},
		"not serving": {func(s *grpc.Server) {
			h := health.NewServer()
			h.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
			healthpb.RegisterHealthServer(s, h)
		}, interop.Warned, "CS-GRPC-020"},
		"listed and silent": {func(s *grpc.Server) { healthpb.RegisterHealthServer(s, healthpb.UnimplementedHealthServer{}) }, interop.Warned, "CS-GRPC-021"},
		"other services":    {func(s *grpc.Server) { channelz.RegisterChannelzServiceToServer(s) }, interop.NotApplicable, ""},
	} {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		server := grpc.NewServer()
		c.register(server)
		reflection.Register(server)
		go func() { _ = server.Serve(listener) }()
		report, err := grpccheck.Run(context.Background(), grpccheck.Options{Address: listener.Addr().String(), Plaintext: true, Timeout: 3 * time.Second})
		server.Stop()
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, s := range report.Steps {
			if s.Name == grpccheck.StepHealth {
				found = true
				if s.Status != c.status || s.CheckID != c.id {
					t.Errorf("%s: %+v", name, s)
				}
			}
		}
		if !found {
			t.Errorf("%s: no health step in %+v", name, report.Steps)
		}
	}
}
