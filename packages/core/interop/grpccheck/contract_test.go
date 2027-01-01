package grpccheck_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bufbuild/protocompile"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	v1alpha "google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

const shop = `syntax = "proto3";
package shop.v1;
import "google/protobuf/timestamp.proto";
enum Size { SIZE_UNSET = 0; SMALL = 1; LARGE = 2; }
message Item { string name = 1; Size size = 2; map<string, int32> stock = 3; Item part = 4; google.protobuf.Timestamp at = 5; }
message Query { string text = 1; }
service Shop {
  rpc Find(Query) returns (Item);
  rpc Watch(Query) returns (stream Item);
}
`

func protoFile(t *testing.T, source string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shop.proto")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// changed is shop with one piece of text replaced.
func changed(t *testing.T, old, new string) string {
	t.Helper()
	if !strings.Contains(shop, old) {
		t.Fatalf("%q is not in the contract", old)
	}
	return strings.Replace(shop, old, new, 1)
}

type kind int

const (
	noReflection kind = iota
	onlyV1Alpha
)

// shopServer serves the services of source, described by reflection of the given kind.
func shopServer(t *testing.T, source string, how kind) string {
	t.Helper()
	compiler := protocompile.Compiler{Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{
		Accessor: protocompile.SourceAccessorFromMap(map[string]string{"shop.proto": source}),
	})}
	files, err := compiler.Compile(context.Background(), "shop.proto")
	if err != nil {
		t.Fatal(err)
	}
	registry := &protoregistry.Files{}
	if err := registry.RegisterFile(files[0]); err != nil {
		t.Fatal(err)
	}
	l := listen(t)
	s := grpc.NewServer()
	services := files[0].Services()
	for i := range services.Len() {
		s.RegisterService(&grpc.ServiceDesc{ServiceName: string(services.Get(i).FullName()), HandlerType: (*any)(nil), Metadata: "shop.proto"}, struct{}{})
	}
	options := reflection.ServerOptions{Services: s, DescriptorResolver: registry}
	switch how {
	case onlyV1Alpha:
		v1alpha.RegisterServerReflectionServer(s, reflection.NewServer(options))
	}
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	return l.Addr().String()
}

