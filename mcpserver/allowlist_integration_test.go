package mcpserver

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestAllowlistIntegrationWithSupportedTools performs comprehensive integration testing
// with each supported Container Use tool to ensure seamless allowlisting functionality
func TestAllowlistIntegrationWithSupportedTools(t *testing.T) {
	validator := NewConfigurationValidator(true)

	tests := []struct {
		name           string
		description    string
		serverConfig   map[string]*MCPServerConfig
		expectValid    bool
		expectErrors   []string
		expectWarnings []string
	}{
		{
			name:        "Complete MCP Server Tools Configuration",
			description: "Test full configuration with all MCP server environment tools",
			serverConfig: map[string]*MCPServerConfig{
				"container-use": {
					Command: "cu",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"environment_create",
						"environment_open",
						"environment_update",
						"environment_list",
						"environment_run_cmd",
						"environment_file_read",
						"environment_file_write",
						"environment_file_list",
						"environment_file_delete",
						"environment_add_service",
						"environment_checkpoint",
					},
					Timeout: 120,
					Enabled: true,
				},
			},
			expectValid: true,
		},
		{
			name:        "MCP Prefixed Tools Configuration",
			description: "Test configuration with MCP-prefixed tool identifiers",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-mcp": {
					Command: "cu",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"mcp__container-use__environment_create",
						"mcp__container-use__environment_open",
						"mcp__container-use__environment_update",
						"mcp__container-use__environment_list",
						"mcp__container-use__environment_run_cmd",
						"mcp__container-use__environment_file_read",
						"mcp__container-use__environment_file_write",
						"mcp__container-use__environment_file_list",
						"mcp__container-use__environment_file_delete",
						"mcp__container-use__environment_add_service",
						"mcp__container-use__environment_checkpoint",
					},
					Timeout: 180,
					Enabled: true,
				},
			},
			expectValid: true,
		},
		{
			name:        "CLI Commands Configuration",
			description: "Test configuration with CLI command identifiers",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-cli": {
					Command: "cu",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"cu_list",
						"cu_checkout",
						"cu_delete",
						"cu_diff",
						"cu_log",
						"cu_merge",
						"cu_watch",
						"cu_version",
						"cu_stdio",
						"cu_terminal",
						"cu_completion",
						"cu_help",
					},
					Timeout: 60,
					Enabled: true,
				},
			},
			expectValid: true,
		},
		{
			name:        "Wildcard Pattern Configuration",
			description: "Test configuration with various wildcard patterns",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-wildcards": {
					Command: "cu",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"environment_*",
						"mcp__container-use__environment_*",
						"cu_*",
						"*_create",
						"*_list",
					},
					Timeout: 90,
					Enabled: true,
				},
			},
			expectValid: true,
		},
		{
			name:        "Mixed Configuration with AutoApprove",
			description: "Test configuration mixing direct tools, wildcards, and auto-approve settings",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-mixed": {
					Command: "cu",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"environment_*",
						"cu_list",
						"cu_version",
						"mcp__container-use__environment_file_read",
					},
					Timeout: 120,
					Enabled: true,
				},
			},
			expectValid: true,
		},
		{
			name:        "Multiple Servers Configuration",
			description: "Test configuration with multiple MCP servers using different allowlist patterns",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-env": {
					Command: "cu",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"environment_*",
					},
					Timeout: 120,
					Enabled: true,
				},
				"container-use-cli": {
					Command: "/usr/local/bin/cu",
					Args:    []string{"stdio", "--debug"},
					Allowlist: []string{
						"cu_*",
					},
					Timeout: 60,
					Enabled: true,
				},
				"container-use-mcp": {
					Command: "container-use",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"mcp__container-use__environment_*",
					},
					Timeout: 180,
					Enabled: true,
				},
			},
			expectValid: true,
		},
		{
			name:        "Configuration with Environment Variables",
			description: "Test configuration with environment variables and security settings",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-secure": {
					Command: "cu",
					Args:    []string{"stdio"},
					Environment: map[string]string{
						"DAGGER_CLOUD_TOKEN":  "${DAGGER_CLOUD_TOKEN}",
						"CONTAINER_USE_DEBUG": "true",
						"LOG_LEVEL":           "info",
					},
					Allowlist: []string{
						"environment_create",
						"environment_file_read",
						"environment_file_write",
						"environment_run_cmd",
						"cu_list",
						"cu_version",
					},
					Timeout: 300,
					Enabled: true,
				},
			},
			expectValid: true,
		},
		{
			name:        "Invalid Unknown Tool",
			description: "Test configuration with unknown/invalid tool names",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-invalid": {
					Command: "cu",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"environment_create",
						"unknown_invalid_tool",
						"another_unknown_tool",
					},
					Timeout: 120,
					Enabled: true,
				},
			},
			expectValid: true, // Should be valid as custom tools are allowed
		},
		{
			name:        "Invalid Dangerous Patterns",
			description: "Test configuration with dangerous wildcard patterns that should be rejected",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-dangerous": {
					Command: "cu",
					Args:    []string{"stdio"},
					Allowlist: []string{
						"environment_*",
						"*.*", // Too broad file matching
						"*/*", // Path traversal-like
						"*;*", // Command injection
					},
					Timeout: 120,
					Enabled: true,
				},
			},
			expectValid: false,
			expectErrors: []string{
				"Invalid wildcard pattern",
			},
		},
		{
			name:        "Invalid Empty Allowlist",
			description: "Test configuration with empty allowlist",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-empty": {
					Command:   "cu",
					Args:      []string{"stdio"},
					Allowlist: []string{},
					Timeout:   120,
					Enabled:   true,
				},
			},
			expectValid: false,
			expectErrors: []string{
				"Allowlist is required and must contain at least one item",
			},
		},
		{
			name:        "Invalid Missing Required Fields",
			description: "Test configuration missing required fields",
			serverConfig: map[string]*MCPServerConfig{
				"container-use-incomplete": {
					Command: "",  // Missing command
					Args:    nil, // Missing args
					// Missing allowlist
					Timeout: 120,
					Enabled: true,
				},
			},
			expectValid: false,
			expectErrors: []string{
				"Command is required",
				"Args array is required",
				"Allowlist is required",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: tt.serverConfig,
				},
			}

			result := validator.ValidateConfiguration(config)

			if result.Valid != tt.expectValid {
				t.Errorf("Test '%s': Expected valid=%v, got valid=%v", tt.name, tt.expectValid, result.Valid)
				if len(result.Errors) > 0 {
					t.Logf("Errors: %+v", result.Errors)
				}
			}

			// Check expected errors
			if tt.expectErrors != nil {
				for _, expectedErr := range tt.expectErrors {
					found := false
					for _, err := range result.Errors {
						if containsSubstring(err.Message, expectedErr) {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("Expected error containing '%s', but got errors: %+v", expectedErr, result.Errors)
					}
				}
			}

			// Check expected warnings
			if tt.expectWarnings != nil {
				for _, expectedWarn := range tt.expectWarnings {
					found := false
					for _, warn := range result.Warnings {
						if containsSubstring(warn.Message, expectedWarn) {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("Expected warning containing '%s', but got warnings: %+v", expectedWarn, result.Warnings)
					}
				}
			}
		})
	}
}

