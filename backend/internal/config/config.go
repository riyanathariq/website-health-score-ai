package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Scan     ScanConfig
	AI       AIConfig
	Redis    RedisConfig
	Browser  BrowserConfig
	CORS     CORSConfig
}

type ServerConfig struct {
	Port         string
	Environment  string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type ScanConfig struct {
	Timeout       time.Duration
	MaxRedirects  int
	// MaxConcurrentScans bounds how many scans (each with its own headless browser) run at once.
	MaxConcurrentScans int
	// AllowPrivateTargets disables the public-address egress policy. Development and tests only.
	AllowPrivateTargets bool
	CacheTTL      time.Duration
	UserAgent     string
	MaxBodySize   int64
}

type AIConfig struct {
	OpenAIAPIKey string
	OpenAIModel  string
	OpenAIBaseURL string
	Enabled      bool
	Timeout      time.Duration
}

type RedisConfig struct {
	URL     string
	Enabled bool
}

type BrowserConfig struct {
	Enabled    bool
	ChromePath string
	Timeout    time.Duration
}

type CORSConfig struct {
	AllowedOrigins []string
}

func Load() *Config {
	timeout := getDurationEnv("SCAN_TIMEOUT", 45*time.Second)
	return &Config{
		Server: ServerConfig{
			Port:         getEnv("PORT", "8080"),
			Environment:  getEnv("ENV", "development"),
			ReadTimeout:  getDurationEnv("READ_TIMEOUT", 15*time.Second),
			WriteTimeout: getDurationEnv("WRITE_TIMEOUT", 120*time.Second),
		},
		Scan: ScanConfig{
			Timeout:      timeout,
			MaxRedirects: getIntEnv("MAX_REDIRECTS", 10),
			MaxConcurrentScans:  getIntEnv("MAX_CONCURRENT_SCANS", 2),
			AllowPrivateTargets: getEnv("SCAN_ALLOW_PRIVATE_TARGETS", "false") == "true",
			CacheTTL:     getDurationEnv("CACHE_TTL", 15*time.Minute),
			UserAgent:    getEnv("USER_AGENT", "WebsiteHealthScoreAI/1.0 (+https://website-health-score.ai)"),
			MaxBodySize:  int64(getIntEnv("MAX_BODY_SIZE", 5*1024*1024)),
		},
		AI: AIConfig{
			OpenAIAPIKey:  getEnv("OPENAI_API_KEY", ""),
			OpenAIModel:   getEnv("OPENAI_MODEL", "gpt-4o-mini"),
			OpenAIBaseURL: getEnv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
			Enabled:       getEnv("OPENAI_API_KEY", "") != "",
			Timeout:       getDurationEnv("OPENAI_TIMEOUT", 30*time.Second),
		},
		Redis: RedisConfig{
			URL:     getEnv("REDIS_URL", ""),
			Enabled: getEnv("REDIS_URL", "") != "",
		},
		Browser: BrowserConfig{
			Enabled:    getEnv("BROWSER_SCANNER_ENABLED", "true") == "true",
			ChromePath: getEnv("CHROME_PATH", ""),
			Timeout:    getDurationEnv("BROWSER_TIMEOUT", 30*time.Second),
		},
		CORS: CORSConfig{
			AllowedOrigins: splitEnv("CORS_ORIGINS", []string{"http://localhost:3000", "http://127.0.0.1:3000"}),
		},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func splitEnv(key string, fallback []string) []string {
	if v := os.Getenv(key); v != "" {
		parts := []string{}
		for _, p := range splitComma(v) {
			if p != "" {
				parts = append(parts, p)
			}
		}
		if len(parts) > 0 {
			return parts
		}
	}
	return fallback
}

func splitComma(s string) []string {
	out := []string{}
	cur := ""
	for _, ch := range s {
		if ch == ',' {
			out = append(out, cur)
			cur = ""
			continue
		}
		cur += string(ch)
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
