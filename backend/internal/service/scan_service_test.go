package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/repository"
	"github.com/website-health-score-ai/backend/internal/scanner"
)

func newTestService(maxScans int) *ScanService {
	cfg := config.Load()
	cfg.Scan.MaxConcurrentScans = maxScans
	return NewScanService(cfg, repository.NewMemoryRepository(time.Minute))
}

func TestAcquireSlotFailsFastWhenFull(t *testing.T) {
	s := newTestService(1)
	release, err := s.acquireSlot(context.Background())
	require.NoError(t, err)

	start := time.Now()
	_, err = s.acquireSlot(context.Background())
	assert.ErrorIs(t, err, ErrScannerBusy)
	assert.Less(t, time.Since(start), scanQueueWait+2*time.Second, "a waiting request must not queue indefinitely")

	release()
	release2, err := s.acquireSlot(context.Background())
	require.NoError(t, err, "a released slot is reusable")
	release2()
}

func TestAcquireSlotStopsWaitingWhenClientLeaves(t *testing.T) {
	s := newTestService(1)
	release, err := s.acquireSlot(context.Background())
	require.NoError(t, err)
	defer release()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = s.acquireSlot(ctx)
	assert.True(t, errors.Is(err, context.DeadlineExceeded))
	assert.Less(t, time.Since(start), time.Second)
}

func TestSlotsAreIndependent(t *testing.T) {
	s := newTestService(2)
	r1, err := s.acquireSlot(context.Background())
	require.NoError(t, err)
	r2, err := s.acquireSlot(context.Background())
	require.NoError(t, err, "a second concurrent scan must not wait behind the first")
	r1()
	r2()
}

func TestStartScanRejectsInternalTarget(t *testing.T) {
	s := newTestService(1)
	s.cfg.Scan.AllowPrivateTargets = false
	_, err := s.StartScan(context.Background(), "http://127.0.0.1:8080/", nil)
	assert.ErrorIs(t, err, scanner.ErrBlockedDestination)
}
