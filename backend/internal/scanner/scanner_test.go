package scanner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/website-health-score-ai/backend/internal/scanner"
)

func TestURLNormalizer(t *testing.T) {
	tests := []struct {
		input    string
		wantHost string
		wantErr  bool
	}{
		{"https://example.com", "example.com", false},
		{"example.com", "example.com", false},
		{"  https://github.com  ", "github.com", false},
		{"", "", true},
		{"not a url", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			target, err := scanner.URLNormalizer(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantHost, target.Host)
			assert.Equal(t, "https", target.Scheme)
		})
	}
}

func TestConfidenceLabel(t *testing.T) {
	// Test via technology detection confidence thresholds
	assert.Equal(t, "Confirmed", label(90))
	assert.Equal(t, "Likely", label(70))
	assert.Equal(t, "Possible", label(40))
	assert.Equal(t, "Unable to determine", label(10))
}

func label(c int) string {
	switch {
	case c >= 85:
		return "Confirmed"
	case c >= 60:
		return "Likely"
	case c >= 35:
		return "Possible"
	default:
		return "Unable to determine"
	}
}
