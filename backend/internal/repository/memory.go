package repository

import (
	"context"
	"sync"
	"time"

	"github.com/website-health-score-ai/backend/internal/domain"
)

// MemoryRepository is an in-memory scan cache with TTL cleanup.
type MemoryRepository struct {
	mu   sync.RWMutex
	data map[string]*domain.ScanReport
	ttl  time.Duration
}

func NewMemoryRepository(ttl time.Duration) *MemoryRepository {
	r := &MemoryRepository{
		data: make(map[string]*domain.ScanReport),
		ttl:  ttl,
	}
	go r.cleanupLoop()
	return r
}

func (r *MemoryRepository) Save(_ context.Context, report *domain.ScanReport) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[report.ID] = report
	return nil
}

func (r *MemoryRepository) Get(_ context.Context, id string) (*domain.ScanReport, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	report, ok := r.data[id]
	if !ok {
		return nil, nil
	}
	return report, nil
}

func (r *MemoryRepository) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		r.mu.Lock()
		for id, report := range r.data {
			if report.CompletedAt != nil && time.Since(*report.CompletedAt) > r.ttl {
				delete(r.data, id)
			}
		}
		r.mu.Unlock()
	}
}
