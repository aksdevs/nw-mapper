package orchestration

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/example/nw-mapper/internal/analysis"
	"github.com/example/nw-mapper/internal/confidence"
	"github.com/example/nw-mapper/internal/dns"
	"github.com/example/nw-mapper/internal/integrations"
	"github.com/example/nw-mapper/internal/models"
	"github.com/example/nw-mapper/internal/probe"
	"github.com/example/nw-mapper/internal/vendor"
	"github.com/example/nw-mapper/internal/whois"
)

// Intermediate result types
type probeResult struct {
	Traceroute []*probe.Hop
	OpenPorts  []int
	Latency    float64
	Banners    map[int]string
}

type whoisResult = whois.WHOISResult

type apiResult struct {
	IP     string
	Geo    *integrations.GeoIPResult
	Threat *integrations.ReputationResult
}

// NetworkAnalyzer orchestrates all analysis modules
type NetworkAnalyzer struct {
	probeModule      *probe.Module
	dnsModule        *dns.Module
	whoisModule      *whois.Module
	vendorModule     *vendor.Module
	confidenceModule *confidence.Module
	ipinfoClient     *integrations.IPInfoClient
	abuseIPDBClient  *integrations.AbuseIPDBClient
	aggregator       *analysis.Aggregator
	progressChan     chan string
}

// NewNetworkAnalyzer creates a new analyzer with all modules
func NewNetworkAnalyzer() *NetworkAnalyzer {
	return &NetworkAnalyzer{
		probeModule:      probe.NewModule(),
		dnsModule:        dns.NewModule(),
		whoisModule:      whois.NewModule(),
		vendorModule:     vendor.NewModule(),
		confidenceModule: confidence.NewModule(),
		ipinfoClient:     integrations.NewIPInfoClient(""),
		abuseIPDBClient:  integrations.NewAbuseIPDBClient(""),
		aggregator:       analysis.NewAggregator(),
		progressChan:     make(chan string, 100),
	}
}

// GetProgressChannel returns the progress channel for real-time updates
func (na *NetworkAnalyzer) GetProgressChannel() <-chan string {
	return na.progressChan
}

// AnalyzeURL processes a full analysis from URL to results
func (na *NetworkAnalyzer) AnalyzeURL(ctx context.Context, targetURL string) (*models.AnalysisResult, error) {
	startTime := time.Now()
	na.aggregator.Clear()

	// Step 1: Parse URL and extract hostname
	hostname, err := na.parseURL(targetURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}
	na.logProgress(fmt.Sprintf("Target: %s", hostname))

	// Step 2: DNS resolution - get IP addresses
	na.logProgress("Step 1/6: DNS Resolution...")
	dnsResults, err := na.dnsModule.Resolve(ctx, hostname)
	if err != nil {
		na.logProgress(fmt.Sprintf("Warning: DNS resolution failed: %v", err))
	}

	var targetIPs []string
	if dnsResults != nil {
		targetIPs = append(targetIPs, dnsResults.A...)
		targetIPs = append(targetIPs, dnsResults.AAAA...)
	} else {
		// Fallback to single IP resolution
		resolved, err := net.LookupIP(hostname)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve hostname: %w", err)
		}
		for _, ip := range resolved {
			targetIPs = append(targetIPs, ip.String())
		}
	}

	na.logProgress(fmt.Sprintf("Resolved %d IPs: %v", len(targetIPs), targetIPs))

	// Step 3: Network probing (parallel)
	na.logProgress("Step 2/6: Network Probing...")
	probeResults := na.parallelProbing(ctx, targetIPs)

	// Step 4: WHOIS lookups (parallel)
	na.logProgress("Step 3/6: WHOIS Lookups...")
	whoisResults := na.parallelWHOIS(ctx, targetIPs)

	// Step 5: Vendor identification (parallel)
	na.logProgress("Step 4/6: Vendor Identification...")
	vendorResults := na.parallelVendorIdentification(ctx, targetIPs, probeResults)

	// Step 6: Third-party API queries (parallel)
	na.logProgress("Step 5/6: Third-party API Queries...")
	apiResults := na.parallelAPIQueries(ctx, targetIPs)

	// Step 7: Aggregation and confidence scoring
	na.logProgress("Step 6/6: Aggregation & Scoring...")
	na.aggregateResults(probeResults, whoisResults, vendorResults, apiResults, dnsResults, hostname)

	// Get final result
	result := na.aggregator.GetAnalysisResult()
	result.StartTime = startTime
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime).Seconds()
	if result.Metadata == nil {
		result.Metadata = make(map[string]interface{})
	}
	result.Metadata["target"] = hostname

	na.logProgress("Analysis complete")
	return result, nil
}

