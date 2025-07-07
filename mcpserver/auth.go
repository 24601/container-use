package mcpserver

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

// AuthConfig defines the authentication configuration
type AuthConfig struct {
	// Type specifies the authentication method: "none", "api_key", "oauth2", "mutual_tls"
	Type string `json:"type"`

	// APIKey configuration
	APIKey *APIKeyConfig `json:"api_key,omitempty"`

	// OAuth2 configuration
	OAuth2 *OAuth2Config `json:"oauth2,omitempty"`

	// Mutual TLS configuration
	MutualTLS *MutualTLSConfig `json:"mutual_tls,omitempty"`

	// Environment-specific settings
	Environment string `json:"environment"` // "development", "staging", "production"
}

// APIKeyConfig contains API key authentication settings
type APIKeyConfig struct {
	// Keys is a list of valid API keys for authentication
	Keys []string `json:"keys"`

	// Header specifies the HTTP header name for the API key (default: "X-API-Key")
	Header string `json:"header"`

	// EnvVar specifies the environment variable name containing valid API keys (comma-separated)
	EnvVar string `json:"env_var"`
}

// OAuth2Config contains OAuth 2.0 authentication settings
type OAuth2Config struct {
	// ClientID for OAuth2 authentication
	ClientID string `json:"client_id"`

	// ClientSecret for OAuth2 authentication
	ClientSecret string `json:"client_secret"`

	// AuthURL is the authorization endpoint
	AuthURL string `json:"auth_url"`

	// TokenURL is the token endpoint
	TokenURL string `json:"token_url"`

	// RedirectURL for OAuth2 callback
	RedirectURL string `json:"redirect_url"`

	// Scopes required for authentication
	Scopes []string `json:"scopes"`

	// Issuer for JWT token validation (optional)
	Issuer string `json:"issuer,omitempty"`
}

// MutualTLSConfig contains mutual TLS authentication settings
type MutualTLSConfig struct {
	// CACertPath is the path to the CA certificate file
	CACertPath string `json:"ca_cert_path"`

	// ServerCertPath is the path to the server certificate file
	ServerCertPath string `json:"server_cert_path"`

	// ServerKeyPath is the path to the server private key file
	ServerKeyPath string `json:"server_key_path"`

	// ClientCertRequired specifies if client certificates are required
	ClientCertRequired bool `json:"client_cert_required"`

	// AllowedCNs is a list of allowed Common Names in client certificates
	AllowedCNs []string `json:"allowed_cns,omitempty"`
}

// AuthContext contains authentication information for a request
type AuthContext struct {
	// Authenticated indicates if the request is authenticated
	Authenticated bool

	// Principal contains the authenticated identity (API key, user ID, etc.)
	Principal string

	// Method indicates the authentication method used
	Method string

	// Claims contains additional authentication claims (for OAuth2/JWT)
	Claims map[string]interface{}

	// ClientCert contains client certificate information (for mutual TLS)
	ClientCert *tls.Certificate
}

// AuthManager handles authentication for MCP server requests
type AuthManager struct {
	config       *AuthConfig
	oauth2Config *oauth2.Config
}

// NewAuthManager creates a new authentication manager with the given configuration
func NewAuthManager(config *AuthConfig) (*AuthManager, error) {
	if config == nil {
		return &AuthManager{
			config: &AuthConfig{Type: "none"},
		}, nil
	}

	manager := &AuthManager{
		config: config,
	}

	// Initialize OAuth2 configuration if specified
	if config.OAuth2 != nil {
		manager.oauth2Config = &oauth2.Config{
			ClientID:     config.OAuth2.ClientID,
			ClientSecret: config.OAuth2.ClientSecret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  config.OAuth2.AuthURL,
				TokenURL: config.OAuth2.TokenURL,
			},
			RedirectURL: config.OAuth2.RedirectURL,
			Scopes:      config.OAuth2.Scopes,
		}
	}

	// Validate configuration
	if err := manager.validateConfig(); err != nil {
		return nil, fmt.Errorf("invalid authentication configuration: %w", err)
	}

	slog.Info("Authentication manager initialized",
		"type", config.Type,
		"environment", config.Environment)

	return manager, nil
}

