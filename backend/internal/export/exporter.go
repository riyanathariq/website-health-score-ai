package export

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
	"github.com/website-health-score-ai/backend/internal/domain"
)

type Exporter struct{}

func NewExporter() *Exporter { return &Exporter{} }

func (e *Exporter) ToJSON(report *domain.ScanReport) ([]byte, error) {
	return json.MarshalIndent(report, "", "  ")
}

func (e *Exporter) ToMarkdown(report *domain.ScanReport) ([]byte, error) {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Website Health Report\n\n"))
	b.WriteString(fmt.Sprintf("**URL:** %s  \n", report.NormalizedURL))
	b.WriteString(fmt.Sprintf("**Scan ID:** %s  \n", report.ID))
	b.WriteString(fmt.Sprintf("**Date:** %s  \n\n", report.StartedAt.Format(time.RFC3339)))

	b.WriteString(fmt.Sprintf("## Overall Score: %d/100 (%s)\n\n", report.OverallScore.Score, report.OverallScore.Grade))
	b.WriteString(report.Recommendations.ExecutiveSummary + "\n\n")

	b.WriteString("## Scores\n\n")
	b.WriteString("| Category | Score | Grade |\n|---|---|---|\n")
	for name, s := range report.Scores {
		b.WriteString(fmt.Sprintf("| %s | %d | %s |\n", name, s.Score, s.Grade))
	}

	b.WriteString("\n## Technology Stack\n\n")
	b.WriteString(fmt.Sprintf("**Technology Score:** %d/100 (%s)\n\n", report.TechnologyScore.Score, report.TechnologyScore.Grade))
	for _, t := range report.Technologies {
		b.WriteString(fmt.Sprintf("- **%s** — %s (%d%% confidence, %s)\n", t.Name, t.Category, t.Confidence, t.ConfidenceLabel))
	}

	b.WriteString("\n## Strengths\n\n")
	for _, s := range report.TechnologyScore.Strengths {
		b.WriteString("- ✓ " + s + "\n")
	}
	b.WriteString("\n## Weaknesses\n\n")
	for _, w := range report.TechnologyScore.Weaknesses {
		b.WriteString("- ⚠ " + w + "\n")
	}

	b.WriteString("\n## Issues\n\n")
	for _, issue := range report.Issues {
		b.WriteString(fmt.Sprintf("### [%s] %s\n\n", strings.ToUpper(string(issue.Severity)), issue.Title))
		b.WriteString(issue.Description + "\n\n")
		b.WriteString(fmt.Sprintf("**Fix:** %s\n\n", issue.ExampleFix))
	}

	b.WriteString("\n## AI Recommendations\n\n")
	b.WriteString("### Quick Wins\n\n")
	for _, q := range report.Recommendations.QuickWins {
		b.WriteString("- " + q + "\n")
	}

	b.WriteString("\n### Developer Action Plan\n\n")
	for _, step := range report.Recommendations.DeveloperActionPlan {
		b.WriteString("- " + step + "\n")
	}

	return []byte(b.String()), nil
}

func (e *Exporter) ToCSV(report *domain.ScanReport) ([]byte, error) {
	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)

	_ = w.Write([]string{"category", "score", "grade", "weight"})
	for name, s := range report.Scores {
		_ = w.Write([]string{name, fmt.Sprintf("%d", s.Score), s.Grade, fmt.Sprintf("%.2f", s.Weight)})
	}
	_ = w.Write([]string{})
	_ = w.Write([]string{"technology", "confidence", "category", "label"})
	for _, t := range report.Technologies {
		_ = w.Write([]string{t.Name, fmt.Sprintf("%d", t.Confidence), t.Category, t.ConfidenceLabel})
	}
	_ = w.Write([]string{})
	_ = w.Write([]string{"severity", "title", "category", "fix_time", "difficulty"})
	for _, issue := range report.Issues {
		_ = w.Write([]string{string(issue.Severity), issue.Title, issue.Category, issue.EstimatedFixTime, issue.Difficulty})
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func (e *Exporter) ToPDF(report *domain.ScanReport) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 20)
	pdf.Cell(0, 12, "Website Health Score Report")
	pdf.Ln(14)

	pdf.SetFont("Arial", "", 11)
	pdf.Cell(0, 7, fmt.Sprintf("URL: %s", report.NormalizedURL))
	pdf.Ln(7)
	pdf.Cell(0, 7, fmt.Sprintf("Overall Score: %d/100 (Grade %s)", report.OverallScore.Score, report.OverallScore.Grade))
	pdf.Ln(10)

	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Executive Summary")
	pdf.Ln(9)
	pdf.SetFont("Arial", "", 10)
	pdf.MultiCell(0, 5, report.Recommendations.ExecutiveSummary, "", "", false)
	pdf.Ln(5)

	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Scores")
	pdf.Ln(9)
	pdf.SetFont("Arial", "", 10)
	for name, s := range report.Scores {
		pdf.Cell(0, 6, fmt.Sprintf("%s: %d/100 (%s)", name, s.Score, s.Grade))
		pdf.Ln(6)
	}

	pdf.AddPage()
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Technology Stack")
	pdf.Ln(9)
	pdf.SetFont("Arial", "", 10)
	for _, t := range report.Technologies {
		pdf.Cell(0, 6, fmt.Sprintf("%s — %d%% (%s)", t.Name, t.Confidence, t.ConfidenceLabel))
		pdf.Ln(6)
	}

	pdf.Ln(5)
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Top Issues")
	pdf.Ln(9)
	pdf.SetFont("Arial", "", 10)
	for i, issue := range report.Issues {
		if i >= 15 {
			break
		}
		pdf.MultiCell(0, 5, fmt.Sprintf("[%s] %s: %s", issue.Severity, issue.Title, issue.Description), "", "", false)
		pdf.Ln(3)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
