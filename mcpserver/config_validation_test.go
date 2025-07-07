package mcpserver

import (
	"strings"
	"testing"
)

func TestConfigValidation(t *testing.T) {
	validator := NewConfigurationValidator(true)

	tests := []struct {
		name        string
		config      *Configuration
		expectValid bool
		expectError string
	}{
		{
			name: "Valid basic configuration",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command:   "cu",
							Args:      []string{"stdio"},
							Allowlist: []string{"environment_*"},
							Timeout:   120,
							Enabled:   true,
						},
					},
				},
			},
			expectValid: true,
		},
		{
			name: "Invalid version format",
			config: &Configuration{
				Version: "1.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command:   "cu",
							Args:      []string{"stdio"},
							Allowlist: []string{"environment_*"},
							Timeout:   120,
							Enabled:   true,
						},
					},
				},
			},
			expectValid: false,
			expectError: "version must be in semver format",
		},
		{
			name: "Missing global configuration",
			config: &Configuration{
				Version: "1.0.0",
			},
			expectValid: false,
			expectError: "Global configuration is required",
		},
		{
			name: "Empty MCP server command",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command:   "",
							Args:      []string{"stdio"},
							Allowlist: []string{"environment_*"},
							Timeout:   120,
							Enabled:   true,
						},
					},
				},
			},
			expectValid: false,
			expectError: "Command is required",
		},
		{
			name: "Empty allowlist",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command:   "cu",
							Args:      []string{"stdio"},
							Allowlist: []string{},
							Timeout:   120,
							Enabled:   true,
						},
					},
				},
			},
			expectValid: false,
			expectError: "Allowlist is required and must contain at least one item",
		},
		{
			name: "Invalid timeout",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command:   "cu",
							Args:      []string{"stdio"},
							Allowlist: []string{"environment_*"},
							Timeout:   -1,
							Enabled:   true,
						},
					},
				},
			},
			expectValid: false,
			expectError: "Timeout must be positive",
		},
		{
			name: "Invalid server name",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"-invalid-name": {
							Command:   "cu",
							Args:      []string{"stdio"},
							Allowlist: []string{"environment_*"},
							Timeout:   120,
							Enabled:   true,
						},
					},
				},
			},
			expectValid: false,
			expectError: "Server name must start with alphanumeric",
		},
		{
			name: "Invalid UI theme",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command:   "cu",
							Args:      []string{"stdio"},
							Allowlist: []string{"environment_*"},
							Timeout:   120,
							Enabled:   true,
						},
					},
					UI: &UIPreferences{
						Theme:    "invalid-theme",
						Language: "en",
					},
				},
			},
			expectValid: false,
			expectError: "Invalid theme",
		},
		{
			name: "Invalid email format in users",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command:   "cu",
							Args:      []string{"stdio"},
							Allowlist: []string{"environment_*"},
							Timeout:   120,
							Enabled:   true,
						},
					},
				},
				Users: map[string]*UserAssignment{
					"user1": {
						Email: "invalid-email",
						Name:  "Test User",
						Roles: []string{"admin"},
					},
				},
			},
			expectValid: false,
			expectError: "Invalid email format",
		},
		{
			name: "Invalid role reference",
			config: &Configuration{
				Version: "1.0.0",
				Global: &GlobalConfiguration{
					MCPServers: map[string]*MCPServerConfig{
						"container-use": {
							Command:   "cu",
							Args:      []string{"stdio"},
							Allowlist: []string{"environment_*"},
							Timeout:   120,
							Enabled:   true,
						},
					},
				},
				Users: map[string]*UserAssignment{
					"user1": {
						Email: "user@example.com",
						Name:  "Test User",
						Roles: []string{"nonexistent-role"},
					},
				},
				Roles: map[string]*ConfigRole{
					"admin": {
						Name: "Administrator",
						Permissions: []Permission{
							{
								ID:       "test",
								Name:     "Test Permission",
								Resource: "test",
								Actions:  []string{"read"},
							},
						},
					},
				},
			},
			expectValid: false,
			expectError: "Referenced role 'nonexistent-role' does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.ValidateConfiguration(tt.config)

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

func TestJSONValidation(t *testing.T) {
	validator := NewConfigurationValidator(true)

	tests := []struct {
		name        string
		jsonData    string
		expectValid bool
		expectError string
	}{
		{
			name: "Valid JSON configuration",
			jsonData: `{
				"version": "1.0.0",
				"global": {
					"mcpServers": {
						"container-use": {
							"command": "cu",
							"args": ["stdio"],
							"allowlist": ["environment_*"],
							"timeout": 120,
							"enabled": true
						}
					}
				}
			}`,
			expectValid: true,
		},
		{
			name:        "Invalid JSON",
			jsonData:    `{"version": "1.0.0", "global": {`,
			expectValid: false,
			expectError: "Invalid JSON format",
		},
		{
			name: "Valid JSON but invalid configuration",
			jsonData: `{
				"version": "invalid-version",
				"global": {
					"mcpServers": {
						"container-use": {
							"command": "cu",
							"args": ["stdio"],
							"allowlist": ["environment_*"],
							"timeout": 120,
							"enabled": true
						}
					}
				}
			}`,
			expectValid: false,
			expectError: "version must be in semver format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validator.ValidateJSON([]byte(tt.jsonData))
			if err != nil {
				t.Fatalf("ValidateJSON returned error: %v", err)
			}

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

func TestValidationErrorCodes(t *testing.T) {
	validator := NewConfigurationValidator(true)

	config := &Configuration{
		Version: "invalid",
		Global: &GlobalConfiguration{
			MCPServers: map[string]*MCPServerConfig{
				"": {
					Command:   "",
					Args:      []string{},
					Allowlist: []string{},
					Timeout:   -1,
					Enabled:   true,
				},
			},
		},
	}

	result := validator.ValidateConfiguration(config)

	expectedErrorCodes := []string{
		"INVALID_VERSION",
		"INVALID_SERVER_NAME",
		"MISSING_COMMAND",
		"MISSING_ARGS",
		"EMPTY_ALLOWLIST",
		"INVALID_TIMEOUT",
	}

	for _, expectedCode := range expectedErrorCodes {
		found := false
		for _, err := range result.Errors {
			if err.Code == expectedCode {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected error code '%s' not found in validation result", expectedCode)
		}
	}
}

func TestValidationWarnings(t *testing.T) {
	validator := NewConfigurationValidator(true)

	config := &Configuration{
		Version: "1.0.0",
		Global: &GlobalConfiguration{
			MCPServers: map[string]*MCPServerConfig{
				"container-use": {
					Command:   "cu",
					Args:      []string{"stdio"},
					Allowlist: []string{"environment_*", "environment_*"}, // Duplicate
					Timeout:   7200,                                       // Very high timeout
					Enabled:   true,
				},
			},
		},
	}

	result := validator.ValidateConfiguration(config)

	if len(result.Warnings) == 0 {
		t.Error("Expected warnings but got none")
	}

	// Check for duplicate allowlist warning
	foundDuplicate := false
	foundHighTimeout := false
	for _, warning := range result.Warnings {
		if warning.Code == "DUPLICATE_ALLOWLIST_ITEM" {
			foundDuplicate = true
		}
		if warning.Code == "HIGH_TIMEOUT" {
			foundHighTimeout = true
		}
	}

	if !foundDuplicate {
		t.Error("Expected duplicate allowlist warning")
	}
	if !foundHighTimeout {
		t.Error("Expected high timeout warning")
	}
}

func TestCrossValidation(t *testing.T) {
	validator := NewConfigurationValidator(true)

	config := &Configuration{
		Version: "1.0.0",
		Global: &GlobalConfiguration{
			MCPServers: map[string]*MCPServerConfig{
				"container-use": {
					Command:   "cu",
					Args:      []string{"stdio"},
					Allowlist: []string{"environment_*"},
					Timeout:   120,
					Enabled:   true,
				},
			},
		},
		Users: map[string]*UserAssignment{
			"user1": {
				Email: "user@example.com",
				Name:  "Test User",
				Roles: []string{"admin", "nonexistent"},
			},
		},
		Roles: map[string]*ConfigRole{
			"admin": {
				Name: "Administrator",
				Permissions: []Permission{
					{
						ID:       "test",
						Name:     "Test Permission",
						Resource: "test",
						Actions:  []string{"read"},
					},
				},
			},
		},
		Teams: map[string]*Team{
			"team1": {
				Name:    "Test Team",
				Members: []string{"user1", "nonexistent-user"},
			},
		},
	}

	result := validator.ValidateConfiguration(config)

	if result.Valid {
		t.Error("Expected validation to fail due to cross-validation errors")
	}

	// Check for role reference error
	foundRoleError := false
	foundUserError := false
	for _, err := range result.Errors {
		if strings.Contains(err.Message, "Referenced role 'nonexistent' does not exist") {
			foundRoleError = true
		}
		if strings.Contains(err.Message, "Referenced user 'nonexistent-user' does not exist") {
			foundUserError = true
		}
	}

	if !foundRoleError {
		t.Error("Expected role reference error")
	}
	if !foundUserError {
		t.Error("Expected user reference error")
	}
}
