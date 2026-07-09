package dns

import (
	"context"
	"net"
	"strings"
	"time"
)

// DNSResult represents DNS resolution results
type DNSResult struct {
	Domain      string
	A           []string // IPv4 addresses
	AAAA        []string // IPv6 addresses
	CNAME       []string
	MX          []*MXRecord
	SRV         []*SRVRecord
	NS          []string
	Nameservers []string
	Error       string
}

// MXRecord represents an MX record
type MXRecord struct {
	Host       string
	Preference int
}

// SRVRecord represents an SRV record
type SRVRecord struct {
	Service  string
	Protocol string
	Priority int
	Weight   int
	Port     int
	Target   string
}

// Resolver handles DNS resolution
type Resolver struct {
	timeout     int
	nameservers []string
}

// NewResolver creates a new DNS Resolver
func NewResolver(timeout int, nameservers []string) *Resolver {
	if len(nameservers) == 0 {
		nameservers = []string{"8.8.8.8:53", "8.8.4.4:53"}
	} else {
		// Add port if not present
		for i, ns := range nameservers {
			if !strings.Contains(ns, ":") {
				nameservers[i] = ns + ":53"
			}
		}
	}
	return &Resolver{
		timeout:     timeout,
		nameservers: nameservers,
	}
}

// Resolve performs a comprehensive DNS resolution
func (r *Resolver) Resolve(ctx context.Context, domain string) (*DNSResult, error) {
	result := &DNSResult{
		Domain: domain,
	}

	// Resolve A records (IPv4)
	if a, err := r.LookupIPv4(ctx, domain); err == nil {
		result.A = a
	}

	// Resolve AAAA records (IPv6)
	if aaaa, err := r.LookupIPv6(ctx, domain); err == nil {
		result.AAAA = aaaa
	}

	// Resolve CNAME records
	if cnames, err := r.LookupCNAME(ctx, domain); err == nil {
		result.CNAME = cnames
	}

	// Resolve MX records
	if mxRecords, err := r.LookupMX(ctx, domain); err == nil {
		result.MX = mxRecords
	}

	// Resolve NS records
	if ns, err := r.LookupNS(ctx, domain); err == nil {
		result.NS = ns
		result.Nameservers = ns
	}

	// Resolve SRV records (common services)
	if srvRecords, err := r.LookupSRV(ctx, domain); err == nil {
		result.SRV = srvRecords
	}

	return result, nil
}

// LookupIPv4 resolves IPv4 addresses for a domain
func (r *Resolver) LookupIPv4(ctx context.Context, domain string) ([]string, error) {
	var addresses []string

	// Use system resolver with context
	resolver := &net.Resolver{
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: time.Duration(r.timeout) * time.Second}
			return d.DialContext(ctx, network, address)
		},
	}

	ips, err := resolver.LookupIPAddr(ctx, domain)
	if err != nil {
		return addresses, err
	}

	for _, ip := range ips {
		if ip.IP.To4() != nil {
			addresses = append(addresses, ip.IP.String())
		}
	}

	return addresses, nil
}

// LookupIPv6 resolves IPv6 addresses for a domain
func (r *Resolver) LookupIPv6(ctx context.Context, domain string) ([]string, error) {
	var addresses []string

	resolver := &net.Resolver{
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: time.Duration(r.timeout) * time.Second}
			return d.DialContext(ctx, network, address)
		},
	}

	ips, err := resolver.LookupIPAddr(ctx, domain)
	if err != nil {
		return addresses, err
	}

	for _, ip := range ips {
		if ip.IP.To4() == nil {
			addresses = append(addresses, ip.IP.String())
		}
	}

	return addresses, nil
}

// LookupMX resolves MX records
func (r *Resolver) LookupMX(ctx context.Context, domain string) ([]*MXRecord, error) {
	resolver := &net.Resolver{
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: time.Duration(r.timeout) * time.Second}
			return d.DialContext(ctx, network, address)
		},
	}

	mxRecords, err := resolver.LookupMX(ctx, domain)
	if err != nil {
		return nil, err
	}

	var results []*MXRecord
	for _, mx := range mxRecords {
		results = append(results, &MXRecord{
			Host:       mx.Host,
			Preference: int(mx.Pref),
		})
	}

	return results, nil
}

// LookupNS resolves NS records
func (r *Resolver) LookupNS(ctx context.Context, domain string) ([]string, error) {
	resolver := &net.Resolver{
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: time.Duration(r.timeout) * time.Second}
			return d.DialContext(ctx, network, address)
		},
	}

	nsRecords, err := resolver.LookupNS(ctx, domain)
	if err != nil {
		return nil, err
	}

	var results []string
	for _, ns := range nsRecords {
		results = append(results, ns.Host)
	}

	return results, nil
}

// LookupCNAME resolves CNAME records
func (r *Resolver) LookupCNAME(ctx context.Context, domain string) ([]string, error) {
	resolver := &net.Resolver{
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: time.Duration(r.timeout) * time.Second}
			return d.DialContext(ctx, network, address)
		},
	}

	cname, err := resolver.LookupCNAME(ctx, domain)
	if err != nil {
		return nil, err
	}

	if cname != "" {
		return []string{cname}, nil
	}

	return []string{}, nil
}

// LookupSRV resolves SRV records for common services
func (r *Resolver) LookupSRV(ctx context.Context, domain string) ([]*SRVRecord, error) {
	var results []*SRVRecord
	commonServices := []struct {
		service  string
		protocol string
	}{
		{"_sip", "._tcp"},
		{"_http", "._tcp"},
		{"_https", "._tcp"},
		{"_ldap", "._tcp"},
		{"_kerberos", "._tcp"},
	}

	resolver := &net.Resolver{
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: time.Duration(r.timeout) * time.Second}
			return d.DialContext(ctx, network, address)
		},
	}

	for _, svc := range commonServices {
		_, srvRecords, err := resolver.LookupSRV(ctx, "", svc.protocol, domain)
		if err == nil {
			for _, srv := range srvRecords {
				results = append(results, &SRVRecord{
					Service:  svc.service,
					Protocol: svc.protocol,
					Priority: int(srv.Priority),
					Weight:   int(srv.Weight),
					Port:     int(srv.Port),
					Target:   srv.Target,
				})
			}
		}
	}

	return results, nil
}

// WalkSubdomains recursively resolves subdomains
func (r *Resolver) WalkSubdomains(ctx context.Context, domain string) ([]string, error) {
	var discovered []string
	commonSubdomains := []string{
		"www", "mail", "ftp", "localhost", "webmail", "smtp", "pop", "imap",
		"admin", "test", "portal", "api", "cdn", "blog", "shop", "download",
		"status", "secure", "app", "dev", "staging", "prod",
	}

	for _, sub := range commonSubdomains {
		select {
		case <-ctx.Done():
			return discovered, ctx.Err()
		default:
		}

		subdomain := sub + "." + domain
		if ips, err := r.LookupIPv4(ctx, subdomain); err == nil && len(ips) > 0 {
			discovered = append(discovered, subdomain)
		}
	}

	return discovered, nil
}