// validateConfig validates the authentication configuration
func (am *AuthManager) validateConfig() error {
	switch am.config.Type {
	case "none":
		// No validation needed for no authentication
		if am.config.Environment == "production" {
			slog.Warn("No authentication configured in production environment")
		}
	case "api_key":
		if am.config.APIKey == nil {
			return fmt.Errorf("api_key configuration is required when type is 'api_key'")
		}
		if len(am.config.APIKey.Keys) == 0 && am.config.APIKey.EnvVar == "" {
			return fmt.Errorf("either keys or env_var must be specified for api_key authentication")
		}
	case "oauth2":
		if am.config.OAuth2 == nil {
			return fmt.Errorf("oauth2 configuration is required when type is 'oauth2'")
		}
		if am.config.OAuth2.ClientID == "" || am.config.OAuth2.ClientSecret == "" {
			return fmt.Errorf("client_id and client_secret are required for oauth2 authentication")
		}
	case "mutual_tls":
		if am.config.MutualTLS == nil {
			return fmt.Errorf("mutual_tls configuration is required when type is 'mutual_tls'")
		}
		if am.config.MutualTLS.CACertPath == "" {
			return fmt.Errorf("ca_cert_path is required for mutual_tls authentication")
		}
	default:
		return fmt.Errorf("unsupported authentication type: %s", am.config.Type)
	}

	return nil
}

// AuthenticateRequest authenticates an incoming request
func (am *AuthManager) AuthenticateRequest(ctx context.Context, req *http.Request) *AuthContext {
	authCtx := &AuthContext{
		Authenticated: false,
		Method:        am.config.Type,
	}

	switch am.config.Type {
	case "none":
		authCtx.Authenticated = true
		authCtx.Principal = "anonymous"
		slog.Debug("Authentication bypassed (none)")

	case "api_key":
		return am.authenticateAPIKey(req)

	case "oauth2":
		return am.authenticateOAuth2(ctx, req)

	case "mutual_tls":
		return am.authenticateMutualTLS(req)

	default:
		slog.Error("Unknown authentication type", "type", am.config.Type)
		authCtx.Authenticated = false
	}

	return authCtx
}

// authenticateAPIKey handles API key authentication
func (am *AuthManager) authenticateAPIKey(req *http.Request) *AuthContext {
	authCtx := &AuthContext{
		Method: "api_key",
	}

	// Get header name (default to X-API-Key)
	headerName := am.config.APIKey.Header
	if headerName == "" {
		headerName = "X-API-Key"
	}

	// Extract API key from header
	apiKey := req.Header.Get(headerName)
	if apiKey == "" {
		slog.Debug("API key not found in request header", "header", headerName)
		return authCtx
	}

	// Get valid API keys
	validKeys := am.getValidAPIKeys()
	if len(validKeys) == 0 {
		slog.Error("No valid API keys configured")
		return authCtx
	}

	// Validate API key using constant-time comparison
	for _, validKey := range validKeys {
		if subtle.ConstantTimeCompare([]byte(apiKey), []byte(validKey)) == 1 {
			authCtx.Authenticated = true
			authCtx.Principal = fmt.Sprintf("api_key:%s", apiKey[:min(8, len(apiKey))]+"...")
			slog.Info("API key authentication successful", "principal", authCtx.Principal)
			return authCtx
		}
	}

	slog.Warn("Invalid API key provided", "key_prefix", apiKey[:min(8, len(apiKey))])
	return authCtx
}

