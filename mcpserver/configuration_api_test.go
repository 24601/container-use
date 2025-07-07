package mcpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigurationAPI(t *testing.T) {
	// Create temporary directory for test configuration
	tempDir, err := os.MkdirTemp("", "config_test_")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create test logger and auth manager
	logger := NewStructuredLogger("test", "1.0.0")
	authConfig := &AuthConfig{Type: "none"} // No auth for testing
	authManager, err := NewAuthManager(authConfig)
	require.NoError(t, err)

	// Create configuration API
	configAPI, err := NewConfigurationAPI(tempDir, authManager, logger)
	require.NoError(t, err)

	// Create router and register routes
	router := mux.NewRouter()
	configAPI.RegisterRoutes(router)

	t.Run("TestHealthCheck", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/api/health", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)

		var health map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &health)
		require.NoError(t, err)
		assert.Equal(t, "healthy", health["status"])
	})

	t.Run("TestGetVersion", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/api/version", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)

		var version map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &version)
		require.NoError(t, err)
		assert.Equal(t, "1.0.0", version["version"])
		assert.Equal(t, "1.0.0", version["api_version"])
	})

	t.Run("TestGetConfiguration", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/api/configuration", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)

		var config Configuration
		err = json.Unmarshal(rr.Body.Bytes(), &config)
		require.NoError(t, err)
		assert.Equal(t, "1.0.0", config.Version)
		assert.NotNil(t, config.Global)
		assert.NotNil(t, config.Roles)
	})

	t.Run("TestGetGlobalConfiguration", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/api/configuration/global", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)

		var globalConfig GlobalConfiguration
		err = json.Unmarshal(rr.Body.Bytes(), &globalConfig)
		require.NoError(t, err)
		assert.NotNil(t, globalConfig.MCPServers)
		assert.NotNil(t, globalConfig.UI)
		assert.Contains(t, globalConfig.MCPServers, "container-use")
	})

	t.Run("TestUpdateGlobalConfiguration", func(t *testing.T) {
		// Get current configuration
		req, err := http.NewRequest("GET", "/api/configuration/global", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		require.Equal(t, http.StatusOK, rr.Code)

		var originalConfig GlobalConfiguration
		err = json.Unmarshal(rr.Body.Bytes(), &originalConfig)
		require.NoError(t, err)

		// Modify configuration
		updatedConfig := originalConfig
		updatedConfig.UI.Theme = "dark"
		updatedConfig.MCPServers["container-use"].Timeout = 180

		// Update configuration
		configJSON, err := json.Marshal(updatedConfig)
		require.NoError(t, err)

		req, err = http.NewRequest("PUT", "/api/configuration/global", bytes.NewBuffer(configJSON))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)

		var response map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.True(t, response["success"].(bool))

		// Verify changes were saved
		req, err = http.NewRequest("GET", "/api/configuration/global", nil)
		require.NoError(t, err)

		rr = httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		require.Equal(t, http.StatusOK, rr.Code)

		var savedConfig GlobalConfiguration
		err = json.Unmarshal(rr.Body.Bytes(), &savedConfig)
		require.NoError(t, err)
		assert.Equal(t, "dark", savedConfig.UI.Theme)
		assert.Equal(t, 180, savedConfig.MCPServers["container-use"].Timeout)
	})

	t.Run("TestTestConfiguration", func(t *testing.T) {
		testConfig := Configuration{
			Version: "1.0.0",
			Global: &GlobalConfiguration{
				MCPServers: map[string]*MCPServerConfig{
					"test-server": {
						Command:   "test",
						Args:      []string{"stdio"},
						Allowlist: []string{"*"},
						Timeout:   60,
						Enabled:   true,
					},
				},
				UI: &UIPreferences{
					Theme:         "light",
					Language:      "en",
					Notifications: true,
					AutoSave:      true,
					SaveDelay:     5,
				},
			},
		}

		configJSON, err := json.Marshal(testConfig)
		require.NoError(t, err)

		req, err := http.NewRequest("POST", "/api/configuration/test", bytes.NewBuffer(configJSON))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)

		var result TestResult
		err = json.Unmarshal(rr.Body.Bytes(), &result)
		require.NoError(t, err)
		assert.True(t, result.Success)
		assert.NotEmpty(t, result.Message)
	})

	t.Run("TestInvalidConfiguration", func(t *testing.T) {
		invalidConfig := map[string]interface{}{
			"version": "", // Invalid - empty version
			"global": map[string]interface{}{
				"mcpServers": map[string]interface{}{
					"invalid-server": map[string]interface{}{
						"command": "", // Invalid - empty command
						"timeout": -1, // Invalid - negative timeout
					},
				},
			},
		}

		configJSON, err := json.Marshal(invalidConfig)
		require.NoError(t, err)

		req, err := http.NewRequest("PUT", "/api/configuration/global", bytes.NewBuffer(configJSON))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)

		require.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestConfigurationStore(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "store_test_")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	t.Run("TestNewConfigurationStore", func(t *testing.T) {
		store, err := NewConfigurationStore(tempDir)
		require.NoError(t, err)
		assert.NotNil(t, store.globalConfig)
		assert.NotNil(t, store.roles)
		assert.NotNil(t, store.users)
		assert.NotNil(t, store.metadata)

		// Verify default roles were created
		assert.Contains(t, store.roles, "admin")
		assert.Contains(t, store.roles, "developer")
		assert.Contains(t, store.roles, "viewer")
	})

	t.Run("TestLoadAndSaveConfiguration", func(t *testing.T) {
		store, err := NewConfigurationStore(tempDir)
		require.NoError(t, err)

		// Modify configuration
		store.globalConfig.UI.Theme = "dark"
		store.globalConfig.Security.SessionTimeout = 7200

		// Save configuration
		err = store.saveConfiguration()
		require.NoError(t, err)

		// Create new store instance and verify it loads the saved config
		store2, err := NewConfigurationStore(tempDir)
		require.NoError(t, err)
		assert.Equal(t, "dark", store2.globalConfig.UI.Theme)
		assert.Equal(t, 7200, store2.globalConfig.Security.SessionTimeout)
	})

	t.Run("TestRepositoryConfiguration", func(t *testing.T) {
		store, err := NewConfigurationStore(tempDir)
		require.NoError(t, err)

		// Add repository configuration
		repoConfig := &RepositoryConfiguration{
			Inherit: false,
			Environment: &EnvironmentSettings{
				MaxEnvironments: 10,
				AutoCleanup:     true,
				CleanupDelay:    30,
				IsolationLevel:  "container",
			},
			Security: &SecurityOverrides{
				CustomAllowlist: []string{"environment_*", "list_*"},
				MaxTimeout:      300,
				RequireApproval: true,
			},
			Metadata: &RepositoryMetadata{
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				LastAccess:  time.Now(),
				AccessCount: 1,
			},
		}

		store.repoConfigs["test-repo"] = repoConfig

		// Save and reload
		err = store.saveConfiguration()
		require.NoError(t, err)

		store2, err := NewConfigurationStore(tempDir)
		require.NoError(t, err)

		loadedConfig, exists := store2.repoConfigs["test-repo"]
		require.True(t, exists)
		assert.False(t, loadedConfig.Inherit)
		assert.Equal(t, 10, loadedConfig.Environment.MaxEnvironments)
		assert.True(t, loadedConfig.Security.RequireApproval)
	})
}

