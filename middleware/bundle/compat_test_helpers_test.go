package bundle

import (
	"context"
	"reflect"
	"testing"

	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
)

func mustMiddleware(t *testing.T, raw string) *bootstrapv1.Server_Http_Middleware {
	t.Helper()
	mw := new(bootstrapv1.Server_Http_Middleware)
	if err := protojson.Unmarshal([]byte(raw), mw); err != nil {
		t.Fatalf("parse HTTP middleware: %v", err)
	}
	return mw
}

func mustGRPCMiddleware(t *testing.T, raw string) *bootstrapv1.Server_Grpc_Middleware {
	t.Helper()
	mw := new(bootstrapv1.Server_Grpc_Middleware)
	if err := protojson.Unmarshal([]byte(raw), mw); err != nil {
		t.Fatalf("parse gRPC middleware: %v", err)
	}
	return mw
}

func chainInvoke(ics []grpc.UnaryServerInterceptor, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler, ctx context.Context, req any) (any, error) {
	h := handler
	for i := len(ics) - 1; i >= 0; i-- {
		ic, next := ics[i], h
		h = func(ctx context.Context, req any) (any, error) { return ic(ctx, req, info, next) }
	}
	return h(ctx, req)
}

func hasGRPCBreaker(b *Bundle) bool {
	field := reflect.ValueOf(b).Elem().FieldByName("grpcCircuitBreaker")
	return field.IsValid() && !field.IsNil()
}

func hasHTTPBreaker(b *Bundle) bool {
	field := reflect.ValueOf(b).Elem().FieldByName("circuitBreaker")
	return field.IsValid() && !field.IsNil()
}
