package scanner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/website-health-score-ai/backend/internal/config"
)

func policyConfig() *config.Config {
	cfg := config.Load()
	cfg.Scan.AllowPrivateTargets = false
	return cfg
}

// internalFixture stands in for an internal service the scanner must never reach.
func internalFixture(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Internal-Token", "must-not-leak")
		_, _ = w.Write([]byte("<html><title>internal-admin</title></html>"))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestIsPublicAddr(t *testing.T) {
	cases := map[string]bool{
		"8.8.8.8":          true,
		"2606:4700::1111":  true,
		"127.0.0.1":        false,
		"::1":              false,
		"::ffff:127.0.0.1": false,
		"10.0.0.5":         false,
		"172.18.0.1":       false,
		"192.168.1.1":      false,
		"169.254.0.23":     false, // Tencent Cloud metadata
		"169.254.169.254":  false,
		"100.64.1.1":       false,
		"0.1.2.3":          false,
		"fd00::1":          false,
		"fe80::1":          false,
		"64:ff9b::a00:1":   false,
	}
	for in, want := range cases {
		assert.Equal(t, want, IsPublicAddr(netip.MustParseAddr(in)), in)
	}
}

func TestCheckTargetRejectsInternalHosts(t *testing.T) {
	cfg := policyConfig()
	for _, raw := range []string{"127.0.0.1:8080", "localhost:8080", "169.254.0.23/latest/meta-data/", "http://[::ffff:127.0.0.1]:8080/", "http://10.0.0.5./"} {
		target, err := URLNormalizer(raw)
		require.NoError(t, err, raw)
		assert.ErrorIs(t, CheckTarget(context.Background(), cfg, target), ErrBlockedDestination, raw)
	}

	cfg.Scan.AllowPrivateTargets = true
	target, err := URLNormalizer("127.0.0.1:8080")
	require.NoError(t, err)
	assert.NoError(t, CheckTarget(context.Background(), cfg, target))
}

func TestFetchPageBlocksInternalDestination(t *testing.T) {
	srv := internalFixture(t)
	target, err := URLNormalizer(srv.URL)
	require.NoError(t, err)

	fetch := FetchPage(context.Background(), policyConfig(), target)
	require.Error(t, fetch.Error)
	assert.True(t, errors.Is(fetch.Error, ErrBlockedDestination), fetch.Error.Error())
	assert.Empty(t, fetch.Headers.Get("X-Internal-Token"))
	assert.NotContains(t, fetch.Body, "internal-admin")
}

func TestCheckLinkBlocksInternalDestination(t *testing.T) {
	srv := internalFixture(t)
	_, err := checkLink(context.Background(), policyConfig(), srv.URL+"/admin")
	assert.ErrorIs(t, err, ErrBlockedDestination)
}

func TestHTTPGetBlocksInternalDestination(t *testing.T) {
	srv := internalFixture(t)
	_, err := httpGet(context.Background(), policyConfig(), srv.URL+"/robots.txt")
	assert.ErrorIs(t, err, ErrBlockedDestination)
}

func TestTLSScannerBlocksInternalDestination(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	result := NewTLSScanner(policyConfig()).Scan(context.Background(), ScanTarget{Host: "127.0.0.1", Scheme: "https"})
	assert.Equal(t, "error", result.Status)
	assert.Contains(t, result.Error, ErrBlockedDestination.Error())
}

func TestRedirectToInternalDestinationIsBlocked(t *testing.T) {
	internal := internalFixture(t)
	// The first hop is allowed (stands in for a public site); the redirect target is not.
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, internal.URL+"/admin", http.StatusFound)
	}))
	defer front.Close()
	frontAddr := front.Listener.Addr().String()

	cfg := policyConfig()
	client := newHTTPClient(cfg, 0, 10, nil)
	base := client.Transport.(*http.Transport)
	policyDial := base.DialContext
	allowFront := &net.Dialer{}
	base.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr == frontAddr {
			return allowFront.DialContext(ctx, network, addr)
		}
		return policyDial(ctx, network, addr)
	}

	_, err := client.Get(front.URL)
	assert.ErrorIs(t, err, ErrBlockedDestination)
}

func TestEgressProxyBlocksInternalDestinations(t *testing.T) {
	srv := internalFixture(t)
	proxy, err := startEgressProxy(policyConfig())
	require.NoError(t, err)
	defer proxy.Close()

	// Plain HTTP through the proxy, as Chromium sends it.
	proxyURL, _ := url.Parse("http://" + proxy.addr)
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	resp, err := client.Get(srv.URL + "/admin")
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, http.StatusBadGateway, resp.StatusCode)
	assert.Empty(t, resp.Header.Get("X-Internal-Token"))

	// CONNECT tunnel, as Chromium uses for https and WebSockets.
	conn, err := net.Dial("tcp", proxy.addr)
	require.NoError(t, err)
	defer conn.Close()
	host := strings.TrimPrefix(srv.URL, "http://")
	_, err = fmt.Fprintf(conn, "CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", host, host)
	require.NoError(t, err)
	tunnelResp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadGateway, tunnelResp.StatusCode)
}
