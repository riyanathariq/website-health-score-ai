package scanner

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

type PerformanceScanner struct {
	cfg *config.Config
}

func NewPerformanceScanner(cfg *config.Config) *PerformanceScanner {
	return &PerformanceScanner{cfg: cfg}
}

func (s *PerformanceScanner) Name() string     { return "performance" }
func (s *PerformanceScanner) Category() string { return "performance" }

func (s *PerformanceScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	encoding := fetch.Headers.Get("Content-Encoding")
	cacheControl := fetch.Headers.Get("Cache-Control")
	bodySize := len(fetch.Body)

	data := map[string]interface{}{
		"responseTimeMs":   fetch.ResponseTime.Milliseconds(),
		"ttfbMs":           fetch.TTFB.Milliseconds(),
		"statusCode":       fetch.StatusCode,
		"contentEncoding":  encoding,
		"cacheControl":     cacheControl,
		"bodySizeBytes":    bodySize,
		"redirectCount":    len(fetch.RedirectChain),
		"redirectChain":    fetch.RedirectChain,
		"compressionEnabled": encoding != "" && (strings.Contains(encoding, "gzip") || strings.Contains(encoding, "br")),
	}

	issues := []domain.Issue{}

	if fetch.TTFB > 800*time.Millisecond {
		issues = append(issues, domain.Issue{
			ID: "perf-slow-ttfb", Title: "Slow Time to First Byte",
			Description: "TTFB exceeds 800ms, indicating slow server or backend response.",
			Severity: domain.SeverityHigh, Category: "performance",
			WhyItMatters: "TTFB directly impacts perceived load speed and Core Web Vitals.",
			BusinessImpact: "Higher bounce rates and lower conversion on slow pages.",
			DeveloperImpact: "Optimize backend queries, enable CDN caching, reduce server processing.",
			EstimatedFixTime: "4-8 hours", Difficulty: "Medium",
			ExampleFix: "Add edge caching for static pages and optimize database queries.",
			ExpectedScoreImprovement: 10,
		})
	}

	if encoding == "" && bodySize > 1024 {
		issues = append(issues, domain.Issue{
			ID: "perf-no-compression", Title: "Response not compressed",
			Description: "No gzip or Brotli compression detected on HTML response.",
			Severity: domain.SeverityMedium, Category: "performance",
			WhyItMatters: "Compression reduces transfer size significantly.",
			BusinessImpact: "Slower loads on mobile and metered connections.",
			DeveloperImpact: "Enable Brotli/gzip at CDN or web server.",
			EstimatedFixTime: "30 minutes", Difficulty: "Easy",
			ExampleFix: "nginx: gzip on; gzip_types text/html text/css application/javascript;",
			ExpectedScoreImprovement: 5,
		})
	}

	if cacheControl == "" {
		issues = append(issues, domain.Issue{
			ID: "perf-no-cache", Title: "Missing Cache-Control header",
			Description: "No caching policy defined for the main document.",
			Severity: domain.SeverityMedium, Category: "performance",
			WhyItMatters: "Proper caching reduces server load and repeat visit latency.",
			BusinessImpact: "Higher hosting costs and slower repeat visits.",
			DeveloperImpact: "Set appropriate Cache-Control for static assets and HTML.",
			EstimatedFixTime: "1 hour", Difficulty: "Easy",
			ExampleFix: "Cache-Control: public, max-age=3600, s-maxage=86400",
			ExpectedScoreImprovement: 4,
		})
	}

	// Detect large inline scripts
	scriptRe := regexp.MustCompile(`(?i)<script[^>]*>`)
	scriptCount := len(scriptRe.FindAllStringIndex(fetch.Body, -1))
	data["scriptTagCount"] = scriptCount
	if scriptCount > 15 {
		issues = append(issues, domain.Issue{
			ID: "perf-many-scripts", Title: "Excessive script tags",
			Description: "Page contains many script tags which may increase parse time.",
			Severity: domain.SeverityMedium, Category: "performance",
			WhyItMatters: "Each script blocks parsing and increases main-thread work.",
			BusinessImpact: "Poor mobile performance and lower search rankings.",
			DeveloperImpact: "Bundle scripts, defer non-critical JS, use code splitting.",
			EstimatedFixTime: "1-2 days", Difficulty: "Hard",
			ExampleFix: "Use dynamic imports and defer/async attributes on non-critical scripts.",
			ExpectedScoreImprovement: 8,
		})
	}

	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

type SEOScanner struct {
	cfg *config.Config
}

func NewSEOScanner(cfg *config.Config) *SEOScanner { return &SEOScanner{cfg: cfg} }

func (s *SEOScanner) Name() string     { return "seo" }
func (s *SEOScanner) Category() string { return "seo" }

func (s *SEOScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	body := fetch.Body
	title := extractMeta(body, `<title[^>]*>([^<]*)</title>`)
	description := extractMeta(body, `<meta[^>]+name=["']description["'][^>]+content=["']([^"']*)["']`)
	canonical := extractMeta(body, `<link[^>]+rel=["']canonical["'][^>]+href=["']([^"']*)["']`)
	ogTitle := extractMeta(body, `<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']*)["']`)
	h1Count := len(regexp.MustCompile(`(?i)<h1[^>]*>`).FindAllStringIndex(body, -1))

	data := map[string]interface{}{
		"title":           title,
		"titleLength":     len(title),
		"description":     description,
		"descriptionLength": len(description),
		"canonical":       canonical,
		"ogTitle":         ogTitle,
		"h1Count":         h1Count,
		"hasViewport":     strings.Contains(strings.ToLower(body), "name=\"viewport\""),
		"hasLang":         regexp.MustCompile(`(?i)<html[^>]+lang=`).MatchString(body),
	}

	issues := []domain.Issue{}
	if title == "" {
		issues = append(issues, seoIssue("seo-no-title", "Missing page title", "No <title> tag found.", domain.SeverityCritical))
	} else if len(title) < 30 || len(title) > 60 {
		issues = append(issues, seoIssue("seo-title-length", "Suboptimal title length",
			"Title should be 30-60 characters for optimal SERP display.", domain.SeverityMedium))
	}
	if description == "" {
		issues = append(issues, seoIssue("seo-no-description", "Missing meta description",
			"No meta description found.", domain.SeverityHigh))
	}
	if h1Count == 0 {
		issues = append(issues, seoIssue("seo-no-h1", "Missing H1 heading", "Page has no H1 element.", domain.SeverityMedium))
	} else if h1Count > 1 {
		issues = append(issues, seoIssue("seo-multiple-h1", "Multiple H1 headings",
			fmt.Sprintf("Page has %d H1 elements; one is recommended.", h1Count), domain.SeverityLow))
	}
	if canonical == "" {
		issues = append(issues, seoIssue("seo-no-canonical", "Missing canonical URL",
			"No canonical link tag detected.", domain.SeverityMedium))
	}

	// robots.txt
	robotsURL := target.Scheme + "://" + target.Host + "/robots.txt"
	robotsResp, err := httpGet(ctx, s.cfg, robotsURL)
	robotsFound := err == nil && robotsResp != nil && robotsResp.StatusCode == 200
	data["robotsTxtFound"] = robotsFound

	// sitemap
	sitemapURL := target.Scheme + "://" + target.Host + "/sitemap.xml"
	sitemapResp, err := httpGet(ctx, s.cfg, sitemapURL)
	sitemapFound := err == nil && sitemapResp != nil && sitemapResp.StatusCode == 200
	data["sitemapFound"] = sitemapFound
	if !sitemapFound {
		issues = append(issues, seoIssue("seo-no-sitemap", "Sitemap not found",
			"/sitemap.xml returned non-200 status.", domain.SeverityLow))
	}

	// Schema.org
	data["hasSchemaOrg"] = strings.Contains(body, "application/ld+json")
	if !data["hasSchemaOrg"].(bool) {
		issues = append(issues, seoIssue("seo-no-schema", "No structured data",
			"No JSON-LD structured data detected.", domain.SeverityLow))
	}

	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

func seoIssue(id, title, desc string, sev domain.Severity) domain.Issue {
	return domain.Issue{
		ID: id, Title: title, Description: desc, Severity: sev, Category: "seo",
		WhyItMatters: "SEO issues reduce organic visibility and click-through rates.",
		BusinessImpact: "Lower search traffic and fewer qualified leads.",
		DeveloperImpact: "Add missing meta tags, headings, and structured data.",
		EstimatedFixTime: "1-3 hours", Difficulty: "Easy", ExpectedScoreImprovement: 4,
	}
}

func extractMeta(body, pattern string) string {
	re := regexp.MustCompile(pattern)
	m := re.FindStringSubmatch(body)
	if len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func httpGet(ctx context.Context, cfg *config.Config, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", cfg.Scan.UserAgent)
	client := &http.Client{Timeout: 10 * time.Second}
	return client.Do(req)
}
