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

type TechnologyScanner struct {
	cfg *config.Config
}

func NewTechnologyScanner(cfg *config.Config) *TechnologyScanner {
	return &TechnologyScanner{cfg: cfg}
}

func (s *TechnologyScanner) Name() string     { return "technology" }
func (s *TechnologyScanner) Category() string { return "technology" }

func (s *TechnologyScanner) Scan(ctx context.Context, target ScanTarget) domain.ScannerResult {
	start := time.Now()
	fetch := FetchPage(ctx, s.cfg, target)
	if fetch.Error != nil {
		return resultBase(s.Name(), s.Category(), start, nil, nil, fetch.Error)
	}

	technologies := detectTechnologies(fetch.Headers, fetch.Body, fetch.Server)
	techMaps := make([]map[string]interface{}, 0, len(technologies))
	for _, t := range technologies {
		techMaps = append(techMaps, map[string]interface{}{
			"name":             t.Name,
			"version":          t.Version,
			"confidence":       t.Confidence,
			"confidenceLabel":  t.ConfidenceLabel,
			"category":         t.Category,
			"purpose":          t.Purpose,
			"description":      t.Description,
			"documentationUrl": t.DocumentationURL,
		})
	}

	data := map[string]interface{}{
		"technologies": techMaps,
		"count":        len(technologies),
	}
	return resultBase(s.Name(), s.Category(), start, data, nil, nil)
}

