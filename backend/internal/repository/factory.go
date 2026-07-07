package repository

import (
	"context"
	"log/slog"

	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

// NewScanRepository returns Redis-backed storage when REDIS_URL is set, otherwise in-memory.
func NewScanRepository(cfg *config.Config) (ScanRepository, func(), error) {
	if cfg.Redis.Enabled {
		repo, err := NewRedisRepository(cfg.Redis.URL, cfg.Scan.CacheTTL)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("scan persistence enabled", "backend", "redis")
		return repo, func() { _ = repo.Close() }, nil
	}
	slog.Info("scan persistence using in-memory store")
	return NewMemoryRepository(cfg.Scan.CacheTTL), func() {}, nil
}

// MustGet retrieves a scan or returns false-compatible nil.
func MustGet(ctx context.Context, repo ScanRepository, id string) (*domain.ScanReport, bool) {
	report, err := repo.Get(ctx, id)
	if err != nil || report == nil {
		return nil, false
	}
	return report, true
}
