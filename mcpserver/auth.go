package mcpserver

import (
	"context"
	"crypto/rsa"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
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

	// Capabilities configuration for fine-grained authorization
	Capabilities *CapabilitiesConfig `json:"capabilities,omitempty"`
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

// CapabilitiesConfig defines authorization capabilities and roles
type CapabilitiesConfig struct {
	// DefaultRole is the default role assigned to authenticated users
	DefaultRole string `json:"default_role"`

	// Roles defines available roles and their capabilities
	Roles map[string]*Role `json:"roles"`

	// PrincipalRoles maps principals (API keys, user IDs) to specific roles
	PrincipalRoles map[string]string `json:"principal_roles,omitempty"`

	// EnableAuditLogging enables detailed capability-based audit logging
	EnableAuditLogging bool `json:"enable_audit_logging"`
}

// Role defines a set of capabilities
type Role struct {
	// Name of the role
	Name string `json:"name"`

	// Description of the role
	Description string `json:"description"`

	// Capabilities are the allowed operations for this role
	Capabilities []string `json:"capabilities"`

	// ResourcePermissions define granular permissions for specific resources
	ResourcePermissions map[string][]string `json:"resource_permissions,omitempty"`

	// Inherits allows roles to inherit capabilities from other roles
	Inherits []string `json:"inherits,omitempty"`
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

	// Role contains the assigned role for this authenticated principal
	Role string

	// Capabilities contains the effective capabilities for this principal
	Capabilities []string
}

// AuthManager handles authentication for MCP server requests
type AuthManager struct {
	config           *AuthConfig
	oauth2Config     *oauth2.Config
	structuredLogger *StructuredLogger
	auditLogger      *AuditLogger
}

// NewAuthManager creates a new authentication manager with the given configuration
func NewAuthManager(config *AuthConfig) (*AuthManager, error) {
	if config == nil {
		return &AuthManager{
			config:           &AuthConfig{Type: "none"},
			structuredLogger: GetStructuredLogger(),
			auditLogger:      GetAuditLogger(),
		}, nil
	}

	manager := &AuthManager{
		config:           config,
		structuredLogger: GetStructuredLogger(),
		auditLogger:      GetAuditLogger(),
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

	// Initialize default capabilities if not specified
	if config.Capabilities == nil {
		config.Capabilities = manager.getDefaultCapabilities()
	}

	// Validate configuration
	if err := manager.validateConfig(); err != nil {
		return nil, fmt.Errorf("invalid authentication configuration: %w", err)
	}

	// Validate capabilities configuration
	if err := manager.ValidateCapabilitiesConfig(); err != nil {
		return nil, fmt.Errorf("invalid capabilities configuration: %w", err)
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

		// Assign role and capabilities even for no-auth
		am.assignRoleAndCapabilities(authCtx)

		// Log authentication event with both structured and audit logging
		am.structuredLogger.LogAuthentication(ctx, "none", authCtx.Principal, true, map[string]interface{}{
			"role":         authCtx.Role,
			"capabilities": authCtx.Capabilities,
		})

		// Enhanced audit logging for login event
		am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeSuccess, "")

	case "api_key":
		return am.authenticateAPIKey(ctx, req)

	case "oauth2":
		return am.authenticateOAuth2(ctx, req)

	case "mutual_tls":
		return am.authenticateMutualTLS(ctx, req)

	default:
		slog.Error("Unknown authentication type", "type", am.config.Type)
		authCtx.Authenticated = false
		// Log authentication failure
		am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeError, "unknown_authentication_type")
	}

	return authCtx
}