func contract(t *testing.T, files grpccheck.ContractFiles) *grpccheck.Contract {
	t.Helper()
	c, err := grpccheck.LoadContract(context.Background(), files)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func compareWith(t *testing.T, server string, how kind) *interop.Report {
	t.Helper()
	return check(t, grpccheck.Options{
		Address: shopServer(t, server, how), Plaintext: true,
		Contract: contract(t, grpccheck.ContractFiles{Protos: []string{protoFile(t, shop)}}),
	})
}

func differences(r *interop.Report) string {
	var out []string
	for _, s := range r.Steps {
		if s.Name == grpccheck.StepCompare && s.CheckID != "" {
			out = append(out, s.CheckID+" "+s.Detail)
		}
	}
	return strings.Join(out, "\n")
}

func TestServerThatMatchesTheContract(t *testing.T) {
	r := compareWith(t, shop, onlyV1Alpha)
	s := expect(t, r, grpccheck.StepReflection, interop.Passed, "")
	if !strings.Contains(s.Detail, "v1alpha") {
		t.Errorf("detail: %s", s.Detail)
	}
	expect(t, r, grpccheck.StepCompare, interop.Passed, "")
	if r.Contract == nil || !r.Contract.Compared || r.Contract.Source != "files" || len(r.Contract.Services) != 1 || len(r.Contract.Services[0].Methods) != 2 || r.Fails(checks.Warning) {
		t.Fatalf("%+v", r.Contract)
	}
}

func TestReflectionV1(t *testing.T) {
	address := serveGRPC(t)
	r := check(t, grpccheck.Options{Address: address, Plaintext: true})
	// this server has no reflection; the next one has both versions and no services
	expect(t, r, grpccheck.StepReflection, interop.NotChecked, "CS-GRPC-009")
	l := listen(t)
	s := grpc.NewServer()
	reflection.RegisterV1(s)
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	r = check(t, grpccheck.Options{Address: l.Addr().String(), Plaintext: true})
	if got := expect(t, r, grpccheck.StepReflection, interop.Passed, ""); !strings.Contains(got.Detail, "(v1)") {
		t.Errorf("detail: %s", got.Detail)
	}
}

func TestContractFromReflectionAlone(t *testing.T) {
	r := check(t, grpccheck.Options{Address: shopServer(t, shop, onlyV1Alpha), Plaintext: true})
	if r.Contract == nil || r.Contract.Source != "reflection" || r.Contract.Compared || r.Contract.Services[0].Name != "shop.v1.Shop" {
		t.Fatalf("%+v", r.Contract)
	}
	if !r.Contract.Services[0].Methods[1].ServerStreams {
		t.Errorf("Watch streams: %+v", r.Contract.Services[0].Methods)
	}
}

func TestNoReflectionIsNotAFailure(t *testing.T) {
	r := check(t, grpccheck.Options{Address: shopServer(t, shop, noReflection), Plaintext: true})
	expect(t, r, grpccheck.StepReflection, interop.NotChecked, "CS-GRPC-009")
	expect(t, r, grpccheck.StepContract, interop.NotChecked, "CS-GRPC-010")
	if r.Contract != nil || r.Fails(checks.Warning) {
		t.Fatalf("%+v", r)
	}
	r = compareWith(t, shop, noReflection)
	expect(t, r, grpccheck.StepContract, interop.Passed, "")
	expect(t, r, grpccheck.StepCompare, interop.NotChecked, "CS-GRPC-008")
	if r.Contract.Compared || !strings.Contains(strings.Join(r.NotCovered, ";"), "whether the server has what the contract says") {
		t.Fatalf("%+v", r)
	}
}

func TestServerDiffersFromContract(t *testing.T) {
	for name, c := range map[string]struct{ old, new, id, says string }{
		"method missing":  {"  rpc Watch(Query) returns (stream Item);\n", "", "CS-GRPC-011", "shop.v1.Shop.Watch is not on the server"},
		"service missing": {"service Shop {", "service Store {", "CS-GRPC-011", "service shop.v1.Shop is not on the server"},
		"streaming":       {"returns (stream Item)", "returns (Item)", "CS-GRPC-012", "server streaming"},
		"field type":      {"string text = 1", "int32 text = 1", "CS-GRPC-012", "is string in the contract and int32"},
		"field missing":   {" Item part = 4;", "", "CS-GRPC-012", "shop.v1.Item.part (number 4) is not on the server"},
		"map value":       {"map<string, int32>", "map<string, string>", "CS-GRPC-012", "map<string, string>"},
		"enum value":      {" LARGE = 2;", "", "CS-GRPC-012", "LARGE (2)"},
		"response type":   {"returns (Item);", "returns (Query);", "CS-GRPC-012", "response of shop.v1.Shop.Find"},
	} {
		t.Run(name, func(t *testing.T) {
			r := compareWith(t, changed(t, c.old, c.new), onlyV1Alpha)
			got := differences(r)
			if !strings.Contains(got, c.id) || !strings.Contains(got, c.says) || !r.Fails(checks.Failure) {
				t.Errorf("want %s %q, got:\n%s", c.id, c.says, got)
			}
		})
	}
}

func TestRenamedFieldWarns(t *testing.T) {
	r := compareWith(t, changed(t, "string text = 1", "string words = 1"), onlyV1Alpha)
	if got := differences(r); !strings.Contains(got, "CS-GRPC-013") || r.Fails(checks.Failure) || !r.Fails(checks.Warning) {
		t.Errorf("%s", got)
	}
}

func TestServerWithMoreIsNotAFailure(t *testing.T) {
	r := compareWith(t, changed(t, "  rpc Find(Query) returns (Item);\n", "  rpc Find(Query) returns (Item);\n  rpc Extra(Query) returns (Item);\n"), onlyV1Alpha)
	if got := differences(r); !strings.Contains(got, "CS-GRPC-014 the server also has method shop.v1.Shop.Extra") || r.Fails(checks.Warning) {
		t.Errorf("%s", got)
	}
}

func TestDescriptorSet(t *testing.T) {
	compiler := protocompile.Compiler{Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{
		Accessor: protocompile.SourceAccessorFromMap(map[string]string{"shop.proto": shop}),
	})}
	files, err := compiler.Compile(context.Background(), "shop.proto")
	if err != nil {
		t.Fatal(err)
	}
	// without the imported timestamp.proto, as protoc writes it without --include_imports
	data, err := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{protodesc.ToFileDescriptorProto(files[0])}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "shop.binpb")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	r := check(t, grpccheck.Options{Address: shopServer(t, shop, onlyV1Alpha), Plaintext: true, Contract: contract(t, grpccheck.ContractFiles{DescriptorSet: path})})
	expect(t, r, grpccheck.StepCompare, interop.Passed, "")
	if r.Contract.Source != "descriptor set" {
		t.Errorf("source: %s", r.Contract.Source)
	}
}

