package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

func TestScoreEngineOverall(t *testing.T) {
	engine := NewScoreEngine()
	scores := map[string]domain.ScoreDetail{
		"performance":   {Score: 80, Weight: 0.5},
		"security":      {Score: 90, Weight: 0.5},
	}
	overall := engine.OverallScore(scores)
	assert.Equal(t, 85, overall.Score)
	assert.Equal(t, "B", overall.Grade)
}

func TestScoreEngineTechnology(t *testing.T) {
	engine := NewScoreEngine()
	techs := []domain.Technology{
		{Name: "Next.js", Category: "frontend", Confidence: 95},
		{Name: "Cloudflare", Category: "infrastructure", Confidence: 100},
	}
	scores, techScore := engine.CalculateScores(nil, techs)
	assert.NotEmpty(t, scores)
	assert.Greater(t, techScore.Score, 60)
	assert.NotEmpty(t, techScore.Strengths)
}

func TestAIEngineGeneratesFromFacts(t *testing.T) {
	aiEng := NewAIEngine(&config.Config{})
	report := &domain.ScanReport{
		NormalizedURL: "https://example.com",
		OverallScore:  domain.ScoreDetail{Score: 75, Grade: "C"},
		Issues: []domain.Issue{
			{Title: "Missing HSTS", Severity: domain.SeverityHigh, Category: "security", Difficulty: "Easy", ExampleFix: "Add HSTS header"},
		},
		TechnologyScore: domain.TechnologyStackScore{Score: 70, Grade: "C"},
	}
	rec := aiEng.GenerateRecommendations(context.Background(), report)
	assert.Contains(t, rec.ExecutiveSummary, "75/100")
	assert.NotEmpty(t, rec.TopIssues)
	assert.NotEmpty(t, rec.DeveloperActionPlan)
}