// parseURL extracts hostname from URL
func (na *NetworkAnalyzer) parseURL(targetURL string) (string, error) {
	// Simple extraction: remove protocol if present
	hostname := targetURL
	if len(hostname) > 8 && hostname[:8] == "https://" {
		hostname = hostname[8:]
	} else if len(hostname) > 7 && hostname[:7] == "http://" {
		hostname = hostname[7:]
	}

	// Remove path if present
	for i, c := range hostname {
		if c == '/' || c == ':' {
			hostname = hostname[:i]
			break
		}
	}

	if hostname == "" {
		return "", fmt.Errorf("invalid URL")
	}

	return hostname, nil
}

// parallelProbing executes probing for all IPs in parallel
func (na *NetworkAnalyzer) parallelProbing(ctx context.Context, ips []string) map[string]*probeResult {
	results := make(map[string]*probeResult)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, ip := range ips {
		wg.Add(1)
		go func(targetIP string) {
			defer wg.Done()

			result := &probeResult{
				Traceroute: nil,
				OpenPorts:  []int{},
				Latency:    0,
				Banners:    make(map[int]string),
			}

			// Traceroute
			trace, err := na.probeModule.Traceroute(ctx, targetIP)
			if err != nil {
				log.Printf("Traceroute to %s failed: %v", targetIP, err)
			} else if trace != nil {
				result.Traceroute = trace.Hops
			}

			// ICMP ping
			latency, err := na.probeModule.ICMP(ctx, targetIP)
			if err != nil {
				log.Printf("ICMP ping to %s failed: %v", targetIP, err)
			} else {
				result.Latency = latency
			}

			// Port scan
			ports, err := na.probeModule.PortScan(ctx, targetIP)
			if err != nil {
				log.Printf("Port scan of %s failed: %v", targetIP, err)
			} else {
				result.OpenPorts = ports
			}

			// Banner grabbing for each open port
			for _, port := range ports {
				banner, err := na.probeModule.ServiceBanner(ctx, targetIP, port)
				if err != nil {
					log.Printf("Banner grab for %s:%d failed: %v", targetIP, port, err)
				} else {
					result.Banners[port] = banner
				}
			}

			mu.Lock()
			results[targetIP] = result
			mu.Unlock()
		}(ip)
	}

	wg.Wait()
	return results
}

// parallelWHOIS performs WHOIS lookups in parallel
func (na *NetworkAnalyzer) parallelWHOIS(ctx context.Context, ips []string) map[string]*whoisResult {
	results := make(map[string]*whoisResult)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, ip := range ips {
		wg.Add(1)
		go func(targetIP string) {
			defer wg.Done()

			// Access client through public method
			whoisClient := na.whoisModule.Client()
			if whoisData, err := whoisClient.LookupIP(ctx, targetIP); err == nil {
				mu.Lock()
				results[targetIP] = whoisData
				mu.Unlock()
			} else {
				log.Printf("WHOIS lookup for %s failed: %v", targetIP, err)
			}
		}(ip)
	}

	wg.Wait()
	return results
}

// parallelVendorIdentification identifies vendors in parallel
func (na *NetworkAnalyzer) parallelVendorIdentification(ctx context.Context, ips []string, probeResults map[string]*probeResult) map[string]*vendor.FingerprintResult {
	results := make(map[string]*vendor.FingerprintResult)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, ip := range ips {
		wg.Add(1)
		go func(targetIP string) {
			defer wg.Done()

			// Attempt service fingerprinting on port 80 or 443
			fps, err := na.vendorModule.FingerprintService(ctx, targetIP, 80)
			if err != nil {
				// Try HTTPS if HTTP fails
				fps, err = na.vendorModule.FingerprintService(ctx, targetIP, 443)
			}

			if fps != nil {
				mu.Lock()
				results[targetIP] = fps
				mu.Unlock()
			}
		}(ip)
	}

	wg.Wait()
	return results
}

