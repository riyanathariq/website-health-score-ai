package domain

import "time"

type ScanStatus string

const (
	ScanStatusPending   ScanStatus = "pending"
	ScanStatusRunning   ScanStatus = "running"
	ScanStatusCompleted ScanStatus = "completed"
	ScanStatusFailed    ScanStatus = "failed"
	ScanStatusCancelled ScanStatus = "cancelled"
)

type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
)

type ScanRequest struct {
	URL string `json:"url" binding:"required"`
}

type ScanProgressEvent struct {
	ScanID    string  `json:"scanId"`
	Stage     string  `json:"stage"`
	Message   string  `json:"message"`
	Progress  float64 `json:"progress"`
	Timestamp string  `json:"timestamp"`
}

type ScannerResult struct {
	ScannerName string                 `json:"scannerName"`
	Category    string                 `json:"category"`
	Status      string                 `json:"status"`
	Duration    int64                  `json:"durationMs"`
	Data        map[string]interface{} `json:"data"`
	Issues      []Issue                `json:"issues,omitempty"`
	Error       string                 `json:"error,omitempty"`
}

type Issue struct {
	ID                     string   `json:"id"`
	Title                  string   `json:"title"`
	Description            string   `json:"description"`
	Severity               Severity `json:"severity"`
	Category               string   `json:"category"`
	WhyItMatters           string   `json:"whyItMatters"`
	BusinessImpact         string   `json:"businessImpact"`
	DeveloperImpact        string   `json:"developerImpact"`
	EstimatedFixTime       string   `json:"estimatedFixTime"`
	Difficulty             string   `json:"difficulty"`
	ExampleFix             string   `json:"exampleFix"`
	ExpectedScoreImprovement int    `json:"expectedScoreImprovement"`
	References             []string `json:"references,omitempty"`
}

type Technology struct {
	Name            string   `json:"name"`
	Version         string   `json:"version,omitempty"`
	Confidence      int      `json:"confidence"`
	ConfidenceLabel string   `json:"confidenceLabel"`
	Category        string   `json:"category"`
	Purpose         string   `json:"purpose"`
	Description     string   `json:"description"`
	Benefits        []string `json:"benefits,omitempty"`
	Drawbacks       []string `json:"drawbacks,omitempty"`
	DocumentationURL string  `json:"documentationUrl,omitempty"`
	Popularity      string   `json:"popularity,omitempty"`
	Alternatives    []string `json:"alternatives,omitempty"`
}

type ScoreDetail struct {
	Score                  int      `json:"score"`
	Grade                  string   `json:"grade"`
	Weight                 float64  `json:"weight"`
	Explanation            string   `json:"explanation"`
	ImprovementSuggestions []string `json:"improvementSuggestions"`
}

type TechnologyStackScore struct {
	Score       int      `json:"score"`
	Grade       string   `json:"grade"`
	Strengths   []string `json:"strengths"`
	Weaknesses  []string `json:"weaknesses"`
	Suggestions []string `json:"modernizationSuggestions"`
}

type ArchitectureNode struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Layer    string `json:"layer"`
	Estimated bool  `json:"estimated"`
}

type ArchitectureEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type ArchitectureEstimate struct {
	Estimated bool               `json:"estimated"`
	Nodes     []ArchitectureNode `json:"nodes"`
	Edges     []ArchitectureEdge `json:"edges"`
	Summary   string             `json:"summary"`
}

type AIRecommendations struct {
	ExecutiveSummary        string            `json:"executiveSummary"`
	EngineeringSummary      string            `json:"engineeringSummary"`
	BusinessSummary         string            `json:"businessSummary"`
	TopIssues               []string          `json:"topIssues"`
	QuickWins               []string          `json:"quickWins"`
	LongTermImprovements    []string          `json:"longTermImprovements"`
	PerformanceImprovements []string          `json:"performanceImprovements"`
	SecurityImprovements    []string          `json:"securityImprovements"`
	SEOImprovements         []string          `json:"seoImprovements"`
	AccessibilityImprovements []string        `json:"accessibilityImprovements"`
	TechnologyImprovements  []string          `json:"technologyImprovements"`
	InfrastructureImprovements []string       `json:"infrastructureImprovements"`
	EstimatedBusinessImpact string            `json:"estimatedBusinessImpact"`
	EstimatedEngineeringEffort string         `json:"estimatedEngineeringEffort"`
	PriorityMatrix          map[string]string `json:"priorityMatrix"`
	DeveloperActionPlan     []string          `json:"developerActionPlan"`
	BusinessActionPlan      []string          `json:"businessActionPlan"`
	CodeSnippets            []CodeSnippet     `json:"codeSnippets,omitempty"`
	LLMEnhanced             bool              `json:"llmEnhanced"`
}

type CodeSnippet struct {
	Title       string `json:"title"`
	Language    string `json:"language"`
	Description string `json:"description"`
	Code        string `json:"code"`
}

type ScanReport struct {
	ID              string                `json:"id"`
	URL             string                `json:"url"`
	NormalizedURL   string                `json:"normalizedUrl"`
	Status          ScanStatus            `json:"status"`
	StartedAt       time.Time             `json:"startedAt"`
	CompletedAt     *time.Time            `json:"completedAt,omitempty"`
	DurationMs      int64                 `json:"durationMs"`
	OverallScore    ScoreDetail           `json:"overallScore"`
	Scores          map[string]ScoreDetail `json:"scores"`
	Technologies    []Technology          `json:"technologies"`
	TechnologyScore TechnologyStackScore  `json:"technologyScore"`
	Architecture    ArchitectureEstimate  `json:"architecture"`
	Issues          []Issue               `json:"issues"`
	ScannerResults  []ScannerResult       `json:"scannerResults"`
	Recommendations AIRecommendations     `json:"recommendations"`
	ServerInfo      map[string]interface{} `json:"serverInfo"`
	Error           string                `json:"error,omitempty"`
}

type ScanSummary struct {
	ID           string     `json:"id"`
	URL          string     `json:"url"`
	Status       ScanStatus `json:"status"`
	OverallScore int        `json:"overallScore,omitempty"`
	Grade        string     `json:"grade,omitempty"`
	StartedAt    time.Time  `json:"startedAt"`
}
