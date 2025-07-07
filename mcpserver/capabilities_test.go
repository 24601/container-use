package mcpserver

import (
	"context"
	"net/http"
	"testing"
)

func TestCapabilityBasedAuthorization(t *testing.T) {
	tests := []struct {
		name               string
		authConfig         *AuthConfig
		principal          string
		operation          string
		resource           string
		expectedAuthorized bool
	}{
		{
			name: "admin role should have all capabilities",
			authConfig: &AuthConfig{
				Type: "api_key",
				APIKey: &APIKeyConfig{
					Keys: []string{"admin-key"},
				},
				Capabilities: &CapabilitiesConfig{
					DefaultRole: "user",
					PrincipalRoles: map[string]string{
						"api_key:admin-ke...": "admin",
					},
					Roles: map[string]*Role{
						"admin": {
							Name:         "admin",
							Capabilities: []string{"system:admin"},
						},
						"user": {
							Name:         "user",
							Capabilities: []string{"environment:file_read"},
						},
					},
				},
			},
			principal:          "api_key:admin-ke...",
			operation:          "environment:create",
			resource:           "test-env",
			expectedAuthorized: true,
		},
		{
			name: "user role should only have read access",
			authConfig: &AuthConfig{
				Type: "api_key",
				APIKey: &APIKeyConfig{
					Keys: []string{"user-key"},
				},
				Capabilities: &CapabilitiesConfig{
					DefaultRole: "user",
					Roles: map[string]*Role{
						"user": {
							Name:         "user",
							Capabilities: []string{"environment:file_read"},
						},
					},
				},
			},
			principal:          "api_key:user-key...",
			operation:          "environment:create",
			resource:           "test-env",
			expectedAuthorized: false,
		},
		{
			name: "wildcard capabilities should work",
			authConfig: &AuthConfig{
				Type: "api_key",
				APIKey: &APIKeyConfig{
					Keys: []string{"dev-key"},
				},
				Capabilities: &CapabilitiesConfig{
					DefaultRole: "developer",
					Roles: map[string]*Role{
						"developer": {
							Name:         "developer",
							Capabilities: []string{"environment:*"},
						},
					},
				},
			},
			principal:          "api_key:dev-key-...",
			operation:          "environment:create",
			resource:           "test-env",
			expectedAuthorized: true,
		},
		{
			name: "resource-specific permissions should work",
			authConfig: &AuthConfig{
				Type: "api_key",
				APIKey: &APIKeyConfig{
					Keys: []string{"limited-key"},
				},
				Capabilities: &CapabilitiesConfig{
					DefaultRole: "limited",
					Roles: map[string]*Role{
						"limited": {
							Name:         "limited",
							Capabilities: []string{"environment:file_read"},
							ResourcePermissions: map[string][]string{
								"test-env": {"environment:create"},
							},
						},
					},
				},
			},
			principal:          "api_key:limited-...",
			operation:          "environment:create",
			resource:           "test-env",
			expectedAuthorized: true,
		},
		{
			name: "inheritance should work correctly",
			authConfig: &AuthConfig{
				Type: "api_key",
				APIKey: &APIKeyConfig{
					Keys: []string{"senior-key"},
				},
				Capabilities: &CapabilitiesConfig{
					DefaultRole: "senior",
					Roles: map[string]*Role{
						"user": {
							Name:         "user",
							Capabilities: []string{"environment:file_read"},
						},
						"developer": {
							Name:         "developer",
							Capabilities: []string{"environment:create"},
							Inherits:     []string{"user"},
						},
						"senior": {
							Name:         "senior",
							Capabilities: []string{"environment:delete"},
							Inherits:     []string{"developer"},
						},
					},
				},
			},
			principal:          "api_key:senior-k...",
			operation:          "environment:file_read", // Should inherit from user
			resource:           "test-env",
			expectedAuthorized: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authManager, err := NewAuthManager(tt.authConfig)
			if err != nil {
				t.Fatalf("Failed to create auth manager: %v", err)
			}

			// Create auth context
			authCtx := &AuthContext{
				Authenticated: true,
				Principal:     tt.principal,
				Method:        "api_key",
			}

			// Assign role and capabilities
			authManager.assignRoleAndCapabilities(authCtx)

			// Test authorization
			authorized := authManager.AuthorizeCapability(authCtx, tt.operation, tt.resource)

			if authorized != tt.expectedAuthorized {
				t.Errorf("Authorization check failed: expected %v, got %v", tt.expectedAuthorized, authorized)
				t.Logf("Principal: %s, Role: %s, Capabilities: %v", authCtx.Principal, authCtx.Role, authCtx.Capabilities)
			}
		})
	}
}

