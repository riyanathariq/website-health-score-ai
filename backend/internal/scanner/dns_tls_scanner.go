package scanner

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/miekg/dns"
	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

type DNSScanner struct {
	cfg *config.Config
}

func NewDNSScanner(cfg *config.Config) *DNSScanner { return &DNSScanner{cfg: cfg} }

func (s *DNSScanner) Name() string     { return "dns" }
func (s *DNSScanner) Category() string { return "infrastructure" }

func (s *DNSScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	data := map[string]interface{}{}
	issues := []domain.Issue{}

	resolver := &net.Resolver{PreferGo: true}
	addrs, err := resolver.LookupHost(ctx, target.Host)
	if err != nil {
		return resultBase(s.Name(), s.Category(), start, data, issues, fmt.Errorf("DNS lookup failed: %w", err))
	}
	// Never echo internal addresses back to the requester (e.g. after DNS rebinding).
	if !s.cfg.Scan.AllowPrivateTargets {
		public := addrs[:0]
		for _, a := range addrs {
			if ip, err := netip.ParseAddr(a); err == nil && IsPublicAddr(ip) {
				public = append(public, a)
			}
		}
		addrs = public
	}
	data["addresses"] = addrs
	data["recordCount"] = len(addrs)

	mx, _ := resolver.LookupMX(ctx, target.Host)
	if len(mx) > 0 {
		mxRecords := make([]map[string]interface{}, 0, len(mx))
		for _, r := range mx {
			mxRecords = append(mxRecords, map[string]interface{}{
				"host": r.Host,
				"pref": r.Pref,
			})
		}
		data["mxRecords"] = mxRecords
	}

	txt, _ := resolver.LookupTXT(ctx, target.Host)
	data["txtRecords"] = txt

	ns, _ := resolver.LookupNS(ctx, target.Host)
	if len(ns) > 0 {
		nsHosts := make([]string, 0, len(ns))
		for _, n := range ns {
			nsHosts = append(nsHosts, n.Host)
		}
		data["nameservers"] = nsHosts
		data["dnsProvider"] = inferDNSProvider(nsHosts)
	}

	cname, _ := resolver.LookupCNAME(ctx, target.Host)
	if cname != "" && cname != target.Host+"." {
		data["cname"] = strings.TrimSuffix(cname, ".")
	}

	// DNSSEC check via DNSKEY lookup
	dnssecEnabled := checkDNSSEC(target.Host)
	data["dnssec"] = dnssecEnabled
	if !dnssecEnabled {
		issues = append(issues, domain.Issue{
			ID:                       "dns-no-dnssec",
			Title:                    "DNSSEC not detected",
			Description:              "DNSSEC validation records were not found for this domain.",
			Severity:                 domain.SeverityLow,
			Category:                 "infrastructure",
			WhyItMatters:             "DNSSEC prevents DNS spoofing and cache poisoning attacks.",
			BusinessImpact:           "Increased risk of traffic hijacking and phishing using your domain.",
			DeveloperImpact:          "Enable DNSSEC at your DNS provider and publish DS records at registrar.",
			EstimatedFixTime:         "2-4 hours",
			Difficulty:               "Medium",
			ExampleFix:               "Enable DNSSEC in Cloudflare DNS settings and add DS records at your registrar.",
			ExpectedScoreImprovement: 2,
			References:               []string{"https://developers.cloudflare.com/dns/dnssec/"},
		})
	}

	// SPF check
	spfFound := false
	for _, record := range txt {
		if strings.HasPrefix(record, "v=spf1") {
			spfFound = true
			data["spf"] = record
			break
		}
	}
	data["spfConfigured"] = spfFound

	// DMARC check
	dmarcRecords, _ := resolver.LookupTXT(ctx, "_dmarc."+target.Host)
	dmarcFound := false
	for _, record := range dmarcRecords {
		if strings.HasPrefix(record, "v=DMARC1") {
			dmarcFound = true
			data["dmarc"] = record
			break
		}
	}
	data["dmarcConfigured"] = dmarcFound

	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

func inferDNSProvider(ns []string) string {
	joined := strings.ToLower(strings.Join(ns, " "))
	switch {
	case strings.Contains(joined, "cloudflare"):
		return "Cloudflare"
	case strings.Contains(joined, "awsdns") || strings.Contains(joined, "route53"):
		return "AWS Route 53"
	case strings.Contains(joined, "googledomains") || strings.Contains(joined, "google.com"):
		return "Google Cloud DNS"
	case strings.Contains(joined, "azure"):
		return "Azure DNS"
	case strings.Contains(joined, "domaincontrol"):
		return "GoDaddy"
	case strings.Contains(joined, "dnsimple"):
		return "DNSimple"
	default:
		return "Unknown"
	}
}

func checkDNSSEC(host string) bool {
	c := dns.Client{Timeout: 5 * time.Second}
	m := dns.Msg{}
	m.SetEdns0(4096, true)
	m.SetQuestion(dns.Fqdn(host), dns.TypeDNSKEY)
	r, _, err := c.Exchange(&m, "8.8.8.8:53")
	if err != nil || r == nil {
		return false
	}
	for _, ans := range r.Answer {
		if _, ok := ans.(*dns.DNSKEY); ok {
			return true
		}
	}
	return false
}

type TLSScanner struct {
	cfg *config.Config
}

func NewTLSScanner(cfg *config.Config) *TLSScanner { return &TLSScanner{cfg: cfg} }

func (s *TLSScanner) Name() string     { return "tls" }
func (s *TLSScanner) Category() string { return "security" }

func (s *TLSScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	data := map[string]interface{}{}
	issues := []domain.Issue{}

	if target.Scheme != "https" {
		issues = append(issues, domain.Issue{
			ID:                       "tls-no-https",
			Title:                    "Site not served over HTTPS",
			Description:              "The analyzed URL uses HTTP instead of HTTPS.",
			Severity:                 domain.SeverityCritical,
			Category:                 "security",
			WhyItMatters:             "Unencrypted connections expose user data and hurt trust.",
			BusinessImpact:           "Browsers mark HTTP sites as not secure; conversions and SEO suffer.",
			DeveloperImpact:          "Provision TLS certificate and redirect all HTTP traffic to HTTPS.",
			EstimatedFixTime:         "1-2 hours",
			Difficulty:               "Easy",
			ExampleFix:               "Use Let's Encrypt or Cloudflare SSL and add 301 redirects from HTTP to HTTPS.",
			ExpectedScoreImprovement: 15,
			References:               []string{"https://letsencrypt.org/getting-started/"},
		})
		return resultBase(s.Name(), s.Category(), start, data, issues, nil)
	}

	dialer := newDialer(s.cfg, 10*time.Second)
	conn, err := tls.DialWithDialer(dialer, "tcp", target.Host+":443", &tls.Config{
		ServerName:         target.Host,
		InsecureSkipVerify: false,
		MinVersion:         tls.VersionTLS12,
	})
	if err != nil {
		return resultBase(s.Name(), s.Category(), start, data, issues, fmt.Errorf("TLS handshake failed: %w", err))
	}
	defer conn.Close()

	state := conn.ConnectionState()
	data["tlsVersion"] = tlsVersionName(state.Version)
	data["cipherSuite"] = tls.CipherSuiteName(state.CipherSuite)
	data["alpn"] = state.NegotiatedProtocol

	certs := state.PeerCertificates
	if len(certs) > 0 {
		leaf := certs[0]
		data["issuer"] = leaf.Issuer.CommonName
		data["subject"] = leaf.Subject.CommonName
		data["validFrom"] = leaf.NotBefore.UTC().Format(time.RFC3339)
		data["validTo"] = leaf.NotAfter.UTC().Format(time.RFC3339)
		data["daysUntilExpiry"] = int(time.Until(leaf.NotAfter).Hours() / 24)
		data["sanCount"] = len(leaf.DNSNames)

		if time.Until(leaf.NotAfter) < 14*24*time.Hour {
			issues = append(issues, domain.Issue{
				ID:                       "tls-cert-expiring",
				Title:                    "TLS certificate expiring soon",
				Description:              fmt.Sprintf("Certificate expires in %d days.", int(time.Until(leaf.NotAfter).Hours()/24)),
				Severity:                 domain.SeverityHigh,
				Category:                 "security",
				WhyItMatters:             "Expired certificates break HTTPS and cause browser warnings.",
				BusinessImpact:           "Site downtime and loss of customer trust during expiry window.",
				DeveloperImpact:          "Renew certificate and automate renewal with ACME.",
				EstimatedFixTime:         "30 minutes",
				Difficulty:               "Easy",
				ExampleFix:               "Renew via cert-manager, Cloudflare, or Let's Encrypt auto-renewal.",
				ExpectedScoreImprovement: 8,
			})
		}
	}

	if state.Version < tls.VersionTLS12 {
		issues = append(issues, domain.Issue{
			ID:          "tls-deprecated-version",
			Title:       "Deprecated TLS version in use",
			Description: "Server negotiated TLS 1.0 or TLS 1.1.",
			Severity:    domain.SeverityHigh,
			Category:    "security",
			WhyItMatters: "Older TLS versions have known vulnerabilities.",
			BusinessImpact: "Compliance failures and browser compatibility issues.",
			DeveloperImpact: "Configure server to require TLS 1.2+.",
			EstimatedFixTime: "1 hour",
			Difficulty: "Medium",
			ExampleFix: "nginx: ssl_protocols TLSv1.2 TLSv1.3;",
			ExpectedScoreImprovement: 10,
		})
	}

	data["hstsPreloaded"] = false
	return resultBase(s.Name(), s.Category(), start, data, issues, nil)
}

func tlsVersionName(v uint16) string {
	switch v {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return fmt.Sprintf("Unknown (%d)", v)
	}
}
