package service

import (
	"math"
	"strings"

	"github.com/website-health-score-ai/backend/internal/domain"
)

type ScoreEngine struct{}

func NewScoreEngine() *ScoreEngine { return &ScoreEngine{} }

type scoreWeights struct {
	performance     float64
	security        float64
	seo             float64
	accessibility   float64
	technology      float64
	infrastructure  float64
	scalability     float64
	maintainability float64
	bestPractices   float64
	availability    float64
	ux              float64
}

var defaultWeights = scoreWeights{
	performance: 0.18, security: 0.18, seo: 0.10, accessibility: 0.10,
	technology: 0.12, infrastructure: 0.08, scalability: 0.08,
	maintainability: 0.06, bestPractices: 0.05, availability: 0.03, ux: 0.02,
}

// CalculateScores aggregates scanner results into weighted health scores.
func (e *ScoreEngine) CalculateScores(results []domain.ScannerResult, technologies []domain.Technology) (map[string]domain.ScoreDetail, domain.TechnologyStackScore) {
	scores := map[string]domain.ScoreDetail{}

	perfScore := e.scorePerformanceFromResults(results)
	secScore := e.scoreSecurity(results)
	seoScore := e.scoreSEO(findResult(results, "seo"))
	a11yScore := e.scoreAccessibility(findResult(results, "accessibility"))
	infraScore := e.scoreInfrastructure(findResult(results, "infrastructure"))
	techScore := e.scoreTechnologyStack(technologies, results)
	scalScore := e.scoreScalability(results, technologies)
	maintScore := e.scoreMaintainability(technologies)
	bpScore := e.scoreBestPractices(results)
	availScore := e.scoreAvailability(findResult(results, "dns"), findResult(results, "performance"))
	uxScore := e.scoreUX(perfScore, a11yScore)

	scores["performance"] = detail(perfScore, defaultWeights.performance, perfExplanation(perfScore), perfSuggestions(perfScore))
	scores["security"] = detail(secScore, defaultWeights.security, secExplanation(secScore), secSuggestions(secScore))
	scores["seo"] = detail(seoScore, defaultWeights.seo, seoExplanation(seoScore), seoSuggestions(seoScore))
	scores["accessibility"] = detail(a11yScore, defaultWeights.accessibility, a11yExplanation(a11yScore), a11ySuggestions(a11yScore))
	scores["technology"] = detail(techScore.Score, defaultWeights.technology, "Technology stack modernity and tooling quality.", techScore.Suggestions)
	scores["infrastructure"] = detail(infraScore, defaultWeights.infrastructure, "Hosting, CDN, and delivery infrastructure.", infraSuggestions(infraScore))
	scores["scalability"] = detail(scalScore, defaultWeights.scalability, "Ability to handle traffic growth.", []string{"Enable CDN caching", "Use stateless backend", "Add horizontal scaling"})
	scores["maintainability"] = detail(maintScore, defaultWeights.maintainability, "Long-term code and stack maintainability.", maintSuggestions(technologies))
	scores["bestPractices"] = detail(bpScore, defaultWeights.bestPractices, "HTTP, caching, and web standards compliance.", []string{"Enable HTTP/3", "Add security headers", "Compress responses"})
	scores["availability"] = detail(availScore, defaultWeights.availability, "DNS reliability and uptime indicators.", []string{"Configure DNS failover", "Monitor uptime"})
	scores["ux"] = detail(uxScore, defaultWeights.ux, "Combined performance and accessibility UX signals.", []string{"Improve mobile responsiveness", "Reduce layout shift"})

	return scores, techScore
}

func (e *ScoreEngine) OverallScore(scores map[string]domain.ScoreDetail) domain.ScoreDetail {
	total := 0.0
	for _, s := range scores {
		total += float64(s.Score) * s.Weight
	}
	overall := int(math.Round(total))
	return domain.ScoreDetail{
		Score:       overall,
		Grade:       gradeFromScore(overall),
		Weight:      1.0,
		Explanation: overallExplanation(overall),
		ImprovementSuggestions: []string{
			"Address critical security headers first",
			"Optimize TTFB and enable compression",
			"Complete SEO meta tags and structured data",
		},
	}
}