func TestConfigurationValidation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "validation_test_")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	logger := NewStructuredLogger("test", "1.0.0")
	authConfig := &AuthConfig{Type: "none"}
	authManager, err := NewAuthManager(authConfig)
	require.NoError(t, err)

	configAPI, err := NewConfigurationAPI(tempDir, authManager, logger)
	require.NoError(t, err)

	t.Run("TestValidConfiguration", func(t *testing.T) {
		validConfig := &Configuration{
			Version: "1.0.0",
			Global: &GlobalConfiguration{
				MCPServers: map[string]*MCPServerConfig{
					"test-server": {
						Command:   "test",
						Args:      []string{"stdio"},
						Allowlist: []string{"*"},
						Timeout:   60,
						Enabled:   true,
					},
				},
				UI: &UIPreferences{
					Theme:         "light",
					Language:      "en",
					Notifications: true,
					AutoSave:      true,
					SaveDelay:     5,
				},
			},
		}

		err := configAPI.validateConfiguration(validConfig)
		assert.NoError(t, err)
	})

	t.Run("TestInvalidVersion", func(t *testing.T) {
		invalidConfig := &Configuration{
			Version: "", // Empty version
		}

		err := configAPI.validateConfiguration(invalidConfig)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "version is required")
	})

	t.Run("TestInvalidMCPServer", func(t *testing.T) {
		invalidConfig := &GlobalConfiguration{
			MCPServers: map[string]*MCPServerConfig{
				"invalid-server": {
					Command: "", // Empty command
					Timeout: -1, // Negative timeout
				},
			},
		}

		err := configAPI.validateGlobalConfiguration(invalidConfig)
		assert.Error(t, err)
	})

	t.Run("TestInvalidTheme", func(t *testing.T) {
		invalidConfig := &GlobalConfiguration{
			UI: &UIPreferences{
				Theme: "rainbow", // Invalid theme
			},
		}

		err := configAPI.validateGlobalConfiguration(invalidConfig)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid theme")
	})
}

