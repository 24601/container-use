package mcpserver

import (
	"strings"
	"testing"
)

func TestWildcardPatternValidation(t *testing.T) {
	validator := NewConfigurationValidator(true)

	tests := []struct {
		name     string
		pattern  string
		expected bool
		reason   string
	}{
		// Valid patterns
		{
			name:     "Single wildcard",
			pattern:  "*",
			expected: true,
			reason:   "Single wildcard should be allowed",
		},
		{
			name:     "Environment prefix",
			pattern:  "environment_*",
			expected: true,
			reason:   "Standard environment prefix pattern should be valid",
		},
		{
			name:     "Container use prefix",
			pattern:  "cu_*",
			expected: true,
			reason:   "Container use tool prefix should be valid",
		},
		{
			name:     "MCP tool pattern",
			pattern:  "mcp__container-use__*",
			expected: true,
			reason:   "MCP tool pattern should be valid",
		},
		{
			name:     "Hyphen separator",
			pattern:  "prefix-*",
			expected: true,
			reason:   "Hyphen separator should be valid",
		},
		{
			name:     "Dot separator",
			pattern:  "prefix.*",
			expected: true,
			reason:   "Dot separator should be valid",
		},
		{
			name:     "Colon separator",
			pattern:  "prefix:*",
			expected: true,
			reason:   "Colon separator should be valid",
		},
		{
			name:     "Wildcard suffix",
			pattern:  "*_suffix",
			expected: true,
			reason:   "Wildcard suffix should be valid",
		},

		// Invalid patterns - Double wildcards
		{
			name:     "Double wildcard",
			pattern:  "**",
			expected: false,
			reason:   "Double wildcards should not be allowed",
		},
		{
			name:     "Double wildcard in middle",
			pattern:  "prefix**suffix",
			expected: false,
			reason:   "Double wildcards anywhere should not be allowed",
		},

		// Invalid patterns - Empty/whitespace
		{
			name:     "Empty pattern",
			pattern:  "",
			expected: false,
			reason:   "Empty pattern should not be allowed",
		},
		{
			name:     "Whitespace only",
			pattern:  "   ",
			expected: false,
			reason:   "Whitespace-only pattern should not be allowed",
		},

		// Invalid patterns - Poor separation
		{
			name:     "Wildcard in middle without separator",
			pattern:  "pre*fix",
			expected: false,
			reason:   "Wildcard in middle without separator should not be allowed",
		},
		{
			name:     "Multiple wildcards without proper separation",
			pattern:  "prefix*middle*suffix",
			expected: false,
			reason:   "Multiple wildcards without proper separation should not be allowed",
		},

		// Invalid patterns - Security risks
		{
			name:     "Regex-style wildcard",
			pattern:  ".*",
			expected: false,
			reason:   "Regex-style patterns should not be allowed",
		},
		{
			name:     "Hidden file pattern",
			pattern:  "..*",
			expected: false,
			reason:   "Hidden file patterns should not be allowed",
		},
		{
			name:     "Too broad file matching",
			pattern:  "*.*",
			expected: false,
			reason:   "Too broad file matching should not be allowed",
		},
		{
			name:     "Path traversal-like",
			pattern:  "*/*",
			expected: false,
			reason:   "Path traversal-like patterns should not be allowed",
		},
		{
			name:     "Windows path separator",
			pattern:  "*\\*",
			expected: false,
			reason:   "Windows path separators should not be allowed",
		},
		{
			name:     "Command injection semicolon",
			pattern:  "*;*",
			expected: false,
			reason:   "Command injection patterns should not be allowed",
		},
		{
			name:     "Pipe separator",
			pattern:  "*|*",
			expected: false,
			reason:   "Pipe separators should not be allowed",
		},
		{
			name:     "Command chaining ampersand",
			pattern:  "*&*",
			expected: false,
			reason:   "Command chaining patterns should not be allowed",
		},
		{
			name:     "Variable expansion",
			pattern:  "*$*",
			expected: false,
			reason:   "Variable expansion patterns should not be allowed",
		},
		{
			name:     "Command substitution",
			pattern:  "*`*",
			expected: false,
			reason:   "Command substitution patterns should not be allowed",
		},
		{
			name:     "Function call parentheses",
			pattern:  "*(*",
			expected: false,
			reason:   "Function call patterns should not be allowed",
		},
		{
			name:     "Closing parentheses",
			pattern:  "*)*",
			expected: false,
			reason:   "Function call patterns should not be allowed",
		},
		{
			name:     "Bracket expressions",
			pattern:  "*[*",
			expected: false,
			reason:   "Bracket expressions should not be allowed",
		},
		{
			name:     "Closing brackets",
			pattern:  "*]*",
			expected: false,
			reason:   "Bracket expressions should not be allowed",
		},
		{
			name:     "Brace expressions",
			pattern:  "*{*",
			expected: false,
			reason:   "Brace expressions should not be allowed",
		},
		{
			name:     "Closing braces",
			pattern:  "*}*",
			expected: false,
			reason:   "Brace expressions should not be allowed",
		},

		// Invalid patterns - Control characters
		{
			name:     "Control character",
			pattern:  "prefix*\x00suffix",
			expected: false,
			reason:   "Control characters should not be allowed",
		},
		{
			name:     "DEL character",
			pattern:  "prefix*\x7fsuffix",
			expected: false,
			reason:   "DEL character should not be allowed",
		},

		// Invalid patterns - Length limits
		{
			name:     "Excessively long pattern",
			pattern:  "extremely_long_pattern_" + string(make([]byte, 250)) + "*",
			expected: false,
			reason:   "Excessively long patterns should not be allowed",
		},

		// Valid patterns - Multiple wildcards with proper separation
		{
			name:     "Multiple wildcards with underscore separation",
			pattern:  "prefix_*_suffix_*",
			expected: true,
			reason:   "Multiple wildcards with proper separation should be valid",
		},
		{
			name:     "Multiple wildcards with hyphen separation",
			pattern:  "prefix-*-suffix-*",
			expected: true,
			reason:   "Multiple wildcards with hyphen separation should be valid",
		},

		// Invalid patterns - MCP pattern validation
		{
			name:     "Invalid MCP-style pattern with empty parts",
			pattern:  "prefix__*",
			expected: false,
			reason:   "MCP-style patterns with empty parts should not be valid",
		},
		{
			name:     "Double underscore not starting with mcp",
			pattern:  "invalid__pattern__*",
			expected: false,
			reason:   "Double underscore patterns not starting with mcp should validate parts",
		},

		// Edge cases
		{
			name:     "Just underscore and wildcard",
			pattern:  "_*",
			expected: true,
			reason:   "Underscore prefix should be valid",
		},
		{
			name:     "Just wildcard and underscore",
			pattern:  "*_",
			expected: true,
			reason:   "Underscore suffix should be valid",
		},
		{
			name:     "Number with wildcard",
			pattern:  "tool123_*",
			expected: true,
			reason:   "Numbers in prefix should be valid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.isValidWildcardPattern(tt.pattern)
			if result != tt.expected {
				t.Errorf("Pattern '%s': expected %v, got %v. Reason: %s",
					tt.pattern, tt.expected, result, tt.reason)
			}
		})
	}
}

