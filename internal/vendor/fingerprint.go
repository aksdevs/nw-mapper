package vendor

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"
)

// FingerprintResult represents service fingerprint results
type FingerprintResult struct {
	Service       string
	Version       string
	OS            string
	Vendor        string
	OSFingerprint string
	Confidence    float64
	Methods       []string
}

// Fingerprinter handles service fingerprinting
type Fingerprinter struct {
	timeout int
}

// NewFingerprinter creates a new fingerprinter
func NewFingerprinter(timeout int) *Fingerprinter {
	return &Fingerprinter{
		timeout: timeout,
	}
}

// FingerprintService performs service fingerprinting on a port
func (f *Fingerprinter) FingerprintService(ctx context.Context, host string, port int) (*FingerprintResult, error) {
	result := &FingerprintResult{
		Methods:    []string{},
		Confidence: 0.0,
	}

	// Try TLS analysis first (works for HTTPS, IMAPS, etc.)
	if tlsResult, err := f.AnalyzeTLS(ctx, host, port); err == nil && tlsResult != nil {
		result.Vendor = tlsResult.Vendor
		result.Methods = append(result.Methods, tlsResult.Methods...)
		result.Confidence = 0.3
	}

	// Try banner grabbing
	if banner, err := f.BannerGrab(ctx, host, port); err == nil && banner != "" {
		bannerResult := f.AnalyzeResponse(map[string]string{"Banner": banner})
		result.Service = bannerResult.Service
		result.Version = bannerResult.Version
		result.Methods = append(result.Methods, "banner_grab")
		result.Confidence = 0.6
	}

	// Try OS detection
	osResult := f.DetectOS(64, "")
	if osResult.OS != "" {
		result.OS = osResult.OS
		result.Methods = append(result.Methods, "os_detection")
		if result.Confidence < 0.5 {
			result.Confidence = 0.4
		}
	}

	return result, nil
}

// BannerGrab retrieves and analyzes service banner
func (f *Fingerprinter) BannerGrab(ctx context.Context, host string, port int) (string, error) {
	address := fmt.Sprintf("%s:%d", host, port)
	dialer := net.Dialer{Timeout: time.Duration(f.timeout) * time.Second}

	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	banner := make([]byte, 1024)
	n, _ := conn.Read(banner)

	if n > 0 {
		return string(banner[:n]), nil
	}

	return "", fmt.Errorf("no banner received")
}

// AnalyzeTLS examines TLS certificate for vendor information
func (f *Fingerprinter) AnalyzeTLS(ctx context.Context, host string, port int) (*FingerprintResult, error) {
	result := &FingerprintResult{
		Methods: []string{"tls_certificate"},
	}

	address := fmt.Sprintf("%s:%d", host, port)
	dialer := &tls.Dialer{
		Config: &tls.Config{
			InsecureSkipVerify: true,
			ServerName:         host,
		},
	}

	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("TLS dial failed: %w", err)
	}
	defer conn.Close()

	tlsConn := conn.(*tls.Conn)
	if tlsConn.ConnectionState().PeerCertificates != nil {
		cert := tlsConn.ConnectionState().PeerCertificates[0]
		result.Vendor = cert.Issuer.String()

		// Extract CDN info from issuer
		issuer := cert.Issuer.String()
		if strings.Contains(strings.ToLower(issuer), "cloudflare") {
			result.Vendor = "Cloudflare"
		} else if strings.Contains(strings.ToLower(issuer), "fastly") {
			result.Vendor = "Fastly"
		} else if strings.Contains(strings.ToLower(issuer), "akamai") {
			result.Vendor = "Akamai"
		} else if strings.Contains(strings.ToLower(issuer), "letsencrypt") {
			result.Vendor = "Let's Encrypt"
		}
	}

	return result, nil
}

// DetectOS performs OS detection based on TTL and response patterns
func (f *Fingerprinter) DetectOS(ttl int, responsePattern string) *FingerprintResult {
	result := &FingerprintResult{
		Methods: []string{"ttl_analysis"},
	}

	// Simple TTL-based OS detection
	// Initial TTL values typically:
	// Windows: 128
	// Linux: 64
	// Mac: 64
	// Routers/Network: 255

	switch {
	case ttl >= 120 && ttl <= 128:
		result.OS = "Windows"
		result.OSFingerprint = fmt.Sprintf("TTL=%d (likely Windows)", ttl)
	case ttl >= 55 && ttl <= 65:
		result.OS = "Linux/Unix/Mac"
		result.OSFingerprint = fmt.Sprintf("TTL=%d (likely Linux/Unix)", ttl)
	case ttl > 200:
		result.OS = "Network Device"
		result.OSFingerprint = fmt.Sprintf("TTL=%d (likely router/network device)", ttl)
	default:
		result.OS = "Unknown"
	}

	return result
}

// AnalyzeResponse parses HTTP response headers for vendor clues
func (f *Fingerprinter) AnalyzeResponse(headers map[string]string) *FingerprintResult {
	result := &FingerprintResult{
		Methods: []string{"http_headers"},
	}

	// Check Server header
	if server, ok := headers["Server"]; ok {
		result.Service = server
		result.Vendor = extractVendor(server)
	}

	// Check X-Powered-By header
	if xPoweredBy, ok := headers["X-Powered-By"]; ok {
		result.Version = xPoweredBy
	}

	// Check for CDN headers
	cdnHeaders := []string{
		"Cf-Ray", "CF-Connection-IP", // Cloudflare
		"X-Cache", "X-Served-By", // Fastly
		"X-Akamai-Transformed", // Akamai
		"X-GitHub-Request-Id",  // GitHub
		"X-Amzn-RequestId",     // AWS
	}

	for _, header := range cdnHeaders {
		if _, ok := headers[header]; ok {
			if strings.Contains(header, "Cf-") {
				result.Vendor = "Cloudflare"
			} else if strings.Contains(header, "Akamai") {
				result.Vendor = "Akamai"
			} else if strings.Contains(header, "Amzn") {
				result.Vendor = "AWS"
			} else if strings.Contains(header, "GitHub") {
				result.Vendor = "GitHub"
			} else if strings.Contains(header, "Served-By") {
				result.Vendor = "Fastly"
			}
		}
	}

	return result
}

// extractVendor extracts vendor name from service string
func extractVendor(service string) string {
	service = strings.ToLower(service)

	vendors := map[string]string{
		"nginx":             "Nginx",
		"apache":            "Apache",
		"iis":               "Microsoft IIS",
		"cloudflare":        "Cloudflare",
		"fastly":            "Fastly",
		"akamai":            "Akamai",
		"github":            "GitHub",
		"amazon-s3":         "AWS S3",
		"amazon cloudfront": "AWS CloudFront",
		"google":            "Google",
		"microsoft":         "Microsoft",
	}

	for key, vendor := range vendors {
		if strings.Contains(service, key) {
			return vendor
		}
	}

	// Return first word if no match found
	parts := strings.Fields(service)
	if len(parts) > 0 {
		return parts[0]
	}

	return ""
}