func (e *ScoreEngine) scorePerformance(r *domain.ScannerResult) int {
	if r == nil {
		return 50
	}
	score := 100
	if ttfb, ok := r.Data["ttfbMs"].(int64); ok && ttfb > 600 {
		score -= 20
	}
	if rt, ok := r.Data["responseTimeMs"].(int64); ok && rt > 2000 {
		score -= 15
	}
	if comp, ok := r.Data["compressionEnabled"].(bool); ok && !comp {
		score -= 10
	}
	if cc, ok := r.Data["cacheControl"].(string); ok && cc == "" {
		score -= 8
	}
	score -= len(r.Issues) * 5
	return clamp(score)
}

func (e *ScoreEngine) scorePerformanceFromResults(results []domain.ScannerResult) int {
	perf := findResult(results, "performance")
	vitals := findResult(results, "web_vitals")
	links := findResult(results, "broken_links")

	score := e.scorePerformance(perf)

	if vitals != nil && vitals.Status == "success" {
		if skipped, ok := vitals.Data["skipped"].(bool); ok && skipped {
			// no adjustment when browser unavailable
		} else if ratingsRaw, ok := vitals.Data["ratings"].(map[string]interface{}); ok {
			for _, ratingVal := range ratingsRaw {
				if rating, ok := ratingVal.(string); ok {
					switch rating {
					case "poor":
						score -= 12
					case "needs-improvement":
						score -= 5
					}
				}
			}
		} else if ratings, ok := vitals.Data["ratings"].(map[string]string); ok {
			for _, rating := range ratings {
				switch rating {
				case "poor":
					score -= 12
				case "needs-improvement":
					score -= 5
				}
			}
		}
		for _, issue := range vitals.Issues {
			switch issue.Severity {
			case domain.SeverityHigh:
				score -= 8
			case domain.SeverityMedium:
				score -= 4
			}
		}
	}

	if links != nil {
		if broken, ok := links.Data["brokenCount"].(int); ok && broken > 0 {
			score -= broken * 3
		}
	}

	return clamp(score)
}

func (e *ScoreEngine) scoreSecurity(results []domain.ScannerResult) int {
	score := 100
	tls := findResult(results, "tls")
	sec := findResult(results, "security_headers")
	cookies := findResult(results, "cookies")

	for _, r := range []*domain.ScannerResult{tls, sec, cookies} {
		if r == nil {
			continue
		}
		for _, issue := range r.Issues {
			switch issue.Severity {
			case domain.SeverityCritical:
				score -= 25
			case domain.SeverityHigh:
				score -= 15
			case domain.SeverityMedium:
				score -= 8
			case domain.SeverityLow:
				score -= 3
			}
		}
	}
	if sec != nil {
		if s, ok := sec.Data["score"].(int); ok {
			score = (score + s) / 2
		}
	}
	return clamp(score)
}

func (e *ScoreEngine) scoreSEO(r *domain.ScannerResult) int {
	if r == nil {
		return 50
	}
	score := 100
	if title, ok := r.Data["title"].(string); ok && title == "" {
		score -= 20
	}
	if desc, ok := r.Data["description"].(string); ok && desc == "" {
		score -= 15
	}
	if h1, ok := r.Data["h1Count"].(int); ok && h1 == 0 {
		score -= 10
	}
	if canon, ok := r.Data["canonical"].(string); ok && canon == "" {
		score -= 8
	}
	if schema, ok := r.Data["hasSchemaOrg"].(bool); ok && !schema {
		score -= 5
	}
	score -= len(r.Issues) * 4
	return clamp(score)
}