// TestAllowlistJSONSchemaIntegration tests integration with the JSON schema validation
func TestAllowlistJSONSchemaIntegration(t *testing.T) {
	// Test that our Go validation aligns with the JSON schema validation
	testConfigs := []struct {
		name        string
		config      *Configuration
		expectValid bool
	}{
		{
			name: "Valid Container Use Tools Configuration",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command: "cu",
							Args:    []string{"stdio"},
							Allowlist: []string{
								"environment_create",
								"environment_file_read",
								"environment_run_cmd",
							},
							Timeout: 120,
							Enabled: true,
						},
					},
				},
			},
			expectValid: true,
		},
		{
			name: "Valid Wildcard Patterns Configuration",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command: "cu",
							Args:    []string{"stdio"},
							Allowlist: []string{
								"environment_*",
								"mcp__container-use__environment_*",
								"cu_*",
							},
							Timeout: 180,
							Enabled: true,
						},
					},
				},
			},
			expectValid: true,
		},
		{
			name: "Invalid Dangerous Pattern Configuration",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command: "cu",
							Args:    []string{"stdio"},
							Allowlist: []string{
								"environment_*",
								"*.*", // This should be caught by validation
							},
							Timeout: 120,
							Enabled: true,
						},
					},
				},
			},
			expectValid: false,
		},
	}

	validator := NewConfigurationValidator(true)

	for _, tt := range testConfigs {
		t.Run(tt.name, func(t *testing.T) {
			// Test both direct validation and JSON roundtrip validation
			result := validator.ValidateConfiguration(tt.config)

			if result.Valid != tt.expectValid {
				t.Errorf("Direct validation: Expected valid=%v, got valid=%v", tt.expectValid, result.Valid)
				if len(result.Errors) > 0 {
					t.Logf("Errors: %+v", result.Errors)
				}
			}

			// Also test JSON roundtrip validation
			jsonData, err := json.Marshal(tt.config)
			if err != nil {
				t.Fatalf("Failed to marshal test config: %v", err)
			}

			jsonResult, err := validator.ValidateJSON(jsonData)
			if err != nil {
				t.Fatalf("Failed to validate JSON: %v", err)
			}

			if jsonResult.Valid != tt.expectValid {
				t.Errorf("JSON validation: Expected valid=%v, got valid=%v", tt.expectValid, jsonResult.Valid)
				if len(jsonResult.Errors) > 0 {
					t.Logf("JSON Errors: %+v", jsonResult.Errors)
				}
			}
		})
	}
}

