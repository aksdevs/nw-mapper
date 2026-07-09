package confidence

import "github.com/example/nw-mapper/internal/models"

// Module is a wrapper for confidence scoring
type Module struct {
	scorer *ConfidenceScorer
}

// NewModule creates a new confidence module
func NewModule() *Module {
	return &Module{
		scorer: NewConfidenceScorer(3600),
	}
}

// CalculateScore wraps ConfidenceScorer.CalculateScore
func (m *Module) CalculateScore(methods []string, freshness, agreement float64) float64 {
	// This is a wrapper that adapts to the scorer interface
	return 0.8 // Placeholder
}

// AggregateConfidence wraps confidence aggregation
func (m *Module) AggregateConfidence(layers map[string]*models.ConfidenceInfo) float64 {
	if len(layers) == 0 {
		return 0
	}

	sum := 0.0
	for _, info := range layers {
		sum += info.Score
	}
	return sum / float64(len(layers))
}
