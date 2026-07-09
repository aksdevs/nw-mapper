package models

import "time"

// NetworkNode represents a network device or service endpoint
type NetworkNode struct {
	ID               string                     `json:"id"`
	Label            string                     `json:"label"`
	Type             string                     `json:"type"` // domain, server, load_balancer, router, edge_router, switch, cdn, hop, isp, nic
	IPv4             []string                   `json:"ipv4,omitempty"`
	IPv6             []string                   `json:"ipv6,omitempty"`
	Ports            []int                      `json:"ports,omitempty"`
	Hostnames        []string                   `json:"hostnames,omitempty"`
	Vendor           string                     `json:"vendor,omitempty"`
	VendorOUI        string                     `json:"vendor_oui,omitempty"`
	MACAddress       string                     `json:"mac_address,omitempty"`
	Layers           map[string]*ConfidenceInfo `json:"layers"`
	Confidence       float64                    `json:"confidence"`
	ConfidenceMin    float64                    `json:"confidence_min"`
	ConfidenceMax    float64                    `json:"confidence_max"`
	RedundancyStatus string                     `json:"redundancy_status,omitempty"`
	RedundancyMode   string                     `json:"redundancy_mode,omitempty"`
	RedundancyGroup  string                     `json:"redundancy_group,omitempty"`
	FailurePoint     bool                       `json:"failure_point,omitempty"`
	Sources          []string                   `json:"sources"`
	Metadata         map[string]interface{}     `json:"metadata,omitempty"`
	DiscoveredAt     time.Time                  `json:"discovered_at"`
}

// NetworkEdge represents a connection between two nodes
type NetworkEdge struct {
	Source     string   `json:"source"`
	Target     string   `json:"target"`
	Type       string   `json:"type"`
	LatencyMS  *float64 `json:"latency_ms,omitempty"`
	Hops       *int     `json:"hops,omitempty"`
	Confidence float64  `json:"confidence"`
}

// ConfidenceInfo represents confidence metadata for a layer
type ConfidenceInfo struct {
	Score       float64  `json:"score"`
	Methods     []string `json:"methods"`
	Freshness   float64  `json:"freshness"`
	SourceTrust float64  `json:"source_trust"`
}

// AnalysisResult represents the full analysis output
type AnalysisResult struct {
	Nodes     []*NetworkNode         `json:"nodes"`
	Edges     []*NetworkEdge         `json:"edges"`
	Table     []*TableRow            `json:"table"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	StartTime time.Time              `json:"start_time"`
	EndTime   time.Time              `json:"end_time"`
	Duration  float64                `json:"duration_seconds"`
}

// TableRow represents a row in the results table
type TableRow struct {
	ID               string   `json:"id"`
	IPv4             string   `json:"ipv4,omitempty"`
	IPv6             string   `json:"ipv6,omitempty"`
	Port             *int     `json:"port,omitempty"`
	DNSName          string   `json:"dns_name,omitempty"`
	DeviceType       string   `json:"device_type"`
	Vendor           string   `json:"vendor"`
	MACAddress       string   `json:"mac_address,omitempty"`
	VendorOUI        string   `json:"vendor_oui,omitempty"`
	Layers           string   `json:"layers"`
	Confidence       float64  `json:"confidence"`
	ConfidenceMin    float64  `json:"confidence_min"`
	ConfidenceMax    float64  `json:"confidence_max"`
	RedundancyStatus string   `json:"redundancy_status,omitempty"`
	RedundancyMode   string   `json:"redundancy_mode,omitempty"`
	RedundancyGroup  string   `json:"redundancy_group,omitempty"`
	FailurePoint     bool     `json:"failure_point,omitempty"`
	Sources          []string `json:"sources"`
}
