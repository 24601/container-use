package mcpserver

import (
	"context"
	"net/http"
	"os"
	"testing"
)

func TestNewAuthManager(t *testing.T) {
	tests := []struct {
		name    string
		config  *AuthConfig
		wantErr bool
	}{
		{
			name:    "nil config should create no-auth manager",
			config:  nil,
			wantErr: false,
		},
		{
			name: "none auth config",
			config: &AuthConfig{
				Type:        "none",
				Environment: "development",
			},
			wantErr: false,
		},
		{
			name: "api_key auth config with keys",
			config: &AuthConfig{
				Type:        "api_key",
				Environment: "development",
				APIKey: &APIKeyConfig{
					Keys:   []string{"test-key-123"},
					Header: "X-API-Key",
				},
			},
			wantErr: false,
		},
		{
			name: "api_key auth config with env var",
			config: &AuthConfig{
				Type:        "api_key",
				Environment: "development",
				APIKey: &APIKeyConfig{
					EnvVar: "TEST_API_KEYS",
					Header: "X-API-Key",
				},
			},
			wantErr: false,
		},
		{
			name: "oauth2 auth config",
			config: &AuthConfig{
				Type:        "oauth2",
				Environment: "production",
				OAuth2: &OAuth2Config{
					ClientID:     "test-client-id",
					ClientSecret: "test-client-secret",
					AuthURL:      "https://auth.example.com/oauth2/authorize",
					TokenURL:     "https://auth.example.com/oauth2/token",
					RedirectURL:  "https://app.example.com/callback",
					Scopes:       []string{"read", "write"},
				},
			},
			wantErr: false,
		},
		{
			name: "mutual_tls auth config",
			config: &AuthConfig{
				Type:        "mutual_tls",
				Environment: "production",
				MutualTLS: &MutualTLSConfig{
					CACertPath:         "/etc/ssl/certs/ca.pem",
					ServerCertPath:     "/etc/ssl/certs/server.pem",
					ServerKeyPath:      "/etc/ssl/private/server.key",
					ClientCertRequired: true,
					AllowedCNs:         []string{"client1.example.com"},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid auth type",
			config: &AuthConfig{
				Type:        "invalid",
				Environment: "development",
			},
			wantErr: true,
		},
		{
			name: "api_key config without keys or env_var",
			config: &AuthConfig{
				Type:        "api_key",
				Environment: "development",
				APIKey:      &APIKeyConfig{},
			},
			wantErr: true,
		},
		{
			name: "oauth2 config missing client_id",
			config: &AuthConfig{
				Type:        "oauth2",
				Environment: "production",
				OAuth2: &OAuth2Config{
					ClientSecret: "test-client-secret",
				},
			},
			wantErr: true,
		},
		{
			name: "mutual_tls config missing ca_cert_path",
			config: &AuthConfig{
				Type:        "mutual_tls",
				Environment: "production",
				MutualTLS:   &MutualTLSConfig{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager, err := NewAuthManager(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAuthManager() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && manager == nil {
				t.Errorf("NewAuthManager() returned nil manager")
			}
		})
	}
}

func TestAuthManager_AuthenticateRequest_None(t *testing.T) {
	manager, err := NewAuthManager(&AuthConfig{
		Type:        "none",
		Environment: "development",
	})
	if err != nil {
		t.Fatalf("Failed to create auth manager: %v", err)
	}

	req, _ := http.NewRequest("GET", "/test", nil)
	authCtx := manager.AuthenticateRequest(context.Background(), req)

	if !authCtx.Authenticated {
		t.Errorf("Expected authenticated=true for 'none' auth type")
	}
	if authCtx.Principal != "anonymous" {
		t.Errorf("Expected principal='anonymous', got %s", authCtx.Principal)
	}
	if authCtx.Method != "none" {
		t.Errorf("Expected method='none', got %s", authCtx.Method)
	}
}

func TestAuthManager_AuthenticateRequest_APIKey(t *testing.T) {
	// Test with configured keys
	manager, err := NewAuthManager(&AuthConfig{
		Type:        "api_key",
		Environment: "development",
		APIKey: &APIKeyConfig{
			Keys:   []string{"valid-key-123", "another-valid-key"},
			Header: "X-API-Key",
		},
	})
	if err != nil {
		t.Fatalf("Failed to create auth manager: %v", err)
	}

	tests := []struct {
		name           string
		apiKey         string
		authenticated  bool
		principalCheck func(string) bool
	}{
		{
			name:          "valid API key",
			apiKey:        "valid-key-123",
			authenticated: true,
			principalCheck: func(p string) bool {
				return len(p) > 0 && p != "anonymous"
			},
		},
		{
			name:          "another valid API key",
			apiKey:        "another-valid-key",
			authenticated: true,
			principalCheck: func(p string) bool {
				return len(p) > 0 && p != "anonymous"
			},
		},
		{
			name:          "invalid API key",
			apiKey:        "invalid-key",
			authenticated: false,
			principalCheck: func(p string) bool {
				return p == ""
			},
		},
		{
			name:          "empty API key",
			apiKey:        "",
			authenticated: false,
			principalCheck: func(p string) bool {
				return p == ""
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/test", nil)
			if tt.apiKey != "" {
				req.Header.Set("X-API-Key", tt.apiKey)
			}

			authCtx := manager.AuthenticateRequest(context.Background(), req)

			if authCtx.Authenticated != tt.authenticated {
				t.Errorf("Expected authenticated=%v, got %v", tt.authenticated, authCtx.Authenticated)
			}
			if authCtx.Method != "api_key" {
				t.Errorf("Expected method='api_key', got %s", authCtx.Method)
			}
			if !tt.principalCheck(authCtx.Principal) {
				t.Errorf("Principal check failed for %s", authCtx.Principal)
			}
		})
	}
}

func TestAuthManager_AuthenticateRequest_APIKey_EnvVar(t *testing.T) {
	// Set environment variable for testing
	os.Setenv("TEST_API_KEYS", "env-key-1,env-key-2,env-key-3")
	defer os.Unsetenv("TEST_API_KEYS")

	manager, err := NewAuthManager(&AuthConfig{
		Type:        "api_key",
		Environment: "development",
		APIKey: &APIKeyConfig{
			EnvVar: "TEST_API_KEYS",
			Header: "Authorization",
		},
	})
	if err != nil {
		t.Fatalf("Failed to create auth manager: %v", err)
	}

	tests := []struct {
		name          string
		apiKey        string
		authenticated bool
	}{
		{
			name:          "valid env key 1",
			apiKey:        "env-key-1",
			authenticated: true,
		},
		{
			name:          "valid env key 2",
			apiKey:        "env-key-2",
			authenticated: true,
		},
		{
			name:          "valid env key 3",
			apiKey:        "env-key-3",
			authenticated: true,
		},
		{
			name:          "invalid env key",
			apiKey:        "invalid-env-key",
			authenticated: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/test", nil)
			req.Header.Set("Authorization", tt.apiKey)

			authCtx := manager.AuthenticateRequest(context.Background(), req)

			if authCtx.Authenticated != tt.authenticated {
				t.Errorf("Expected authenticated=%v, got %v", tt.authenticated, authCtx.Authenticated)
			}
		})
	}
}

func TestAuthManager_AuthenticateRequest_OAuth2(t *testing.T) {
	manager, err := NewAuthManager(&AuthConfig{
		Type:        "oauth2",
		Environment: "production",
		OAuth2: &OAuth2Config{
			ClientID:     "test-client-id",
			ClientSecret: "test-client-secret",
			AuthURL:      "https://auth.example.com/oauth2/authorize",
			TokenURL:     "https://auth.example.com/oauth2/token",
		},
	})
	if err != nil {
		t.Fatalf("Failed to create auth manager: %v", err)
	}

	tests := []struct {
		name          string
		authHeader    string
		authenticated bool
	}{
		{
			name:          "valid bearer token",
			authHeader:    "Bearer valid-token-12345678901234567890",
			authenticated: true, // simplified validation will pass
		},
		{
			name:          "short bearer token",
			authHeader:    "Bearer short",
			authenticated: false, // simplified validation will fail
		},
		{
			name:          "invalid auth header format",
			authHeader:    "Invalid token",
			authenticated: false,
		},
		{
			name:          "empty auth header",
			authHeader:    "",
			authenticated: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			authCtx := manager.AuthenticateRequest(context.Background(), req)

			if authCtx.Authenticated != tt.authenticated {
				t.Errorf("Expected authenticated=%v, got %v", tt.authenticated, authCtx.Authenticated)
			}
			if authCtx.Method != "oauth2" {
				t.Errorf("Expected method='oauth2', got %s", authCtx.Method)
			}
		})
	}
}

func TestLoadAuthConfig(t *testing.T) {
	// Test loading non-existent config
	config, err := LoadAuthConfig("")
	if err != nil {
		t.Errorf("LoadAuthConfig(\"\") should not return error: %v", err)
	}
	if config.Type != "none" {
		t.Errorf("Expected default config type 'none', got %s", config.Type)
	}

	// Test loading non-existent file
	_, err = LoadAuthConfig("/non/existent/file.json")
	if err == nil {
		t.Errorf("LoadAuthConfig() should return error for non-existent file")
	}
}

func TestEnhancedMCPServer_WithAuth(t *testing.T) {
	authConfig := &AuthConfig{
		Type:        "api_key",
		Environment: "development",
		APIKey: &APIKeyConfig{
			Keys:   []string{"test-key-123"},
			Header: "X-API-Key",
		},
	}

	server, err := NewEnhancedMCPServer("test-server", "1.0.0", authConfig)
	if err != nil {
		t.Fatalf("Failed to create enhanced MCP server: %v", err)
	}

	if server.GetAuthManager() == nil {
		t.Errorf("Expected auth manager to be initialized")
	}

	// Test authentication
	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-API-Key", "test-key-123")

	authCtx := server.AuthenticateRequest(context.Background(), req)
	if !authCtx.Authenticated {
		t.Errorf("Expected authentication to succeed")
	}

	// Test authorization
	authorized := server.AuthorizeRequest(authCtx, "tool_call", "environment_create")
	if !authorized {
		t.Errorf("Expected authorization to succeed for authenticated request")
	}

	// Test authorization for unauthenticated request
	unauthCtx := &AuthContext{Authenticated: false}
	authorized = server.AuthorizeRequest(unauthCtx, "tool_call", "environment_create")
	if authorized {
		t.Errorf("Expected authorization to fail for unauthenticated request")
	}
}

func TestEnhancedMCPServer_ValidateAuthenticationForEnvironment(t *testing.T) {
	tests := []struct {
		name        string
		authConfig  *AuthConfig
		environment string
		wantErr     bool
	}{
		{
			name: "no auth in development",
			authConfig: &AuthConfig{
				Type:        "none",
				Environment: "development",
			},
			environment: "development",
			wantErr:     false,
		},
		{
			name: "no auth in production",
			authConfig: &AuthConfig{
				Type:        "none",
				Environment: "production",
			},
			environment: "production",
			wantErr:     true,
		},
		{
			name: "api key in production",
			authConfig: &AuthConfig{
				Type:        "api_key",
				Environment: "production",
				APIKey: &APIKeyConfig{
					Keys: []string{"test-key"},
				},
			},
			environment: "production",
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, err := NewEnhancedMCPServer("test-server", "1.0.0", tt.authConfig)
			if err != nil {
				t.Fatalf("Failed to create enhanced MCP server: %v", err)
			}

			err = server.ValidateAuthenticationForEnvironment(tt.environment)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAuthenticationForEnvironment() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
