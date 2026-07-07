package scanner

import (
	"context"

	"github.com/website-health-score-ai/backend/internal/domain"
)

// Scanner defines the contract for every independent audit module.
// Each scanner must be stateless, context-aware, and must not depend on other scanners.
type Scanner interface {
	Name() string
	Category() string
	Scan(ctx context.Context, target ScanTarget) domain.ScannerResult
}

// ScanTarget holds normalized request data shared across scanners.
type ScanTarget struct {
	OriginalURL   string
	NormalizedURL string
	Host          string
	Scheme        string
}

// ProgressReporter receives live scan stage updates.
type ProgressReporter func(stage, message string, progress float64)