// parallelAPIQueries performs third-party API queries in parallel
func (na *NetworkAnalyzer) parallelAPIQueries(ctx context.Context, ips []string) map[string]*apiResult {
	results := make(map[string]*apiResult)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, ip := range ips {
		wg.Add(1)
		go func(targetIP string) {
			defer wg.Done()

			result := &apiResult{
				IP: targetIP,
			}

			// IPInfo query
			if geoRes, err := na.ipinfoClient.LookupIP(ctx, targetIP); err == nil {
				result.Geo = geoRes
			} else {
				log.Printf("IPInfo query for %s failed: %v", targetIP, err)
			}

			// Threat intelligence query
			if threatRes, err := na.abuseIPDBClient.CheckReputation(ctx, targetIP); err == nil {
				result.Threat = threatRes
			} else {
				log.Printf("AbuseIPDB query for %s failed: %v", targetIP, err)
			}

			mu.Lock()
			results[targetIP] = result
			mu.Unlock()
		}(ip)
	}

	wg.Wait()
	return results
}

// aggregateResults combines all results into the aggregator
func (na *NetworkAnalyzer) aggregateResults(
	probeResults map[string]*probeResult,
	whoisResults map[string]*whoisResult,
	vendorResults map[string]*vendor.FingerprintResult,
	apiResults map[string]*apiResult,
	dnsResults *dns.DNSResult,
	hostname string,
) {
	for ip, probeResult := range probeResults {
		node := &models.NetworkNode{
			ID:           ip,
			Label:        ip,
			Type:         na.inferTargetDeviceType(len(probeResults), probeResult.OpenPorts),
			IPv4:         na.ipv4List(ip),
			IPv6:         na.ipv6List(ip),
			Ports:        probeResult.OpenPorts,
			Hostnames:    na.hostnamesForTarget(hostname, dnsResults),
			Sources:      []string{"probe", "dns"},
			Layers:       make(map[string]*models.ConfidenceInfo),
			Metadata:     map[string]interface{}{"role": "target"},
			DiscoveredAt: time.Now(),
		}

		if len(node.Hostnames) > 0 {
			node.Layers["L7"] = &models.ConfidenceInfo{
				Score:   0.90,
				Methods: []string{"dns_resolution"},
			}
		}

		if len(probeResult.Traceroute) > 0 {
			node.Layers["L3"] = &models.ConfidenceInfo{
				Score:   0.85,
				Methods: []string{"traceroute"},
			}
		}

		if len(probeResult.OpenPorts) > 0 {
			node.Layers["L4"] = &models.ConfidenceInfo{
				Score:   0.90,
				Methods: []string{"port_scan"},
			}
		}

		if whoisData, ok := whoisResults[ip]; ok {
			if whoisData.Organization != "" {
				node.Metadata["organization"] = whoisData.Organization
				node.Metadata["country"] = whoisData.Country
				node.Metadata["asn"] = whoisData.ASN
				if node.Vendor == "" {
					node.Vendor = whoisData.Organization
				}
			}
			node.Sources = append(node.Sources, "whois")
		}

		if vendorData, ok := vendorResults[ip]; ok && vendorData != nil {
			if vendorData.Vendor != "" {
				node.Vendor = vendorData.Vendor
			}
			node.Sources = append(node.Sources, "vendor_id")
		}

		if apiData, ok := apiResults[ip]; ok {
			if apiData.Geo != nil {
				node.Metadata["geo"] = map[string]string{
					"country": apiData.Geo.CountryCode,
					"city":    apiData.Geo.City,
				}
			}
			if apiData.Threat != nil && apiData.Threat.ThreatLevel > 0 {
				node.Metadata["threat_level"] = apiData.Threat.ThreatLevel
			}
		}

		if node.Vendor == "" {
			node.Vendor = "Unknown"
		}
		node.Confidence = na.confidenceModule.AggregateConfidence(node.Layers)
		na.aggregator.AddNode(node)
	}

	na.addLocalPhysicalNodes(probeResults)

	for _, probeResult := range probeResults {
		if probeResult.Traceroute == nil {
			continue
		}

		for i, hop := range probeResult.Traceroute {
			if hop.IPAddress == "" {
				continue
			}

			hopNode := &models.NetworkNode{
				ID:        hop.IPAddress,
				Label:     hop.IPAddress,
				Type:      na.inferHopDeviceType(i, len(probeResult.Traceroute)),
				IPv4:      na.ipv4List(hop.IPAddress),
				IPv6:      na.ipv6List(hop.IPAddress),
				Hostnames: na.compactStrings([]string{hop.Hostname}),
				Vendor:    "Unknown",
				Sources:   []string{"traceroute"},
				Layers: map[string]*models.ConfidenceInfo{
					"L3": &models.ConfidenceInfo{
						Score:   0.85,
						Methods: []string{"traceroute"},
					},
				},
				Metadata: map[string]interface{}{
					"hop":        hop.Number,
					"latency_ms": hop.LatencyMS,
				},
				DiscoveredAt: time.Now(),
			}
			hopNode.Confidence = na.confidenceModule.AggregateConfidence(hopNode.Layers)
			na.aggregator.AddNode(hopNode)
		}

		for i := 0; i < len(probeResult.Traceroute)-1; i++ {
			hop := probeResult.Traceroute[i]
			nextHop := probeResult.Traceroute[i+1]

			if hop.IPAddress != "" && nextHop.IPAddress != "" {
				hopNum := i + 1
				edge := &models.NetworkEdge{
					Source:     hop.IPAddress,
					Target:     nextHop.IPAddress,
					Type:       "routing",
					Confidence: 0.85,
					LatencyMS:  &hop.LatencyMS,
					Hops:       &hopNum,
				}
				na.aggregator.AddEdge(edge)
			}
		}
	}
}