func TestContractThatCannotBeReadIsAnError(t *testing.T) {
	good := protoFile(t, shop)
	for name, c := range map[string]struct {
		files grpccheck.ContractFiles
		says  string
	}{
		"missing file":      {grpccheck.ContractFiles{Protos: []string{"no-such.proto"}}, "no-such.proto"},
		"missing import":    {grpccheck.ContractFiles{Protos: []string{protoFile(t, "syntax = \"proto3\";\nimport \"gone/types.proto\";\n")}}, "gone/types.proto"},
		"no service":        {grpccheck.ContractFiles{Protos: []string{protoFile(t, "syntax = \"proto3\";\n")}}, "no service"},
		"outside the paths": {grpccheck.ContractFiles{Protos: []string{good}, ImportPaths: []string{t.TempDir()}}, "not inside"},
		"both kinds":        {grpccheck.ContractFiles{Protos: []string{good}, DescriptorSet: "x"}, "not both"},
		"not a set":         {grpccheck.ContractFiles{DescriptorSet: good}, "not a descriptor set"},
		"paths alone":       {grpccheck.ContractFiles{ImportPaths: []string{"."}}, "none was given"},
	} {
		if _, err := grpccheck.LoadContract(context.Background(), c.files); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestATypeChangeThatStillReadsIsAWarning(t *testing.T) {
	for name, change := range map[string][2]string{
		"integers":        {"int32 text = 1", "int64 text = 1"},
		"bool and number": {"bool text = 1", "uint32 text = 1"},
		"zigzag":          {"sint32 text = 1", "sint64 text = 1"},
		"fixed":           {"fixed32 text = 1", "sfixed32 text = 1"},
		"text":            {"bytes text = 1", "string text = 1"},
		"repeated":        {"repeated int32 text = 1", "repeated int64 text = 1"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := wireChange(t, change[0], change[1]); !strings.Contains(got, "CS-GRPC-022") || strings.Contains(got, "CS-GRPC-012") {
				t.Errorf("%s to %s: %q", change[0], change[1], got)
			}
		})
	}
	for name, change := range map[string][2]string{
		"written differently": {"int32 text = 1", "sint32 text = 1"},
		"another size":        {"fixed32 text = 1", "fixed64 text = 1"},
		"repeated to single":  {"repeated string text = 1", "string text = 1"},
		"number to text":      {"string text = 1", "int32 text = 1"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := wireChange(t, change[0], change[1]); !strings.Contains(got, "CS-GRPC-012") || strings.Contains(got, "CS-GRPC-022") {
				t.Errorf("%s to %s: %q", change[0], change[1], got)
			}
		})
	}
}

// wireChange compares a server whose one request field is declared one way with a contract that
// declares it another way.
func wireChange(t *testing.T, contracted, served string) string {
	t.Helper()
	return differences(check(t, grpccheck.Options{
		Address: shopServer(t, changed(t, "string text = 1", served), onlyV1Alpha), Plaintext: true,
		Contract: contract(t, grpccheck.ContractFiles{Protos: []string{protoFile(t, changed(t, "string text = 1", contracted))}}),
	}))
}
