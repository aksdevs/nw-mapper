package whois

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/likexian/whois"
)

// WHOISResult represents WHOIS query results
type WHOISResult struct {
	Query            string
	Organization     string
	RegistryOperator string
	ASN              string
	Country          string
	IPRange          string
	Abuse            string
	Admin            string
	Raw              string
	Error            string
}

// ASNInfo represents ASN lookup information
type ASNInfo struct {
	ASN          string
	Prefix       string
	ISP          string
	Organization string
	Country      string
	RegisteredAt string
}

// Client handles WHOIS queries
type Client struct {
	timeout int
}

// NewClient creates a new WHOIS client
func NewClient(timeout int) *Client {
	return &Client{
		timeout: timeout,
	}
}

// Query performs a WHOIS query
func (c *Client) Query(ctx context.Context, query string) (*WHOISResult, error) {
	result := &WHOISResult{
		Query: query,
	}

	// Respect context cancellation
	select {
	case <-ctx.Done():
		return result, ctx.Err()
	default:
	}

	raw, err := whois.Whois(query)
	if err != nil {
		result.Error = err.Error()
		return result, err
	}

	result.Raw = raw
	c.parseRawWhois(raw, result)
	return result, nil
}

// LookupIP performs WHOIS lookup for an IP address
func (c *Client) LookupIP(ctx context.Context, ip string) (*WHOISResult, error) {
	if net.ParseIP(ip) == nil {
		return nil, fmt.Errorf("invalid IP address: %s", ip)
	}

	result := &WHOISResult{
		Query: ip,
	}

	select {
	case <-ctx.Done():
		return result, ctx.Err()
	default:
	}

	raw, err := whois.Whois(ip)
	if err != nil {
		result.Error = err.Error()
		return result, err
	}

	result.Raw = raw
	c.parseRawWhois(raw, result)
	return result, nil
}

// LookupASN performs WHOIS lookup for an ASN
func (c *Client) LookupASN(ctx context.Context, asn string) (*ASNInfo, error) {
	// Normalize ASN (add AS prefix if missing)
	if !strings.HasPrefix(strings.ToUpper(asn), "AS") {
		asn = "AS" + asn
	}

	result := &ASNInfo{
		ASN: asn,
	}

	select {
	case <-ctx.Done():
		return result, ctx.Err()
	default:
	}

	raw, err := whois.Whois(asn)
	if err != nil {
		return result, err
	}

	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(strings.ToLower(line), "as-name:") {
			result.ISP = strings.TrimSpace(line[8:])
		} else if strings.HasPrefix(strings.ToLower(line), "org-name:") {
			result.Organization = strings.TrimSpace(line[9:])
		} else if strings.HasPrefix(strings.ToLower(line), "country:") {
			result.Country = strings.TrimSpace(line[8:])
		} else if strings.HasPrefix(strings.ToLower(line), "route:") {
			result.Prefix = strings.TrimSpace(line[6:])
		} else if strings.HasPrefix(strings.ToLower(line), "created:") || strings.HasPrefix(strings.ToLower(line), "registration-date:") {
			result.RegisteredAt = strings.TrimSpace(line[strings.Index(line, ":")+1:])
		}
	}

	return result, nil
}

// LookupDomain performs WHOIS lookup for a domain
func (c *Client) LookupDomain(ctx context.Context, domain string) (*WHOISResult, error) {
	result := &WHOISResult{
		Query: domain,
	}

	select {
	case <-ctx.Done():
		return result, ctx.Err()
	default:
	}

	raw, err := whois.Whois(domain)
	if err != nil {
		result.Error = err.Error()
		return result, err
	}

	result.Raw = raw
	c.parseRawWhois(raw, result)
	return result, nil
}

// LookupIPRange resolves IP range to organization
func (c *Client) LookupIPRange(ctx context.Context, ip string) (string, string, error) {
	if net.ParseIP(ip) == nil {
		return "", "", fmt.Errorf("invalid IP address: %s", ip)
	}

	result, err := c.LookupIP(ctx, ip)
	if err != nil {
		return "", "", err
	}

	return result.Organization, result.Country, nil
}

// parseRawWhois extracts fields from raw WHOIS output
func (c *Client) parseRawWhois(raw string, result *WHOISResult) {
	lines := strings.Split(raw, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(strings.ToLower(line), "org:") {
			result.Organization = strings.TrimSpace(line[4:])
		} else if strings.HasPrefix(strings.ToLower(line), "organization:") {
			result.Organization = strings.TrimSpace(line[13:])
		} else if strings.HasPrefix(strings.ToLower(line), "asn:") || strings.HasPrefix(strings.ToLower(line), "origin as:") {
			parts := strings.Split(line, ":")
			if len(parts) > 1 {
				asn := strings.TrimSpace(parts[1])
				result.ASN = strings.TrimPrefix(asn, "AS")
			}
		} else if strings.HasPrefix(strings.ToLower(line), "country:") || strings.HasPrefix(strings.ToLower(line), "country:") {
			result.Country = strings.TrimSpace(line[8:])
		} else if strings.HasPrefix(strings.ToLower(line), "inetnum:") || strings.HasPrefix(strings.ToLower(line), "route:") {
			result.IPRange = strings.TrimSpace(line[strings.Index(line, ":")+1:])
		} else if strings.HasPrefix(strings.ToLower(line), "abuse-c:") || strings.HasPrefix(strings.ToLower(line), "abuse-mailbox:") {
			result.Abuse = strings.TrimSpace(line[strings.Index(line, ":")+1:])
		} else if strings.HasPrefix(strings.ToLower(line), "admin-c:") || strings.HasPrefix(strings.ToLower(line), "admin-name:") {
			result.Admin = strings.TrimSpace(line[strings.Index(line, ":")+1:])
		}
	}
}
