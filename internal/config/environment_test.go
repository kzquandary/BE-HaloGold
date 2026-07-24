package config

import "testing"

// TestParseEnvLine verifies the documented behavior and guards against regression.
func TestParseEnvLine(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantKey   string
		wantValue string
		wantOK    bool
	}{
		{name: "plain", input: "APP_PORT=8080", wantKey: "APP_PORT", wantValue: "8080", wantOK: true},
		{name: "export quoted", input: `export TOKEN="abc=123"`, wantKey: "TOKEN", wantValue: "abc=123", wantOK: true},
		{name: "comment", input: "# ignored", wantOK: false},
		{name: "blank", input: "   ", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, value, ok := parseEnvLine(tt.input)
			if key != tt.wantKey || value != tt.wantValue || ok != tt.wantOK {
				t.Fatalf("parseEnvLine(%q) = (%q, %q, %v), want (%q, %q, %v)", tt.input, key, value, ok, tt.wantKey, tt.wantValue, tt.wantOK)
			}
		})
	}
}
