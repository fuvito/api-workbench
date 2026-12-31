package grpccheck

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/fuvito/api-workbench/packages/core/interop"
)

// reflectionPrefix is the service that answers questions about the others; it is not part of
// what an agent offers.
const reflectionPrefix = "grpc.reflection."

// Contract is what the user supplied: .proto files or a descriptor set.
type Contract struct {
	source   string
	services []protoreflect.ServiceDescriptor
}

// ContractFiles says where the contract is.
type ContractFiles struct {
	// Protos are .proto files. ImportPaths are the folders their imports are read from; without
	// any, the folders of the files themselves.
	Protos      []string
	ImportPaths []string
	// DescriptorSet is a file written by protoc --descriptor_set_out --include_imports.
	DescriptorSet string
}

// LoadContract reads the files. It returns nil when none are named. Nothing is sent anywhere.
func LoadContract(ctx context.Context, f ContractFiles) (*Contract, error) {
	switch {
	case len(f.Protos) > 0 && f.DescriptorSet != "":
		return nil, errors.New("give .proto files or a descriptor set, not both")
	case len(f.Protos) > 0:
		return loadProtos(ctx, f)
	case f.DescriptorSet != "":
		return loadDescriptorSet(f.DescriptorSet)
	case len(f.ImportPaths) > 0:
		return nil, errors.New("import paths are for .proto files, and none was given")
	}
	return nil, nil
}

func loadProtos(ctx context.Context, f ContractFiles) (*Contract, error) {
	paths := append([]string(nil), f.ImportPaths...)
	if len(paths) == 0 {
		for _, file := range f.Protos {
			paths = append(paths, filepath.Dir(file))
		}
	}
	names := make([]string, len(f.Protos))
	for i, file := range f.Protos {
		if _, err := os.Stat(file); err != nil {
			return nil, fmt.Errorf("contract: %w", err)
		}
		name, ok := importName(file, paths)
		if !ok {
			return nil, fmt.Errorf("contract: %s is not inside any of the import paths", file)
		}
		names[i] = name
	}
	compiler := protocompile.Compiler{Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{ImportPaths: paths})}
	files, err := compiler.Compile(ctx, names...)
	if err != nil {
		return nil, fmt.Errorf("contract: %w (a missing import is looked for in: %s; add --import-path)", err, strings.Join(paths, ", "))
	}
	c := &Contract{source: "files"}
	for _, file := range files {
		c.add(file)
	}
	return c.checked()
}

// importName is the name of file as an import statement would write it.
func importName(file string, paths []string) (string, bool) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", false
	}
	for _, p := range paths {
		root, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(root, abs)
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return filepath.ToSlash(rel), true
		}
	}
	return "", false
}

func loadDescriptorSet(path string) (*Contract, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("contract: %w", err)
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(data, &set); err != nil {
		return nil, fmt.Errorf("contract: %s is not a descriptor set: %w", path, err)
	}
	withStandardImports(&set)
	files, err := protodesc.NewFiles(&set)
	if err != nil {
		return nil, fmt.Errorf("contract: %s: %w (write it with protoc --include_imports)", path, err)
	}
	c := &Contract{source: "descriptor set"}
	files.RangeFiles(func(file protoreflect.FileDescriptor) bool {
		c.add(file)
		return true
	})
	return c.checked()
}

// withStandardImports adds the google/protobuf files a set refers to but does not carry.
func withStandardImports(set *descriptorpb.FileDescriptorSet) {
	have := map[string]bool{}
	for _, f := range set.File {
		have[f.GetName()] = true
	}
	for i := 0; i < len(set.File); i++ {
		for _, dep := range set.File[i].Dependency {
			if have[dep] {
				continue
			}
			if known, err := protoregistry.GlobalFiles.FindFileByPath(dep); err == nil {
				have[dep] = true
				set.File = append(set.File, protodesc.ToFileDescriptorProto(known))
			}
		}
	}
}

func (c *Contract) add(file protoreflect.FileDescriptor) {
	services := file.Services()
	for i := range services.Len() {
		if s := services.Get(i); !strings.HasPrefix(string(s.FullName()), reflectionPrefix) {
			c.services = append(c.services, s)
		}
	}
}

func (c *Contract) checked() (*Contract, error) {
	if len(c.services) == 0 {
		return nil, errors.New("contract: no service is defined in what was given")
	}
	sortServices(c.services)
	return c, nil
}

func sortServices(s []protoreflect.ServiceDescriptor) {
	sort.Slice(s, func(i, j int) bool { return s[i].FullName() < s[j].FullName() })
}

// listed turns descriptors into what the report shows.
func listed(services []protoreflect.ServiceDescriptor) []interop.Service {
	out := make([]interop.Service, 0, len(services))
	for _, s := range services {
		service := interop.Service{Name: string(s.FullName()), Methods: []interop.Method{}}
		methods := s.Methods()
		for i := range methods.Len() {
			m := methods.Get(i)
			service.Methods = append(service.Methods, interop.Method{
				Name:          string(m.Name()),
				Request:       string(m.Input().FullName()),
				Response:      string(m.Output().FullName()),
				ClientStreams: m.IsStreamingClient(),
				ServerStreams: m.IsStreamingServer(),
			})
		}
		out = append(out, service)
	}
	return out
}