// authenticateAPIKey handles API key authentication
func (am *AuthManager) authenticateAPIKey(ctx context.Context, req *http.Request) *AuthContext {
	// Use the passed context instead of creating a new one
	if ctx == nil {
		ctx = CreateRequestContext(req.Context())
	}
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
		am.structuredLogger.LogAuthentication(ctx, "api_key", "", false, map[string]interface{}{
			"reason": "api_key_missing",
			"header": headerName,
		})
		// Enhanced audit logging for failed login
		am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeFailure, "api_key_missing")
		return authCtx
	}

	// Get valid API keys
	validKeys := am.getValidAPIKeys()
	if len(validKeys) == 0 {
		am.structuredLogger.LogError(ctx, "api_key_authentication", fmt.Errorf("no valid API keys configured"), map[string]interface{}{
			"config_issue": "missing_api_keys",
		})
		return authCtx
	}

	// Validate API key using constant-time comparison
	for _, validKey := range validKeys {
		if subtle.ConstantTimeCompare([]byte(apiKey), []byte(validKey)) == 1 {
			authCtx.Authenticated = true
			authCtx.Principal = fmt.Sprintf("api_key:%s", apiKey[:min(8, len(apiKey))]+"...")

			// Assign role and capabilities
			am.assignRoleAndCapabilities(authCtx)

			// Log successful authentication
			am.structuredLogger.LogAuthentication(ctx, "api_key", authCtx.Principal, true, map[string]interface{}{
				"role":         authCtx.Role,
				"capabilities": authCtx.Capabilities,
			})
			// Enhanced audit logging for successful login
			am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeSuccess, "")
			return authCtx
		}
	}

	// Log failed authentication
	am.structuredLogger.LogAuthentication(ctx, "api_key", fmt.Sprintf("invalid_key:%s", apiKey[:min(8, len(apiKey))]+"..."), false, map[string]interface{}{
		"reason":     "invalid_api_key",
		"key_prefix": apiKey[:min(8, len(apiKey))],
	})
	// Enhanced audit logging for failed login
	authCtx.Principal = fmt.Sprintf("invalid_key:%s", apiKey[:min(8, len(apiKey))]+"...")
	am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeFailure, "invalid_api_key")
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

		// Assign role and capabilities
		am.assignRoleAndCapabilities(authCtx)

		slog.Info("OAuth2 authentication successful", "principal", authCtx.Principal, "role", authCtx.Role)
		// Enhanced audit logging for successful login
		am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeSuccess, "")
	} else {
		slog.Warn("Invalid OAuth2 token")
		// Enhanced audit logging for failed login
		authCtx.Principal = "oauth2:invalid_token"
		am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeFailure, "invalid_oauth2_token")
	}

	return authCtx
}

// authenticateMutualTLS handles mutual TLS authentication
func (am *AuthManager) authenticateMutualTLS(ctx context.Context, req *http.Request) *AuthContext {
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

		// Assign role and capabilities
		am.assignRoleAndCapabilities(authCtx)

		slog.Info("Mutual TLS authentication successful", "cn", clientCert.Subject.CommonName, "role", authCtx.Role)
		// Enhanced audit logging for successful login
		am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeSuccess, "")
	} else {
		// Enhanced audit logging for failed login
		authCtx.Principal = "mtls:authentication_failed"
		am.auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeFailure, "mutual_tls_authentication_failed")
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

