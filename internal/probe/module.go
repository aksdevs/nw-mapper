package probe

import "context"

// Module is a wrapper for the probe functionality
type Module struct {
	prober *Prober
}

// NewModule creates a new probe module
func NewModule() *Module {
	return &Module{
		prober: NewProber(5, 30, 4),
	}
}

// Traceroute wraps Prober.Traceroute
func (m *Module) Traceroute(ctx context.Context, target string) (*ProbeResult, error) {
	return m.prober.Traceroute(ctx, target)
}

// ICMP wraps ping functionality
func (m *Module) ICMP(ctx context.Context, target string) (float64, error) {
	return m.prober.ICMP(ctx, target)
}

// PortScan wraps port scanning
func (m *Module) PortScan(ctx context.Context, target string) ([]int, error) {
	// Default common ports
	commonPorts := []int{80, 443, 8080, 8443, 22, 21, 25, 53, 67, 68, 69, 139, 389, 445, 636, 1433, 3306, 5432, 6379}
	return m.prober.PortScan(ctx, target, commonPorts)
}

// ServiceBanner wraps service banner grabbing
func (m *Module) ServiceBanner(ctx context.Context, ip string, port int) (string, error) {
	return m.prober.ServiceBanner(ctx, ip, port)
}