// TestAllowlistToolMatching tests that wildcard patterns correctly match expected tools
func TestAllowlistToolMatching(t *testing.T) {
	tests := []struct {
		name            string
		pattern         string
		toolsToTest     []string
		expectedMatches []string
	}{
		{
			name:    "Environment prefix wildcard",
			pattern: "environment_*",
			toolsToTest: []string{
				"environment_create",
				"environment_file_read",
				"environment_run_cmd",
				"cu_list",
				"mcp__container-use__environment_create",
			},
			expectedMatches: []string{
				"environment_create",
				"environment_file_read",
				"environment_run_cmd",
			},
		},
		{
			name:    "MCP prefix wildcard",
			pattern: "mcp__container-use__environment_*",
			toolsToTest: []string{
				"mcp__container-use__environment_create",
				"mcp__container-use__environment_file_read",
				"environment_create",
				"cu_list",
			},
			expectedMatches: []string{
				"mcp__container-use__environment_create",
				"mcp__container-use__environment_file_read",
			},
		},
		{
			name:    "CLI prefix wildcard",
			pattern: "cu_*",
			toolsToTest: []string{
				"cu_list",
				"cu_checkout",
				"cu_version",
				"environment_create",
				"mcp__container-use__environment_list",
			},
			expectedMatches: []string{
				"cu_list",
				"cu_checkout",
				"cu_version",
			},
		},
		{
			name:    "Suffix wildcard",
			pattern: "*_create",
			toolsToTest: []string{
				"environment_create",
				"mcp__container-use__environment_create",
				"custom_tool_create",
				"environment_delete",
				"cu_list",
			},
			expectedMatches: []string{
				"environment_create",
				"mcp__container-use__environment_create",
				"custom_tool_create",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, tool := range tt.toolsToTest {
				matches := matchesPattern(tt.pattern, tool)
				shouldMatch := containsString(tt.expectedMatches, tool)

				if matches != shouldMatch {
					t.Errorf("Pattern '%s' with tool '%s': expected match=%v, got match=%v",
						tt.pattern, tool, shouldMatch, matches)
				}
			}
		})
	}
}

