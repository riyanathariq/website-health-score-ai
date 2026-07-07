package scanner

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

const (
	maxHTMLBytes = 512 * 1024
)

// FetchContext stores HTTP response data for scanners that need page content.
type FetchContext struct {
	FinalURL     string
	StatusCode   int
	Headers      http.Header
	Body         string
	ResponseTime time.Duration
	TTFB         time.Duration
	ContentType  string
	Server       string
	RedirectChain []string
	Error        error
}

// URLNormalizer validates and normalizes user input URLs.
func URLNormalizer(raw string) (ScanTarget, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ScanTarget{}, fmt.Errorf("URL is required")
	}
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ScanTarget{}, fmt.Errorf("invalid URL format")
	}
	if parsed.Host == "" {
		return ScanTarget{}, fmt.Errorf("URL must include a valid host")
	}
	host := parsed.Hostname()
	if host == "" || !strings.Contains(parsed.Host, ".") && host != "localhost" {
		return ScanTarget{}, fmt.Errorf("URL must include a valid domain")
	}
	parsed.Fragment = ""
	parsed.RawQuery = parsed.RawQuery
	normalized := parsed.String()
	if !strings.HasSuffix(normalized, "/") && parsed.Path == "" {
		normalized += "/"
	}
	scheme := parsed.Scheme
	if scheme == "" {
		scheme = "https"
	}
	return ScanTarget{
		OriginalURL:   raw,
		NormalizedURL: normalized,
		Host:          host,
		Scheme:        scheme,
	}, nil
}

// FetchPage performs a shared HTTP fetch used by multiple scanners.
func FetchPage(ctx context.Context, cfg *config.Config, target ScanTarget) *FetchContext {
	result := &FetchContext{RedirectChain: []string{}}
	start := time.Now()

	client := &http.Client{
		Timeout: cfg.Scan.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			result.RedirectChain = append(result.RedirectChain, req.URL.String())
			if len(via) >= cfg.Scan.MaxRedirects {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   10 * time.Second,
			ResponseHeaderTimeout: 15 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			ForceAttemptHTTP2:     true,
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.NormalizedURL, nil)
	if err != nil {
		result.Error = err
		return result
	}
	req.Header.Set("User-Agent", cfg.Scan.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	ttfbStart := time.Now()
	resp, err := client.Do(req)
	result.TTFB = time.Since(ttfbStart)
	result.ResponseTime = time.Since(start)
	if err != nil {
		result.Error = err
		return result
	}
	defer resp.Body.Close()

	result.FinalURL = resp.Request.URL.String()
	result.StatusCode = resp.StatusCode
	result.Headers = resp.Header.Clone()
	result.ContentType = resp.Header.Get("Content-Type")
	result.Server = resp.Header.Get("Server")

	limited := io.LimitReader(resp.Body, cfg.Scan.MaxBodySize)
	bodyBytes, err := io.ReadAll(limited)
	if err != nil {
		result.Error = err
		return result
	}
	body := string(bodyBytes)
	if len(body) > maxHTMLBytes {
		body = body[:maxHTMLBytes]
	}
	result.Body = body
	return result
}

func resultBase(name, category string, start time.Time, data map[string]interface{}, issues []domain.Issue, err error) domain.ScannerResult {
	status := "success"
	errMsg := ""
	if err != nil {
		status = "error"
		errMsg = err.Error()
	}
	if data == nil {
		data = map[string]interface{}{}
	}
	return domain.ScannerResult{
		ScannerName: name,
		Category:    category,
		Status:      status,
		Duration:    time.Since(start).Milliseconds(),
		Data:        data,
		Issues:      issues,
		Error:       errMsg,
	}
}

func headerPresent(headers http.Header, key string) bool {
	return strings.TrimSpace(headers.Get(key)) != ""
}

func boolToScore(pass bool, passScore, failScore int) int {
	if pass {
		return passScore
	}
	return failScore
}

func gradeFromScore(score int) string {
	switch {
	case score >= 97:
		return "A+"
	case score >= 93:
		return "A"
	case score >= 90:
		return "A-"
	case score >= 87:
		return "B+"
	case score >= 83:
		return "B"
	case score >= 80:
		return "B-"
	case score >= 77:
		return "C+"
	case score >= 73:
		return "C"
	case score >= 70:
		return "C-"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}

func confidenceLabel(confidence int) string {
	switch {
	case confidence >= 85:
		return "Confirmed"
	case confidence >= 60:
		return "Likely"
	case confidence >= 35:
		return "Possible"
	default:
		return "Unable to determine"
	}
}
