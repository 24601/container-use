package mcpserver

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// EnhancedMCPServer wraps the standard MCP server with additional functionality
// including protocol version negotiation, authentication, and enhanced error handling
type EnhancedMCPServer struct {
	*server.MCPServer
	negotiatedVersion string
	supportedVersions []string
	authManager       *AuthManager
}

// NewEnhancedMCPServer creates a new enhanced MCP server with version negotiation and authentication capabilities
func NewEnhancedMCPServer(name, version string, authConfig *AuthConfig, opts ...server.ServerOption) (*EnhancedMCPServer, error) {
	baseServer := server.NewMCPServer(name, version, opts...)

	// Initialize authentication manager
	authManager, err := NewAuthManager(authConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize authentication manager: %w", err)
	}

	enhanced := &EnhancedMCPServer{
		MCPServer:         baseServer,
		negotiatedVersion: GetLatestSupportedVersion(),
		supportedVersions: SupportedProtocolVersions,
		authManager:       authManager,
	}

	// Override the initialize handler to add version negotiation
	enhanced.registerInitializeHandler()

	return enhanced, nil
}

// registerInitializeHandler sets up a custom initialization handler with version negotiation
func (s *EnhancedMCPServer) registerInitializeHandler() {
	// Note: Since we can't override the built-in initialize handler in mcp-go,
	// we'll document the expected behavior and ensure our negotiation logic is available
	// for custom implementations. The actual integration would require modifying
	// the mcp-go library or creating our own MCP implementation.

	slog.Info("Enhanced MCP server initialized with version negotiation support",
		"supported_versions", s.supportedVersions,
		"default_version", s.negotiatedVersion)
}

// HandleInitializeWithVersionNegotiation implements custom initialization logic
// This method demonstrates how version negotiation should work
func (s *EnhancedMCPServer) HandleInitializeWithVersionNegotiation(
	ctx context.Context,
	id any,
	request mcp.InitializeRequest,
) (*mcp.InitializeResult, error) {

	clientVersion := request.Params.ProtocolVersion
	slog.Info("Client initialization request received",
		"client_version", clientVersion,
		"client_info", request.Params.ClientInfo)

	// Negotiate protocol version
	negotiatedVersion, err := NegotiateProtocolVersion(clientVersion)
	if err != nil {
		slog.Warn("Protocol version negotiation encountered an issue",
			"client_version", clientVersion,
			"fallback_version", negotiatedVersion,
			"error", err)
	}

	s.negotiatedVersion = negotiatedVersion

	slog.Info("Protocol version negotiated",
		"client_requested", clientVersion,
		"server_selected", negotiatedVersion)

	// Validate that the transport is supported for the negotiated version
	// This would need to be determined based on the connection type
	transport := "stdio" // Default assumption, should be determined from context
	if err := ValidateVersionForTransport(negotiatedVersion, transport); err != nil {
		slog.Error("Transport validation failed",
			"version", negotiatedVersion,
			"transport", transport,
			"error", err)
		return nil, fmt.Errorf("transport %s not supported for protocol version %s: %w", transport, negotiatedVersion, err)
	}

	// Get version-specific capabilities
	versionInfo, err := GetVersionInfo(negotiatedVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to get version info: %w", err)
	}

	// Build capabilities based on the negotiated version
	capabilities := s.buildCapabilitiesForVersion(versionInfo)

	// Create the result
	result := &mcp.InitializeResult{
		ProtocolVersion: negotiatedVersion,
		ServerInfo: mcp.Implementation{
			Name:    "Container Use Enhanced MCP Server",
			Version: "1.0.0",
		},
		Capabilities: capabilities,
		Instructions: s.getInstructionsForVersion(versionInfo),
	}

	slog.Info("Initialization completed successfully",
		"negotiated_version", negotiatedVersion,
		"capabilities", capabilities)

	return result, nil
}

// buildCapabilitiesForVersion constructs server capabilities based on the protocol version
func (s *EnhancedMCPServer) buildCapabilitiesForVersion(versionInfo ProtocolVersionInfo) mcp.ServerCapabilities {
	capabilities := mcp.ServerCapabilities{}

	// Always provide tools capability for all versions
	capabilities.Tools = &struct {
		ListChanged bool `json:"listChanged,omitempty"`
	}{
		ListChanged: true,
	}

	// Add resources capability for versions that support it
	for _, feature := range versionInfo.Features {
		switch feature {
		case "resources":
			capabilities.Resources = &struct {
				Subscribe   bool `json:"subscribe,omitempty"`
				ListChanged bool `json:"listChanged,omitempty"`
			}{
				Subscribe:   true,
				ListChanged: true,
			}
		case "prompts":
			capabilities.Prompts = &struct {
				ListChanged bool `json:"listChanged,omitempty"`
			}{
				ListChanged: true,
			}
		case "logging":
			capabilities.Logging = &struct{}{}
		}
	}

	return capabilities
}

