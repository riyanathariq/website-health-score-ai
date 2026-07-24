export type Severity = "critical" | "high" | "medium" | "low";

export interface ScanProgressEvent {
  scanId: string;
  stage: string;
  message: string;
  progress: number;
  timestamp: string;
}

export interface ScoreDetail {
  score: number;
  grade: string;
  weight: number;
  explanation: string;
  improvementSuggestions: string[];
}

export interface Technology {
  name: string;
  version?: string;
  confidence: number;
  confidenceLabel: string;
  category: string;
  purpose: string;
  description: string;
  benefits?: string[];
  drawbacks?: string[];
  documentationUrl?: string;
  popularity?: string;
  alternatives?: string[];
}

export interface Issue {
  id: string;
  title: string;
  description: string;
  severity: Severity;
  category: string;
  whyItMatters: string;
  businessImpact: string;
  developerImpact: string;
  estimatedFixTime: string;
  difficulty: string;
  exampleFix: string;
  expectedScoreImprovement: number;
  references?: string[];
}

export interface TechnologyStackScore {
  score: number;
  grade: string;
  strengths: string[];
  weaknesses: string[];
  modernizationSuggestions: string[];
}

export interface ArchitectureNode {
  id: string;
  label: string;
  layer: string;
  estimated: boolean;
}

export interface ArchitectureEdge {
  from: string;
  to: string;
}

export interface ArchitectureEstimate {
  estimated: boolean;
  nodes: ArchitectureNode[];
  edges: ArchitectureEdge[];
  summary: string;
}

export interface AIRecommendations {
  executiveSummary: string;
  engineeringSummary: string;
  businessSummary: string;
  topIssues: string[];
  quickWins: string[];
  longTermImprovements: string[];
  performanceImprovements: string[];
  securityImprovements: string[];
  seoImprovements: string[];
  accessibilityImprovements: string[];
  technologyImprovements: string[];
  infrastructureImprovements: string[];
  estimatedBusinessImpact: string;
  estimatedEngineeringEffort: string;
  priorityMatrix: Record<string, string>;
  developerActionPlan: string[];
  businessActionPlan: string[];
  codeSnippets?: CodeSnippet[];
  llmEnhanced?: boolean;
}

export interface CodeSnippet {
  title: string;
  language: string;
  description: string;
  code: string;
}

export interface ScanReport {
  id: string;
  url: string;
  normalizedUrl: string;
  status: string;
  startedAt: string;
  completedAt?: string;
  durationMs: number;
  overallScore: ScoreDetail;
  scores: Record<string, ScoreDetail>;
  technologies: Technology[];
  technologyScore: TechnologyStackScore;
  architecture: ArchitectureEstimate;
  issues: Issue[];
  recommendations: AIRecommendations;
  serverInfo: Record<string, unknown>;
}
