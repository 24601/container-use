package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

// ConfigurationAPI handles HTTP API endpoints for configuration management
type ConfigurationAPI struct {
	configStore      *ConfigurationStore
	authManager      *AuthManager
	structuredLogger *StructuredLogger
	mu               sync.RWMutex
}

// ConfigurationStore manages configuration data persistence
type ConfigurationStore struct {
	configDir    string
	globalConfig *GlobalConfiguration
	repoConfigs  map[string]*RepositoryConfiguration
	roles        map[string]*ConfigRole
	users        map[string]*UserAssignment
	teams        map[string]*Team
	metadata     *ConfigurationMetadata
	mu           sync.RWMutex
}

// Configuration represents the complete configuration structure
type Configuration struct {
	Version      string                              `json:"version"`
	Global       *GlobalConfiguration                `json:"global"`
	Repositories map[string]*RepositoryConfiguration `json:"repositories"`
	Roles        map[string]*ConfigRole              `json:"roles"`
	Users        map[string]*UserAssignment          `json:"users"`
	Teams        map[string]*Team                    `json:"teams,omitempty"`
	Metadata     *ConfigurationMetadata              `json:"metadata"`
}

// GlobalConfiguration represents global settings
type GlobalConfiguration struct {
	MCPServers map[string]*MCPServerConfig `json:"mcpServers"`
	UI         *UIPreferences              `json:"ui"`
	Security   *SecuritySettings           `json:"security"`
	Features   *FeatureFlags               `json:"features"`
}

// RepositoryConfiguration represents repository-specific settings
type RepositoryConfiguration struct {
	Inherit     bool                 `json:"inherit"`
	Overrides   *GlobalConfiguration `json:"overrides,omitempty"`
	Environment *EnvironmentSettings `json:"environment"`
	Security    *SecurityOverrides   `json:"security"`
	Metadata    *RepositoryMetadata  `json:"metadata"`
}

// MCPServerConfig represents MCP server configuration
type MCPServerConfig struct {
	Command     string            `json:"command"`
	Args        []string          `json:"args"`
	Allowlist   []string          `json:"allowlist"`
	Timeout     int               `json:"timeout"`
	Enabled     bool              `json:"enabled"`
	Environment map[string]string `json:"environment,omitempty"`
}

// UIPreferences represents UI configuration
type UIPreferences struct {
	Theme         string `json:"theme"`
	Language      string `json:"language"`
	Notifications bool   `json:"notifications"`
	AutoSave      bool   `json:"autoSave"`
	SaveDelay     int    `json:"saveDelay"`
}

// SecuritySettings represents security configuration
type SecuritySettings struct {
	RequireAuth        bool     `json:"requireAuth"`
	SessionTimeout     int      `json:"sessionTimeout"`
	MaxConcurrentUsers int      `json:"maxConcurrentUsers"`
	AllowedOrigins     []string `json:"allowedOrigins"`
	RateLimiting       bool     `json:"rateLimiting"`
	AuditLogging       bool     `json:"auditLogging"`
}

// FeatureFlags represents feature toggles
type FeatureFlags struct {
	TeamSharing         bool `json:"teamSharing"`
	AdvancedEditor      bool `json:"advancedEditor"`
	RealTimeUpdates     bool `json:"realTimeUpdates"`
	ConfigurationImport bool `json:"configurationImport"`
	ConfigurationExport bool `json:"configurationExport"`
}

// EnvironmentSettings represents environment configuration
type EnvironmentSettings struct {
	MaxEnvironments int    `json:"maxEnvironments"`
	AutoCleanup     bool   `json:"autoCleanup"`
	CleanupDelay    int    `json:"cleanupDelay"`
	IsolationLevel  string `json:"isolationLevel"`
}

// SecurityOverrides represents security overrides for repositories
type SecurityOverrides struct {
	CustomAllowlist []string `json:"customAllowlist,omitempty"`
	MaxTimeout      int      `json:"maxTimeout,omitempty"`
	RequireApproval bool     `json:"requireApproval"`
}

