package mcpserver

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/gorilla/mux"
	"github.com/mark3labs/mcp-go/server"
)

// HTTPIntegration adds HTTP API capabilities to the Enhanced MCP Server
type HTTPIntegration struct {
	server        *EnhancedMCPServer
	configAPI     *ConfigurationAPI
	router        *mux.Router
	httpServer    *http.Server
	configDir     string
	listenAddress string
}

// NewHTTPIntegration creates a new HTTP integration for the MCP server
func NewHTTPIntegration(mcpServer *EnhancedMCPServer, configDir, listenAddress string) (*HTTPIntegration, error) {
	// Create configuration API
	configAPI, err := NewConfigurationAPI(configDir, mcpServer.authManager, mcpServer.structuredLogger)
	if err != nil {
		return nil, fmt.Errorf("failed to create configuration API: %w", err)
	}

	// Create router
	router := mux.NewRouter()

	// Create HTTP server
	httpServer := &http.Server{
		Addr:         listenAddress,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	integration := &HTTPIntegration{
		server:        mcpServer,
		configAPI:     configAPI,
		router:        router,
		httpServer:    httpServer,
		configDir:     configDir,
		listenAddress: listenAddress,
	}

	// Register API routes
	integration.setupRoutes()

	return integration, nil
}

// setupRoutes configures all HTTP routes
func (hi *HTTPIntegration) setupRoutes() {
	// Health check endpoint (no auth required)
	hi.router.HandleFunc("/health", hi.configAPI.handleHealthCheck).Methods("GET")

	// API routes with authentication
	apiRouter := hi.router.PathPrefix("/api").Subrouter()
	hi.configAPI.RegisterRoutes(apiRouter)

	// Static file serving for UI (if needed in future)
	// hi.router.PathPrefix("/ui/").Handler(http.StripPrefix("/ui/", http.FileServer(http.Dir("./ui/dist/"))))

	// Root endpoint
	hi.router.HandleFunc("/", hi.handleRoot).Methods("GET")
}

// handleRoot provides basic information about the API
func (hi *HTTPIntegration) handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{
		"service": "Container Use MCP Server",
		"version": "1.0.0",
		"endpoints": {
			"health": "/health",
			"configuration": "/api/configuration",
			"global_config": "/api/configuration/global",
			"repository_config": "/api/configuration/repository/{id}",
			"roles": "/api/roles",
			"users": "/api/users",
			"teams": "/api/teams",
			"audit": "/api/audit",
			"permissions": "/api/permissions"
		},
		"timestamp": "%s"
	}`, time.Now().UTC().Format(time.RFC3339))
}

// Start starts the HTTP server
func (hi *HTTPIntegration) Start(ctx context.Context) error {
	hi.server.structuredLogger.LogSystemEvent(ctx, "http_server_starting", map[string]interface{}{
		"listen_address": hi.listenAddress,
		"config_dir":     hi.configDir,
	})

	go func() {
		if err := hi.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			hi.server.structuredLogger.LogError(ctx, "http_server_error", err, map[string]interface{}{
				"listen_address": hi.listenAddress,
			})
		}
	}()

	hi.server.structuredLogger.LogSystemEvent(ctx, "http_server_started", map[string]interface{}{
		"listen_address": hi.listenAddress,
	})

	return nil
}

// Stop gracefully stops the HTTP server
func (hi *HTTPIntegration) Stop(ctx context.Context) error {
	hi.server.structuredLogger.LogSystemEvent(ctx, "http_server_stopping", map[string]interface{}{
		"listen_address": hi.listenAddress,
	})

	// Create context with timeout for graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := hi.httpServer.Shutdown(shutdownCtx); err != nil {
		hi.server.structuredLogger.LogError(ctx, "http_server_shutdown_error", err, map[string]interface{}{
			"listen_address": hi.listenAddress,
		})
		return err
	}

	hi.server.structuredLogger.LogSystemEvent(ctx, "http_server_stopped", map[string]interface{}{
		"listen_address": hi.listenAddress,
	})

	return nil
}

// GetListenAddress returns the HTTP server listen address
func (hi *HTTPIntegration) GetListenAddress() string {
	return hi.listenAddress
}

// GetConfigAPI returns the configuration API instance
func (hi *HTTPIntegration) GetConfigAPI() *ConfigurationAPI {
	return hi.configAPI
}

// EnhancedMCPServerWithHTTP extends EnhancedMCPServer with HTTP capabilities
type EnhancedMCPServerWithHTTP struct {
	*EnhancedMCPServer
	httpIntegration *HTTPIntegration
}

// NewEnhancedMCPServerWithHTTP creates a new enhanced MCP server with HTTP API
func NewEnhancedMCPServerWithHTTP(name, version string, authConfig *AuthConfig, configDir, httpListenAddr string, opts ...server.ServerOption) (*EnhancedMCPServerWithHTTP, error) {
	// Create base enhanced MCP server
	baseServer, err := NewEnhancedMCPServer(name, version, authConfig, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create base MCP server: %w", err)
	}

	// Ensure config directory exists and is absolute
	if !filepath.IsAbs(configDir) {
		configDir, err = filepath.Abs(configDir)
		if err != nil {
			return nil, fmt.Errorf("failed to get absolute config directory path: %w", err)
		}
	}

	// Create HTTP integration
	httpIntegration, err := NewHTTPIntegration(baseServer, configDir, httpListenAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP integration: %w", err)
	}

	return &EnhancedMCPServerWithHTTP{
		EnhancedMCPServer: baseServer,
		httpIntegration:   httpIntegration,
	}, nil
}

// StartHTTPServer starts the HTTP API server
func (server *EnhancedMCPServerWithHTTP) StartHTTPServer(ctx context.Context) error {
	return server.httpIntegration.Start(ctx)
}

// StopHTTPServer stops the HTTP API server
func (server *EnhancedMCPServerWithHTTP) StopHTTPServer(ctx context.Context) error {
	return server.httpIntegration.Stop(ctx)
}

// GetHTTPIntegration returns the HTTP integration instance
func (server *EnhancedMCPServerWithHTTP) GetHTTPIntegration() *HTTPIntegration {
	return server.httpIntegration
}

// GetConfigurationAPI returns the configuration API instance
func (server *EnhancedMCPServerWithHTTP) GetConfigurationAPI() *ConfigurationAPI {
	return server.httpIntegration.GetConfigAPI()
}
