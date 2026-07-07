package repository

import (
	"context"

	"github.com/website-health-score-ai/backend/internal/domain"
)

// ScanRepository persists scan reports across restarts when backed by Redis.
type ScanRepository interface {
	Save(ctx context.Context, report *domain.ScanReport) error
	Get(ctx context.Context, id string) (*domain.ScanReport, error)
}