// GetTLSConfig creates a hardened TLS configuration for mutual TLS authentication
func (am *AuthManager) GetTLSConfig() (*tls.Config, error) {
	if am.config.Type != "mutual_tls" || am.config.MutualTLS == nil {
		return nil, nil
	}

	tlsConfig := &tls.Config{
		// Enforce TLS 1.3 minimum for production security
		MinVersion: tls.VersionTLS13,
		MaxVersion: tls.VersionTLS13,

		// Prefer server cipher suites for better security control
		PreferServerCipherSuites: true,

		// Disable session resumption for enhanced security
		SessionTicketsDisabled: true,

		// Enable TLS renegotiation protection
		Renegotiation: tls.RenegotiateNever,

		// Set secure cipher suites (TLS 1.3 uses AEAD ciphers only)
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_CHACHA20_POLY1305_SHA256,
			tls.TLS_AES_128_GCM_SHA256,
		},

		// Disable insecure features
		InsecureSkipVerify: false,

		// Set next protocol negotiation for HTTP/2 support
		NextProtos: []string{"h2", "http/1.1"},
	}

	// Load server certificate and key with validation
	if am.config.MutualTLS.ServerCertPath != "" && am.config.MutualTLS.ServerKeyPath != "" {
		cert, err := tls.LoadX509KeyPair(am.config.MutualTLS.ServerCertPath, am.config.MutualTLS.ServerKeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load server certificate: %w", err)
		}

		// Validate certificate expiry
		if len(cert.Certificate) > 0 {
			x509Cert, err := x509.ParseCertificate(cert.Certificate[0])
			if err == nil && x509Cert != nil {
				now := time.Now()
				if now.Before(x509Cert.NotBefore) {
					slog.Warn("Server certificate is not yet valid",
						"not_before", x509Cert.NotBefore,
						"current_time", now)
				}
				if now.After(x509Cert.NotAfter) {
					return nil, fmt.Errorf("server certificate has expired on %v", x509Cert.NotAfter)
				}

				// Warn if certificate expires within 30 days
				if now.Add(30 * 24 * time.Hour).After(x509Cert.NotAfter) {
					slog.Warn("Server certificate expires soon",
						"expires_on", x509Cert.NotAfter,
						"days_remaining", int(time.Until(x509Cert.NotAfter).Hours()/24))
				}
			}
		}

		tlsConfig.Certificates = []tls.Certificate{cert}
	}

	// Configure strict client certificate requirements for mutual TLS
	if am.config.MutualTLS.ClientCertRequired {
		tlsConfig.ClientAuth = tls.RequireAndVerifyClientCert

		// Add custom client certificate verification
		tlsConfig.VerifyConnection = func(cs tls.ConnectionState) error {
			// Ensure client provided a certificate
			if len(cs.PeerCertificates) == 0 {
				return fmt.Errorf("client certificate required but not provided")
			}

			clientCert := cs.PeerCertificates[0]

			// Verify certificate validity period
			now := time.Now()
			if now.Before(clientCert.NotBefore) || now.After(clientCert.NotAfter) {
				return fmt.Errorf("client certificate is expired or not yet valid")
			}

			// Check certificate key usage
			if clientCert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
				return fmt.Errorf("client certificate lacks required key usage: digital signature")
			}

			// Verify extended key usage for client authentication
			hasClientAuth := false
			for _, usage := range clientCert.ExtKeyUsage {
				if usage == x509.ExtKeyUsageClientAuth {
					hasClientAuth = true
					break
				}
			}
			if !hasClientAuth {
				return fmt.Errorf("client certificate lacks required extended key usage: client authentication")
			}

			// Check allowed Common Names if configured
			if len(am.config.MutualTLS.AllowedCNs) > 0 {
				allowed := false
				for _, allowedCN := range am.config.MutualTLS.AllowedCNs {
					if clientCert.Subject.CommonName == allowedCN {
						allowed = true
						break
					}
				}
				if !allowed {
					return fmt.Errorf("client certificate CN '%s' is not in allowed list", clientCert.Subject.CommonName)
				}
			}

			return nil
		}
	} else {
		tlsConfig.ClientAuth = tls.RequestClientCert
	}

	// Log TLS configuration for audit
	slog.Info("TLS configuration initialized",
		"min_version", "TLS 1.3",
		"max_version", "TLS 1.3",
		"client_auth_required", am.config.MutualTLS.ClientCertRequired,
		"session_tickets_disabled", true,
		"renegotiation", "never")

	return tlsConfig, nil
}

// getDefaultCapabilities returns default capability configuration
func (am *AuthManager) getDefaultCapabilities() *CapabilitiesConfig {
	return &CapabilitiesConfig{
		DefaultRole: "user",
		Roles: map[string]*Role{
			"admin": {
				Name:        "admin",
				Description: "Full administrative access to all tools and resources",
				Capabilities: []string{
					"environment:create", "environment:open", "environment:update", "environment:delete",
					"environment:run_cmd", "environment:file_read", "environment:file_write",
					"environment:file_delete", "environment:file_list", "environment:add_service",
					"environment:checkpoint", "tool_call", "system:admin",
				},
			},
			"developer": {
				Name:        "developer",
				Description: "Standard developer access to environment operations",
				Capabilities: []string{
					"environment:create", "environment:open", "environment:update",
					"environment:run_cmd", "environment:file_read", "environment:file_write",
					"environment:file_list", "environment:add_service", "environment:checkpoint", "tool_call",
				},
			},
			"user": {
				Name:        "user",
				Description: "Basic user access for read-only operations",
				Capabilities: []string{
					"environment:open", "environment:file_read", "environment:file_list", "tool_call",
				},
			},
			"readonly": {
				Name:        "readonly",
				Description: "Read-only access to environments and files",
				Capabilities: []string{
					"environment:file_read", "environment:file_list", "tool_call",
				},
			},
		},
		PrincipalRoles:     make(map[string]string),
		EnableAuditLogging: true,
	}
}