func TestWildcardPatternInConfiguration(t *testing.T) {
	validator := NewConfigurationValidator(true)

	tests := []struct {
		name           string
		allowlistItems []string
		expectValid    bool
		expectError    string
	}{
		{
			name:           "Valid wildcard patterns in allowlist",
			allowlistItems: []string{"environment_*", "cu_*", "mcp__container-use__*"},
			expectValid:    true,
		},
		{
			name:           "Invalid double wildcard in allowlist",
			allowlistItems: []string{"environment_*", "invalid**pattern"},
			expectValid:    false,
			expectError:    "Invalid wildcard pattern",
		},
		{
			name:           "Invalid dangerous pattern in allowlist",
			allowlistItems: []string{"environment_*", "*.*"},
			expectValid:    false,
			expectError:    "Invalid wildcard pattern",
		},
		{
			name:           "Mixed valid and invalid patterns",
			allowlistItems: []string{"environment_*", "cu_*", "*;*"},
			expectValid:    false,
			expectError:    "Invalid wildcard pattern",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"test-server": {
							Command:   "test",
							Args:      []string{"stdio"},
							Allowlist: tt.allowlistItems,
							Timeout:   120,
							Enabled:   true,
						},
					},
				},
			}

			result := validator.ValidateConfiguration(config)

			if result.Valid != tt.expectValid {
				t.Errorf("Expected valid=%v, got valid=%v", tt.expectValid, result.Valid)
			}

			if !tt.expectValid && tt.expectError != "" {
				found := false
				for _, err := range result.Errors {
					if strings.Contains(err.Message, tt.expectError) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected error containing '%s', but got errors: %v", tt.expectError, result.Errors)
				}
			}
		})
	}
}

func TestWildcardPatternSecurity(t *testing.T) {
	validator := NewConfigurationValidator(true)

	// Test a comprehensive list of potentially dangerous patterns
	dangerousPatterns := []string{
		"../../../*",         // Path traversal
		"~/*",                // Home directory access
		"/etc/*",             // System directory access
		"/bin/*",             // Binary directory access
		"${*}",               // Variable expansion attempts
		"$(command)*",        // Command substitution attempts
		"`command`*",         // Backtick command execution
		"*; rm -rf /",        // Command injection
		"*| cat /etc/passwd", // Pipe to dangerous command
		"*&& malicious",      // Command chaining
		"<script>*",          // XSS-like patterns
		"javascript:*",       // JavaScript injection
		"data:*",             // Data URL patterns
		"file://*",           // File URL patterns
		"\\\\server\\*",      // UNC path patterns
	}

	for _, pattern := range dangerousPatterns {
		t.Run("Security_test_"+pattern, func(t *testing.T) {
			result := validator.isValidWildcardPattern(pattern)
			if result {
				t.Errorf("Dangerous pattern '%s' was incorrectly validated as safe", pattern)
			}
		})
	}
}

func TestWildcardPatternPerformance(t *testing.T) {
	validator := NewConfigurationValidator(true)

	// Test patterns of various lengths to ensure no exponential time complexity
	patterns := []string{
		"short_*",
		"medium_length_pattern_with_multiple_words_*",
		"very_long_pattern_with_many_underscores_and_words_that_goes_on_and_on_*",
	}

	for _, pattern := range patterns {
		t.Run("Performance_test_len_"+string(rune(len(pattern))), func(t *testing.T) {
			// This should complete quickly regardless of pattern length
			result := validator.isValidWildcardPattern(pattern)
			// All these patterns should be valid
			if !result {
				t.Errorf("Valid pattern '%s' was incorrectly rejected", pattern)
			}
		})
	}

	// Test the maximum allowed length (>256 should be rejected)
	maxLengthPattern := "prefix_" + string(make([]byte, 250)) + "*"
	if len(maxLengthPattern) <= 256 {
		t.Errorf("Test setup error: pattern length is %d, should be > 256", len(maxLengthPattern))
	}

	result := validator.isValidWildcardPattern(maxLengthPattern)
	if result {
		t.Error("Pattern longer than 256 characters should be rejected")
	}
}
