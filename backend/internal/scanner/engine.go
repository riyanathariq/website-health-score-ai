package scanner

import (
	"context"
	"sync"

	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
	"golang.org/x/sync/errgroup"
)

// Engine orchestrates concurrent scanner execution with progress reporting.
type Engine struct {
	cfg      *config.Config
	scanners []Scanner
}

func NewEngine(cfg *config.Config) *Engine {
	return &Engine{
		cfg: cfg,
		scanners: []Scanner{
			NewDNSScanner(cfg),
			NewTLSScanner(cfg),
			NewSecurityHeaderScanner(cfg),
			NewCookieScanner(cfg),
			NewHTTPVersionScanner(cfg),
			NewPerformanceScanner(cfg),
			NewBrokenLinksScanner(cfg),
			NewWebVitalsScanner(cfg),
			NewSEOScanner(cfg),
			NewTechnologyScanner(cfg),
			NewAccessibilityScanner(cfg),
			NewInfrastructureScanner(cfg),
		},
	}
}

var scanStages = []struct {
	scanner string
	stage   string
	message string
}{
	{"dns", "Resolving DNS...", "Looking up DNS records and nameservers"},
	{"tls", "Checking SSL...", "Validating TLS certificate and protocol"},
	{"security_headers", "Scanning Headers...", "Analyzing HTTP response headers"},
	{"cookies", "Checking SSL...", "Inspecting cookie security flags"},
	{"http_version", "Scanning Headers...", "Detecting HTTP/2 and HTTP/3 support"},
	{"performance", "Analyzing Performance...", "Measuring response time and compression"},
	{"broken_links", "Analyzing Performance...", "Checking for broken links on page"},
	{"web_vitals", "Analyzing Performance...", "Measuring Core Web Vitals via headless browser"},
	{"seo", "Checking SEO...", "Evaluating meta tags, sitemap, and robots.txt"},
	{"technology", "Detecting Framework...", "Identifying frameworks and third-party services"},
	{"accessibility", "Checking Accessibility...", "Scanning for accessibility issues"},
	{"infrastructure", "Analyzing Architecture...", "Detecting hosting and CDN providers"},
}

// RunAll executes every scanner concurrently and returns aggregated results.
func (e *Engine) RunAll(ctx context.Context, target ScanTarget, reporter ProgressReporter) []domain.ScannerResult {
	results := make([]domain.ScannerResult, len(e.scanners))
	var mu sync.Mutex
	completed := 0
	total := float64(len(e.scanners))

	g, gctx := errgroup.WithContext(ctx)

	for i, sc := range e.scanners {
		i, sc := i, sc
		g.Go(func() error {
			if reporter != nil {
				stage, msg := stageFor(sc.Name())
				reporter(stage, msg, float64(completed)/total*85)
			}

			result := sc.Scan(gctx, target)

			mu.Lock()
			results[i] = result
			completed++
			if reporter != nil {
				reporter("Scanning...", sc.Name()+" complete", float64(completed)/total*85)
			}
			mu.Unlock()
			return nil
		})
	}

	_ = g.Wait()

	if reporter != nil {
		reporter("Finalizing Report...", "All scanners completed", 90)
	}
	return results
}

func stageFor(scannerName string) (string, string) {
	for _, s := range scanStages {
		if s.scanner == scannerName {
			return s.stage, s.message
		}
	}
	return "Running Security Audit...", "Executing " + scannerName
}

func (e *Engine) ScannerCount() int {
	return len(e.scanners)
}
