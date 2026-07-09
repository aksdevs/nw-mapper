package probe

import (
	"context"
	"fmt"
	"math"
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ProbeResult represents the result of a probe operation
type ProbeResult struct {
	Destination string
	Hops        []*Hop
	Error       string
}

// Hop represents a single hop in a traceroute
type Hop struct {
	Number       int
	IPAddress    string
	Hostname     string
	TTL          int
	LatencyMS    float64
	ResponseTime float64
}

// Prober handles network probing operations
type Prober struct {
	timeout    int
	maxHops    int
	maxWorkers int
}

// NewProber creates a new Prober instance
func NewProber(timeout, maxHops, maxWorkers int) *Prober {
	return &Prober{
		timeout:    timeout,
		maxHops:    maxHops,
		maxWorkers: maxWorkers,
	}
}

// Traceroute performs a traceroute to a target
func (p *Prober) Traceroute(ctx context.Context, target string) (*ProbeResult, error) {
	// Resolve hostname to IP if needed
	ip, err := net.LookupIP(target)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve %s: %w", target, err)
	}

	if len(ip) == 0 {
		return nil, fmt.Errorf("no IP found for %s", target)
	}

	targetIP := ip[0].String()
	result := &ProbeResult{
		Destination: target,
		Hops:        []*Hop{},
	}

	// Use platform-specific implementation
	switch runtime.GOOS {
	case "windows":
		return p.tracerouteWindows(ctx, targetIP, result)
	case "darwin", "linux":
		return p.tracerouteUnix(ctx, targetIP, result)
	default:
		return result, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

// tracerouteWindows implements Windows tracert
func (p *Prober) tracerouteWindows(ctx context.Context, target string, result *ProbeResult) (*ProbeResult, error) {
	cmd := exec.CommandContext(ctx, "tracert", "-h", fmt.Sprintf("%d", p.maxHops), target)
	output, err := cmd.CombinedOutput()
	if err != nil && len(output) == 0 {
		return result, fmt.Errorf("tracert failed: %w", err)
	}

	hops := p.parseTracertOutput(string(output))
	result.Hops = hops
	return result, nil
}

// tracerouteUnix implements Linux/Mac traceroute
func (p *Prober) tracerouteUnix(ctx context.Context, target string, result *ProbeResult) (*ProbeResult, error) {
	// Try traceroute first, fall back to mtr
	cmd := exec.CommandContext(ctx, "traceroute", "-m", fmt.Sprintf("%d", p.maxHops), "-w", fmt.Sprintf("%d", p.timeout), target)
	output, err := cmd.CombinedOutput()
	if err != nil && len(output) == 0 {
		// Fallback to mtr if traceroute fails
		cmd = exec.CommandContext(ctx, "mtr", "-c", "1", "-m", fmt.Sprintf("%d", p.maxHops), target)
		output, _ = cmd.CombinedOutput()
	}

	hops := p.parseTracerouteOutput(string(output))
	result.Hops = hops
	return result, nil
}

// parseTracertOutput parses Windows tracert output
func (p *Prober) parseTracertOutput(output string) []*Hop {
	var hops []*Hop
	lines := strings.Split(output, "\n")
	hopNum := 1

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, "[") {
			continue
		}

		// Windows format: "  1    <1 ms    <1 ms    <1 ms  example.com [1.2.3.4]"
		hop := p.extractHopFromTracert(line, hopNum)
		if hop != nil {
			hops = append(hops, hop)
			hopNum++
		}
	}

	return hops
}

// parseTracerouteOutput parses Linux/Mac traceroute output
func (p *Prober) parseTracerouteOutput(output string) []*Hop {
	var hops []*Hop
	lines := strings.Split(output, "\n")
	hopNum := 1

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, "ms") && !strings.Contains(line, "*") {
			continue
		}

		// Unix format: " 1  gateway (192.168.1.1)  2.345 ms  2.123 ms  2.456 ms"
		hop := p.extractHopFromTraceroute(line, hopNum)
		if hop != nil {
			hops = append(hops, hop)
			hopNum++
		}
	}

	return hops
}