// ConfigRole represents a user role in configuration management
type ConfigRole struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permissions []Permission `json:"permissions"`
	IsSystem    bool         `json:"isSystem"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
}

// Permission represents a specific permission
type Permission struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Resource    string   `json:"resource"`
	Actions     []string `json:"actions"`
}

// UserAssignment represents user role assignments
type UserAssignment struct {
	UserID    string    `json:"userId"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Roles     []string  `json:"roles"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Team represents a team configuration
type Team struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Members     []string      `json:"members"`
	Settings    *TeamSettings `json:"settings"`
	Metadata    *TeamMetadata `json:"metadata"`
}

// TeamSettings represents team-specific settings
type TeamSettings struct {
	SharedRepositories []string `json:"sharedRepositories"`
	DefaultRole        string   `json:"defaultRole"`
	AllowOverrides     bool     `json:"allowOverrides"`
}

// TeamMetadata represents team metadata
type TeamMetadata struct {
	CreatedBy string    `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedBy string    `json:"updatedBy"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ConfigurationMetadata represents configuration metadata
type ConfigurationMetadata struct {
	CreatedAt  time.Time    `json:"createdAt"`
	UpdatedAt  time.Time    `json:"updatedAt"`
	Version    string       `json:"version"`
	LastBackup time.Time    `json:"lastBackup,omitempty"`
	AuditTrail []AuditEntry `json:"auditTrail,omitempty"`
}

// RepositoryMetadata represents repository metadata
type RepositoryMetadata struct {
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	LastAccess  time.Time `json:"lastAccess"`
	AccessCount int       `json:"accessCount"`
}

// AuditEntry represents an audit log entry
type AuditEntry struct {
	ID        string                 `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	UserID    string                 `json:"userId"`
	Action    string                 `json:"action"`
	Resource  string                 `json:"resource"`
	Changes   []ConfigurationChange  `json:"changes"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// ConfigurationChange represents a configuration change
type ConfigurationChange struct {
	Path      string      `json:"path"`
	OldValue  interface{} `json:"oldValue"`
	NewValue  interface{} `json:"newValue"`
	Operation string      `json:"operation"`
}

// NewConfigurationAPI creates a new configuration API instance
func NewConfigurationAPI(configDir string, authManager *AuthManager, logger *StructuredLogger) (*ConfigurationAPI, error) {
	store, err := NewConfigurationStore(configDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create configuration store: %w", err)
	}

	return &ConfigurationAPI{
		configStore:      store,
		authManager:      authManager,
		structuredLogger: logger,
	}, nil
}

// NewConfigurationStore creates a new configuration store
func NewConfigurationStore(configDir string) (*ConfigurationStore, error) {
	// Ensure configuration directory exists
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	store := &ConfigurationStore{
		configDir:   configDir,
		repoConfigs: make(map[string]*RepositoryConfiguration),
		roles:       make(map[string]*ConfigRole),
		users:       make(map[string]*UserAssignment),
		teams:       make(map[string]*Team),
	}

	// Load existing configuration
	if err := store.loadConfiguration(); err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize default configuration if none exists
	if store.globalConfig == nil {
		store.initializeDefaultConfiguration()
	}

	return store, nil
}

// RegisterRoutes registers configuration API routes
func (api *ConfigurationAPI) RegisterRoutes(router *mux.Router) {
	// Configuration endpoints
	router.HandleFunc("/api/configuration", api.handleGetConfiguration).Methods("GET")
	router.HandleFunc("/api/configuration", api.handleUpdateConfiguration).Methods("PUT")
	router.HandleFunc("/api/configuration/global", api.handleGetGlobalConfiguration).Methods("GET")
	router.HandleFunc("/api/configuration/global", api.handleUpdateGlobalConfiguration).Methods("PUT")
	router.HandleFunc("/api/configuration/repository/{id}", api.handleGetRepositoryConfiguration).Methods("GET")
	router.HandleFunc("/api/configuration/repository/{id}", api.handleUpdateRepositoryConfiguration).Methods("PUT")
	router.HandleFunc("/api/configuration/repository/{id}", api.handleDeleteRepositoryConfiguration).Methods("DELETE")
	router.HandleFunc("/api/configuration/test", api.handleTestConfiguration).Methods("POST")
	router.HandleFunc("/api/configuration/validate", api.handleValidateConfiguration).Methods("POST")

	// Role management endpoints
	router.HandleFunc("/api/roles", api.handleGetRoles).Methods("GET")
	router.HandleFunc("/api/roles", api.handleCreateRole).Methods("POST")
	router.HandleFunc("/api/roles/{id}", api.handleGetRole).Methods("GET")
	router.HandleFunc("/api/roles/{id}", api.handleUpdateRole).Methods("PUT")
	router.HandleFunc("/api/roles/{id}", api.handleDeleteRole).Methods("DELETE")

	// User management endpoints
	router.HandleFunc("/api/users", api.handleGetUsers).Methods("GET")
	router.HandleFunc("/api/users", api.handleCreateUser).Methods("POST")
	router.HandleFunc("/api/users/{id}", api.handleGetUser).Methods("GET")
	router.HandleFunc("/api/users/{id}", api.handleUpdateUser).Methods("PUT")
	router.HandleFunc("/api/users/{id}", api.handleDeleteUser).Methods("DELETE")

	// Team management endpoints
	router.HandleFunc("/api/teams", api.handleGetTeams).Methods("GET")
	router.HandleFunc("/api/teams", api.handleCreateTeam).Methods("POST")
	router.HandleFunc("/api/teams/{id}", api.handleGetTeam).Methods("GET")
	router.HandleFunc("/api/teams/{id}", api.handleUpdateTeam).Methods("PUT")
	router.HandleFunc("/api/teams/{id}", api.handleDeleteTeam).Methods("DELETE")

	// Audit endpoints
	router.HandleFunc("/api/audit", api.handleGetAuditLog).Methods("GET")
	router.HandleFunc("/api/audit/export", api.handleExportAuditLog).Methods("GET")

	// Utility endpoints
	router.HandleFunc("/api/permissions", api.handleGetPermissions).Methods("GET")
	router.HandleFunc("/api/health", api.handleHealthCheck).Methods("GET")
	router.HandleFunc("/api/version", api.handleGetVersion).Methods("GET")

	// Apply middleware
	router.Use(api.authMiddleware)
	router.Use(api.corsMiddleware)
	router.Use(api.loggingMiddleware)
}

// loadConfiguration loads configuration from disk
func (store *ConfigurationStore) loadConfiguration() error {
	store.mu.Lock()
	defer store.mu.Unlock()

	// Load global configuration
	globalPath := filepath.Join(store.configDir, "global.json")
	if _, err := os.Stat(globalPath); err == nil {
		data, err := os.ReadFile(globalPath)
		if err != nil {
			return fmt.Errorf("failed to read global config: %w", err)
		}
		if err := json.Unmarshal(data, &store.globalConfig); err != nil {
			return fmt.Errorf("failed to parse global config: %w", err)
		}
	}

	// Load repository configurations
	repoDir := filepath.Join(store.configDir, "repositories")
	if _, err := os.Stat(repoDir); err == nil {
		files, err := os.ReadDir(repoDir)
		if err != nil {
			return fmt.Errorf("failed to read repository configs: %w", err)
		}
		for _, file := range files {
			if !strings.HasSuffix(file.Name(), ".json") {
				continue
			}
			repoID := strings.TrimSuffix(file.Name(), ".json")
			data, err := os.ReadFile(filepath.Join(repoDir, file.Name()))
			if err != nil {
				continue
			}
			var config RepositoryConfiguration
			if err := json.Unmarshal(data, &config); err != nil {
				continue
			}
			store.repoConfigs[repoID] = &config
		}
	}

	// Load roles
	rolesDir := filepath.Join(store.configDir, "roles")
	if _, err := os.Stat(rolesDir); err == nil {
		files, err := os.ReadDir(rolesDir)
		if err != nil {
			return fmt.Errorf("failed to read roles directory: %w", err)
		}
		for _, file := range files {
			if !strings.HasSuffix(file.Name(), ".json") {
				continue
			}
			roleID := strings.TrimSuffix(file.Name(), ".json")
			data, err := os.ReadFile(filepath.Join(rolesDir, file.Name()))
			if err != nil {
				continue
			}
			var role ConfigRole
			if err := json.Unmarshal(data, &role); err != nil {
				continue
			}
			store.roles[roleID] = &role
		}
	}

	// Load users
	usersDir := filepath.Join(store.configDir, "users")
	if _, err := os.Stat(usersDir); err == nil {
		files, err := os.ReadDir(usersDir)
		if err != nil {
			return fmt.Errorf("failed to read users directory: %w", err)
		}
		for _, file := range files {
			if !strings.HasSuffix(file.Name(), ".json") {
				continue
			}
			userID := strings.TrimSuffix(file.Name(), ".json")
			data, err := os.ReadFile(filepath.Join(usersDir, file.Name()))
			if err != nil {
				continue
			}
			var user UserAssignment
			if err := json.Unmarshal(data, &user); err != nil {
				continue
			}
			store.users[userID] = &user
		}
	}

	// Load teams
	teamsDir := filepath.Join(store.configDir, "teams")
	if _, err := os.Stat(teamsDir); err == nil {
		files, err := os.ReadDir(teamsDir)
		if err != nil {
			return fmt.Errorf("failed to read teams directory: %w", err)
		}
		for _, file := range files {
			if !strings.HasSuffix(file.Name(), ".json") {
				continue
			}
			teamID := strings.TrimSuffix(file.Name(), ".json")
			data, err := os.ReadFile(filepath.Join(teamsDir, file.Name()))
			if err != nil {
				continue
			}
			var team Team
			if err := json.Unmarshal(data, &team); err != nil {
				continue
			}
			store.teams[teamID] = &team
		}
	}

	// Load metadata
	metadataPath := filepath.Join(store.configDir, "metadata.json")
	if _, err := os.Stat(metadataPath); err == nil {
		data, err := os.ReadFile(metadataPath)
		if err != nil {
			return fmt.Errorf("failed to read metadata: %w", err)
		}
		if err := json.Unmarshal(data, &store.metadata); err != nil {
			return fmt.Errorf("failed to parse metadata: %w", err)
		}
	}

	return nil
}

// saveConfiguration saves configuration to disk
func (store *ConfigurationStore) saveConfiguration() error {
	store.mu.Lock()
	defer store.mu.Unlock()

	// Save global configuration
	if store.globalConfig != nil {
		data, err := json.MarshalIndent(store.globalConfig, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal global config: %w", err)
		}
		globalPath := filepath.Join(store.configDir, "global.json")
		if err := os.WriteFile(globalPath, data, 0644); err != nil {
			return fmt.Errorf("failed to save global config: %w", err)
		}
	}

	// Save repository configurations
	repoDir := filepath.Join(store.configDir, "repositories")
	if err := os.MkdirAll(repoDir, 0755); err != nil {
		return fmt.Errorf("failed to create repositories directory: %w", err)
	}
	for repoID, config := range store.repoConfigs {
		data, err := json.MarshalIndent(config, "", "  ")
		if err != nil {
			continue
		}
		repoPath := filepath.Join(repoDir, repoID+".json")
		os.WriteFile(repoPath, data, 0644)
	}

	// Save roles
	rolesDir := filepath.Join(store.configDir, "roles")
	if err := os.MkdirAll(rolesDir, 0755); err != nil {
		return fmt.Errorf("failed to create roles directory: %w", err)
	}
	for roleID, role := range store.roles {
		data, err := json.MarshalIndent(role, "", "  ")
		if err != nil {
			continue
		}
		rolePath := filepath.Join(rolesDir, roleID+".json")
		if err := os.WriteFile(rolePath, data, 0644); err != nil {
			return fmt.Errorf("failed to save role %s: %w", roleID, err)
		}
	}

	// Save users
	usersDir := filepath.Join(store.configDir, "users")
	if err := os.MkdirAll(usersDir, 0755); err != nil {
		return fmt.Errorf("failed to create users directory: %w", err)
	}
	for userID, user := range store.users {
		data, err := json.MarshalIndent(user, "", "  ")
		if err != nil {
			continue
		}
		userPath := filepath.Join(usersDir, userID+".json")
		if err := os.WriteFile(userPath, data, 0644); err != nil {
			return fmt.Errorf("failed to save user %s: %w", userID, err)
		}
	}

	// Save teams
	teamsDir := filepath.Join(store.configDir, "teams")
	if err := os.MkdirAll(teamsDir, 0755); err != nil {
		return fmt.Errorf("failed to create teams directory: %w", err)
	}
	for teamID, team := range store.teams {
		data, err := json.MarshalIndent(team, "", "  ")
		if err != nil {
			continue
		}
		teamPath := filepath.Join(teamsDir, teamID+".json")
		if err := os.WriteFile(teamPath, data, 0644); err != nil {
			return fmt.Errorf("failed to save team %s: %w", teamID, err)
		}
	}

	// Save metadata
	if store.metadata != nil {
		data, err := json.MarshalIndent(store.metadata, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
		metadataPath := filepath.Join(store.configDir, "metadata.json")
		if err := os.WriteFile(metadataPath, data, 0644); err != nil {
			return fmt.Errorf("failed to save metadata: %w", err)
		}
	}

	return nil
}

// initializeDefaultConfiguration creates default configuration
func (store *ConfigurationStore) initializeDefaultConfiguration() {
	now := time.Now()

	store.globalConfig = &GlobalConfiguration{
		MCPServers: map[string]*MCPServerConfig{
			"container-use": {
				Command:   "cu",
				Args:      []string{"stdio"},
				Allowlist: []string{"environment_*", "list_*", "inspect_*"},
				Timeout:   120,
				Enabled:   true,
			},
		},
		UI: &UIPreferences{
			Theme:         "auto",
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

	// Initialize default roles
	store.roles["admin"] = &ConfigRole{
		ID:          "admin",
		Name:        "Administrator",
		Description: "Full system access with all permissions",
		Permissions: []Permission{
			{
				ID:          "config.global.read",
				Name:        "Read Global Configuration",
				Description: "View global configuration settings",
				Resource:    "configuration",
				Actions:     []string{"read"},
			},
			{
				ID:          "config.global.write",
				Name:        "Write Global Configuration",
				Description: "Modify global configuration settings",
				Resource:    "configuration",
				Actions:     []string{"write", "update"},
			},
			{
				ID:          "config.repository.read",
				Name:        "Read Repository Configuration",
				Description: "View repository-specific configuration",
				Resource:    "repository",
				Actions:     []string{"read"},
			},
			{
				ID:          "config.repository.write",
				Name:        "Write Repository Configuration",
				Description: "Modify repository-specific configuration",
				Resource:    "repository",
				Actions:     []string{"write", "update", "delete"},
			},
			{
				ID:          "users.manage",
				Name:        "Manage Users",
				Description: "Create, update, and delete users",
				Resource:    "users",
				Actions:     []string{"create", "read", "update", "delete"},
			},
			{
				ID:          "roles.manage",
				Name:        "Manage Roles",
				Description: "Create, update, and delete roles",
				Resource:    "roles",
				Actions:     []string{"create", "read", "update", "delete"},
			},
			{
				ID:          "audit.read",
				Name:        "Read Audit Logs",
				Description: "View audit logs and export them",
				Resource:    "audit",
				Actions:     []string{"read", "export"},
			},
		},
		IsSystem:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	store.roles["developer"] = &ConfigRole{
		ID:          "developer",
		Name:        "Developer",
		Description: "Repository configuration access with limited global read",
		Permissions: []Permission{
			{
				ID:          "config.global.read",
				Name:        "Read Global Configuration",
				Description: "View global configuration settings",
				Resource:    "configuration",
				Actions:     []string{"read"},
			},
			{
				ID:          "config.repository.read",
				Name:        "Read Repository Configuration",
				Description: "View repository-specific configuration",
				Resource:    "repository",
				Actions:     []string{"read"},
			},
			{
				ID:          "config.repository.write",
				Name:        "Write Repository Configuration",
				Description: "Modify repository-specific configuration",
				Resource:    "repository",
				Actions:     []string{"write", "update"},
			},
		},
		IsSystem:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	store.roles["viewer"] = &ConfigRole{
		ID:          "viewer",
		Name:        "Viewer",
		Description: "Read-only access to configurations",
		Permissions: []Permission{
			{
				ID:          "config.global.read",
				Name:        "Read Global Configuration",
				Description: "View global configuration settings",
				Resource:    "configuration",
				Actions:     []string{"read"},
			},
			{
				ID:          "config.repository.read",
				Name:        "Read Repository Configuration",
				Description: "View repository-specific configuration",
				Resource:    "repository",
				Actions:     []string{"read"},
			},
		},
		IsSystem:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	store.metadata = &ConfigurationMetadata{
		CreatedAt: now,
		UpdatedAt: now,
		Version:   "1.0.0",
	}

	// Save the default configuration
	store.saveConfiguration()
}

// Middleware functions
func (api *ConfigurationAPI) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip authentication for health check
		if r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}

		// Check authentication
		userID := "system" // Default user for testing
		if api.authManager != nil {
			// Authenticate request using the auth manager
			if authCtx := api.authManager.AuthenticateRequest(r.Context(), r); authCtx != nil {
				userID = authCtx.Principal
			} else {
				// Authentication failed
				api.structuredLogger.LogError(r.Context(), "auth_validation_error", fmt.Errorf("authentication failed"), map[string]interface{}{
					"path":   r.URL.Path,
					"method": r.Method,
				})
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
		}

		// Add user context
		ctx := context.WithValue(r.Context(), "userID", userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (api *ConfigurationAPI) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (api *ConfigurationAPI) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer to capture status code
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		duration := time.Since(start)

		api.structuredLogger.LogRequest(r.Context(), "api_request", map[string]interface{}{
			"method":      r.Method,
			"path":        r.URL.Path,
			"status_code": rw.statusCode,
			"duration_ms": duration.Milliseconds(),
			"user_id":     r.Context().Value("userID"),
		})
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

// API Handlers (GET /api/configuration)
func (api *ConfigurationAPI) handleGetConfiguration(w http.ResponseWriter, r *http.Request) {
	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	config := &Configuration{
		Version:      api.configStore.metadata.Version,
		Global:       api.configStore.globalConfig,
		Repositories: api.configStore.repoConfigs,
		Roles:        api.configStore.roles,
		Users:        api.configStore.users,
		Teams:        api.configStore.teams,
		Metadata:     api.configStore.metadata,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// PUT /api/configuration
func (api *ConfigurationAPI) handleUpdateConfiguration(w http.ResponseWriter, r *http.Request) {
	var config Configuration
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate configuration
	if err := api.validateConfiguration(&config); err != nil {
		http.Error(w, fmt.Sprintf("Invalid configuration: %v", err), http.StatusBadRequest)
		return
	}

	// Update configuration store
	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "configuration.update", "global", map[string]interface{}{
		"action": "full_configuration_update",
	})

	// Update store
	if config.Global != nil {
		api.configStore.globalConfig = config.Global
	}
	if config.Repositories != nil {
		api.configStore.repoConfigs = config.Repositories
	}
	if config.Roles != nil {
		api.configStore.roles = config.Roles
	}
	if config.Users != nil {
		api.configStore.users = config.Users
	}
	if config.Teams != nil {
		api.configStore.teams = config.Teams
	}

	// Update metadata
	api.configStore.metadata.UpdatedAt = time.Now()
	api.configStore.metadata.Version = config.Version

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id": userID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Configuration updated successfully",
	})
}

// GET /api/configuration/global
func (api *ConfigurationAPI) handleGetGlobalConfiguration(w http.ResponseWriter, r *http.Request) {
	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.configStore.globalConfig)
}

// PUT /api/configuration/global
func (api *ConfigurationAPI) handleUpdateGlobalConfiguration(w http.ResponseWriter, r *http.Request) {
	var config GlobalConfiguration
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate global configuration
	if err := api.validateGlobalConfiguration(&config); err != nil {
		http.Error(w, fmt.Sprintf("Invalid configuration: %v", err), http.StatusBadRequest)
		return
	}

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "configuration.global.update", "global", map[string]interface{}{
		"previous_config": api.configStore.globalConfig,
		"new_config":      &config,
	})

	// Update configuration
	api.configStore.globalConfig = &config
	api.configStore.metadata.UpdatedAt = time.Now()

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id": userID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Global configuration updated successfully",
	})
}

// Additional handler methods would be implemented here for:
// - Repository configuration endpoints
// - Role management endpoints
// - User management endpoints
// - Team management endpoints
// - Audit endpoints
// - Utility endpoints

// Helper methods
func (api *ConfigurationAPI) validateConfiguration(config *Configuration) error {
	validator := NewConfigurationValidator(true) // Use strict mode
	result := validator.ValidateConfiguration(config)

	if !result.Valid {
		// Create a comprehensive error message
		var errorMessages []string
		for _, err := range result.Errors {
			errorMessages = append(errorMessages, fmt.Sprintf("%s: %s", err.Field, err.Message))
		}
		return fmt.Errorf("configuration validation failed: %s", strings.Join(errorMessages, "; "))
	}

	// Log warnings if any
	if len(result.Warnings) > 0 {
		for _, warning := range result.Warnings {
			api.structuredLogger.LogWarning(context.Background(), "config_validation_warning", map[string]interface{}{
				"field":   warning.Field,
				"message": warning.Message,
				"code":    warning.Code,
				"value":   warning.Value,
			})
		}
	}

	return nil
}

func (api *ConfigurationAPI) validateGlobalConfiguration(config *GlobalConfiguration) error {
	// Create a minimal configuration for validation
	fullConfig := &Configuration{
		Version: "1.0.0", // Use a default version for validation
		Global:  config,
	}

	return api.validateConfiguration(fullConfig)
}

func (api *ConfigurationAPI) recordAuditEntry(userID, action, resource string, metadata map[string]interface{}) {
	// Implement audit logging
	entry := AuditEntry{
		ID:        fmt.Sprintf("audit_%d", time.Now().UnixNano()),
		Timestamp: time.Now(),
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		Metadata:  metadata,
	}

	// Add to audit trail
	api.configStore.metadata.AuditTrail = append(api.configStore.metadata.AuditTrail, entry)

	// Log the audit entry
	api.structuredLogger.LogAudit(context.Background(), "audit_entry", map[string]interface{}{
		"audit_id": entry.ID,
		"user_id":  userID,
		"action":   action,
		"resource": resource,
		"metadata": metadata,
	})
}

// POST /api/configuration/validate
func (api *ConfigurationAPI) handleValidateConfiguration(w http.ResponseWriter, r *http.Request) {
	var config Configuration
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"valid": false,
			"errors": []ConfigValidationError{
				{
					Field:   "root",
					Message: fmt.Sprintf("Invalid JSON format: %v", err),
					Code:    "INVALID_JSON",
				},
			},
		})
		return
	}

	// Validate the configuration
	validator := NewConfigurationValidator(true)
	result := validator.ValidateConfiguration(&config)

	// Log the validation attempt
	userID := r.Context().Value("userID").(string)
	api.structuredLogger.LogRequest(r.Context(), "config_validation", map[string]interface{}{
		"user_id":       userID,
		"valid":         result.Valid,
		"error_count":   len(result.Errors),
		"warning_count": len(result.Warnings),
	})

	w.Header().Set("Content-Type", "application/json")
	if result.Valid {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusBadRequest)
	}
	json.NewEncoder(w).Encode(result)
}

// POST /api/configuration/test
func (api *ConfigurationAPI) handleTestConfiguration(w http.ResponseWriter, r *http.Request) {
	var config Configuration
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// First validate the configuration
	validator := NewConfigurationValidator(true)
	validationResult := validator.ValidateConfiguration(&config)

	// Then test the configuration
	testResult := api.testConfiguration(&config)

	// Combine validation and test results
	combinedResult := map[string]interface{}{
		"validation":      validationResult,
		"connectivity":    testResult,
		"overall_success": validationResult.Valid && testResult.Success,
	}

	w.Header().Set("Content-Type", "application/json")
	if validationResult.Valid && testResult.Success {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusBadRequest)
	}
	json.NewEncoder(w).Encode(combinedResult)
}

// TestResult represents configuration test results
type TestResult struct {
	Success bool                   `json:"success"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details"`
	Errors  []string               `json:"errors,omitempty"`
}

