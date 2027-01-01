package grpccheck_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/fuvito/api-workbench/packages/core/interop"
	"github.com/fuvito/api-workbench/packages/core/interop/agentfile"
	"github.com/fuvito/api-workbench/packages/core/interop/grpccheck"
)

func judged(t *testing.T, address string, call agentfile.Call) interop.CallResult {
	t.Helper()
	r, err := grpccheck.Run(context.Background(), grpccheck.Options{Address: address, Plaintext: true, Timeout: 5 * time.Second, Calls: []agentfile.Call{call}})
	if err != nil || len(r.Calls) != 1 {
		t.Fatalf("%v %+v", err, r)
	}
	return r.Calls[0]
}

func TestAFaultIsNotARefusal(t *testing.T) {
	for _, code := range []codes.Code{codes.Internal, codes.Unknown, codes.DataLoss} {
		address := findServer(t, func(context.Context, string, *dynamicpb.Message) (any, error) { return nil, status.Error(code, "boom") }, false)
		if got := judged(t, address, agentfile.Call{Protocol: "grpc", Operation: "shop.v1.Shop/Find", Expect: "refused"}); got.Status != interop.Failed {
			t.Errorf("%s: %+v", code, got)
		}
	}
}

func TestALongReplyIsJudgedWhole(t *testing.T) {
	address := findServer(t, echoName, false)
	long := strings.Repeat("a ", 3000) + "the-needle"
	got := judged(t, address, agentfile.Call{Protocol: "grpc", Operation: "shop.v1.Shop/Find", Input: map[string]any{"text": long}, Contains: "the-needle"})
	if got.Status != interop.Passed || len([]rune(got.Reply)) > 4001 {
		t.Errorf("%d %+v", len(got.Reply), got.Steps)
	}
}
