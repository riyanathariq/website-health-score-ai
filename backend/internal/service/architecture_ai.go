package service

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/website-health-score-ai/backend/internal/ai"
	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

type ArchitectureEstimator struct{}

func NewArchitectureEstimator() *ArchitectureEstimator { return &ArchitectureEstimator{} }

// Estimate builds a likely architecture diagram from scanner outputs.
// Results are explicitly marked as estimated.
func (a *ArchitectureEstimator) Estimate(url string, results []domain.ScannerResult, technologies []domain.Technology) domain.ArchitectureEstimate {
	nodes := []domain.ArchitectureNode{
		{ID: "browser", Label: "Browser", Layer: "client", Estimated: false},
	}
	edges := []domain.ArchitectureEdge{}

	addNode := func(id, label, layer string) {
		for _, n := range nodes {
			if n.ID == id {
				return
			}
		}
		nodes = append(nodes, domain.ArchitectureNode{ID: id, Label: label, Layer: layer, Estimated: true})
	}

	prev := "browser"

	// CDN
	for _, t := range technologies {
		if t.Name == "Cloudflare" && t.Confidence >= 60 {
			addNode("cdn", "Cloudflare CDN", "edge")
			edges = append(edges, domain.ArchitectureEdge{From: prev, To: "cdn"})
			prev = "cdn"
			break
		}
	}

	// Hosting
	hosting := ""
	infra := findResult(results, "infrastructure")
	if infra != nil {
		if h, ok := infra.Data["hostingProvider"].(string); ok {
			hosting = h
		}
	}
	for _, t := range technologies {
		if t.Category == "hosting" && t.Confidence >= 60 {
			hosting = t.Name
		}
	}
	if hosting != "" && hosting != "Unknown" {
		id := strings.ToLower(strings.ReplaceAll(hosting, " ", "-"))
		addNode(id, hosting, "hosting")
		edges = append(edges, domain.ArchitectureEdge{From: prev, To: id})
		prev = id
	}

	// Frontend
	frontend := ""
	for _, t := range technologies {
		if t.Category == "frontend" && (t.Name == "Next.js" || t.Name == "Nuxt" || t.Name == "React" || t.Name == "Vue" || t.Name == "Angular") {
			if t.Confidence >= 60 {
				frontend = t.Name
				break
			}
		}
	}
	if frontend != "" {
		id := strings.ToLower(strings.ReplaceAll(frontend, ".", ""))
		addNode(id, frontend, "frontend")
		edges = append(edges, domain.ArchitectureEdge{From: prev, To: id})
		prev = id
	}

	// CMS
	for _, t := range technologies {
		if t.Category == "cms" && t.Confidence >= 60 {
			id := strings.ToLower(t.Name)
			addNode(id, t.Name, "cms")
			edges = append(edges, domain.ArchitectureEdge{From: prev, To: id})
			prev = id
			break
		}
	}

	// Backend hint
	backend := ""
	for _, t := range technologies {
		if t.Category == "backend" && t.Confidence >= 60 {
			backend = t.Name
			break
		}
	}
	if backend != "" {
		id := strings.ToLower(strings.ReplaceAll(backend, ".", ""))
		addNode(id, backend+" Backend", "backend")
		edges = append(edges, domain.ArchitectureEdge{From: prev, To: id})
		prev = id
	} else if frontend == "Next.js" || frontend == "Nuxt" {
		addNode("api", "API / Server Functions", "backend")
		edges = append(edges, domain.ArchitectureEdge{From: prev, To: "api"})
		prev = "api"
	}

	// Database - only if strong signals (usually not detectable)
	addNode("storage", "Data Storage (estimated)", "data")
	edges = append(edges, domain.ArchitectureEdge{From: prev, To: "storage"})

	summary := fmt.Sprintf(
		"Estimated architecture for %s based on HTTP headers, HTML fingerprints, and DNS. "+
			"Backend and database layers are inferred and may not reflect actual infrastructure.",
		url,
	)

	return domain.ArchitectureEstimate{
		Estimated: true,
		Nodes:     nodes,
		Edges:     edges,
		Summary:   summary,
	}
}

type AIEngine struct {
	cfg *config.Config
	llm *ai.OpenAIClient
}

func NewAIEngine(cfg *config.Config) *AIEngine {
	return &AIEngine{
		cfg: cfg,
		llm: ai.NewOpenAIClient(&cfg.AI),
	}
}