func TestHTTPIntegration(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "http_test_")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create test MCP server
	authConfig := &AuthConfig{Type: "none"}
	mcpServer, err := NewEnhancedMCPServer("test", "1.0.0", authConfig)
	require.NoError(t, err)

	// Create HTTP integration
	httpIntegration, err := NewHTTPIntegration(mcpServer, tempDir, ":0") // Use random port
	require.NoError(t, err)

	t.Run("TestHTTPIntegrationCreation", func(t *testing.T) {
		assert.NotNil(t, httpIntegration.server)
		assert.NotNil(t, httpIntegration.configAPI)
		assert.NotNil(t, httpIntegration.router)
		assert.NotNil(t, httpIntegration.httpServer)
	})

	t.Run("TestRootEndpoint", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()
		httpIntegration.router.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)

		var response map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, "Container Use MCP Server", response["service"])
		assert.NotNil(t, response["endpoints"])
	})
}

func TestAuditLogging(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "audit_test_")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	logger := NewStructuredLogger("test", "1.0.0")
	authConfig := &AuthConfig{Type: "none"}
	authManager, err := NewAuthManager(authConfig)
	require.NoError(t, err)

	configAPI, err := NewConfigurationAPI(tempDir, authManager, logger)
	require.NoError(t, err)

	t.Run("TestAuditEntryRecording", func(t *testing.T) {
		initialAuditCount := len(configAPI.configStore.metadata.AuditTrail)

		configAPI.recordAuditEntry("test-user", "test.action", "test-resource", map[string]interface{}{
			"test_field": "test_value",
		})

		assert.Equal(t, initialAuditCount+1, len(configAPI.configStore.metadata.AuditTrail))

		lastEntry := configAPI.configStore.metadata.AuditTrail[len(configAPI.configStore.metadata.AuditTrail)-1]
		assert.Equal(t, "test-user", lastEntry.UserID)
		assert.Equal(t, "test.action", lastEntry.Action)
		assert.Equal(t, "test-resource", lastEntry.Resource)
		assert.Equal(t, "test_value", lastEntry.Metadata["test_field"])
	})
}

// Benchmark tests
func BenchmarkConfigurationAPI(b *testing.B) {
	tempDir, err := os.MkdirTemp("", "benchmark_test_")
	require.NoError(b, err)
	defer os.RemoveAll(tempDir)

	logger := NewStructuredLogger("test", "1.0.0")
	authConfig := &AuthConfig{Type: "none"}
	authManager, err := NewAuthManager(authConfig)
	require.NoError(b, err)

	configAPI, err := NewConfigurationAPI(tempDir, authManager, logger)
	require.NoError(b, err)

	router := mux.NewRouter()
	configAPI.RegisterRoutes(router)

	b.Run("GetConfiguration", func(b *testing.B) {
		req, _ := http.NewRequest("GET", "/api/configuration", nil)
		for i := 0; i < b.N; i++ {
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)
		}
	})

	b.Run("GetGlobalConfiguration", func(b *testing.B) {
		req, _ := http.NewRequest("GET", "/api/configuration/global", nil)
		for i := 0; i < b.N; i++ {
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)
		}
	})
}

// Helper functions for testing

func createTestGlobalConfiguration() *GlobalConfiguration {
	return &GlobalConfiguration{
		MCPServers: map[string]*MCPServerConfig{
			"test-server": {
				Command:   "test",
				Args:      []string{"stdio"},
				Allowlist: []string{"environment_*", "list_*"},
				Timeout:   60,
				Enabled:   true,
			},
		},
		UI: &UIPreferences{
			Theme:         "light",
			Language:      "en",
			Notifications: true,
			AutoSave:      true,
			SaveDelay:     5,
		},
		Security: &SecuritySettings{
			RequireAuth:        true,
			SessionTimeout:     3600,
			MaxConcurrentUsers: 100,
			AllowedOrigins:     []string{"*"},
			RateLimiting:       true,
			AuditLogging:       true,
		},
		Features: &FeatureFlags{
			TeamSharing:         true,
			AdvancedEditor:      true,
			RealTimeUpdates:     true,
			ConfigurationImport: true,
			ConfigurationExport: true,
		},
	}
}

func createTestRepositoryConfiguration() *RepositoryConfiguration {
	return &RepositoryConfiguration{
		Inherit: false,
		Environment: &EnvironmentSettings{
			MaxEnvironments: 5,
			AutoCleanup:     true,
			CleanupDelay:    60,
			IsolationLevel:  "container",
		},
		Security: &SecurityOverrides{
			CustomAllowlist: []string{"environment_*"},
			MaxTimeout:      120,
			RequireApproval: false,
		},
		Metadata: &RepositoryMetadata{
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			LastAccess:  time.Now(),
			AccessCount: 1,
		},
	}
}
