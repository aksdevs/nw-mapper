package vendor

import "context"

// Module is a wrapper for vendor identification
type Module struct {
	oui           *OUILookup
	fingerprinter *Fingerprinter
}

// NewModule creates a new vendor module
func NewModule() *Module {
	oui := NewOUILookup()
	_ = oui.LoadDatabase()

	return &Module{
		oui:           oui,
		fingerprinter: NewFingerprinter(5),
	}
}

// FingerprintService wraps fingerprinting
func (m *Module) FingerprintService(ctx context.Context, ip string, port int) (*FingerprintResult, error) {
	return m.fingerprinter.FingerprintService(ctx, ip, port)
}
