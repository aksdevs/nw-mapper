package confidence

import (
	"math"
	"time"
)

// ConfidenceScorer calculates confidence scores for discovered information
type ConfidenceScorer struct {
	dataFreshnessTTL int // seconds
	baseMethodTrust  map[string]float64
}

// NewConfidenceScorer creates a new confidence scorer
func NewConfidenceScorer(dataTTL int) *ConfidenceScorer {
	return &ConfidenceScorer{
		dataFreshnessTTL: dataTTL,
		baseMethodTrust: map[string]float64{
			"traceroute":       0.85,
			"dns_resolution":   0.90,
			"whois":            0.88,
			"mac_oui":          0.92,
			"tls_certificate":  0.95,
			"http_headers":     0.70,
			"third_party_api":  0.80,
			"packet_capture":   0.98,
			"ttl_analysis":     0.65,
			"service_finger":   0.75,
		},
	}
}

// CalculateScore computes confidence score based on multiple factors
func (cs *ConfidenceScorer) CalculateScore(
	methods []string,
	discoveredAt time.Time,
	agreementLevel float64, // 0-1: how well multiple methods agree
) float64 {
	if len(methods) == 0 {
		return 0
	}

	// 1. Calculate average method trust
	methodTrust := cs.calculateAverageTrust(methods)

	// 2. Calculate data freshness factor
	freshness := cs.calculateFreshness(discoveredAt)

	// 3. Calculate method agreement bonus
	agreement := cs.calculateAgreement(agreementLevel, len(methods))

	// Combine factors: (method_trust * 0.4) + (freshness * 0.3) + (agreement * 0.3)
	finalScore := (methodTrust * 0.4) + (freshness * 0.3) + (agreement * 0.3)

	return math.Min(finalScore, 1.0) // Cap at 1.0
}

// CalculatePerLayerConfidence computes confidence for each OSI layer
func (cs *ConfidenceScorer) CalculatePerLayerConfidence(
	layer string,
	methods []string,
	discoveredAt time.Time,
) float64 {
	// TODO: Implement layer-specific confidence
	// Different layers may have different confidence factors
	// e.g., L7 application layer vs L2 link layer

	score := cs.CalculateScore(methods, discoveredAt, 0.8)

	// Layer-specific adjustments
	switch layer {
	case "L7":
		score *= 0.95 // Application layer usually reliable
	case "L6":
		score *= 0.90 // Presentation
	case "L5":
		score *= 0.85 // Session
	case "L4":
		score *= 0.88 // Transport
	case "L3":
		score *= 0.92 // Network
	case "L2":
		score *= 0.95 // Data link
	case "L1":
		score *= 0.60 // Physical (harder to determine)
	}

	return math.Min(score, 1.0)
}

// calculateAverageTrust computes average trust weighted by method
func (cs *ConfidenceScorer) calculateAverageTrust(methods []string) float64 {
	if len(methods) == 0 {
		return 0
	}

	sum := 0.0
	count := 0

	for _, method := range methods {
		if trust, exists := cs.baseMethodTrust[method]; exists {
			sum += trust
			count++
		}
	}

	if count == 0 {
		return 0.5 // Default trust for unknown methods
	}

	return sum / float64(count)
}

// calculateFreshness computes freshness score based on age
func (cs *ConfidenceScorer) calculateFreshness(discoveredAt time.Time) float64 {
	age := time.Since(discoveredAt).Seconds()
	maxAge := float64(cs.dataFreshnessTTL)

	if age < 0 {
		age = 0
	}

	// Linear decay: 1.0 at discovery, 0.0 after TTL
	freshness := 1.0 - (age / maxAge)
	if freshness < 0 {
		freshness = 0
	}

	return freshness
}

// calculateAgreement computes bonus for multiple independent methods
func (cs *ConfidenceScorer) calculateAgreement(agreementLevel float64, methodCount int) float64 {
	// More methods that agree = higher confidence
	// agreementLevel is user-provided measure of how well methods agree (0-1)

	if methodCount < 2 {
		return 0 // No backup confirmation
	}

	methodBonus := math.Min(float64(methodCount-1)*0.15, 0.5) // Max 0.5 bonus
	return (agreementLevel * methodBonus)
}

// AggregateConfidence merges confidence scores from multiple discoveries
func (cs *ConfidenceScorer) AggregateConfidence(scores []float64) float64 {
	if len(scores) == 0 {
		return 0
	}

	// Simple averaging with slight bias toward higher scores
	sum := 0.0
	for _, score := range scores {
		sum += score
	}

	avg := sum / float64(len(scores))
	maxScore := scores[0]
	for _, s := range scores {
		if s > maxScore {
			maxScore = s
		}
	}

	// Blend average with max (40% avg, 60% max)
	return (avg * 0.4) + (maxScore * 0.6)
}

// GetConfidenceDescription returns human-readable confidence description
func GetConfidenceDescription(score float64) string {
	switch {
	case score >= 0.9:
		return "Very High"
	case score >= 0.7:
		return "High"
	case score >= 0.5:
		return "Medium"
	case score >= 0.3:
		return "Low"
	default:
		return "Very Low"
	}
}