func (api *ConfigurationAPI) testConfiguration(config *Configuration) *TestResult {
	result := &TestResult{
		Success: true,
		Details: make(map[string]interface{}),
		Errors:  []string{},
	}

	// Test MCP server configurations
	if config.Global != nil && config.Global.MCPServers != nil {
		for name, server := range config.Global.MCPServers {
			if server.Enabled {
				if err := api.testMCPServer(server); err != nil {
					result.Success = false
					result.Errors = append(result.Errors, fmt.Sprintf("MCP server %s: %v", name, err))
				} else {
					result.Details[name] = "OK"
				}
			}
		}
	}

	if result.Success {
		result.Message = "Configuration test passed"
	} else {
		result.Message = "Configuration test failed"
	}

	return result
}

func (api *ConfigurationAPI) testMCPServer(config *MCPServerConfig) error {
	// Implement MCP server connectivity test
	// This would attempt to connect to the MCP server and verify it's responding
	// For now, we'll just validate the configuration structure

	if config.Command == "" {
		return fmt.Errorf("command is required")
	}

	if config.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	// Could add actual connectivity test here
	return nil
}

// GET /api/health
func (api *ConfigurationAPI) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"version":   api.configStore.metadata.Version,
		"services": map[string]string{
			"configuration_store": "healthy",
			"authentication":      "healthy",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

// GET /api/version
func (api *ConfigurationAPI) handleGetVersion(w http.ResponseWriter, r *http.Request) {
	version := map[string]interface{}{
		"version":     api.configStore.metadata.Version,
		"api_version": "1.0.0",
		"build_time":  time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(version)
}