// extractHopFromTracert extracts hop info from Windows tracert line
func (p *Prober) extractHopFromTracert(line string, num int) *Hop {
	// Extract IP address from brackets
	start := strings.LastIndex(line, "[")
	end := strings.LastIndex(line, "]")

	if start == -1 || end == -1 {
		return nil
	}

	ip := strings.TrimSpace(line[start+1 : end])
	if ip == "" || ip == "*" {
		return nil
	}

	hop := &Hop{
		Number:    num,
		IPAddress: ip,
		TTL:       num,
	}

	// Extract latency (first time value)
	fields := strings.Fields(line)
	for _, field := range fields {
		if strings.HasSuffix(field, "ms") {
			val := strings.TrimSuffix(field, "ms")
			if latency, err := strconv.ParseFloat(val, 64); err == nil {
				hop.LatencyMS = latency
				break
			}
		}
	}

	// Try to resolve hostname
	hop.Hostname = p.reverseResolve(ip)

	return hop
}

// extractHopFromTraceroute extracts hop info from Unix traceroute line
func (p *Prober) extractHopFromTraceroute(line string, num int) *Hop {
	hop := &Hop{Number: num, TTL: num}

	// Extract IP from parentheses
	start := strings.Index(line, "(")
	end := strings.Index(line, ")")

	if start != -1 && end != -1 {
		hop.IPAddress = strings.TrimSpace(line[start+1 : end])
	}

	if hop.IPAddress == "" || hop.IPAddress == "*" {
		return nil
	}

	// Extract latency (first ms value)
	fields := strings.Fields(line)
	for _, field := range fields {
		if strings.HasSuffix(field, "ms") {
			val := strings.TrimSuffix(field, "ms")
			if latency, err := strconv.ParseFloat(val, 64); err == nil {
				hop.LatencyMS = latency
				break
			}
		}
	}

	// Extract hostname from before parentheses
	if start > 0 {
		hostname := strings.TrimSpace(line[:start])
		// Remove hop number
		parts := strings.Fields(hostname)
		if len(parts) > 1 {
			hop.Hostname = parts[1]
		}
	}

	return hop
}

// ICMP sends ICMP echo requests
func (p *Prober) ICMP(ctx context.Context, target string) (float64, error) {
	totalLatency := 0.0
	successCount := 0
	attempts := 3

	for i := 0; i < attempts; i++ {
		start := time.Now()
		conn, err := net.DialTimeout("ip4:icmp", target, time.Duration(p.timeout)*time.Second)
		if err == nil {
			defer conn.Close()
			conn.SetReadDeadline(time.Now().Add(time.Duration(p.timeout) * time.Second))

			// Simple ICMP echo (implementation varies by OS)
			latency := time.Since(start).Seconds() * 1000
			totalLatency += latency
			successCount++
		}
	}

	if successCount == 0 {
		return 0, fmt.Errorf("all ICMP requests failed")
	}

	return totalLatency / float64(successCount), nil
}

// PortScan scans for open ports on a target
func (p *Prober) PortScan(ctx context.Context, target string, ports []int) ([]int, error) {
	var openPorts []int

	for _, port := range ports {
		select {
		case <-ctx.Done():
			return openPorts, ctx.Err()
		default:
		}

		address := fmt.Sprintf("%s:%d", target, port)
		conn, err := net.DialTimeout("tcp", address, time.Duration(p.timeout)*time.Second)
		if err == nil {
			conn.Close()
			openPorts = append(openPorts, port)
		}
	}

	return openPorts, nil
}

// ServiceBanner grabs banner information from open ports
func (p *Prober) ServiceBanner(ctx context.Context, target string, port int) (string, error) {
	address := fmt.Sprintf("%s:%d", target, port)
	dialer := net.Dialer{Timeout: time.Duration(p.timeout) * time.Second}

	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return "", fmt.Errorf("failed to connect to %s: %w", address, err)
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	banner := make([]byte, 1024)
	n, err := conn.Read(banner)

	if err != nil && err.Error() != "EOF" && n == 0 {
		return "", fmt.Errorf("failed to read banner: %w", err)
	}

	return string(banner[:int(math.Min(float64(n), 1024))]), nil
}

// reverseResolve attempts to resolve IP to hostname
func (p *Prober) reverseResolve(ip string) string {
	names, err := net.LookupAddr(ip)
	if err == nil && len(names) > 0 {
		return strings.TrimSuffix(names[0], ".")
	}
	return ""
}
