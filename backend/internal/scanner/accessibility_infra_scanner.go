package scanner

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

type AccessibilityScanner struct {
	cfg *config.Config
}

func NewAccessibilityScanner(cfg *config.Config) *AccessibilityScanner {
	return &AccessibilityScanner{cfg: cfg}
}

func (s *AccessibilityScanner) Name() string     { return "accessibility" }
func (s *AccessibilityScanner) Category() string { return "accessibility" }

func (s *AccessibilityScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	body := fetch.Body
	imgTags := regexp.MustCompile(`(?i)<img[^>]*>`).FindAllString(body, -1)
	imagesWithoutAlt := 0
	for _, img := range imgTags {
		if !regexp.MustCompile(`(?i)\balt\s*=`).MatchString(img) {
			imagesWithoutAlt++
		}
	}

	hasLang := regexp.MustCompile(`(?i)<html[^>]+lang=`).MatchString(body)
	hasViewport := strings.Contains(strings.ToLower(body), "name=\"viewport\"")
	hasSkipLink := strings.Contains(strings.ToLower(body), "skip to content") ||
		strings.Contains(strings.ToLower(body), "skip-link")
	formInputs := len(regexp.MustCompile(`(?i)<input[^>]*>`).FindAllStringIndex(body, -1))
	labels := len(regexp.MustCompile(`(?i)<label[^>]*>`).FindAllStringIndex(body, -1))

	data := map[string]interface{}{
		"imageCount":         len(imgTags),
		"imagesWithoutAlt":   imagesWithoutAlt,
		"hasLangAttribute":   hasLang,
		"hasViewportMeta":    hasViewport,
		"hasSkipLink":        hasSkipLink,
		"formInputCount":     formInputs,
		"labelCount":         labels,
	}

	issues := []domain.Issue{}
	if !hasLang {
		issues = append(issues, a11yIssue("a11y-no-lang", "Missing lang attribute",
			"HTML element lacks lang attribute for screen readers.", domain.SeverityMedium))
	}
	if imagesWithoutAlt > 0 {
		issues = append(issues, domain.Issue{
			ID: "a11y-missing-alt", Title: "Images missing alt text",
			Description: "Some images do not have alt attributes.",
			Severity: domain.SeverityHigh, Category: "accessibility",
			WhyItMatters: "Alt text is essential for screen reader users.",
			BusinessImpact: "Legal compliance risk (ADA, WCAG) and excluded users.",
			DeveloperImpact: "Add descriptive alt text to all meaningful images.",
			EstimatedFixTime: "2-4 hours", Difficulty: "Easy",
			ExampleFix: `<img src="logo.png" alt="Company name logo">`,
			ExpectedScoreImprovement: 6,
			References: []string{"https://www.w3.org/WAI/tutorials/images/"},
		})
	}
	if formInputs > labels && formInputs > 0 {
		issues = append(issues, a11yIssue("a11y-unlabeled-inputs", "Form inputs may lack labels",
			"More form inputs than label elements detected.", domain.SeverityMedium))
	}

	// Mixed content check
	if target.Scheme == "https" && strings.Contains(body, "http://") {
		issues = append(issues, a11yIssue("a11y-mixed-content", "Possible mixed content",
			"Page may load HTTP resources over HTTPS.", domain.SeverityHigh))
	}

	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

func a11yIssue(id, title, desc string, sev domain.Severity) domain.Issue {
	return domain.Issue{
		ID: id, Title: title, Description: desc, Severity: sev, Category: "accessibility",
		WhyItMatters: "Accessibility barriers exclude users and create legal exposure.",
		BusinessImpact: "Lost customers and potential accessibility lawsuits.",
		DeveloperImpact: "Follow WCAG 2.1 AA guidelines.",
		EstimatedFixTime: "2-6 hours", Difficulty: "Medium", ExpectedScoreImprovement: 5,
		References: []string{"https://www.w3.org/WAI/WCAG21/quickref/"},
	}
}

type InfrastructureScanner struct {
	cfg *config.Config
}

func NewInfrastructureScanner(cfg *config.Config) *InfrastructureScanner {
	return &InfrastructureScanner{cfg: cfg}
}

func (s *InfrastructureScanner) Name() string     { return "infrastructure" }
func (s *InfrastructureScanner) Category() string { return "infrastructure" }

func (s *InfrastructureScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	hosting := inferHosting(fetch.Headers, fetch.Server)
	cdn := inferCDN(fetch.Headers)

	data := map[string]interface{}{
		"hostingProvider": hosting,
		"cdnProvider":     cdn,
		"server":          fetch.Server,
		"finalURL":        fetch.FinalURL,
		"statusCode":      fetch.StatusCode,
		"contentType":     fetch.ContentType,
		"ipHint":          target.Host,
	}

	// PWA checks
	body := fetch.Body
	data["hasManifest"] = strings.Contains(body, "manifest.json") || strings.Contains(body, `rel="manifest"`)
	data["hasServiceWorker"] = strings.Contains(body, "serviceWorker") || strings.Contains(body, "navigator.serviceWorker")

	issues := []domain.Issue{}
	if hosting == "Unknown" {
		data["hostingConfidence"] = "Unable to determine"
	}

	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

func inferHosting(headers http.Header, server string) string {
	h := flattenHeaderString(headers)
	switch {
	case strings.Contains(h, "x-vercel"):
		return "Vercel"
	case strings.Contains(h, "netlify"):
		return "Netlify"
	case strings.Contains(h, "fly-request"):
		return "Fly.io"
	case strings.Contains(h, "x-render"):
		return "Render"
	case strings.Contains(h, "railway"):
		return "Railway"
	case strings.Contains(strings.ToLower(server), "cloudflare"):
		return "Cloudflare"
	case strings.Contains(h, "amazonaws"):
		return "AWS"
	case strings.Contains(h, "google"):
		return "Google Cloud"
	case strings.Contains(h, "azure"):
		return "Azure"
	default:
		return "Unknown"
	}
}

func inferCDN(headers http.Header) string {
	if headers.Get("CF-Ray") != "" {
		return "Cloudflare"
	}
	if headers.Get("X-Cache") != "" || headers.Get("X-Served-By") != "" {
		return "Likely CDN"
	}
	if headers.Get("Via") != "" {
		return "Proxy/CDN"
	}
	return "None detected"
}
