package analysis

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/example/nw-mapper/internal/models"
)

// Aggregator handles result aggregation and deduplication
type Aggregator struct {
	nodes map[string]*models.NetworkNode
	edges map[string]*models.NetworkEdge // Use map for deduplication
	mu    sync.RWMutex
}

// NewAggregator creates a new Aggregator
func NewAggregator() *Aggregator {
	return &Aggregator{
		nodes: make(map[string]*models.NetworkNode),
		edges: make(map[string]*models.NetworkEdge),
	}
}

// AddNode adds or merges a network node
func (a *Aggregator) AddNode(node *models.NetworkNode) {
	if node == nil {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if existingNode, exists := a.nodes[node.ID]; exists {
		a.mergeNode(existingNode, node)
	} else {
		a.nodes[node.ID] = node
	}
}

// AddEdge adds a network edge with deduplication
func (a *Aggregator) AddEdge(edge *models.NetworkEdge) {
	if edge == nil {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	edgeKey := fmt.Sprintf("%s-%s-%s", edge.Source, edge.Target, edge.Type)
	if existingEdge, exists := a.edges[edgeKey]; exists {
		if edge.Confidence > existingEdge.Confidence {
			existingEdge.Confidence = edge.Confidence
		}
	} else {
		a.edges[edgeKey] = edge
	}
}

// AddNodeBatch adds multiple nodes efficiently
func (a *Aggregator) AddNodeBatch(nodes []*models.NetworkNode) {
	for _, node := range nodes {
		a.AddNode(node)
	}
}

// AddEdgeBatch adds multiple edges efficiently
func (a *Aggregator) AddEdgeBatch(edges []*models.NetworkEdge) {
	for _, edge := range edges {
		a.AddEdge(edge)
	}
}

// GetAnalysisResult generates the final result
func (a *Aggregator) GetAnalysisResult() *models.AnalysisResult {
	a.mu.Lock()
	defer a.mu.Unlock()

	redundancySummary := a.annotateReliabilityLocked()

	nodes := make([]*models.NetworkNode, 0, len(a.nodes))
	for _, node := range a.nodes {
		nodes = append(nodes, node)
	}

	edges := make([]*models.NetworkEdge, 0, len(a.edges))
	for _, edge := range a.edges {
		edges = append(edges, edge)
	}

	table := a.generateTable(nodes)

	result := &models.AnalysisResult{
		Nodes:     nodes,
		Edges:     edges,
		Table:     table,
		StartTime: time.Now(),
		EndTime:   time.Now(),
		Metadata: map[string]interface{}{
			"node_count":         len(nodes),
			"edge_count":         len(edges),
			"total_ips":          a.countIPs(nodes),
			"total_vendors":      a.countVendors(nodes),
			"redundancy_summary": redundancySummary,
		},
	}

	result.Duration = result.EndTime.Sub(result.StartTime).Seconds()
	return result
}

// mergeNode merges source node into destination node
func (a *Aggregator) mergeNode(dest, src *models.NetworkNode) {
	seen := make(map[string]bool)
	for _, ip := range dest.IPv4 {
		seen[ip] = true
	}
	for _, ip := range src.IPv4 {
		if !seen[ip] && ip != "" {
			dest.IPv4 = append(dest.IPv4, ip)
		}
	}

	for _, ip := range src.IPv6 {
		if !seen[ip] && ip != "" {
			dest.IPv6 = append(dest.IPv6, ip)
		}
	}

	portSeen := make(map[int]bool)
	for _, port := range dest.Ports {
		portSeen[port] = true
	}
	for _, port := range src.Ports {
		if !portSeen[port] && port != 0 {
			dest.Ports = append(dest.Ports, port)
		}
	}

	hostSeen := make(map[string]bool)
	for _, host := range dest.Hostnames {
		hostSeen[host] = true
	}
	for _, host := range src.Hostnames {
		if !hostSeen[host] && host != "" {
			dest.Hostnames = append(dest.Hostnames, host)
		}
	}

	srcSet := make(map[string]bool)
	for _, s := range dest.Sources {
		srcSet[s] = true
	}
	for _, s := range src.Sources {
		if !srcSet[s] && s != "" {
			dest.Sources = append(dest.Sources, s)
		}
	}

	if dest.Layers == nil {
		dest.Layers = make(map[string]*models.ConfidenceInfo)
	}
	for layer, info := range src.Layers {
		if _, exists := dest.Layers[layer]; !exists {
			dest.Layers[layer] = info
		} else if info.Score > dest.Layers[layer].Score {
			dest.Layers[layer] = info
		}
	}

	if src.Confidence > dest.Confidence {
		dest.Confidence = src.Confidence
	}
	if src.Vendor != "" && dest.Vendor == "" {
		dest.Vendor = src.Vendor
	}
	if src.VendorOUI != "" && dest.VendorOUI == "" {
		dest.VendorOUI = src.VendorOUI
	}
	if src.MACAddress != "" && dest.MACAddress == "" {
		dest.MACAddress = src.MACAddress
	}
	if src.DiscoveredAt.After(dest.DiscoveredAt) {
		dest.DiscoveredAt = src.DiscoveredAt
	}
}

func (a *Aggregator) generateTable(nodes []*models.NetworkNode) []*models.TableRow {
	rows := make([]*models.TableRow, 0, len(nodes))

	for _, node := range nodes {
		ips := append([]string{}, node.IPv4...)
		ips = append(ips, node.IPv6...)
		if len(ips) == 0 {
			ips = []string{""}
		}

		ports := append([]int{}, node.Ports...)
		if len(ports) == 0 {
			ports = []int{0}
		}

		for _, ip := range ips {
			for _, port := range ports {
				row := &models.TableRow{
					ID:               a.tableRowID(node.ID, ip, port),
					DNSName:          a.firstHostname(node.Hostnames),
					DeviceType:       node.Type,
					Vendor:           node.Vendor,
					MACAddress:       node.MACAddress,
					VendorOUI:        node.VendorOUI,
					Layers:           a.layersToString(node.Layers),
					Confidence:       node.Confidence,
					ConfidenceMin:    node.ConfidenceMin,
					ConfidenceMax:    node.ConfidenceMax,
					RedundancyStatus: node.RedundancyStatus,
					RedundancyMode:   node.RedundancyMode,
					RedundancyGroup:  node.RedundancyGroup,
					FailurePoint:     node.FailurePoint,
					Sources:          node.Sources,
				}

				if ip != "" {
					if strings.Contains(ip, ":") {
						row.IPv6 = ip
					} else {
						row.IPv4 = ip
					}
				}
				if port != 0 {
					row.Port = &port
				}

				rows = append(rows, row)
			}
		}
	}

	return rows
}

func (a *Aggregator) tableRowID(nodeID, ip string, port int) string {
	if port != 0 && ip != "" {
		return fmt.Sprintf("%s_%s_%d", nodeID, ip, port)
	}
	if ip != "" {
		return fmt.Sprintf("%s_%s", nodeID, ip)
	}
	return nodeID
}

type redundancySummary struct {
	ActiveActiveGroups int `json:"active_active_groups"`
	SinglePoints       int `json:"single_points"`
	ObservedActive     int `json:"observed_active"`
}

func (a *Aggregator) annotateReliabilityLocked() redundancySummary {
	groups := make(map[string][]*models.NetworkNode)
	for _, node := range a.nodes {
		node.ConfidenceMin, node.ConfidenceMax = a.confidenceInterval(node)
		if a.isRedundancyCandidate(node) {
			group := a.redundancyGroupKey(node)
			node.RedundancyGroup = group
			node.RedundancyStatus = "active"
			groups[group] = append(groups[group], node)
		}
	}

	summary := redundancySummary{}
	for _, groupNodes := range groups {
		if len(groupNodes) > 1 {
			summary.ActiveActiveGroups++
			for _, node := range groupNodes {
				node.RedundancyMode = "active_active"
				node.FailurePoint = false
			}
			continue
		}

		node := groupNodes[0]
		node.RedundancyMode = "single_observed"
		node.FailurePoint = true
		summary.SinglePoints++
	}

	for _, node := range a.nodes {
		if node.RedundancyStatus == "active" {
			summary.ObservedActive++
		}
	}
	return summary
}

func (a *Aggregator) confidenceInterval(node *models.NetworkNode) (float64, float64) {
	confidence := node.Confidence
	if confidence == 0 {
		confidence = 0.50
	}

	margin := 0.05
	if len(node.Sources) < 2 {
		margin += 0.08
	}
	if len(node.Layers) < 2 {
		margin += 0.05
	}
	if node.Type == "router" || node.Type == "edge_router" {
		margin += 0.03
	}

	min := confidence - margin
	max := confidence + margin
	if min < 0 {
		min = 0
	}
	if max > 1 {
		max = 1
	}
	return min, max
}

func (a *Aggregator) isRedundancyCandidate(node *models.NetworkNode) bool {
	switch node.Type {
	case "load_balancer", "server", "router", "edge_router", "switch", "nic":
		return true
	default:
		return false
	}
}

func (a *Aggregator) redundancyGroupKey(node *models.NetworkNode) string {
	if node.Metadata != nil {
		if hop, ok := node.Metadata["hop"]; ok && (node.Type == "router" || node.Type == "edge_router") {
			return fmt.Sprintf("%s-hop-%v", node.Type, hop)
		}
		if role, ok := node.Metadata["role"].(string); ok && role == "target" {
			return fmt.Sprintf("target-%s-%s", node.Type, a.firstHostname(node.Hostnames))
		}
		if role, ok := node.Metadata["role"].(string); ok && role == "local_physical_interface" {
			return "local-access-interfaces"
		}
	}
	return fmt.Sprintf("%s-%s", node.Type, a.firstHostname(node.Hostnames))
}

func (a *Aggregator) firstHostname(hostnames []string) string {
	if len(hostnames) > 0 {
		return hostnames[0]
	}
	return ""
}

func (a *Aggregator) layersToString(layers map[string]*models.ConfidenceInfo) string {
	var result string
	for layer := range layers {
		if result != "" {
			result += ","
		}
		result += layer
	}
	return result
}

func (a *Aggregator) countIPs(nodes []*models.NetworkNode) int {
	seen := make(map[string]bool)
	for _, node := range nodes {
		for _, ip := range node.IPv4 {
			if ip != "" {
				seen[ip] = true
			}
		}
		for _, ip := range node.IPv6 {
			if ip != "" {
				seen[ip] = true
			}
		}
	}
	return len(seen)
}

func (a *Aggregator) countVendors(nodes []*models.NetworkNode) int {
	vendorSet := make(map[string]bool)
	for _, node := range nodes {
		if node.Vendor != "" && node.Vendor != "Unknown" {
			vendorSet[node.Vendor] = true
		}
	}
	return len(vendorSet)
}

// GetNodeCount returns the number of nodes
func (a *Aggregator) GetNodeCount() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.nodes)
}

// GetEdgeCount returns the number of edges
func (a *Aggregator) GetEdgeCount() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.edges)
}

// Clear resets the aggregator (for new analysis)
func (a *Aggregator) Clear() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.nodes = make(map[string]*models.NetworkNode)
	a.edges = make(map[string]*models.NetworkEdge)
	log.Println("Aggregator cleared")
}
