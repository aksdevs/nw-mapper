package dns

import "context"

// Module is a wrapper for DNS resolution
type Module struct {
	resolver *Resolver
}

// NewModule creates a new DNS module
func NewModule() *Module {
	return &Module{
		resolver: NewResolver(5, []string{}),
	}
}

// Resolve wraps Resolver.Resolve
func (m *Module) Resolve(ctx context.Context, domain string) (*DNSResult, error) {
	return m.resolver.Resolve(ctx, domain)
}