// authenticateOAuth2 handles OAuth 2.0 token authentication
func (am *AuthManager) authenticateOAuth2(ctx context.Context, req *http.Request) *AuthContext {
	authCtx := &AuthContext{
		Method: "oauth2",
	}

	// Extract bearer token from Authorization header
	authHeader := req.Header.Get("Authorization")
	if authHeader == "" {
		slog.Debug("Authorization header not found")
		return authCtx
	}

	if !strings.HasPrefix(authHeader, "Bearer ") {
		slog.Debug("Invalid authorization header format")
		return authCtx
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	// Create a token from the string
	token := &oauth2.Token{
		AccessToken: tokenString,
	}

	// Validate token by making a request to the OAuth2 provider
	// This is a simplified validation - in a real implementation you would:
	// 1. Validate JWT signature if using JWT tokens
	// 2. Check token expiration
	// 3. Verify issuer and audience claims
	// 4. Make introspection request to OAuth2 provider if needed

	if am.validateOAuth2Token(ctx, token) {
		authCtx.Authenticated = true
		authCtx.Principal = fmt.Sprintf("oauth2:user")
		authCtx.Claims = map[string]interface{}{
			"access_token": tokenString,
		}
		slog.Info("OAuth2 authentication successful")
	} else {
		slog.Warn("Invalid OAuth2 token")
	}

	return authCtx
}

// authenticateMutualTLS handles mutual TLS authentication
func (am *AuthManager) authenticateMutualTLS(req *http.Request) *AuthContext {
	authCtx := &AuthContext{
		Method: "mutual_tls",
	}

	// Extract client certificate from TLS connection state
	if req.TLS == nil {
		slog.Debug("No TLS connection state found")
		return authCtx
	}

	if len(req.TLS.PeerCertificates) == 0 {
		slog.Debug("No client certificates provided")
		return authCtx
	}

	clientCert := req.TLS.PeerCertificates[0]

	// Validate client certificate
	if am.config.MutualTLS.ClientCertRequired {
		// Check if client CN is in allowed list
		if len(am.config.MutualTLS.AllowedCNs) > 0 {
			allowed := false
			for _, allowedCN := range am.config.MutualTLS.AllowedCNs {
				if clientCert.Subject.CommonName == allowedCN {
					allowed = true
					break
				}
			}
			if !allowed {
				slog.Warn("Client certificate CN not allowed", "cn", clientCert.Subject.CommonName)
				return authCtx
			}
		}

		// Verify certificate is not expired
		now := time.Now()
		if now.Before(clientCert.NotBefore) || now.After(clientCert.NotAfter) {
			slog.Warn("Client certificate is expired or not yet valid",
				"not_before", clientCert.NotBefore,
				"not_after", clientCert.NotAfter)
			return authCtx
		}

		authCtx.Authenticated = true
		authCtx.Principal = fmt.Sprintf("mtls:%s", clientCert.Subject.CommonName)
		slog.Info("Mutual TLS authentication successful", "cn", clientCert.Subject.CommonName)
	}

	return authCtx
}

// getValidAPIKeys returns the list of valid API keys from configuration or environment
func (am *AuthManager) getValidAPIKeys() []string {
	var keys []string

	// Add keys from configuration
	keys = append(keys, am.config.APIKey.Keys...)

	// Add keys from environment variable
	if am.config.APIKey.EnvVar != "" {
		envKeys := os.Getenv(am.config.APIKey.EnvVar)
		if envKeys != "" {
			for _, key := range strings.Split(envKeys, ",") {
				key = strings.TrimSpace(key)
				if key != "" {
					keys = append(keys, key)
				}
			}
		}
	}

	return keys
}

// validateOAuth2Token validates an OAuth2 token
// This is a simplified implementation - production code should use proper JWT validation
func (am *AuthManager) validateOAuth2Token(ctx context.Context, token *oauth2.Token) bool {
	// In a real implementation, you would:
	// 1. Parse and validate JWT if using JWT tokens
	// 2. Make an introspection request to the OAuth2 provider
	// 3. Check token expiration and other claims
	// 4. Verify token signature

	// For this implementation, we'll do a basic check
	if token.AccessToken == "" {
		return false
	}

	// You could make a request to the OAuth2 provider's userinfo endpoint
	// or token introspection endpoint here
	slog.Debug("OAuth2 token validation", "token_length", len(token.AccessToken))

	// Simplified validation - in production, implement proper token validation
	return len(token.AccessToken) > 10 // Basic sanity check
}

// LoadAuthConfig loads authentication configuration from a JSON file
func LoadAuthConfig(configPath string) (*AuthConfig, error) {
	if configPath == "" {
		// Return default no-auth configuration
		return &AuthConfig{Type: "none"}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read auth config file: %w", err)
	}

	var config AuthConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse auth config: %w", err)
	}

	return &config, nil
}

// GetTLSConfig creates a TLS configuration for mutual TLS authentication
func (am *AuthManager) GetTLSConfig() (*tls.Config, error) {
	if am.config.Type != "mutual_tls" || am.config.MutualTLS == nil {
		return nil, nil
	}

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	// Load server certificate and key
	if am.config.MutualTLS.ServerCertPath != "" && am.config.MutualTLS.ServerKeyPath != "" {
		cert, err := tls.LoadX509KeyPair(am.config.MutualTLS.ServerCertPath, am.config.MutualTLS.ServerKeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load server certificate: %w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}

	// Configure client certificate requirements
	if am.config.MutualTLS.ClientCertRequired {
		tlsConfig.ClientAuth = tls.RequireAndVerifyClientCert
	} else {
		tlsConfig.ClientAuth = tls.RequestClientCert
	}

	return tlsConfig, nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