// assignRoleAndCapabilities assigns role and capabilities to an authenticated context
func (am *AuthManager) assignRoleAndCapabilities(authCtx *AuthContext) {
	if am.config.Capabilities == nil {
		authCtx.Role = "user"
		authCtx.Capabilities = []string{}
		return
	}

	// Check if principal has a specific role assignment
	if role, exists := am.config.Capabilities.PrincipalRoles[authCtx.Principal]; exists {
		authCtx.Role = role
	} else {
		// Use default role
		authCtx.Role = am.config.Capabilities.DefaultRole
		if authCtx.Role == "" {
			authCtx.Role = "user"
		}
	}

	// Get capabilities for the assigned role
	authCtx.Capabilities = am.getEffectiveCapabilities(authCtx.Role)
}

// getEffectiveCapabilities resolves all capabilities for a role, including inherited ones
func (am *AuthManager) getEffectiveCapabilities(roleName string) []string {
	if am.config.Capabilities == nil || am.config.Capabilities.Roles == nil {
		return []string{}
	}

	visited := make(map[string]bool)
	capabilities := make(map[string]bool)

	am.resolveRoleCapabilities(roleName, visited, capabilities)

	// Convert map to slice
	result := make([]string, 0, len(capabilities))
	for capability := range capabilities {
		result = append(result, capability)
	}

	return result
}

// resolveRoleCapabilities recursively resolves role capabilities including inheritance
func (am *AuthManager) resolveRoleCapabilities(roleName string, visited map[string]bool, capabilities map[string]bool) {
	if visited[roleName] {
		return // Avoid circular inheritance
	}
	visited[roleName] = true

	role, exists := am.config.Capabilities.Roles[roleName]
	if !exists {
		slog.Warn("Role not found", "role", roleName)
		return
	}

	// Add direct capabilities
	for _, capability := range role.Capabilities {
		capabilities[capability] = true
	}

	// Resolve inherited capabilities
	for _, inheritedRole := range role.Inherits {
		am.resolveRoleCapabilities(inheritedRole, visited, capabilities)
	}
}

// AuthorizeCapability checks if a principal has the required capability for an operation
func (am *AuthManager) AuthorizeCapability(authCtx *AuthContext, operation string, resource string) bool {
	if !authCtx.Authenticated {
		if am.config.Capabilities.EnableAuditLogging {
			slog.Warn("Authorization denied: unauthenticated request",
				"operation", operation,
				"resource", resource)
		}
		return false
	}

	// Check if the principal has the required capability
	requiredCapability := operation
	hasCapability := am.hasCapability(authCtx.Capabilities, requiredCapability)

	// Also check resource-specific permissions if defined
	if !hasCapability && am.config.Capabilities != nil && am.config.Capabilities.Roles != nil {
		if role, exists := am.config.Capabilities.Roles[authCtx.Role]; exists {
			if resourcePerms, resourceExists := role.ResourcePermissions[resource]; resourceExists {
				hasCapability = am.hasCapability(resourcePerms, operation)
			}
		}
	}

	// Log authorization decision for audit
	if am.config.Capabilities != nil && am.config.Capabilities.EnableAuditLogging {
		if hasCapability {
			slog.Info("Authorization granted",
				"principal", authCtx.Principal,
				"role", authCtx.Role,
				"operation", operation,
				"resource", resource,
				"required_capability", requiredCapability)
		} else {
			slog.Warn("Authorization denied: insufficient capabilities",
				"principal", authCtx.Principal,
				"role", authCtx.Role,
				"operation", operation,
				"resource", resource,
				"required_capability", requiredCapability,
				"available_capabilities", authCtx.Capabilities)
		}
	}

	return hasCapability
}

// hasCapability checks if a capability exists in a list of capabilities
func (am *AuthManager) hasCapability(capabilities []string, requiredCapability string) bool {
	for _, capability := range capabilities {
		if capability == requiredCapability {
			return true
		}
		// Support wildcard capabilities (e.g., "environment:*" matches "environment:create")
		if strings.HasSuffix(capability, ":*") {
			prefix := strings.TrimSuffix(capability, "*")
			if strings.HasPrefix(requiredCapability, prefix) {
				return true
			}
		}
		// Support global admin capability
		if capability == "system:admin" {
			return true
		}
	}
	return false
}