// getInstructionsForVersion returns version-specific instructions
func (s *EnhancedMCPServer) getInstructionsForVersion(versionInfo ProtocolVersionInfo) string {
	baseInstructions := `This is an enhanced Container Use MCP server that provides containerized development environment management.

Available tools:
- environment_create: Create a new development environment
- environment_open: Open an existing environment
- environment_update: Update environment configuration
- environment_run_cmd: Execute commands in environments
- environment_file_read/write/list/delete: File operations
- environment_add_service: Add services to environments
- environment_checkpoint: Create container checkpoints

The server supports protocol version negotiation and enhanced error handling.`

	// Add version-specific instructions
	versionSpecific := fmt.Sprintf("\n\nProtocol Version: %s\nSupported Features: %v\nSupported Transports: %v",
		versionInfo.Version, versionInfo.Features, versionInfo.Transport)

	return baseInstructions + versionSpecific
}

// GetNegotiatedVersion returns the currently negotiated protocol version
func (s *EnhancedMCPServer) GetNegotiatedVersion() string {
	return s.negotiatedVersion
}

// GetSupportedVersions returns all supported protocol versions
func (s *EnhancedMCPServer) GetSupportedVersions() []string {
	return s.supportedVersions
}

// IsFeatureSupported checks if a feature is supported in the current protocol version
func (s *EnhancedMCPServer) IsFeatureSupported(feature string) bool {
	versionInfo, err := GetVersionInfo(s.negotiatedVersion)
	if err != nil {
		return false
	}

	for _, supportedFeature := range versionInfo.Features {
		if supportedFeature == feature {
			return true
		}
	}
	return false
}

// LogVersionInfo logs detailed information about the current protocol version
func (s *EnhancedMCPServer) LogVersionInfo() {
	versionInfo, err := GetVersionInfo(s.negotiatedVersion)
	if err != nil {
		slog.Error("Failed to get version info", "version", s.negotiatedVersion, "error", err)
		return
	}

	slog.Info("Protocol version details",
		"version", versionInfo.Version,
		"release_date", versionInfo.ReleaseDate,
		"features", versionInfo.Features,
		"transports", versionInfo.Transport,
		"deprecated", versionInfo.Deprecated)
}

// AuthenticateRequest authenticates an incoming HTTP request
func (s *EnhancedMCPServer) AuthenticateRequest(ctx context.Context, req *http.Request) *AuthContext {
	return s.authManager.AuthenticateRequest(ctx, req)
}

// GetAuthManager returns the authentication manager
func (s *EnhancedMCPServer) GetAuthManager() *AuthManager {
	return s.authManager
}

// GetTLSConfig returns TLS configuration for mutual TLS authentication
func (s *EnhancedMCPServer) GetTLSConfig() (*tls.Config, error) {
	return s.authManager.GetTLSConfig()
}

// AuthorizeRequest checks if an authenticated request is authorized for a specific operation
func (s *EnhancedMCPServer) AuthorizeRequest(authCtx *AuthContext, operation string, resource string) bool {
	if !authCtx.Authenticated {
		slog.Warn("Authorization denied: request not authenticated", "operation", operation, "resource", resource)
		return false
	}

	// Basic authorization logic - in a production system, you would implement
	// more sophisticated role-based access control (RBAC) or attribute-based access control (ABAC)
	slog.Info("Authorization granted",
		"principal", authCtx.Principal,
		"method", authCtx.Method,
		"operation", operation,
		"resource", resource)

	return true
}

// ValidateAuthenticationForEnvironment ensures authentication is appropriate for the deployment environment
func (s *EnhancedMCPServer) ValidateAuthenticationForEnvironment(environment string) error {
	if s.authManager.config.Type == "none" && environment == "production" {
		return fmt.Errorf("authentication is required in production environment")
	}

	if s.authManager.config.Type == "api_key" && environment == "production" {
		// Ensure API keys are loaded from environment variables in production
		if s.authManager.config.APIKey.EnvVar == "" {
			slog.Warn("API keys should be loaded from environment variables in production")
		}
	}

	return nil
}