func (e *ScoreEngine) scoreAccessibility(r *domain.ScannerResult) int {
	if r == nil {
		return 50
	}
	score := 100
	if withoutAlt, ok := r.Data["imagesWithoutAlt"].(int); ok {
		score -= withoutAlt * 5
	}
	if hasLang, ok := r.Data["hasLangAttribute"].(bool); ok && !hasLang {
		score -= 10
	}
	score -= len(r.Issues) * 6
	return clamp(score)
}

func (e *ScoreEngine) scoreInfrastructure(r *domain.ScannerResult) int {
	if r == nil {
		return 50
	}
	score := 70
	if cdn, ok := r.Data["cdnProvider"].(string); ok && cdn != "None detected" && cdn != "" {
		score += 15
	}
	if hosting, ok := r.Data["hostingProvider"].(string); ok && hosting != "Unknown" {
		score += 10
	}
	if code, ok := r.Data["statusCode"].(int); ok && code >= 200 && code < 400 {
		score += 5
	}
	return clamp(score)
}

func (e *ScoreEngine) scoreTechnologyStack(technologies []domain.Technology, results []domain.ScannerResult) domain.TechnologyStackScore {
	score := 60
	strengths := []string{}
	weaknesses := []string{}
	suggestions := []string{}

	modernFrameworks := map[string]bool{
		"Next.js": true, "React": true, "Vue": true, "Nuxt": true,
		"Astro": true, "Svelte": true, "Remix": true,
	}
	legacyTech := map[string]bool{"jQuery": true}
	hasCDN := false
	hasModernHosting := false

	for _, t := range technologies {
		if modernFrameworks[t.Name] && t.Confidence >= 60 {
			score += 8
			strengths = append(strengths, "Modern "+t.Name+" ecosystem detected")
		}
		if legacyTech[t.Name] {
			score -= 10
			weaknesses = append(weaknesses, "Legacy "+t.Name+" dependency detected")
			suggestions = append(suggestions, "Migrate from jQuery to modern framework patterns")
		}
		if t.Name == "Cloudflare" || t.Category == "infrastructure" && strings.Contains(t.Name, "CDN") {
			hasCDN = true
		}
		if t.Category == "hosting" {
			hasModernHosting = true
			strengths = append(strengths, t.Name+" deployment platform")
		}
	}

	if hasCDN {
		score += 10
		strengths = append(strengths, "CDN enabled")
	} else {
		weaknesses = append(weaknesses, "No CDN detected")
		suggestions = append(suggestions, "Deploy behind Cloudflare or similar CDN")
	}
	if hasModernHosting {
		score += 8
	}

	sec := findResult(results, "security_headers")
	if sec != nil {
		if s, ok := sec.Data["score"].(int); ok && s < 50 {
			weaknesses = append(weaknesses, "Security headers incomplete for modern stack")
		}
	}

	if len(strengths) == 0 {
		strengths = append(strengths, "Technology stack partially identified")
	}
	if len(weaknesses) == 0 {
		weaknesses = append(weaknesses, "Limited technology fingerprint available")
	}

	score = clamp(score)
	return domain.TechnologyStackScore{
		Score: score, Grade: gradeFromScore(score),
		Strengths: strengths, Weaknesses: weaknesses, Suggestions: suggestions,
	}
}

func (e *ScoreEngine) scoreScalability(results []domain.ScannerResult, techs []domain.Technology) int {
	score := 65
	infra := findResult(results, "infrastructure")
	if infra != nil {
		if cdn, ok := infra.Data["cdnProvider"].(string); ok && cdn != "None detected" {
			score += 15
		}
	}
	for _, t := range techs {
		if t.Name == "Vercel" || t.Name == "Cloudflare" || t.Name == "AWS" {
			score += 5
		}
	}
	return clamp(score)
}

func (e *ScoreEngine) scoreMaintainability(techs []domain.Technology) int {
	score := 70
	for _, t := range techs {
		if t.Name == "WordPress" {
			score -= 5
		}
		if t.Name == "Next.js" || t.Name == "React" {
			score += 10
		}
	}
	return clamp(score)
}

