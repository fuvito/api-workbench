package grpccheck

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	v1 "google.golang.org/grpc/reflection/grpc_reflection_v1"
	v1alpha "google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// What a server says about itself is untrusted: these stop it from keeping the check busy.
const (
	maxServices = 200
	maxFiles    = 1000
)

// ask sends one reflection question and returns the answer.
type ask func(*v1.ServerReflectionRequest) (*v1.ServerReflectionResponse, error)

// reflected is what the server says it offers.
type reflected struct {
	version  string
	services []protoreflect.ServiceDescriptor
}

func (r *run) dialGRPC(cfg *tls.Config) (*grpc.ClientConn, error) {
	creds := insecure.NewCredentials()
	if !r.opts.Plaintext {
		creds = credentials.NewTLS(cfg)
	}
	// no proxy, for the same reason as the probe
	return grpc.NewClient("passthrough:///"+r.opts.Address,
		grpc.WithTransportCredentials(creds), grpc.WithNoProxy(), grpc.WithUserAgent("clrsig"))
}

// reflectServer asks the server with reflection v1, and with v1alpha when it has no v1.
func (r *run) reflectServer(cfg *tls.Config) (*reflected, error) {
	conn, err := r.dialGRPC(cfg)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	out, err := r.readServer("v1", func(ctx context.Context) (ask, error) {
		stream, err := v1.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
		if err != nil {
			return nil, err
		}
		return func(q *v1.ServerReflectionRequest) (*v1.ServerReflectionResponse, error) {
			if err := stream.Send(q); err != nil {
				// Send reports only that the stream ended; Recv says why
				_, err = stream.Recv()
				return nil, err
			}
			return stream.Recv()
		}, nil
	})
	if status.Code(err) != codes.Unimplemented {
		return out, err
	}
	return r.readServer("v1alpha", func(ctx context.Context) (ask, error) {
		stream, err := v1alpha.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
		if err != nil {
			return nil, err
		}
		return func(q *v1.ServerReflectionRequest) (*v1.ServerReflectionResponse, error) {
			// the two versions have the same messages under different names
			old := &v1alpha.ServerReflectionRequest{}
			if err := recode(q, old); err != nil {
				return nil, err
			}
			if err := stream.Send(old); err != nil {
				_, err = stream.Recv()
				return nil, err
			}
			answer, err := stream.Recv()
			if err != nil {
				return nil, err
			}
			out := &v1.ServerReflectionResponse{}
			return out, recode(answer, out)
		}, nil
	})
}

// listServices asks for the names only, with reflection v1, and v1alpha when there is no v1. It
// also says which method it asked last.
func listServices(ctx context.Context, conn *grpc.ClientConn) (string, error) {
	stream, err := v1.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
	if err == nil {
		// Send reports only that the stream ended; Recv says why
		_ = stream.Send(&v1.ServerReflectionRequest{MessageRequest: &v1.ServerReflectionRequest_ListServices{}})
		_, err = stream.Recv()
	}
	if status.Code(err) != codes.Unimplemented {
		return v1.ServerReflection_ServerReflectionInfo_FullMethodName, err
	}
	old, err := v1alpha.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
	if err == nil {
		_ = old.Send(&v1alpha.ServerReflectionRequest{MessageRequest: &v1alpha.ServerReflectionRequest_ListServices{}})
		_, err = old.Recv()
	}
	return v1alpha.ServerReflection_ServerReflectionInfo_FullMethodName, err
}

func recode(from, to proto.Message) error {
	data, err := proto.Marshal(from)
	if err != nil {
		return err
	}
	return proto.Unmarshal(data, to)
}

func (r *run) readServer(version string, open func(context.Context) (ask, error)) (*reflected, error) {
	ctx, cancel := context.WithTimeout(r.outgoing(r.ctx), r.opts.Timeout)
	defer cancel()
	question, err := open(ctx)
	if err != nil {
		return nil, err
	}

	answer, err := question(&v1.ServerReflectionRequest{MessageRequest: &v1.ServerReflectionRequest_ListServices{}})
	if err != nil {
		return nil, err
	}
	if e := answer.GetErrorResponse(); e != nil {
		return nil, errors.New(e.ErrorMessage)
	}
	var names []string
	for _, s := range answer.GetListServicesResponse().GetService() {
		if !strings.HasPrefix(s.Name, reflectionPrefix) {
			names = append(names, s.Name)
		}
	}
	if len(names) > maxServices {
		return nil, fmt.Errorf("the server lists %d services; at most %d are read", len(names), maxServices)
	}

	files := map[string]*descriptorpb.FileDescriptorProto{}
	take := func(q *v1.ServerReflectionRequest) error {
		answer, err := question(q)
		if err != nil {
			return err
		}
		if e := answer.GetErrorResponse(); e != nil {
			return errors.New(e.ErrorMessage)
		}
		for _, raw := range answer.GetFileDescriptorResponse().GetFileDescriptorProto() {
			f := &descriptorpb.FileDescriptorProto{}
			if err := proto.Unmarshal(raw, f); err != nil {
				return err
			}
			files[f.GetName()] = f
		}
		if len(files) > maxFiles {
			return fmt.Errorf("the server sends more than %d files", maxFiles)
		}
		return nil
	}
	for _, name := range names {
		if err := take(&v1.ServerReflectionRequest{MessageRequest: &v1.ServerReflectionRequest_FileContainingSymbol{FileContainingSymbol: name}}); err != nil {
			return nil, fmt.Errorf("asking about %s: %w", name, err)
		}
	}

	// a server may leave out imported files; ask for each one that is still missing, once
	asked := map[string]bool{}
	for more := true; more; {
		more = false
		for _, f := range files {
			for _, dep := range f.Dependency {
				if files[dep] != nil || asked[dep] {
					continue
				}
				asked[dep], more = true, true
				// a standard file the server does not have is filled in below
				_ = take(&v1.ServerReflectionRequest{MessageRequest: &v1.ServerReflectionRequest_FileByFilename{FileByFilename: dep}})
			}
		}
	}

	set := &descriptorpb.FileDescriptorSet{}
	for _, f := range files {
		set.File = append(set.File, f)
	}
	withStandardImports(set)
	registry, err := protodesc.NewFiles(set)
	if err != nil {
		return nil, fmt.Errorf("its descriptions do not fit together: %w", err)
	}
	out := &reflected{version: version}
	for _, name := range names {
		d, err := registry.FindDescriptorByName(protoreflect.FullName(name))
		if err != nil {
			return nil, fmt.Errorf("it lists %s but does not describe it", name)
		}
		service, ok := d.(protoreflect.ServiceDescriptor)
		if !ok {
			return nil, fmt.Errorf("it lists %s as a service, which it is not", name)
		}
		out.services = append(out.services, service)
	}
	sortServices(out.services)
	return out, nil
}
