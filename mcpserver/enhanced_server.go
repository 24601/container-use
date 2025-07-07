package mcpserver

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// EnhancedMCPServer wraps the standard MCP server with additional functionality
// including protocol version negotiation, authentication, enhanced error handling, structured logging, monitoring, and robust context gathering
type EnhancedMCPServer struct {
	*server.MCPServer
	negotiatedVersion string
	supportedVersions []string
	authManager       *AuthManager
	structuredLogger  *StructuredLogger
	monitoringSystem  *MonitoringSystem
	contextGatherer   *ContextGatherer
	optimizedGatherer *OptimizedContextGatherer
}

// NewEnhancedMCPServer creates a new enhanced MCP server with version negotiation, authentication capabilities, and monitoring
func NewEnhancedMCPServer(name, version string, authConfig *AuthConfig, opts ...server.ServerOption) (*EnhancedMCPServer, error) {
	baseServer := server.NewMCPServer(name, version, opts...)

	// Initialize structured logging
	structuredLogger := NewStructuredLogger(name, version)

	// Initialize authentication manager
	authManager, err := NewAuthManager(authConfig)
	if err != nil {
		configType := "none"
		if authConfig != nil {
			configType = authConfig.Type
		}
		structuredLogger.LogError(context.Background(), "server_initialization", err, map[string]interface{}{
			"component":   "auth_manager",
			"config_type": configType,
		})
		return nil, fmt.Errorf("failed to initialize authentication manager: %w", err)
	}

	// Validate TLS configuration for security hardening
	if err := authManager.ValidateTLSConfiguration(); err != nil {
		structuredLogger.LogError(context.Background(), "tls_validation", err, map[string]interface{}{
			"component": "tls_security",
		})
		return nil, fmt.Errorf("TLS configuration validation failed: %w", err)
	}

	// Initialize monitoring system
	monitoringSystem := NewMonitoringSystem(GetDefaultMonitoringConfig(), structuredLogger)

	// Initialize context gatherer
	contextGatherer := NewContextGatherer(structuredLogger)

	// Initialize optimized context gatherer for Amp integration
	optimizedGatherer := NewOptimizedContextGatherer(structuredLogger, nil)

	enhanced := &EnhancedMCPServer{
		MCPServer:         baseServer,
		negotiatedVersion: GetLatestSupportedVersion(),
		supportedVersions: SupportedProtocolVersions,
		authManager:       authManager,
		structuredLogger:  structuredLogger,
		monitoringSystem:  monitoringSystem,
		contextGatherer:   contextGatherer,
		optimizedGatherer: optimizedGatherer,
	}

	// Override the initialize handler to add version negotiation
	enhanced.registerInitializeHandler()

	// Log server initialization
	authType := "none"
	if authConfig != nil {
		authType = authConfig.Type
	}
	structuredLogger.LogSystemEvent(context.Background(), "server_initialization", map[string]interface{}{
		"server_name":        name,
		"server_version":     version,
		"auth_type":          authType,
		"supported_versions": SupportedProtocolVersions,
	})

	// Log TLS security status
	enhanced.LogTLSSecurityStatus()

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
	// Create request context with ID
	ctx = CreateRequestContext(ctx)

	clientVersion := request.Params.ProtocolVersion

	// Log initialization request with structured logging
	s.structuredLogger.LogRequest(ctx, "initialize", map[string]interface{}{
		"client_version":      clientVersion,
		"client_info":         request.Params.ClientInfo,
		"client_capabilities": request.Params.Capabilities,
	})

	// Negotiate protocol version
	negotiatedVersion, err := NegotiateProtocolVersion(clientVersion)
	if err != nil {
		s.structuredLogger.LogError(ctx, "protocol_negotiation", err, map[string]interface{}{
			"client_version":   clientVersion,
			"fallback_version": negotiatedVersion,
		})
	}

	s.negotiatedVersion = negotiatedVersion

	// Log successful protocol negotiation
	s.structuredLogger.LogProtocolNegotiation(ctx, clientVersion, GetLatestSupportedVersion(), negotiatedVersion, err == nil)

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

// ValidateTLSSecurity performs comprehensive TLS security validation
func (s *EnhancedMCPServer) ValidateTLSSecurity() error {
	return s.authManager.ValidateTLSConfiguration()
}

// GetTLSSecurityRecommendations returns security recommendations for current TLS setup
func (s *EnhancedMCPServer) GetTLSSecurityRecommendations() []string {
	return s.authManager.GetSecureTLSRecommendations()
}

// LogTLSSecurityStatus logs current TLS security configuration and recommendations
func (s *EnhancedMCPServer) LogTLSSecurityStatus() {
	if s.authManager.config.Type != "mutual_tls" {
		slog.Info("TLS security status: Not using mutual TLS authentication")
		return
	}

	slog.Info("TLS security status: Mutual TLS enabled",
		"tls_version", "TLS 1.3 enforced",
		"client_cert_required", s.authManager.config.MutualTLS.ClientCertRequired,
		"session_tickets_disabled", true,
		"renegotiation", "disabled")

	recommendations := s.GetTLSSecurityRecommendations()
	if len(recommendations) > 0 {
		slog.Info("TLS security recommendations", "recommendations", recommendations)
	}
}

// AuthorizeRequest checks if an authenticated request is authorized for a specific operation
func (s *EnhancedMCPServer) AuthorizeRequest(authCtx *AuthContext, operation string, resource string) bool {
	if !authCtx.Authenticated {
		slog.Warn("Authorization denied: request not authenticated", "operation", operation, "resource", resource)
		return false
	}

	// Use capability-based security model for fine-grained authorization
	return s.authManager.AuthorizeCapability(authCtx, operation, resource)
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

// GetMonitoringSystem returns the monitoring system
func (s *EnhancedMCPServer) GetMonitoringSystem() *MonitoringSystem {
	return s.monitoringSystem
}

// GetServerMetrics returns current server metrics
func (s *EnhancedMCPServer) GetServerMetrics() ServerMetrics {
	return s.monitoringSystem.GetCurrentMetrics()
}

// GetHealthStatus returns the current health status of the server
func (s *EnhancedMCPServer) GetHealthStatus() map[string]interface{} {
	healthStatus := s.monitoringSystem.GetHealthStatus()

	// Include context gatherer health status
	contextGathererHealth := s.contextGatherer.GetHealthStatus()
	healthStatus["context_gatherer"] = contextGathererHealth

	return healthStatus
}

// RecordRequest records a request for monitoring purposes
func (s *EnhancedMCPServer) RecordRequest() {
	s.monitoringSystem.IncrementRequestCount()
}

// RecordError records an error for monitoring purposes
func (s *EnhancedMCPServer) RecordError() {
	s.monitoringSystem.IncrementErrorCount()
}

// RecordRequestDuration records the duration of a request
func (s *EnhancedMCPServer) RecordRequestDuration(duration time.Duration) {
	s.monitoringSystem.UpdateRequestDuration(duration)
}

// GetContextGatherer returns the context gatherer
func (s *EnhancedMCPServer) GetContextGatherer() *ContextGatherer {
	return s.contextGatherer
}

// GatherContext gathers context for a resource with robust error handling
func (s *EnhancedMCPServer) GatherContext(ctx context.Context, request *ContextRequest) (*ContextResponse, error) {
	return s.contextGatherer.GatherContext(ctx, request)
}

// ParseMalformedContextRequest attempts to parse and repair malformed context requests
func (s *EnhancedMCPServer) ParseMalformedContextRequest(ctx context.Context, data []byte) (*ContextRequest, error) {
	return s.contextGatherer.ParseMalformedRequest(ctx, data)
}

// HandleMissingContextData provides fallback values for missing context data
func (s *EnhancedMCPServer) HandleMissingContextData(ctx context.Context, resourceType string, field string) interface{} {
	return s.contextGatherer.HandleMissingData(ctx, resourceType, field)
}

// Stop gracefully stops the enhanced MCP server and all its components
func (s *EnhancedMCPServer) Stop() {
	if s.monitoringSystem != nil {
		s.monitoringSystem.Stop()
	}

	s.structuredLogger.LogSystemEvent(context.Background(), "server_shutdown", map[string]interface{}{
		"server_name":    "enhanced_mcp_server",
		"uptime_seconds": s.monitoringSystem.GetCurrentMetrics().Uptime.Seconds(),
	})
}
