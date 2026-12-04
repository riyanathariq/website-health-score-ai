package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
	"github.com/website-health-score-ai/backend/internal/repository"
	"github.com/website-health-score-ai/backend/internal/scanner"
)

type ProgressCallback func(event domain.ScanProgressEvent)

// ErrScannerBusy is returned when every scan slot stays taken for scanQueueWait.
var ErrScannerBusy = errors.New("scanner is busy, please retry in a moment")

// scanQueueWait is how long a request may wait for a free slot before failing fast.
const scanQueueWait = 5 * time.Second

type ScanService struct {
	cfg      *config.Config
	engine   *scanner.Engine
	scoreEng *ScoreEngine
	archEst  *ArchitectureEstimator
	aiEng    *AIEngine
	repo     repository.ScanRepository
	// slots bounds concurrent scans (each launches its own headless browser).
	slots chan struct{}
}

func NewScanService(cfg *config.Config, repo repository.ScanRepository) *ScanService {
	return &ScanService{
		cfg:      cfg,
		engine:   scanner.NewEngine(cfg),
		scoreEng: NewScoreEngine(),
		archEst:  NewArchitectureEstimator(),
		aiEng:    NewAIEngine(cfg),
		repo:     repo,
		slots:    make(chan struct{}, max(1, cfg.Scan.MaxConcurrentScans)),
	}
}

// acquireSlot waits at most scanQueueWait for a free slot and gives up as soon as
// the caller's request is cancelled, so one slow client can never queue everyone
// else behind it indefinitely.
func (s *ScanService) acquireSlot(ctx context.Context) (func(), error) {
	release := func() { <-s.slots }
	select {
	case s.slots <- struct{}{}:
		return release, nil
	default:
	}
	wait := time.NewTimer(scanQueueWait)
	defer wait.Stop()
	select {
	case s.slots <- struct{}{}:
		return release, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-wait.C:
		return nil, ErrScannerBusy
	}
}

func (s *ScanService) StartScan(ctx context.Context, rawURL string, onProgress ProgressCallback) (*domain.ScanReport, error) {
	target, err := scanner.URLNormalizer(rawURL)
	if err != nil {
		return nil, err
	}
	if err := scanner.CheckTarget(ctx, s.cfg, target); err != nil {
		return nil, err
	}

	release, err := s.acquireSlot(ctx)
	if err != nil {
		return nil, err
	}
	defer release()

	scanID := uuid.New().String()
	started := time.Now()

	report := &domain.ScanReport{
		ID:            scanID,
		URL:           rawURL,
		NormalizedURL: target.NormalizedURL,
		Status:        domain.ScanStatusRunning,
		StartedAt:     started,
	}

	s.repo.Save(ctx, report)

	emit := func(stage, msg string, progress float64) {
		if onProgress == nil {
			return
		}
		onProgress(domain.ScanProgressEvent{
			ScanID: scanID, Stage: stage, Message: msg,
			Progress: progress, Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	}

	emit("Starting scan...", "Validating and normalizing URL", 2)

	scanCtx, cancel := context.WithTimeout(ctx, s.cfg.Scan.Timeout)
	defer cancel()

	emit("Resolving DNS...", "Preparing concurrent scanner execution", 5)

	var mu sync.Mutex
	results := s.engine.RunAll(scanCtx, target, func(stage, msg string, progress float64) {
		emit(stage, msg, progress)
	})

	emit("Calculating scores...", "Aggregating scanner results", 92)

	technologies := extractTechnologies(results)
	allIssues := collectIssues(results)

	scores, techScore := s.scoreEng.CalculateScores(results, technologies)
	overall := s.scoreEng.OverallScore(scores)

	emit("Analyzing Architecture...", "Estimating system architecture", 95)
	architecture := s.archEst.Estimate(target.NormalizedURL, results, technologies)

	completed := time.Now()
	mu.Lock()
	report.Status = domain.ScanStatusCompleted
	report.CompletedAt = &completed
	report.DurationMs = completed.Sub(started).Milliseconds()
	report.OverallScore = overall
	report.Scores = scores
	report.Technologies = technologies
	report.TechnologyScore = techScore
	report.Architecture = architecture
	report.Issues = allIssues
	report.ScannerResults = results
	report.ServerInfo = buildServerInfo(results)
	mu.Unlock()

	emit("Generating AI Recommendations...", "Building actionable recommendations from scan data", 97)
	report.Recommendations = s.aiEng.GenerateRecommendations(scanCtx, report)

	emit("Finalizing Report...", "Report ready", 100)
	s.repo.Save(ctx, report)
	return report, nil
}

func (s *ScanService) GetScan(ctx context.Context, id string) (*domain.ScanReport, bool) {
	return repository.MustGet(ctx, s.repo, id)
}

func extractTechnologies(results []domain.ScannerResult) []domain.Technology {
	r := findResult(results, "technology")
	if r == nil {
		return nil
	}
	raw, ok := r.Data["technologies"].([]map[string]interface{})
	if !ok {
		return nil
	}
	techs := make([]domain.Technology, 0, len(raw))
	for _, item := range raw {
		t := domain.Technology{
			Name:       strVal(item, "name"),
			Version:    strVal(item, "version"),
			Confidence: intVal(item, "confidence"),
			Category:   strVal(item, "category"),
			Purpose:    strVal(item, "purpose"),
			Description: strVal(item, "description"),
			DocumentationURL: strVal(item, "documentationUrl"),
		}
		t.ConfidenceLabel = scannerConfidenceLabel(t.Confidence)
		techs = append(techs, t)
	}
	return techs
}

func collectIssues(results []domain.ScannerResult) []domain.Issue {
	var issues []domain.Issue
	for _, r := range results {
		issues = append(issues, r.Issues...)
	}
	return issues
}

func buildServerInfo(results []domain.ScannerResult) map[string]interface{} {
	info := map[string]interface{}{}
	if perf := findResult(results, "performance"); perf != nil {
		info["responseTimeMs"] = perf.Data["responseTimeMs"]
		info["ttfbMs"] = perf.Data["ttfbMs"]
		info["statusCode"] = perf.Data["statusCode"]
	}
	if infra := findResult(results, "infrastructure"); infra != nil {
		info["server"] = infra.Data["server"]
		info["hosting"] = infra.Data["hostingProvider"]
		info["cdn"] = infra.Data["cdnProvider"]
	}
	if sec := findResult(results, "security_headers"); sec != nil {
		info["securityHeaders"] = sec.Data["checks"]
	}
	if vitals := findResult(results, "web_vitals"); vitals != nil && vitals.Status == "success" {
		info["coreWebVitals"] = map[string]interface{}{
			"lcp":     vitals.Data["lcp"],
			"cls":     vitals.Data["cls"],
			"fcp":     vitals.Data["fcp"],
			"ttfb":    vitals.Data["ttfb"],
			"ratings": vitals.Data["ratings"],
			"skipped": vitals.Data["skipped"],
		}
	}
	if links := findResult(results, "broken_links"); links != nil {
		info["brokenLinks"] = links.Data["brokenCount"]
		info["linksChecked"] = links.Data["linksChecked"]
	}
	return info
}

func strVal(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func intVal(m map[string]interface{}, key string) int {
	switch v := m[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	case int64:
		return int(v)
	default:
		return 0
	}
}

func scannerConfidenceLabel(c int) string {
	switch {
	case c >= 85:
		return "Confirmed"
	case c >= 60:
		return "Likely"
	case c >= 35:
		return "Possible"
	default:
		return "Unable to determine"
	}
}