func (na *NetworkAnalyzer) addLocalPhysicalNodes(probeResults map[string]*probeResult) {
	interfaces, err := net.Interfaces()
	if err != nil {
		log.Printf("Local interface discovery failed: %v", err)
		return
	}

	var firstHop string
	for _, result := range probeResults {
		if len(result.Traceroute) > 0 && result.Traceroute[0].IPAddress != "" {
			firstHop = result.Traceroute[0].IPAddress
			break
		}
	}

	for _, iface := range interfaces {
		if !na.isUsablePhysicalInterface(iface) {
			continue
		}

		nodeID := "iface:" + iface.Name
		node := &models.NetworkNode{
			ID:         nodeID,
			Label:      iface.Name,
			Type:       "nic",
			MACAddress: iface.HardwareAddr.String(),
			Vendor:     "Unknown",
			Sources:    []string{"local_interface"},
			Layers: map[string]*models.ConfidenceInfo{
				"L1": &models.ConfidenceInfo{
					Score:   0.95,
					Methods: []string{"local_interface"},
				},
				"L2": &models.ConfidenceInfo{
					Score:   0.95,
					Methods: []string{"mac_address"},
				},
			},
			Metadata: map[string]interface{}{
				"interface_index": iface.Index,
				"mtu":             iface.MTU,
				"flags":           iface.Flags.String(),
				"role":            "local_physical_interface",
			},
			DiscoveredAt: time.Now(),
		}
		node.Confidence = na.confidenceModule.AggregateConfidence(node.Layers)
		na.aggregator.AddNode(node)

		if firstHop != "" {
			edge := &models.NetworkEdge{
				Source:     nodeID,
				Target:     firstHop,
				Type:       "physical_access",
				Confidence: 0.70,
			}
			na.aggregator.AddEdge(edge)
		}
	}
}

func (na *NetworkAnalyzer) isUsablePhysicalInterface(iface net.Interface) bool {
	if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
		return false
	}
	return len(iface.HardwareAddr) > 0
}
func (na *NetworkAnalyzer) ipv4List(ip string) []string {
	parsed := net.ParseIP(ip)
	if parsed != nil && parsed.To4() != nil {
		return []string{ip}
	}
	return nil
}

func (na *NetworkAnalyzer) ipv6List(ip string) []string {
	parsed := net.ParseIP(ip)
	if parsed != nil && parsed.To4() == nil {
		return []string{ip}
	}
	return nil
}

func (na *NetworkAnalyzer) hostnamesForTarget(hostname string, dnsResults *dns.DNSResult) []string {
	values := []string{hostname}
	if dnsResults != nil {
		values = append(values, dnsResults.CNAME...)
	}
	return na.compactStrings(values)
}

func (na *NetworkAnalyzer) compactStrings(values []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func (na *NetworkAnalyzer) inferTargetDeviceType(targetCount int, ports []int) string {
	if targetCount > 1 && hasAnyPort(ports, 80, 443, 8080, 8443) {
		return "load_balancer"
	}
	if hasAnyPort(ports, 80, 443, 8080, 8443) {
		return "server"
	}
	return "server"
}

func (na *NetworkAnalyzer) inferHopDeviceType(index, total int) string {
	if index == 0 || index >= total-2 {
		return "edge_router"
	}
	return "router"
}

func hasAnyPort(ports []int, candidates ...int) bool {
	for _, port := range ports {
		for _, candidate := range candidates {
			if port == candidate {
				return true
			}
		}
	}
	return false
}

// logProgress sends a progress message
func (na *NetworkAnalyzer) logProgress(message string) {
	log.Println("[PROGRESS]", message)
	select {
	case na.progressChan <- message:
	default:
		// Channel full, non-blocking
	}
}
