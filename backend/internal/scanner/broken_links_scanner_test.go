package scanner_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/scanner"
)

func TestBrokenLinksScanner(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><body>
				<a href="/ok">OK</a>
				<a href="/missing">Missing</a>
			</body></html>`))
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cfg := config.Load()
	cfg.Scan.UserAgent = "test-agent"
	cfg.Scan.AllowPrivateTargets = true // the fixture listens on loopback
	sc := scanner.NewBrokenLinksScanner(cfg)
	target, err := scanner.URLNormalizer(srv.URL)
	require.NoError(t, err)

	result := sc.Scan(context.Background(), target)
	assert.Equal(t, "success", result.Status)
	assert.Greater(t, result.Data["linksChecked"], 0)
	assert.Greater(t, result.Data["brokenCount"], 0)
}

func TestWebVitalsScannerSkipsWithoutBrowser(t *testing.T) {
	cfg := config.Load()
	cfg.Browser.Enabled = false
	sc := scanner.NewWebVitalsScanner(cfg)
	target, err := scanner.URLNormalizer("https://example.com")
	require.NoError(t, err)

	result := sc.Scan(context.Background(), target)
	assert.Equal(t, "success", result.Status)
	assert.Equal(t, true, result.Data["skipped"])
}
