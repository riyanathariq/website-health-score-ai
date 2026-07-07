package scanner

import (
	"context"
	"strings"
	"time"

	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

type SecurityHeaderScanner struct {
	cfg *config.Config
}

func NewSecurityHeaderScanner(cfg *config.Config) *SecurityHeaderScanner {
	return &SecurityHeaderScanner{cfg: cfg}
}

func (s *SecurityHeaderScanner) Name() string     { return "security_headers" }
func (s *SecurityHeaderScanner) Category() string { return "security" }

func (s *SecurityHeaderScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	checks := map[string]bool{
		"strict-transport-security": headerPresent(fetch.Headers, "Strict-Transport-Security"),
		"content-security-policy":   headerPresent(fetch.Headers, "Content-Security-Policy"),
		"x-frame-options":           headerPresent(fetch.Headers, "X-Frame-Options"),
		"x-content-type-options":    headerPresent(fetch.Headers, "X-Content-Type-Options"),
		"referrer-policy":           headerPresent(fetch.Headers, "Referrer-Policy"),
		"permissions-policy":        headerPresent(fetch.Headers, "Permissions-Policy") || headerPresent(fetch.Headers, "Feature-Policy"),
		"x-xss-protection":          headerPresent(fetch.Headers, "X-XSS-Protection"),
	}

	data := map[string]interface{}{
		"checks":  checks,
		"headers": flattenHeaders(fetch.Headers),
	}

	issues := []domain.Issue{}
	if !checks["strict-transport-security"] && target.Scheme == "https" {
		issues = append(issues, securityIssue("sec-no-hsts", "Missing HSTS header", "Strict-Transport-Security header is not set.", domain.SeverityHigh,
			"Prevents SSL stripping and enforces HTTPS.", "Add: Strict-Transport-Security: max-age=31536000; includeSubDomains; preload"))
	}
	if !checks["content-security-policy"] {
		issues = append(issues, securityIssue("sec-no-csp", "Missing Content Security Policy", "No CSP header detected.", domain.SeverityHigh,
			"Mitigates XSS and data injection attacks.", "Content-Security-Policy: default-src 'self'; script-src 'self'"))
	}
	if !checks["x-frame-options"] {
		issues = append(issues, securityIssue("sec-no-xfo", "Missing X-Frame-Options", "Clickjacking protection header missing.", domain.SeverityMedium,
			"Prevents your site from being embedded in malicious iframes.", "X-Frame-Options: DENY"))
	}
	if !checks["x-content-type-options"] {
		issues = append(issues, securityIssue("sec-no-xcto", "Missing X-Content-Type-Options", "MIME sniffing protection missing.", domain.SeverityMedium,
			"Prevents browsers from misinterpreting content types.", "X-Content-Type-Options: nosniff"))
	}

	passed := 0
	for _, v := range checks {
		if v {
			passed++
		}
	}
	data["score"] = int(float64(passed) / float64(len(checks)) * 100)
	data["passedCount"] = passed
	data["totalChecks"] = len(checks)

	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

func securityIssue(id, title, desc string, sev domain.Severity, why, fix string) domain.Issue {
	return domain.Issue{
		ID: id, Title: title, Description: desc, Severity: sev, Category: "security",
		WhyItMatters: why, BusinessImpact: "Security vulnerabilities reduce user trust and increase breach risk.",
		DeveloperImpact: "Configure security headers at CDN, reverse proxy, or application server.",
		EstimatedFixTime: "1-2 hours", Difficulty: "Medium", ExampleFix: fix, ExpectedScoreImprovement: 5,
		References: []string{"https://owasp.org/www-project-secure-headers/"},
	}
}

func flattenHeaders(h map[string][]string) map[string]string {
	out := map[string]string{}
	for k, v := range h {
		out[strings.ToLower(k)] = strings.Join(v, ", ")
	}
	return out
}

type CookieScanner struct {
	cfg *config.Config
}

func NewCookieScanner(cfg *config.Config) *CookieScanner { return &CookieScanner{cfg: cfg} }

func (s *CookieScanner) Name() string     { return "cookies" }
func (s *CookieScanner) Category() string { return "security" }

func (s *CookieScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	cookies := fetch.Headers.Values("Set-Cookie")
	analysis := make([]map[string]interface{}, 0, len(cookies))
	issues := []domain.Issue{}

	for i, raw := range cookies {
		lower := strings.ToLower(raw)
		secure := strings.Contains(lower, "secure")
		httpOnly := strings.Contains(lower, "httponly")
		sameSite := strings.Contains(lower, "samesite")
		analysis = append(analysis, map[string]interface{}{
			"index":    i,
			"secure":   secure,
			"httpOnly": httpOnly,
			"sameSite": sameSite,
		})
		if !secure && target.Scheme == "https" {
			issues = append(issues, domain.Issue{
				ID: "cookie-no-secure", Title: "Cookie missing Secure flag", Description: "One or more cookies lack the Secure attribute.",
				Severity: domain.SeverityMedium, Category: "security",
				WhyItMatters: "Cookies without Secure can be transmitted over HTTP.", BusinessImpact: "Session hijacking risk on mixed networks.",
				DeveloperImpact: "Set Secure, HttpOnly, and SameSite=Lax or Strict on session cookies.",
				EstimatedFixTime: "30 minutes", Difficulty: "Easy",
				ExampleFix: "Set-Cookie: session=...; Secure; HttpOnly; SameSite=Lax",
				ExpectedScoreImprovement: 3,
			})
			break
		}
	}

	data := map[string]interface{}{
		"cookieCount": len(cookies),
		"cookies":     analysis,
	}
	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

type HTTPVersionScanner struct {
	cfg *config.Config
}

func NewHTTPVersionScanner(cfg *config.Config) *HTTPVersionScanner {
	return &HTTPVersionScanner{cfg: cfg}
}

func (s *HTTPVersionScanner) Name() string     { return "http_version" }
func (s *HTTPVersionScanner) Category() string { return "performance" }

func (s *HTTPVersionScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	proto := fetch.Headers.Get("Alt-Svc")
	http2 := strings.Contains(strings.ToLower(fetch.Server), "h2") ||
		strings.Contains(strings.ToLower(proto), "h3") ||
		strings.Contains(strings.ToLower(proto), "h2")

	data := map[string]interface{}{
		"altSvc":      proto,
		"http2Likely": http2,
		"http3Hint":   strings.Contains(strings.ToLower(proto), "h3"),
		"server":      fetch.Server,
	}
	issues := []domain.Issue{}
	if proto == "" {
		issues = append(issues, domain.Issue{
			ID: "http-no-alt-svc", Title: "HTTP/3 not advertised", Description: "No Alt-Svc header for HTTP/3 upgrade.",
			Severity: domain.SeverityLow, Category: "performance",
			WhyItMatters: "HTTP/3 reduces latency on lossy networks.", BusinessImpact: "Slightly slower page loads for mobile users.",
			DeveloperImpact: "Enable HTTP/3 on Cloudflare, nginx with quiche, or compatible CDN.",
			EstimatedFixTime: "1 hour", Difficulty: "Medium",
			ExampleFix: "Enable HTTP/3 in Cloudflare Network settings.",
			ExpectedScoreImprovement: 2,
		})
	}
	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}
