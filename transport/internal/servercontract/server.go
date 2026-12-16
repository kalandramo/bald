// Package servercontract builds a transport server from the shared server section.
package servercontract

import (
	"context"
	"fmt"

	"github.com/kalandramo/bald/api"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
	"github.com/kalandramo/bald/segment"
	"github.com/kalandramo/bald/transport"
)

// Factory constructs a transport server from the common server configuration.
type Factory = func(context.Context, *bootstrapv1.Server) (transport.Server, func(), error)

// FactoryForScope builds a Factory using options from the current application scope.
type FactoryForScope = func(api.ApplyScope) Factory

// New adapts a factory that is fixed when the provider is declared.
func New(path api.SegmentPath, owner string, factory Factory) api.Provider {
	return NewScoped(path, owner, func(api.ApplyScope) Factory { return factory })
}

// NewScoped adapts factories whose options depend on the application scope at Build time.
func NewScoped(path api.SegmentPath, owner string, factoryForScope FactoryForScope) api.Provider {
	return segment.New(path, func(ctx context.Context, scope api.ApplyScope, _ api.Node) (api.Products, api.Cleanup, error) {
		factory := factoryForScope(scope)
		server := scope.Config.GetServer()
		if server == nil {
			return api.Products{}, nil, fmt.Errorf("%s: server section is missing (provider matched by segment path; report this as a bug)", owner)
		}
		srv, cleanup, err := factory(ctx, server)
		if err != nil {
			return api.Products{}, nil, err
		}
		return api.NewProducts(api.ServersProduct(srv)), api.CleanupFrom(cleanup), nil
	})
}