// GetPrincipalCapabilities returns the capabilities for a given principal
func (am *AuthManager) GetPrincipalCapabilities(principal string) []string {
	if am.config.Capabilities == nil {
		return []string{}
	}

	role := am.config.Capabilities.DefaultRole
	if specificRole, exists := am.config.Capabilities.PrincipalRoles[principal]; exists {
		role = specificRole
	}

	return am.getEffectiveCapabilities(role)
}

// ValidateCapabilitiesConfig validates the capabilities configuration
func (am *AuthManager) ValidateCapabilitiesConfig() error {
	if am.config.Capabilities == nil {
		return nil // No capabilities config is valid
	}

	config := am.config.Capabilities

	// Validate default role exists
	if config.DefaultRole != "" {
		if _, exists := config.Roles[config.DefaultRole]; !exists {
			return fmt.Errorf("default role '%s' not found in roles configuration", config.DefaultRole)
		}
	}

	// Validate principal role assignments
	for principal, role := range config.PrincipalRoles {
		if _, exists := config.Roles[role]; !exists {
			return fmt.Errorf("role '%s' assigned to principal '%s' not found in roles configuration", role, principal)
		}
	}

	// Validate role inheritance
	for roleName, role := range config.Roles {
		visited := make(map[string]bool)
		if err := am.validateRoleInheritance(roleName, role, visited); err != nil {
			return fmt.Errorf("invalid role inheritance for '%s': %w", roleName, err)
		}
	}

	return nil
}

// validateRoleInheritance checks for circular inheritance in roles
func (am *AuthManager) validateRoleInheritance(roleName string, role *Role, visited map[string]bool) error {
	if visited[roleName] {
		return fmt.Errorf("circular inheritance detected for role '%s'", roleName)
	}
	visited[roleName] = true

	for _, inheritedRoleName := range role.Inherits {
		inheritedRole, exists := am.config.Capabilities.Roles[inheritedRoleName]
		if !exists {
			return fmt.Errorf("inherited role '%s' not found", inheritedRoleName)
		}
		if err := am.validateRoleInheritance(inheritedRoleName, inheritedRole, visited); err != nil {
			return err
		}
	}

	delete(visited, roleName) // Allow the same role to appear in different inheritance chains
	return nil
}

// ValidateTLSConfiguration performs comprehensive TLS security validation
func (am *AuthManager) ValidateTLSConfiguration() error {
	if am.config.Type != "mutual_tls" || am.config.MutualTLS == nil {
		return nil // No TLS validation needed for non-TLS auth
	}

	// Validate certificate file paths
	if am.config.MutualTLS.ServerCertPath == "" {
		return fmt.Errorf("server_cert_path is required for mutual TLS")
	}
	if am.config.MutualTLS.ServerKeyPath == "" {
		return fmt.Errorf("server_key_path is required for mutual TLS")
	}
	if am.config.MutualTLS.CACertPath == "" {
		return fmt.Errorf("ca_cert_path is required for mutual TLS")
	}

	// Validate file permissions (should be restrictive)
	if info, err := os.Stat(am.config.MutualTLS.ServerKeyPath); err == nil {
		if info.Mode().Perm() > 0600 {
			slog.Warn("Server private key file has overly permissive permissions",
				"file", am.config.MutualTLS.ServerKeyPath,
				"permissions", info.Mode().Perm(),
				"recommended", "0600")
		}
	}

	// Validate certificate chain integrity
	cert, err := tls.LoadX509KeyPair(am.config.MutualTLS.ServerCertPath, am.config.MutualTLS.ServerKeyPath)
	if err != nil {
		return fmt.Errorf("failed to load server certificate pair: %w", err)
	}

	// Parse and validate server certificate
	if len(cert.Certificate) > 0 {
		x509Cert, err := x509.ParseCertificate(cert.Certificate[0])
		if err != nil {
			return fmt.Errorf("failed to parse server certificate: %w", err)
		}

		// Check if certificate is self-signed (not recommended for production)
		if x509Cert.Issuer.String() == x509Cert.Subject.String() {
			if am.config.Environment == "production" {
				slog.Warn("Self-signed certificate detected in production environment",
					"subject", x509Cert.Subject.String())
			}
		}

		// Validate key usage
		if x509Cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
			return fmt.Errorf("server certificate lacks required key usage: digital signature")
		}
		if x509Cert.KeyUsage&x509.KeyUsageKeyEncipherment == 0 {
			return fmt.Errorf("server certificate lacks required key usage: key encipherment")
		}

		// Check extended key usage for server authentication
		hasServerAuth := false
		for _, usage := range x509Cert.ExtKeyUsage {
			if usage == x509.ExtKeyUsageServerAuth {
				hasServerAuth = true
				break
			}
		}
		if !hasServerAuth {
			return fmt.Errorf("server certificate lacks required extended key usage: server authentication")
		}

		// Validate certificate is not weak
		if x509Cert.PublicKeyAlgorithm == x509.RSA {
			if rsaKey, ok := x509Cert.PublicKey.(*rsa.PublicKey); ok {
				if rsaKey.N.BitLen() < 2048 {
					return fmt.Errorf("server certificate uses weak RSA key (less than 2048 bits): %d bits", rsaKey.N.BitLen())
				}
			}
		}
	}

	slog.Info("TLS configuration validation completed successfully",
		"server_cert", am.config.MutualTLS.ServerCertPath,
		"ca_cert", am.config.MutualTLS.CACertPath,
		"client_cert_required", am.config.MutualTLS.ClientCertRequired)

	return nil
}