// GenerateRecommendations produces structured recommendations strictly from scan data,
// optionally enhanced by OpenAI for narrative summaries.
func (a *AIEngine) GenerateRecommendations(ctx context.Context, report *domain.ScanReport) domain.AIRecommendations {
	rec := a.generateBase(report)
	if a.cfg.AI.Enabled {
		enhanced, err := a.llm.EnhanceNarratives(ctx, report, rec)
		if err != nil {
			slog.Warn("llm narrative enhancement failed, using rule-based summaries", "error", err)
		} else if enhanced != nil {
			if enhanced.ExecutiveSummary != "" {
				rec.ExecutiveSummary = enhanced.ExecutiveSummary
			}
			if enhanced.EngineeringSummary != "" {
				rec.EngineeringSummary = enhanced.EngineeringSummary
			}
			if enhanced.BusinessSummary != "" {
				rec.BusinessSummary = enhanced.BusinessSummary
			}
			rec.LLMEnhanced = true
		}
	}
	return rec
}

func (a *AIEngine) generateBase(report *domain.ScanReport) domain.AIRecommendations {
	allIssues := report.Issues
	sort.Slice(allIssues, func(i, j int) bool {
		return severityWeight(allIssues[i].Severity) > severityWeight(allIssues[j].Severity)
	})

	topIssues := []string{}
	for i, issue := range allIssues {
		if i >= 10 {
			break
		}
		topIssues = append(topIssues, fmt.Sprintf("[%s] %s — %s", strings.ToUpper(string(issue.Severity)), issue.Title, issue.Description))
	}

	quickWins := []string{}
	for _, issue := range allIssues {
		if issue.Difficulty == "Easy" && len(quickWins) < 5 {
			quickWins = append(quickWins, issue.Title+": "+issue.ExampleFix)
		}
	}

	perfFixes, secFixes, seoFixes, a11yFixes, techFixes, infraFixes := []string{}, []string{}, []string{}, []string{}, []string{}, []string{}
	for _, issue := range allIssues {
		switch issue.Category {
		case "performance":
			perfFixes = append(perfFixes, issue.Title)
		case "security":
			secFixes = append(secFixes, issue.Title)
		case "seo":
			seoFixes = append(seoFixes, issue.Title)
		case "accessibility":
			a11yFixes = append(a11yFixes, issue.Title)
		case "technology":
			techFixes = append(techFixes, issue.Title)
		default:
			infraFixes = append(infraFixes, issue.Title)
		}
	}

	overall := report.OverallScore.Score
	execSummary := fmt.Sprintf(
		"Website Health Score AI analyzed %s and assigned an overall score of %d/100 (Grade %s). ",
		report.NormalizedURL, overall, report.OverallScore.Grade,
	)
	switch {
	case overall >= 85:
		execSummary += "The site demonstrates strong engineering fundamentals with minor optimization opportunities."
	case overall >= 70:
		execSummary += "The site is functional but has measurable gaps in security, performance, or SEO that affect business outcomes."
	default:
		execSummary += "The site has significant technical debt requiring prioritized remediation."
	}

	criticalCount := countSeverity(allIssues, domain.SeverityCritical)
	highCount := countSeverity(allIssues, domain.SeverityHigh)

	businessImpact := "Moderate revenue and trust impact from technical gaps."
	if criticalCount > 0 {
		businessImpact = fmt.Sprintf("%d critical issues may cause security incidents, lost conversions, or search penalties.", criticalCount)
	} else if highCount > 2 {
		businessImpact = "Multiple high-severity issues compound to reduce user trust and organic traffic."
	}

	effort := "Low — mostly configuration changes"
	if highCount+criticalCount > 5 {
		effort = "Medium — 1-2 sprint cycles recommended"
	}
	if criticalCount > 2 {
		effort = "High — immediate engineering sprint required"
	}

	return domain.AIRecommendations{
		ExecutiveSummary:   execSummary,
		EngineeringSummary: buildEngineeringSummary(report),
		BusinessSummary:    buildBusinessSummary(report, businessImpact),
		TopIssues:          topIssues,
		QuickWins:          quickWins,
		LongTermImprovements: report.TechnologyScore.Suggestions,
		PerformanceImprovements:  uniqueLimit(perfFixes, 5),
		SecurityImprovements:     uniqueLimit(secFixes, 5),
		SEOImprovements:          uniqueLimit(seoFixes, 5),
		AccessibilityImprovements: uniqueLimit(a11yFixes, 5),
		TechnologyImprovements:   uniqueLimit(techFixes, 5),
		InfrastructureImprovements: uniqueLimit(infraFixes, 5),
		EstimatedBusinessImpact:  businessImpact,
		EstimatedEngineeringEffort: effort,
		PriorityMatrix: map[string]string{
			"Critical security fixes": "Do immediately",
			"Performance quick wins":  "This week",
			"SEO metadata":            "This sprint",
			"Technology modernization": "Next quarter",
		},
		DeveloperActionPlan: buildDevPlan(allIssues),
		BusinessActionPlan:  buildBusinessPlan(overall, criticalCount),
		CodeSnippets:        buildCodeSnippets(allIssues),
	}
}