func (e *ScoreEngine) scoreBestPractices(results []domain.ScannerResult) int {
	score := 75
	httpV := findResult(results, "http_version")
	perf := findResult(results, "performance")
	if httpV != nil {
		if h3, ok := httpV.Data["http3Hint"].(bool); ok && h3 {
			score += 10
		}
	}
	if perf != nil {
		if comp, ok := perf.Data["compressionEnabled"].(bool); ok && comp {
			score += 8
		}
	}
	return clamp(score)
}

func (e *ScoreEngine) scoreAvailability(dns, perf *domain.ScannerResult) int {
	score := 80
	if dns != nil {
		if addrs, ok := dns.Data["recordCount"].(int); ok && addrs > 1 {
			score += 10
		}
	}
	if perf != nil {
		if code, ok := perf.Data["statusCode"].(int); ok && code >= 500 {
			score -= 30
		}
	}
	return clamp(score)
}

func (e *ScoreEngine) scoreUX(perf, a11y int) int {
	return clamp((perf + a11y) / 2)
}

func findResult(results []domain.ScannerResult, name string) *domain.ScannerResult {
	for i := range results {
		if results[i].ScannerName == name {
			return &results[i]
		}
	}
	return nil
}

func detail(score int, weight float64, explanation string, suggestions []string) domain.ScoreDetail {
	return domain.ScoreDetail{
		Score: score, Grade: gradeFromScore(score), Weight: weight,
		Explanation: explanation, ImprovementSuggestions: suggestions,
	}
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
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

func overallExplanation(score int) string {
	switch {
	case score >= 90:
		return "Excellent overall website health with strong engineering fundamentals."
	case score >= 80:
		return "Good website health with room for targeted improvements."
	case score >= 70:
		return "Average website health; several areas need attention."
	case score >= 60:
		return "Below average; significant improvements recommended."
	default:
		return "Poor website health; critical issues require immediate action."
	}
}

func perfExplanation(s int) string {
	if s >= 85 {
		return "Strong performance characteristics with acceptable response times."
	}
	return "Performance can be improved through compression, caching, and TTFB optimization."
}

func perfSuggestions(s int) []string {
	if s >= 85 {
		return []string{"Monitor Core Web Vitals continuously"}
	}
	return []string{"Enable Brotli/gzip compression", "Reduce TTFB with CDN edge caching", "Optimize JavaScript bundle size"}
}

func secExplanation(s int) string {
	if s >= 85 {
		return "Strong security posture with TLS and protective headers."
	}
	return "Security headers and TLS configuration need hardening."
}

func secSuggestions(s int) []string {
	return []string{"Add Content-Security-Policy", "Enable HSTS with preload", "Secure all cookies with HttpOnly and SameSite"}
}

func seoExplanation(s int) string {
	if s >= 85 {
		return "SEO fundamentals are well implemented."
	}
	return "SEO metadata and structured data need improvement."
}

func seoSuggestions(s int) []string {
	return []string{"Add meta description and canonical URL", "Implement JSON-LD structured data", "Ensure single H1 per page"}
}

func a11yExplanation(s int) string {
	if s >= 85 {
		return "Good accessibility baseline detected."
	}
	return "Accessibility improvements needed for WCAG compliance."
}

func a11ySuggestions(s int) []string {
	return []string{"Add alt text to all images", "Set html lang attribute", "Ensure form labels are associated"}
}

func infraSuggestions(s int) []string {
	if s >= 85 {
		return []string{"Maintain CDN configuration", "Monitor hosting metrics"}
	}
	return []string{"Deploy behind a CDN", "Use modern hosting platform", "Enable HTTP/3"}
}

func maintSuggestions(techs []domain.Technology) []string {
	for _, t := range techs {
		if t.Name == "WordPress" {
			return []string{"Keep plugins updated", "Use managed hosting", "Consider headless architecture"}
		}
	}
	return []string{"Maintain dependency updates", "Use typed frameworks", "Document architecture decisions"}
}
