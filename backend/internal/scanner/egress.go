package scanner

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/website-health-score-ai/backend/internal/config"
)

// The scanner fetches URLs chosen by anonymous users. Every outbound connection a
// scan makes (Go HTTP clients, the TLS probe, and Chromium via egressProxy) goes
// through newDialer, whose Control hook checks the IP actually being dialed. That
// covers redirects, links taken from the page, and DNS rebinding, which a check on
// the URL string alone cannot. Set SCAN_ALLOW_PRIVATE_TARGETS=true only for local
// development and tests.

// ErrBlockedDestination is returned when a scan would connect to a non-public address.
var ErrBlockedDestination = errors.New("URL points to a private or internal address, which cannot be scanned")

// Ranges that net/netip still reports as global unicast but that are not public
// destinations, or that can be translated to one that is not.
var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),      // "this network"
	netip.MustParsePrefix("100.64.0.0/10"),  // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),   // IETF protocol assignments
	netip.MustParsePrefix("198.18.0.0/15"),  // benchmarking
	netip.MustParsePrefix("240.0.0.0/4"),    // reserved
	netip.MustParsePrefix("64:ff9b::/96"),   // NAT64
	netip.MustParsePrefix("64:ff9b:1::/48"), // local-use NAT64
	netip.MustParsePrefix("2002::/16"),      // 6to4 (embeds an IPv4 address)
}

// IsPublicAddr reports whether ip is a publicly routable unicast address.
func IsPublicAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, p := range blockedPrefixes {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

func dialControl(cfg *config.Config) func(network, address string, c syscall.RawConn) error {
	if cfg.Scan.AllowPrivateTargets {
		return nil
	}
	return func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return ErrBlockedDestination
		}
		ip, err := netip.ParseAddr(host)
		if err != nil || !IsPublicAddr(ip) {
			return ErrBlockedDestination
		}
		return nil
	}
}

func newDialer(cfg *config.Config, timeout time.Duration) *net.Dialer {
	return &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second, Control: dialControl(cfg)}
}

// newTransport never uses an environment proxy, so the dial policy cannot be bypassed.
func newTransport(cfg *config.Config) *http.Transport {
	return &http.Transport{
		Proxy:                 nil,
		DialContext:           newDialer(cfg, 10*time.Second).DialContext,
		TLSClientConfig:       &tls.Config{},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ForceAttemptHTTP2:     true,
	}
}

// newHTTPClient is the only way scanners should build an HTTP client.
func newHTTPClient(cfg *config.Config, timeout time.Duration, maxRedirects int, onRedirect func(*http.Request)) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: newTransport(cfg),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if onRedirect != nil {
				onRedirect(req)
			}
			if len(via) >= maxRedirects {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}
}

// CheckTarget rejects a target whose host is, or resolves to, a non-public address,
// so the user gets a clear error before any scanner runs. The dial-time check in
// newDialer remains the enforcing control. A host that does not resolve is allowed
// through so the DNS scanner can report it.
func CheckTarget(ctx context.Context, cfg *config.Config, target ScanTarget) error {
	if cfg.Scan.AllowPrivateTargets {
		return nil
	}
	// "10.0.0.5." is the same IP literal as "10.0.0.5" to the resolver.
	host := strings.TrimSuffix(target.Host, ".")
	if ip, err := netip.ParseAddr(host); err == nil {
		if !IsPublicAddr(ip) {
			return ErrBlockedDestination
		}
		return nil
	}
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if !IsPublicAddr(a) {
			return ErrBlockedDestination
		}
	}
	return nil
}

// egressProxy is a loopback HTTP proxy that headless Chromium is forced through, so
// navigation, subresources, redirects and page JavaScript obey the same dial policy
// as the Go scanners.
type egressProxy struct {
	addr   string
	srv    *http.Server
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func startEgressProxy(cfg *config.Config) (*egressProxy, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &egressProxy{addr: ln.Addr().String(), cancel: cancel}
	dialer := newDialer(cfg, 10*time.Second)
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}

	p.srv = &http.Server{
		ReadHeaderTimeout: 10 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodConnect {
				p.tunnel(ctx, w, r, dialer)
				return
			}
			if !r.URL.IsAbs() || r.URL.Scheme != "http" {
				http.Error(w, "proxy accepts only absolute http URLs", http.StatusBadRequest)
				return
			}
			out := r.Clone(r.Context())
			out.RequestURI = ""
			for _, h := range []string{"Proxy-Connection", "Proxy-Authorization", "Connection", "Keep-Alive", "Te", "Trailer", "Upgrade"} {
				out.Header.Del(h)
			}
			resp, err := transport.RoundTrip(out)
			if err != nil {
				http.Error(w, "upstream blocked or unreachable", http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()
			for k, vs := range resp.Header {
				for _, v := range vs {
					w.Header().Add(k, v)
				}
			}
			w.WriteHeader(resp.StatusCode)
			_, _ = io.Copy(w, resp.Body)
		}),
	}
	go func() { _ = p.srv.Serve(ln) }()
	return p, nil
}

func (p *egressProxy) tunnel(ctx context.Context, w http.ResponseWriter, r *http.Request, dialer *net.Dialer) {
	upstream, err := dialer.DialContext(r.Context(), "tcp", r.Host)
	if err != nil {
		http.Error(w, "upstream blocked or unreachable", http.StatusBadGateway)
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		upstream.Close()
		http.Error(w, "tunneling not supported", http.StatusInternalServerError)
		return
	}
	client, buf, err := hj.Hijack()
	if err != nil {
		upstream.Close()
		return
	}
	_, _ = client.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		done := make(chan struct{}, 2)
		go func() { _, _ = io.Copy(upstream, buf); done <- struct{}{} }()
		go func() { _, _ = io.Copy(client, upstream); done <- struct{}{} }()
		select {
		case <-done:
		case <-ctx.Done():
		}
		client.Close()
		upstream.Close()
	}()
}

// Close stops the proxy and every open tunnel.
func (p *egressProxy) Close() {
	p.cancel()
	_ = p.srv.Close()
	p.wg.Wait()
}
