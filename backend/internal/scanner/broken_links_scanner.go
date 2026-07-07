package scanner

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

const (
	maxLinksToCheck   = 30
	maxConcurrentLink = 10
)

type BrokenLinksScanner struct {
	cfg *config.Config
}

func NewBrokenLinksScanner(cfg *config.Config) *BrokenLinksScanner {
	return &BrokenLinksScanner{cfg: cfg}
}

func (s *BrokenLinksScanner) Name() string     { return "broken_links" }
func (s *BrokenLinksScanner) Category() string { return "performance" }

func (s *BrokenLinksScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	base, _ := url.Parse(fetch.FinalURL)
	if base == nil {
		base, _ = url.Parse(target.NormalizedURL)
	}

	hrefRe := regexp.MustCompile(`(?i)<a[^>]+href=["']([^"'#][^"']*)["']`)
	matches := hrefRe.FindAllStringSubmatch(fetch.Body, -1)
	seen := map[string]bool{}
	links := []string{}
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		resolved := resolveLink(base, strings.TrimSpace(m[1]))
		if resolved == "" || seen[resolved] {
			continue
		}
		if !strings.HasPrefix(resolved, "http://") && !strings.HasPrefix(resolved, "https://") {
			continue
		}
		seen[resolved] = true
		links = append(links, resolved)
		if len(links) >= maxLinksToCheck {
			break
		}
	}

	broken := []map[string]interface{}{}
	okCount := 0
	var mu sync.Mutex
	sem := make(chan struct{}, maxConcurrentLink)
	var wg sync.WaitGroup

checkLoop:
	for _, link := range links {
		select {
		case <-ctx.Done():
			break checkLoop
		default:
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(linkURL string) {
			defer wg.Done()
			defer func() { <-sem }()
			status, err := checkLink(ctx, s.cfg, linkURL)
			mu.Lock()
			defer mu.Unlock()
			if err != nil || status >= 400 || status == 0 {
				broken = append(broken, map[string]interface{}{
					"url":    linkURL,
					"status": status,
					"error":  errString(err),
				})
			} else {
				okCount++
			}
		}(link)
	}
	wg.Wait()

	data := map[string]interface{}{
		"linksChecked": len(links),
		"linksOk":      okCount,
		"brokenCount":  len(broken),
		"brokenLinks":  broken,
	}

	issues := []domain.Issue{}
	if len(broken) > 0 {
		severity := domain.SeverityMedium
		if len(broken) >= 5 {
			severity = domain.SeverityHigh
		}
		issues = append(issues, domain.Issue{
			ID:          "links-broken",
			Title:       fmt.Sprintf("%d broken link(s) detected", len(broken)),
			Description: fmt.Sprintf("Checked %d links; %d returned errors or 4xx/5xx status.", len(links), len(broken)),
			Severity:    severity,
			Category:    "performance",
			WhyItMatters: "Broken links harm SEO, user experience, and crawl budget.",
			BusinessImpact: "Lost conversions and reduced search engine trust.",
			DeveloperImpact: "Fix or redirect broken URLs; add monitoring for link rot.",
			EstimatedFixTime: "1-4 hours",
			Difficulty:       "Easy",
			ExampleFix:       "Update href targets or add 301 redirects for removed pages.",
			ExpectedScoreImprovement: 4,
		})
	}

	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

func resolveLink(base *url.URL, href string) string {
	if base == nil {
		return href
	}
	ref, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return base.ResolveReference(ref).String()
}

func checkLink(ctx context.Context, cfg *config.Config, linkURL string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, linkURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", cfg.Scan.UserAgent)

	client := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		// Fallback to GET for servers that reject HEAD
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, linkURL, nil)
		if err != nil {
			return 0, err
		}
		req.Header.Set("User-Agent", cfg.Scan.UserAgent)
		resp, err = client.Do(req)
		if err != nil {
			return 0, err
		}
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
