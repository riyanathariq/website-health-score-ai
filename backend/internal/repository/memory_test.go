package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/website-health-score-ai/backend/internal/domain"
	"github.com/website-health-score-ai/backend/internal/repository"
)

func TestMemoryRepositorySaveGet(t *testing.T) {
	repo := repository.NewMemoryRepository(time.Hour)
	ctx := context.Background()

	completed := time.Now()
	report := &domain.ScanReport{
		ID:            "test-id",
		URL:           "https://example.com",
		NormalizedURL: "https://example.com/",
		Status:        domain.ScanStatusCompleted,
		StartedAt:     time.Now(),
		CompletedAt:   &completed,
		OverallScore:  domain.ScoreDetail{Score: 80, Grade: "B"},
	}

	err := repo.Save(ctx, report)
	require.NoError(t, err)

	got, err := repo.Get(ctx, "test-id")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, report.ID, got.ID)
	assert.Equal(t, 80, got.OverallScore.Score)
}

func TestMemoryRepositoryMissing(t *testing.T) {
	repo := repository.NewMemoryRepository(time.Hour)
	got, err := repo.Get(context.Background(), "missing")
	require.NoError(t, err)
	assert.Nil(t, got)
}
