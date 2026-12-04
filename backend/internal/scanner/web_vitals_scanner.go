package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

const measureWebVitalsJS = `(() => {
	const nav = performance.getEntriesByType('navigation')[0];
	const fcp = performance.getEntriesByName('first-contentful-paint')[0];
	const lcpEntries = performance.getEntriesByType('largest-contentful-paint');
	let cls = 0;
	performance.getEntriesByType('layout-shift').forEach(e => {
		if (!e.hadRecentInput) cls += e.value;
	});
	return JSON.stringify({
		lcp: lcpEntries.length ? Math.round(lcpEntries[lcpEntries.length - 1].startTime) : null,
		cls: Math.round(cls * 1000) / 1000,
		fcp: fcp ? Math.round(fcp.startTime) : null,
		ttfb: nav ? Math.round(nav.responseStart - nav.requestStart) : null
	});
})()`

type WebVitalsScanner struct {
	cfg *config.Config
}

func NewWebVitalsScanner(cfg *config.Config) *WebVitalsScanner {
	return &WebVitalsScanner{cfg: cfg}
}

func (s *WebVitalsScanner) Name() string     { return "web_vitals" }
func (s *WebVitalsScanner) Category() string { return "performance" }

func (s *WebVitalsScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	data := map[string]interface{}{}
	issues := []domain.Issue{}

	if !s.cfg.Browser.Enabled {
		data["skipped"] = true
		data["reason"] = "Browser scanner disabled"
		return resultBase(s.Name(), s.Category(), start, data, issues, nil)
	}

	chromePath := resolveChromePath(s.cfg.Browser.ChromePath)
	if chromePath == "" {
		data["skipped"] = true
		data["reason"] = "Chrome/Chromium not available"
		return resultBase(s.Name(), s.Category(), start, data, issues, nil)
	}

	browserCtx, cancel, err := newBrowserContext(ctx, s.cfg, chromePath)
	if err != nil {
		return resultBase(s.Name(), s.Category(), start, data, issues, fmt.Errorf("browser init: %w", err))
	}
	defer cancel()

	var rawJSON string
	err = chromedp.Run(browserCtx,
		chromedp.Navigate(target.NormalizedURL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(4*time.Second),
		chromedp.Evaluate(measureWebVitalsJS, &rawJSON),
	)
	if err != nil {
		return resultBase(s.Name(), s.Category(), start, data, issues, fmt.Errorf("web vitals measurement: %w", err))
	}

	vitals := map[string]interface{}{}
	if err := json.Unmarshal([]byte(rawJSON), &vitals); err != nil {
		return resultBase(s.Name(), s.Category(), start, data, issues, fmt.Errorf("parse web vitals: %w", err))
	}

	for k, v := range vitals {
		data[k] = v
	}
	data["measured"] = true
	data["ratings"] = rateWebVitals(vitals)
	issues = append(issues, webVitalIssues(vitals)...)

	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

func newBrowserContext(parent context.Context, cfg *config.Config, chromePath string) (context.Context, context.CancelFunc, error) {
	timeout := cfg.Browser.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	ctx, timeoutCancel := context.WithTimeout(parent, timeout)

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(chromePath),
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.UserAgent(cfg.Scan.UserAgent),
	)

	// Force every browser connection through the policy-enforcing egress proxy.
	// "<-loopback>" removes Chromium's implicit loopback bypass; QUIC and non-proxied
	// WebRTC UDP are disabled because they would not go through the proxy.
	var proxy *egressProxy
	if !cfg.Scan.AllowPrivateTargets {
		var err error
		proxy, err = startEgressProxy(cfg)
		if err != nil {
			timeoutCancel()
			return nil, nil, fmt.Errorf("start egress proxy: %w", err)
		}
		opts = append(opts,
			chromedp.ProxyServer("http://"+proxy.addr),
			chromedp.Flag("proxy-bypass-list", "<-loopback>"),
			chromedp.Flag("disable-quic", true),
			chromedp.Flag("force-webrtc-ip-handling-policy", "disable_non_proxied_udp"),
		)
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)

	return browserCtx, func() {
		browserCancel()
		allocCancel()
		timeoutCancel()
		if proxy != nil {
			proxy.Close()
		}
	}, nil
}

func resolveChromePath(configured string) string {
	if configured != "" {
		if _, err := os.Stat(configured); err == nil {
			return configured
		}
	}
	candidates := []string{
		"chromium", "chromium-browser", "google-chrome", "google-chrome-stable",
		"/usr/bin/chromium", "/usr/bin/chromium-browser",
	}
	for _, bin := range candidates {
		if path, err := exec.LookPath(bin); err == nil {
			return path
		}
	}
	return ""
}

func rateWebVitals(v map[string]interface{}) map[string]string {
	ratings := map[string]string{}
	if lcp, ok := toFloat(v["lcp"]); ok {
		switch {
		case lcp <= 2500:
			ratings["lcp"] = "good"
		case lcp <= 4000:
			ratings["lcp"] = "needs-improvement"
		default:
			ratings["lcp"] = "poor"
		}
	}
	if cls, ok := toFloat(v["cls"]); ok {
		switch {
		case cls <= 0.1:
			ratings["cls"] = "good"
		case cls <= 0.25:
			ratings["cls"] = "needs-improvement"
		default:
			ratings["cls"] = "poor"
		}
	}
	if fcp, ok := toFloat(v["fcp"]); ok {
		switch {
		case fcp <= 1800:
			ratings["fcp"] = "good"
		case fcp <= 3000:
			ratings["fcp"] = "needs-improvement"
		default:
			ratings["fcp"] = "poor"
		}
	}
	return ratings
}

func webVitalIssues(v map[string]interface{}) []domain.Issue {
	issues := []domain.Issue{}
	ratings := rateWebVitals(v)

	if ratings["lcp"] == "poor" {
		if lcp, ok := toFloat(v["lcp"]); ok {
			issues = append(issues, domain.Issue{
				ID: "cwv-poor-lcp", Title: "Poor Largest Contentful Paint (LCP)",
				Description: fmt.Sprintf("LCP is %.0fms (threshold: 2500ms good, 4000ms poor).", lcp),
				Severity: domain.SeverityHigh, Category: "performance",
				WhyItMatters: "LCP is a Core Web Vital affecting Google rankings and perceived speed.",
				BusinessImpact: "Slow LCP increases bounce rate and reduces conversions.",
				DeveloperImpact: "Optimize hero images, reduce render-blocking resources, use CDN.",
				EstimatedFixTime: "4-8 hours", Difficulty: "Medium",
				ExampleFix: "Preload LCP image, inline critical CSS, defer non-critical JavaScript.",
				ExpectedScoreImprovement: 10,
				References: []string{"https://web.dev/lcp/"},
			})
		}
	}
	if ratings["cls"] == "poor" {
		if cls, ok := toFloat(v["cls"]); ok {
			issues = append(issues, domain.Issue{
				ID: "cwv-poor-cls", Title: "Poor Cumulative Layout Shift (CLS)",
				Description: fmt.Sprintf("CLS is %.3f (threshold: 0.1 good, 0.25 poor).", cls),
				Severity: domain.SeverityHigh, Category: "performance",
				WhyItMatters: "Layout shifts frustrate users and hurt Core Web Vitals scores.",
				BusinessImpact: "Users mis-click buttons; higher abandonment on mobile.",
				DeveloperImpact: "Set explicit dimensions on images/ads; avoid inserting content above existing content.",
				EstimatedFixTime: "2-6 hours", Difficulty: "Medium",
				ExampleFix: "Add width/height to images; reserve space for dynamic content.",
				ExpectedScoreImprovement: 8,
				References: []string{"https://web.dev/cls/"},
			})
		}
	}
	if ratings["fcp"] == "poor" {
		if fcp, ok := toFloat(v["fcp"]); ok {
			issues = append(issues, domain.Issue{
				ID: "cwv-poor-fcp", Title: "Poor First Contentful Paint (FCP)",
				Description: fmt.Sprintf("FCP is %.0fms (threshold: 1800ms good, 3000ms poor).", fcp),
				Severity: domain.SeverityMedium, Category: "performance",
				WhyItMatters: "FCP measures when users first see content on screen.",
				BusinessImpact: "Slow first paint increases perceived wait time.",
				DeveloperImpact: "Reduce render-blocking CSS/JS and optimize server response.",
				EstimatedFixTime: "2-4 hours", Difficulty: "Medium",
				ExampleFix: "Inline critical CSS and defer non-essential scripts.",
				ExpectedScoreImprovement: 6,
			})
		}
	}
	return issues
}

func toFloat(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}
