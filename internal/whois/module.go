package whois

// Module is a wrapper for WHOIS functionality
type Module struct {
	client *Client
}

// NewModule creates a new WHOIS module
func NewModule() *Module {
	return &Module{
		client: NewClient(10),
	}
}

// Client returns the underlying WHOIS client
func (m *Module) Client() *Client {
	return m.client
}