func detectTechnologies(headers http.Header, body, server string) []domain.Technology {
	var techs []domain.Technology
	bodyLower := strings.ToLower(body)
	headerStr := strings.ToLower(flattenHeaderString(headers))

	add := func(name, version, category, purpose, desc, doc string, confidence int, benefits, drawbacks, alts []string) {
		if confidence < 35 {
			return
		}
		techs = append(techs, domain.Technology{
			Name: name, Version: version, Confidence: confidence,
			ConfidenceLabel: confidenceLabel(confidence), Category: category,
			Purpose: purpose, Description: desc, DocumentationURL: doc,
			Benefits: benefits, Drawbacks: drawbacks, Alternatives: alts,
			Popularity: popularityFor(name),
		})
	}

	// CDN / Infrastructure
	if strings.Contains(headerStr, "cloudflare") || headers.Get("CF-Ray") != "" {
		add("Cloudflare", "", "infrastructure", "CDN & Security",
			"Cloudflare provides CDN, DDoS protection, and edge security.",
			"https://developers.cloudflare.com", 100,
			[]string{"Global edge network", "DDoS protection", "Free SSL"},
			[]string{"Vendor lock-in for some features"}, []string{"Fastly", "Akamai"})
	}
	if strings.Contains(headerStr, "x-vercel-id") || strings.Contains(headerStr, "vercel") {
		add("Vercel", "", "hosting", "Frontend Hosting",
			"Vercel is a cloud platform optimized for frontend frameworks and serverless.",
			"https://vercel.com/docs", 98,
			[]string{"Edge deployment", "Preview deployments", "Excellent DX"},
			[]string{"Cost at scale"}, []string{"Netlify", "Cloudflare Pages"})
	}
	if strings.Contains(headerStr, "x-netlify") || strings.Contains(headerStr, "netlify") {
		add("Netlify", "", "hosting", "Jamstack Hosting",
			"Netlify provides static site hosting with serverless functions.",
			"https://docs.netlify.com", 95, nil, nil, []string{"Vercel", "Cloudflare Pages"})
	}
	if strings.Contains(headerStr, "fly-request-id") {
		add("Fly.io", "", "hosting", "Application Hosting",
			"Fly.io runs applications close to users on a global network.",
			"https://fly.io/docs", 90, nil, nil, []string{"Railway", "Render"})
	}
	if strings.Contains(headerStr, "x-amz-") || strings.Contains(headerStr, "amazonaws") {
		add("AWS", "", "cloud", "Cloud Provider",
			"Amazon Web Services cloud infrastructure.",
			"https://docs.aws.amazon.com", 85, nil, nil, []string{"Google Cloud", "Azure"})
	}

	// Frontend frameworks
	if strings.Contains(body, "__NEXT_DATA__") || strings.Contains(bodyLower, "/_next/static") {
		version := extractVersion(body, `_next/static/chunks/webpack`)
		add("Next.js", version, "frontend", "React Framework",
			"Next.js is a React framework with SSR, SSG, and edge capabilities.",
			"https://nextjs.org/docs", 98,
			[]string{"SSR/SSG", "App Router", "Excellent SEO"},
			[]string{"Complexity for simple sites"}, []string{"Remix", "Astro", "Nuxt"})
		add("React", "", "frontend", "UI Library",
			"React is a JavaScript library for building user interfaces.",
			"https://react.dev", 95, nil, nil, []string{"Vue", "Svelte", "Solid"})
	}
	if strings.Contains(body, "data-n-head") || strings.Contains(bodyLower, "/_nuxt/") {
		add("Nuxt", "", "frontend", "Vue Framework",
			"Nuxt is a Vue.js framework for SSR and static sites.",
			"https://nuxt.com/docs", 95, nil, nil, []string{"Next.js", "Astro"})
		add("Vue", "", "frontend", "UI Framework",
			"Vue is a progressive JavaScript framework.",
			"https://vuejs.org", 90, nil, nil, []string{"React", "Svelte"})
	}
	if strings.Contains(bodyLower, "ng-version") || strings.Contains(bodyLower, "angular") && strings.Contains(body, "ng-app") {
		add("Angular", extractMeta(body, `ng-version=["']([^"']*)["']`), "frontend", "UI Framework",
			"Angular is a TypeScript-based web application framework.",
			"https://angular.dev", 80, nil, nil, []string{"React", "Vue"})
	}
	if strings.Contains(bodyLower, "astro") && strings.Contains(bodyLower, "astro-island") {
		add("Astro", "", "frontend", "Static Site Framework",
			"Astro ships minimal JavaScript by default for content sites.",
			"https://docs.astro.build", 85, nil, nil, []string{"Next.js", "Hugo"})
	}
	if strings.Contains(bodyLower, "wp-content") || strings.Contains(bodyLower, "wordpress") {
		add("WordPress", "", "cms", "Content Management",
			"WordPress is the world's most popular CMS.",
			"https://wordpress.org/documentation", 95,
			[]string{"Huge plugin ecosystem", "Easy content editing"},
			[]string{"Security maintenance burden", "Performance overhead"},
			[]string{"Ghost", "Drupal", "Headless CMS"})
	}
	if strings.Contains(bodyLower, "cdn.shopify.com") || strings.Contains(bodyLower, "shopify") {
		add("Shopify", "", "cms", "E-commerce Platform",
			"Shopify is a hosted e-commerce platform.",
			"https://shopify.dev/docs", 90, nil, nil, []string{"WooCommerce", "Magento"})
	}

	// CSS frameworks
	if strings.Contains(bodyLower, "tailwind") || regexp.MustCompile(`class="[^"]*\b(flex|grid|px-|py-|text-)\b`).MatchString(bodyLower) {
		add("TailwindCSS", "", "css", "Utility CSS Framework",
			"Tailwind CSS is a utility-first CSS framework.",
			"https://tailwindcss.com/docs", 75,
			[]string{"Rapid UI development", "Consistent design tokens"},
			[]string{"HTML verbosity"}, []string{"Bootstrap", "Panda CSS"})
	}
	if strings.Contains(bodyLower, "bootstrap") {
		add("Bootstrap", "", "css", "CSS Framework",
			"Bootstrap is a popular CSS framework with pre-built components.",
			"https://getbootstrap.com/docs", 80, nil, nil, []string{"TailwindCSS"})
	}

	// Analytics
	if strings.Contains(bodyLower, "googletagmanager.com") || strings.Contains(bodyLower, "gtm.js") {
		add("Google Tag Manager", "", "analytics", "Tag Management",
			"GTM manages marketing and analytics tags without code changes.",
			"https://developers.google.com/tag-platform/tag-manager", 95, nil, nil, []string{"Segment"})
	}
	if strings.Contains(bodyLower, "google-analytics.com") || strings.Contains(bodyLower, "gtag(") {
		add("Google Analytics", "", "analytics", "Web Analytics",
			"Google Analytics tracks website traffic and user behavior.",
			"https://developers.google.com/analytics", 90, nil, nil, []string{"Plausible", "PostHog"})
	}
	if strings.Contains(bodyLower, "clarity.ms") {
		add("Microsoft Clarity", "", "analytics", "Session Recording",
			"Clarity provides heatmaps and session recordings.",
			"https://learn.microsoft.com/clarity", 90, nil, nil, []string{"Hotjar"})
	}
	if strings.Contains(bodyLower, "hotjar.com") {
		add("Hotjar", "", "analytics", "Behavior Analytics",
			"Hotjar offers heatmaps, recordings, and feedback tools.",
			"https://help.hotjar.com", 85, nil, nil, []string{"Clarity", "FullStory"})
	}
	if strings.Contains(bodyLower, "posthog") {
		add("PostHog", "", "analytics", "Product Analytics",
			"PostHog is open-source product analytics.",
			"https://posthog.com/docs", 85, nil, nil, []string{"Mixpanel", "Amplitude"})
	}

	// Payment
	if strings.Contains(bodyLower, "js.stripe.com") {
		add("Stripe", "", "payment", "Payment Gateway",
			"Stripe processes online payments.",
			"https://stripe.com/docs", 95, nil, nil, []string{"PayPal", "Paddle"})
	}
	if strings.Contains(bodyLower, "midtrans") {
		add("Midtrans", "", "payment", "Payment Gateway",
			"Midtrans is an Indonesian payment gateway.",
			"https://docs.midtrans.com", 90, nil, nil, []string{"Xendit"})
	}

	// Auth
	if strings.Contains(bodyLower, "clerk.dev") || strings.Contains(bodyLower, "clerk.com") {
		add("Clerk", "", "authentication", "Auth Provider",
			"Clerk provides drop-in authentication and user management.",
			"https://clerk.com/docs", 90, nil, nil, []string{"Auth0", "Supabase Auth"})
	}
	if strings.Contains(bodyLower, "auth0.com") {
		add("Auth0", "", "authentication", "Auth Provider",
			"Auth0 is an identity platform for developers.",
			"https://auth0.com/docs", 90, nil, nil, []string{"Clerk", "Firebase Auth"})
	}

	// Monitoring
	if strings.Contains(bodyLower, "sentry.io") || strings.Contains(bodyLower, "sentry-cdn") {
		add("Sentry", "", "monitoring", "Error Tracking",
			"Sentry monitors application errors and performance.",
			"https://docs.sentry.io", 90, nil, nil, []string{"Datadog", "Bugsnag"})
	}

	// Backend hints from headers
	if strings.Contains(strings.ToLower(server), "nginx") {
		add("Nginx", "", "infrastructure", "Reverse Proxy",
			"Nginx is a high-performance web server and reverse proxy.",
			"https://nginx.org/en/docs", 85, nil, nil, []string{"Caddy", "Traefik"})
	}
	if strings.Contains(headerStr, "x-powered-by: express") {
		add("Express", "", "backend", "Node.js Framework",
			"Express is a minimal Node.js web framework.",
			"https://expressjs.com", 80, nil, nil, []string{"Fastify", "NestJS"})
		add("Node.js", "", "backend", "Runtime",
			"Node.js is a JavaScript runtime.",
			"https://nodejs.org/docs", 75, nil, nil, []string{"Deno", "Bun"})
	}
	if headers.Get("X-Powered-By") == "ASP.NET" {
		add("ASP.NET", "", "backend", "Web Framework",
			"ASP.NET is Microsoft's web application framework.",
			"https://learn.microsoft.com/aspnet", 85, nil, nil, []string{"Node.js", "Java Spring"})
	}

	// jQuery (legacy)
	if strings.Contains(bodyLower, "jquery") {
		add("jQuery", "", "frontend", "DOM Library",
			"jQuery is a legacy JavaScript DOM manipulation library.",
			"https://api.jquery.com", 80,
			nil, []string{"Legacy dependency", "Increased bundle size"},
			[]string{"Vanilla JS", "React"})
	}

	return dedupeTechnologies(techs)
}

func flattenHeaderString(h map[string][]string) string {
	var parts []string
	for k, v := range h {
		parts = append(parts, k+": "+strings.Join(v, ", "))
	}
	return strings.Join(parts, "\n")
}

func extractVersion(body, marker string) string {
	if strings.Contains(body, marker) {
		return ""
	}
	return ""
}

func popularityFor(name string) string {
	popular := map[string]string{
		"React": "Very High", "Next.js": "Very High", "WordPress": "Very High",
		"Cloudflare": "Very High", "Google Analytics": "Very High",
		"TailwindCSS": "High", "Vue": "High", "Node.js": "High",
	}
	if p, ok := popular[name]; ok {
		return p
	}
	return "Moderate"
}

func dedupeTechnologies(techs []domain.Technology) []domain.Technology {
	seen := map[string]bool{}
	out := []domain.Technology{}
	for _, t := range techs {
		key := t.Name + t.Category
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
	}
	return out
}