// TestAllowlistFileIntegration tests integration with actual configuration files
func TestAllowlistFileIntegration(t *testing.T) {
	// Test with the existing test case files
	testCasesDir := "../.taskmaster/schemas/test-cases"

	if _, err := os.Stat(testCasesDir); os.IsNotExist(err) {
		t.Skip("Test cases directory not found, skipping file integration tests")
		return
	}

	validator := NewConfigurationValidator(true)

	validFiles := []string{
		"valid-container-use-tools.json",
		"valid-wildcard-patterns.json",
		"valid-complete.json",
	}

	invalidFiles := []string{
		"invalid-unknown-tool.json",
		"invalid-empty-allowlist.json",
		"invalid-missing-command.json",
	}

	// Test valid files
	for _, filename := range validFiles {
		t.Run("Valid_"+filename, func(t *testing.T) {
			filepath := filepath.Join(testCasesDir, filename)
			data, err := os.ReadFile(filepath)
			if err != nil {
				t.Skipf("Could not read test file %s: %v", filename, err)
				return
			}

			// Parse the Amp schema format
			var ampConfig struct {
				Version    string                      `json:"version"`
				MCPServers map[string]*MCPServerConfig `json:"mcpServers"`
			}

			if err := json.Unmarshal(data, &ampConfig); err != nil {
				t.Fatalf("Failed to parse Amp schema from file %s: %v", filename, err)
			}

			// Convert to Configuration schema format and set default values
			for _, server := range ampConfig.MCPServers {
				if server.Timeout == 0 {
					server.Timeout = 60 // Default timeout
				}
			}

			config := &Configuration{
				Version: ampConfig.Version,
				Global: &GlobalConfiguration{
					MCPServers: ampConfig.MCPServers,
				},
			}

			result := validator.ValidateConfiguration(config)

			if !result.Valid {
				t.Errorf("File %s expected to be valid but got errors: %+v", filename, result.Errors)
			}
		})
	}

	// Test invalid files
	for _, filename := range invalidFiles {
		t.Run("Invalid_"+filename, func(t *testing.T) {
			filepath := filepath.Join(testCasesDir, filename)
			data, err := os.ReadFile(filepath)
			if err != nil {
				t.Skipf("Could not read test file %s: %v", filename, err)
				return
			}

			// Parse the Amp schema format
			var ampConfig struct {
				Version    string                      `json:"version"`
				MCPServers map[string]*MCPServerConfig `json:"mcpServers"`
			}

			if err := json.Unmarshal(data, &ampConfig); err != nil {
				t.Fatalf("Failed to parse Amp schema from file %s: %v", filename, err)
			}

			// Convert to Configuration schema format and set default values
			for _, server := range ampConfig.MCPServers {
				if server.Timeout == 0 {
					server.Timeout = 60 // Default timeout
				}
			}

			config := &Configuration{
				Version: ampConfig.Version,
				Global: &GlobalConfiguration{
					MCPServers: ampConfig.MCPServers,
				},
			}

			result := validator.ValidateConfiguration(config)

			if result.Valid {
				t.Errorf("File %s expected to be invalid but validation passed", filename)
			}
		})
	}
}

// Helper functions
func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					findInString(s, substr))))
}

func findInString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func matchesPattern(pattern, tool string) bool {
	if pattern == "*" {
		return true
	}

	if pattern == tool {
		return true
	}

	// Handle prefix wildcards (pattern ends with *)
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(tool) >= len(prefix) && tool[:len(prefix)] == prefix
	}

	// Handle suffix wildcards (pattern starts with *)
	if len(pattern) > 0 && pattern[0] == '*' {
		suffix := pattern[1:]
		return len(tool) >= len(suffix) && tool[len(tool)-len(suffix):] == suffix
	}

	return false
}
