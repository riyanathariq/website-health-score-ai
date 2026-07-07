package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/website-health-score-ai/backend/internal/config"
	"github.com/website-health-score-ai/backend/internal/domain"
)

// NarrativeEnhancement holds LLM-rewritten summary fields only.
type NarrativeEnhancement struct {
	ExecutiveSummary   string `json:"executiveSummary"`
	EngineeringSummary string `json:"engineeringSummary"`
	BusinessSummary    string `json:"businessSummary"`
}

// OpenAIClient calls the OpenAI Chat Completions API for narrative enhancement.
type OpenAIClient struct {
	cfg    *config.AIConfig
	client *http.Client
}

func NewOpenAIClient(cfg *config.AIConfig) *OpenAIClient {
	return &OpenAIClient{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// EnhanceNarratives rewrites summary fields using scan facts. Returns nil on failure.
func (c *OpenAIClient) EnhanceNarratives(ctx context.Context, report *domain.ScanReport, base domain.AIRecommendations) (*NarrativeEnhancement, error) {
	if !c.cfg.Enabled || c.cfg.OpenAIAPIKey == "" {
		return nil, nil
	}

	facts := buildFactsPayload(report, base)
	prompt := fmt.Sprintf(`You are a principal software architect writing website audit summaries.

Rewrite ONLY the three narrative summaries below based STRICTLY on the provided scan facts.
Rules:
- Never invent technologies, scores, or issues not present in the facts
- Never change numeric scores or grades
- Write in clear, professional language for developers and business stakeholders
- Each summary should be 2-4 sentences

Return valid JSON with exactly these keys:
{"executiveSummary":"","engineeringSummary":"","businessSummary":""}

SCAN FACTS:
%s`, facts)

	body := map[string]interface{}{
		"model": c.cfg.OpenAIModel,
		"messages": []map[string]string{
			{"role": "system", "content": "You produce factual technical audit narratives. Output JSON only."},
			{"role": "user", "content": prompt},
		},
		"temperature":     0.3,
		"response_format": map[string]string{"type": "json_object"},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.OpenAIBaseURL, "/")+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.OpenAIAPIKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openai api status %d: %s", resp.StatusCode, truncate(string(respBody), 200))
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, err
	}
	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("openai returned no choices")
	}

	var enhancement NarrativeEnhancement
	if err := json.Unmarshal([]byte(chatResp.Choices[0].Message.Content), &enhancement); err != nil {
		return nil, fmt.Errorf("parse llm json: %w", err)
	}
	return &enhancement, nil
}

func buildFactsPayload(report *domain.ScanReport, base domain.AIRecommendations) string {
	techs := []string{}
	for _, t := range report.Technologies {
		if t.Confidence >= 60 {
			techs = append(techs, fmt.Sprintf("%s (%d%%)", t.Name, t.Confidence))
		}
	}
	issues := []string{}
	for i, issue := range report.Issues {
		if i >= 10 {
			break
		}
		issues = append(issues, fmt.Sprintf("[%s] %s", issue.Severity, issue.Title))
	}

	vitals := extractWebVitals(report.ScannerResults)

	facts := map[string]interface{}{
		"url":           report.NormalizedURL,
		"overallScore":  report.OverallScore.Score,
		"overallGrade":  report.OverallScore.Grade,
		"technologyScore": report.TechnologyScore.Score,
		"technologies":  techs,
		"topIssues":     issues,
		"quickWins":     base.QuickWins,
		"webVitals":     vitals,
		"scoreBreakdown": report.Scores,
	}
	data, _ := json.MarshalIndent(facts, "", "  ")
	return string(data)
}

func extractWebVitals(results []domain.ScannerResult) map[string]interface{} {
	for _, r := range results {
		if r.ScannerName == "web_vitals" && r.Status == "success" {
			return r.Data
		}
	}
	return nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
