package grpccheck

import (
	"context"
	"crypto/tls"
	"slices"
	"time"

	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// StepHealth asks the standard health service, when the server has one.
const StepHealth = "Health"

// health asks for the health of the server as a whole. It is the one method the check calls without
// being told to: it is a standard question that changes nothing.
func (r *run) health(cfg *tls.Config, known []protoreflect.ServiceDescriptor) {
	started := time.Now()
	name := protoreflect.FullName(healthpb.Health_ServiceDesc.ServiceName)
	if !slices.ContainsFunc(known, func(s protoreflect.ServiceDescriptor) bool { return s.FullName() == name }) {
		if len(known) == 0 {
			r.add(interop.Step{Name: StepHealth, Status: interop.NotChecked, CheckID: "CS-GRPC-008", Detail: "the services are not known, so it is not known whether there is a health service"}, started)
			return
		}
		r.add(interop.Step{Name: StepHealth, Status: interop.NotApplicable, Detail: "the server lists no health service, which is allowed"}, started)
		return
	}

	problem := func(id, detail, why, fix string) {
		r.add(interop.Step{Name: StepHealth, Status: interop.Warned, CheckID: id, Detail: r.hide(detail), Why: why, Fix: fix}, started)
	}
	conn, err := r.dialGRPC(cfg)
	if err != nil {
		problem("CS-GRPC-021", err.Error(), "A load balancer cannot tell whether the server is healthy.", "Check that the server is running.")
		return
	}
	defer func() { _ = conn.Close() }()
	ctx, cancel := context.WithTimeout(r.outgoing(r.ctx), r.opts.Timeout)
	defer cancel()

	reply, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	switch code := status.Code(err); {
	case code == codes.Unauthenticated || code == codes.PermissionDenied:
		r.add(interop.Step{Name: StepHealth, Status: interop.NotChecked, CheckID: "CS-GRPC-008", Detail: "the health service refused: " + codeName(int(code)) + " (credentials can be given with --metadata-env)"}, started)
	case err != nil:
		problem("CS-GRPC-021", "the health service is listed and did not answer: "+codeName(int(code))+": "+status.Convert(err).Message(),
			"A load balancer cannot tell whether the server is healthy.", "Implement Check of grpc.health.v1.Health for the empty service name.")
	case reply.GetStatus() != healthpb.HealthCheckResponse_SERVING:
		problem("CS-GRPC-020", "the server says it is "+reply.GetStatus().String(),
			"Load balancers and clients that respect this stop sending it requests.", "Look at why the server does not report SERVING.")
	default:
		r.add(interop.Step{Name: StepHealth, Status: interop.Passed, Detail: "the server says it is SERVING"}, started)
	}
}