func severityWeight(s domain.Severity) int {
	switch s {
	case domain.SeverityCritical:
		return 4
	case domain.SeverityHigh:
		return 3
	case domain.SeverityMedium:
		return 2
	default:
		return 1
	}
}

func countSeverity(issues []domain.Issue, sev domain.Severity) int {
	n := 0
	for _, i := range issues {
		if i.Severity == sev {
			n++
		}
	}
	return n
}

func buildEngineeringSummary(report *domain.ScanReport) string {
	techNames := []string{}
	for _, t := range report.Technologies {
		if t.Confidence >= 60 {
			techNames = append(techNames, t.Name)
		}
	}
	return fmt.Sprintf(
		"Detected stack: %s. Technology score: %d/100. %d issues found across %d scanner modules.",
		strings.Join(techNames, ", "), report.TechnologyScore.Score, len(report.Issues), len(report.ScannerResults),
	)
}

func buildBusinessSummary(report *domain.ScanReport, impact string) string {
	return fmt.Sprintf(
		"Overall health grade %s (%d/100). %s Focus on quick wins for measurable ROI within 30 days.",
		report.OverallScore.Grade, report.OverallScore.Score, impact,
	)
}

func buildDevPlan(issues []domain.Issue) []string {
	plan := []string{
		"1. Fix all critical and high severity security issues",
		"2. Enable compression and caching headers",
		"3. Complete SEO meta tags and structured data",
		"4. Address accessibility blockers (alt text, lang attribute)",
		"5. Set up monitoring for regressions",
	}
	if len(issues) == 0 {
		plan = append(plan, "6. Maintain current standards with automated CI checks")
	}
	return plan
}

func buildBusinessPlan(overall, critical int) []string {
	plan := []string{
		"Communicate security posture to stakeholders",
		"Prioritize fixes that impact conversion and SEO",
		"Schedule quarterly health audits",
	}
	if critical > 0 {
		plan = append([]string{"Escalate critical security findings to leadership immediately"}, plan...)
	}
	if overall < 70 {
		plan = append(plan, "Consider engaging a technical agency for remediation")
	}
	return plan
}

func buildCodeSnippets(issues []domain.Issue) []domain.CodeSnippet {
	snippets := []domain.CodeSnippet{}
	for _, issue := range issues {
		if issue.ID == "sec-no-hsts" {
			snippets = append(snippets, domain.CodeSnippet{
				Title: "Enable HSTS", Language: "nginx",
				Description: "Add Strict-Transport-Security header",
				Code:        "add_header Strict-Transport-Security \"max-age=31536000; includeSubDomains; preload\" always;",
			})
		}
		if issue.ID == "sec-no-csp" {
			snippets = append(snippets, domain.CodeSnippet{
				Title: "Basic CSP", Language: "nginx",
				Description: "Starter Content Security Policy",
				Code:        "add_header Content-Security-Policy \"default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline';\" always;",
			})
		}
		if issue.ID == "perf-no-compression" {
			snippets = append(snippets, domain.CodeSnippet{
				Title: "Enable Gzip", Language: "nginx",
				Description: "Compress text responses",
				Code:        "gzip on;\ngzip_types text/plain text/css application/json application/javascript text/xml application/xml;",
			})
		}
		if len(snippets) >= 3 {
			break
		}
	}
	return snippets
}

func uniqueLimit(items []string, limit int) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range items {
		if seen[item] || item == "" {
			continue
		}
		seen[item] = true
		out = append(out, item)
		if len(out) >= limit {
			break
		}
	}
	return out
}