// GetSecureTLSRecommendations returns security recommendations for TLS configuration
func (am *AuthManager) GetSecureTLSRecommendations() []string {
	recommendations := []string{
		"Use TLS 1.3 exclusively for maximum security",
		"Disable session resumption to prevent session hijacking",
		"Use strong cipher suites (AES-256-GCM, ChaCha20-Poly1305)",
		"Implement certificate pinning for critical clients",
		"Monitor certificate expiration dates",
		"Use HSTS headers for web-based communications",
		"Implement proper certificate revocation checking",
		"Regular security audits of TLS configuration",
	}

	if am.config.Type == "mutual_tls" && am.config.MutualTLS != nil {
		if !am.config.MutualTLS.ClientCertRequired {
			recommendations = append(recommendations, "Consider requiring client certificates for enhanced security")
		}
		if len(am.config.MutualTLS.AllowedCNs) == 0 {
			recommendations = append(recommendations, "Define allowed client certificate CNs for better access control")
		}
	}

	return recommendations
}

// ModifyAccessRights handles access rights modifications with comprehensive audit logging
func (am *AuthManager) ModifyAccessRights(
	ctx context.Context,
	req *http.Request,
	adminAuthCtx *AuthContext,
	targetPrincipal string,
	newRole string,
	justification string,
) error {
	// Verify admin has permission to modify access rights
	if !am.AuthorizeCapability(adminAuthCtx, "system:admin", "access_rights") {
		am.auditLogger.LogAccessRightsModification(
			ctx, req, adminAuthCtx, targetPrincipal, "modify",
			"", "", nil, nil, AuditOutcomeDenied, justification,
		)
		return fmt.Errorf("insufficient privileges to modify access rights")
	}

	// Get current rights for the target principal
	currentCapabilities := am.GetPrincipalCapabilities(targetPrincipal)
	currentRole := am.config.Capabilities.DefaultRole
	if specificRole, exists := am.config.Capabilities.PrincipalRoles[targetPrincipal]; exists {
		currentRole = specificRole
	}

	// Get new capabilities for the new role
	newCapabilities := am.getEffectiveCapabilities(newRole)

	// Update the principal's role
	if am.config.Capabilities.PrincipalRoles == nil {
		am.config.Capabilities.PrincipalRoles = make(map[string]string)
	}
	am.config.Capabilities.PrincipalRoles[targetPrincipal] = newRole

	// Log the access rights modification
	am.auditLogger.LogAccessRightsModification(
		ctx, req, adminAuthCtx, targetPrincipal, "modify",
		currentRole, newRole, currentCapabilities, newCapabilities,
		AuditOutcomeSuccess, justification,
	)

	slog.Info("Access rights modified successfully",
		"admin", adminAuthCtx.Principal,
		"target", targetPrincipal,
		"previous_role", currentRole,
		"new_role", newRole,
		"justification", justification)

	return nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