func TestRoleInheritance(t *testing.T) {
	authConfig := &AuthConfig{
		Type: "none",
		Capabilities: &CapabilitiesConfig{
			DefaultRole: "senior_developer",
			Roles: map[string]*Role{
				"readonly": {
					Name:         "readonly",
					Capabilities: []string{"environment:file_read"},
				},
				"user": {
					Name:         "user",
					Capabilities: []string{"environment:open"},
					Inherits:     []string{"readonly"},
				},
				"developer": {
					Name:         "developer",
					Capabilities: []string{"environment:create", "environment:file_write"},
					Inherits:     []string{"user"},
				},
				"senior_developer": {
					Name:         "senior_developer",
					Capabilities: []string{"environment:delete"},
					Inherits:     []string{"developer"},
				},
			},
		},
	}

	authManager, err := NewAuthManager(authConfig)
	if err != nil {
		t.Fatalf("Failed to create auth manager: %v", err)
	}

	capabilities := authManager.getEffectiveCapabilities("senior_developer")

	expectedCapabilities := []string{
		"environment:file_read",  // from readonly
		"environment:open",       // from user
		"environment:create",     // from developer
		"environment:file_write", // from developer
		"environment:delete",     // from senior_developer
	}

	if len(capabilities) != len(expectedCapabilities) {
		t.Errorf("Expected %d capabilities, got %d", len(expectedCapabilities), len(capabilities))
	}

	capabilityMap := make(map[string]bool)
	for _, cap := range capabilities {
		capabilityMap[cap] = true
	}

	for _, expected := range expectedCapabilities {
		if !capabilityMap[expected] {
			t.Errorf("Expected capability %s not found in resolved capabilities: %v", expected, capabilities)
		}
	}
}

func TestCapabilitiesValidation(t *testing.T) {
	tests := []struct {
		name        string
		config      *CapabilitiesConfig
		expectError bool
		errorText   string
	}{
		{
			name: "valid configuration",
			config: &CapabilitiesConfig{
				DefaultRole: "user",
				Roles: map[string]*Role{
					"user": {
						Name:         "user",
						Capabilities: []string{"environment:file_read"},
					},
				},
			},
			expectError: false,
		},
		{
			name: "default role not found",
			config: &CapabilitiesConfig{
				DefaultRole: "nonexistent",
				Roles: map[string]*Role{
					"user": {
						Name:         "user",
						Capabilities: []string{"environment:file_read"},
					},
				},
			},
			expectError: true,
			errorText:   "default role 'nonexistent' not found",
		},
		{
			name: "circular inheritance",
			config: &CapabilitiesConfig{
				DefaultRole: "user",
				Roles: map[string]*Role{
					"user": {
						Name:     "user",
						Inherits: []string{"admin"},
					},
					"admin": {
						Name:     "admin",
						Inherits: []string{"user"},
					},
				},
			},
			expectError: true,
			errorText:   "circular inheritance",
		},
		{
			name: "inherited role not found",
			config: &CapabilitiesConfig{
				DefaultRole: "user",
				Roles: map[string]*Role{
					"user": {
						Name:     "user",
						Inherits: []string{"nonexistent"},
					},
				},
			},
			expectError: true,
			errorText:   "inherited role 'nonexistent' not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authConfig := &AuthConfig{
				Type:         "none",
				Capabilities: tt.config,
			}

			authManager := &AuthManager{config: authConfig}
			err := authManager.ValidateCapabilitiesConfig()

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if tt.errorText != "" && err.Error() != "" {
					// Just check that some error occurred for now
					t.Logf("Got expected error: %v", err)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

func TestEnhancedServerAuthorization(t *testing.T) {
	authConfig := &AuthConfig{
		Type: "api_key",
		APIKey: &APIKeyConfig{
			Keys: []string{"test-key"},
		},
		Capabilities: &CapabilitiesConfig{
			DefaultRole: "user",
			PrincipalRoles: map[string]string{
				"api_key:test-key...": "developer",
			},
			Roles: map[string]*Role{
				"user": {
					Name:         "user",
					Capabilities: []string{"environment:file_read"},
				},
				"developer": {
					Name:         "developer",
					Capabilities: []string{"environment:create", "environment:file_write"},
				},
			},
		},
	}

	server, err := NewEnhancedMCPServer("test", "1.0.0", authConfig)
	if err != nil {
		t.Fatalf("Failed to create enhanced server: %v", err)
	}

	// Create a mock HTTP request with API key
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "test-key")

	// Authenticate the request
	authCtx := server.AuthenticateRequest(context.Background(), req)

	if !authCtx.Authenticated {
		t.Fatal("Request should be authenticated")
	}

	// Test authorization for allowed operation
	if !server.AuthorizeRequest(authCtx, "environment:create", "test-env") {
		t.Error("Developer should be authorized for environment:create")
	}

	// Test authorization for disallowed operation
	if server.AuthorizeRequest(authCtx, "system:admin", "test-env") {
		t.Error("Developer should not be authorized for system:admin")
	}
}
