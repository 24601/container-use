package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// TeamConfigurationManager handles team-scoped configuration operations
type TeamConfigurationManager struct {
	configStore      *ConfigurationStore
	structuredLogger *StructuredLogger
	mu               sync.RWMutex
	teamConfigs      map[string]*TeamConfiguration
	sharedRepos      map[string]*SharedRepositoryConfig
}

// TeamConfiguration represents team-specific configuration with inheritance
type TeamConfiguration struct {
	TeamID       string                              `json:"teamId"`
	Name         string                              `json:"name"`
	Global       *GlobalConfiguration                `json:"global,omitempty"` // Team's global overrides
	Repositories map[string]*RepositoryConfiguration `json:"repositories"`     // Team's repository configs
	SharedRepos  []string                            `json:"sharedRepos"`      // Repository IDs shared with this team
	Permissions  *TeamPermissions                    `json:"permissions"`      // Team-specific permissions
	Inheritance  *ConfigurationInheritance           `json:"inheritance"`      // Inheritance settings
	Metadata     *TeamConfigurationMetadata          `json:"metadata"`         // Team config metadata
}

// SharedRepositoryConfig represents a repository shared between teams
type SharedRepositoryConfig struct {
	RepositoryID    string                         `json:"repositoryId"`
	OwnerTeamID     string                         `json:"ownerTeamId"`
	SharedWithTeams map[string]*SharingPermissions `json:"sharedWithTeams"`
	Configuration   *RepositoryConfiguration       `json:"configuration"`
	CreatedAt       time.Time                      `json:"createdAt"`
	UpdatedAt       time.Time                      `json:"updatedAt"`
}

// SharingPermissions defines what permissions a team has on a shared repository
type SharingPermissions struct {
	CanRead   bool `json:"canRead"`
	CanWrite  bool `json:"canWrite"`
	CanShare  bool `json:"canShare"`  // Can share with other teams
	CanRevoke bool `json:"canRevoke"` // Can revoke sharing
}

// TeamPermissions defines team-level permission overrides
type TeamPermissions struct {
	AllowGlobalOverrides      bool     `json:"allowGlobalOverrides"`
	AllowRepositorySharing    bool     `json:"allowRepositorySharing"`
	AllowCrossTeamAccess      bool     `json:"allowCrossTeamAccess"`
	RestrictedMCPServers      []string `json:"restrictedMcpServers,omitempty"`
	MaxRepositories           int      `json:"maxRepositories"`
	MaxSharedRepositories     int      `json:"maxSharedRepositories"`
	RequireApprovalForSharing bool     `json:"requireApprovalForSharing"`
}

// ConfigurationInheritance defines how team configurations inherit from global settings
type ConfigurationInheritance struct {
	InheritGlobalMCPServers bool                         `json:"inheritGlobalMcpServers"`
	InheritGlobalSecurity   bool                         `json:"inheritGlobalSecurity"`
	InheritGlobalUI         bool                         `json:"inheritGlobalUi"`
	InheritGlobalFeatures   bool                         `json:"inheritGlobalFeatures"`
	Overrides               *ConfigurationOverridePolicy `json:"overrides"`
}

// ConfigurationOverridePolicy defines which settings can be overridden
type ConfigurationOverridePolicy struct {
	AllowMCPServerOverrides bool `json:"allowMcpServerOverrides"`
	AllowSecurityOverrides  bool `json:"allowSecurityOverrides"`
	AllowUIOverrides        bool `json:"allowUiOverrides"`
	AllowFeatureOverrides   bool `json:"allowFeatureOverrides"`
}

// TeamConfigurationMetadata holds metadata for team configuration
type TeamConfigurationMetadata struct {
	CreatedAt           time.Time            `json:"createdAt"`
	UpdatedAt           time.Time            `json:"updatedAt"`
	LastSyncAt          time.Time            `json:"lastSyncAt"`
	Version             string               `json:"version"`
	ConfigurationHash   string               `json:"configurationHash"`
	InheritanceVersion  string               `json:"inheritanceVersion"`
	SharedRepoCount     int                  `json:"sharedRepoCount"`
	MemberCount         int                  `json:"memberCount"`
	LastModifiedBy      string               `json:"lastModifiedBy"`
	ConflictResolutions []ConflictResolution `json:"conflictResolutions,omitempty"`
}

// ConflictResolution tracks how configuration conflicts were resolved
type ConflictResolution struct {
	Timestamp     time.Time   `json:"timestamp"`
	ConflictType  string      `json:"conflictType"`
	Resolution    string      `json:"resolution"`
	ResolvedBy    string      `json:"resolvedBy"`
	OriginalValue interface{} `json:"originalValue"`
	NewValue      interface{} `json:"newValue"`
	Reason        string      `json:"reason"`
}

// NewTeamConfigurationManager creates a new team configuration manager
func NewTeamConfigurationManager(configStore *ConfigurationStore, logger *StructuredLogger) *TeamConfigurationManager {
	return &TeamConfigurationManager{
		configStore:      configStore,
		structuredLogger: logger,
		teamConfigs:      make(map[string]*TeamConfiguration),
		sharedRepos:      make(map[string]*SharedRepositoryConfig),
	}
}

// LoadTeamConfigurations loads all team configurations from storage
func (tcm *TeamConfigurationManager) LoadTeamConfigurations() error {
	tcm.mu.Lock()
	defer tcm.mu.Unlock()

	// Load team configurations
	teamsDir := filepath.Join(tcm.configStore.configDir, "teams", "shared")
	if _, err := os.Stat(teamsDir); os.IsNotExist(err) {
		// Create teams directory if it doesn't exist
		if err := os.MkdirAll(teamsDir, 0755); err != nil {
			return fmt.Errorf("failed to create teams directory: %w", err)
		}
		return nil
	}

	// Load each team's configuration
	files, err := os.ReadDir(teamsDir)
	if err != nil {
		return fmt.Errorf("failed to read teams directory: %w", err)
	}

	for _, file := range files {
		if !file.IsDir() {
			continue
		}

		teamID := file.Name()
		if err := tcm.loadTeamConfiguration(teamID); err != nil {
			tcm.structuredLogger.LogWarning(context.Background(), "failed_to_load_team_config", map[string]interface{}{
				"team_id": teamID,
				"error":   err.Error(),
			})
			continue
		}
	}

	// Load shared repository configurations
	if err := tcm.loadSharedRepositories(); err != nil {
		return fmt.Errorf("failed to load shared repositories: %w", err)
	}

	return nil
}

// loadTeamConfiguration loads a specific team's configuration
func (tcm *TeamConfigurationManager) loadTeamConfiguration(teamID string) error {
	teamDir := filepath.Join(tcm.configStore.configDir, "teams", "shared", teamID)
	configFile := filepath.Join(teamDir, "config.json")

	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		// Initialize default team configuration
		return tcm.initializeTeamConfiguration(teamID)
	}

	data, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("failed to read team config file: %w", err)
	}

	var teamConfig TeamConfiguration
	if err := json.Unmarshal(data, &teamConfig); err != nil {
		return fmt.Errorf("failed to parse team config: %w", err)
	}

	tcm.teamConfigs[teamID] = &teamConfig
	return nil
}

// initializeTeamConfiguration creates a default configuration for a new team
func (tcm *TeamConfigurationManager) initializeTeamConfiguration(teamID string) error {
	// Get team info from main config store
	team := tcm.configStore.teams[teamID]
	if team == nil {
		return fmt.Errorf("team %s not found in main config store", teamID)
	}

	now := time.Now()
	teamConfig := &TeamConfiguration{
		TeamID:       teamID,
		Name:         team.Name,
		Repositories: make(map[string]*RepositoryConfiguration),
		SharedRepos:  []string{},
		Permissions: &TeamPermissions{
			AllowGlobalOverrides:      true,
			AllowRepositorySharing:    true,
			AllowCrossTeamAccess:      false,
			MaxRepositories:           50,
			MaxSharedRepositories:     10,
			RequireApprovalForSharing: false,
		},
		Inheritance: &ConfigurationInheritance{
			InheritGlobalMCPServers: true,
			InheritGlobalSecurity:   true,
			InheritGlobalUI:         true,
			InheritGlobalFeatures:   true,
			Overrides: &ConfigurationOverridePolicy{
				AllowMCPServerOverrides: true,
				AllowSecurityOverrides:  false, // Teams can't override security by default
				AllowUIOverrides:        true,
				AllowFeatureOverrides:   true,
			},
		},
		Metadata: &TeamConfigurationMetadata{
			CreatedAt:          now,
			UpdatedAt:          now,
			LastSyncAt:         now,
			Version:            "1.0.0",
			InheritanceVersion: "1.0.0",
			SharedRepoCount:    0,
			MemberCount:        len(team.Members),
			LastModifiedBy:     "system",
		},
	}

	tcm.teamConfigs[teamID] = teamConfig
	return tcm.saveTeamConfiguration(teamID)
}

// GetTeamConfiguration retrieves a team's effective configuration with inheritance applied
func (tcm *TeamConfigurationManager) GetTeamConfiguration(teamID string) (*Configuration, error) {
	tcm.mu.RLock()
	defer tcm.mu.RUnlock()

	teamConfig := tcm.teamConfigs[teamID]
	if teamConfig == nil {
		return nil, fmt.Errorf("team configuration not found: %s", teamID)
	}

	// Build effective configuration with inheritance
	effectiveConfig := &Configuration{
		Version:      tcm.configStore.metadata.Version,
		Repositories: make(map[string]*RepositoryConfiguration),
		Roles:        tcm.configStore.roles,
		Users:        tcm.configStore.users,
		Teams:        tcm.configStore.teams,
		Metadata:     tcm.configStore.metadata,
	}

	// Apply inheritance for global configuration
	effectiveConfig.Global = tcm.buildEffectiveGlobalConfig(teamConfig)

	// Apply team's repository configurations
	for repoID, repoConfig := range teamConfig.Repositories {
		effectiveConfig.Repositories[repoID] = repoConfig
	}

	// Add shared repository configurations
	for _, repoID := range teamConfig.SharedRepos {
		if sharedRepo := tcm.sharedRepos[repoID]; sharedRepo != nil {
			// Check if team has access to this shared repository
			if sharing, exists := sharedRepo.SharedWithTeams[teamID]; exists && sharing.CanRead {
				effectiveConfig.Repositories[repoID] = sharedRepo.Configuration
			}
		}
	}

	return effectiveConfig, nil
}

// buildEffectiveGlobalConfig builds the effective global configuration with inheritance
func (tcm *TeamConfigurationManager) buildEffectiveGlobalConfig(teamConfig *TeamConfiguration) *GlobalConfiguration {
	// Start with global configuration as base
	global := &GlobalConfiguration{}
	if tcm.configStore.globalConfig != nil {
		// Deep copy global config
		data, _ := json.Marshal(tcm.configStore.globalConfig)
		json.Unmarshal(data, global)
	}

	if teamConfig.Inheritance == nil {
		return global
	}

	// Apply team overrides based on inheritance settings
	if teamConfig.Global != nil {
		// MCP Server overrides
		if teamConfig.Inheritance.Overrides.AllowMCPServerOverrides && teamConfig.Global.MCPServers != nil {
			if global.MCPServers == nil {
				global.MCPServers = make(map[string]*MCPServerConfig)
			}
			for name, config := range teamConfig.Global.MCPServers {
				global.MCPServers[name] = config
			}
		}

		// UI overrides
		if teamConfig.Inheritance.Overrides.AllowUIOverrides && teamConfig.Global.UI != nil {
			global.UI = teamConfig.Global.UI
		}

		// Feature overrides
		if teamConfig.Inheritance.Overrides.AllowFeatureOverrides && teamConfig.Global.Features != nil {
			global.Features = teamConfig.Global.Features
		}

		// Security overrides (typically restricted)
		if teamConfig.Inheritance.Overrides.AllowSecurityOverrides && teamConfig.Global.Security != nil {
			global.Security = teamConfig.Global.Security
		}
	}

	return global
}

// ShareRepository shares a repository with another team
func (tcm *TeamConfigurationManager) ShareRepository(ownerTeamID, repoID, targetTeamID string, permissions *SharingPermissions, sharedBy string) error {
	tcm.mu.Lock()
	defer tcm.mu.Unlock()

	// Validate owner team exists and has the repository
	ownerConfig := tcm.teamConfigs[ownerTeamID]
	if ownerConfig == nil {
		return fmt.Errorf("owner team not found: %s", ownerTeamID)
	}

	repoConfig := ownerConfig.Repositories[repoID]
	if repoConfig == nil {
		return fmt.Errorf("repository not found in owner team: %s", repoID)
	}

	// Validate target team exists
	targetConfig := tcm.teamConfigs[targetTeamID]
	if targetConfig == nil {
		return fmt.Errorf("target team not found: %s", targetTeamID)
	}

	// Check permissions
	if !ownerConfig.Permissions.AllowRepositorySharing {
		return fmt.Errorf("repository sharing not allowed for team: %s", ownerTeamID)
	}

	// Create or update shared repository configuration
	sharedRepoKey := fmt.Sprintf("%s/%s", ownerTeamID, repoID)
	sharedRepo := tcm.sharedRepos[sharedRepoKey]

	if sharedRepo == nil {
		// Create new shared repository
		sharedRepo = &SharedRepositoryConfig{
			RepositoryID:    repoID,
			OwnerTeamID:     ownerTeamID,
			SharedWithTeams: make(map[string]*SharingPermissions),
			Configuration:   repoConfig,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		tcm.sharedRepos[sharedRepoKey] = sharedRepo
	}

	// Add sharing permissions
	sharedRepo.SharedWithTeams[targetTeamID] = permissions
	sharedRepo.UpdatedAt = time.Now()

	// Update target team's shared repos list
	if !containsString(targetConfig.SharedRepos, sharedRepoKey) {
		targetConfig.SharedRepos = append(targetConfig.SharedRepos, sharedRepoKey)
	}

	// Update metadata
	targetConfig.Metadata.UpdatedAt = time.Now()
	targetConfig.Metadata.LastModifiedBy = sharedBy
	targetConfig.Metadata.SharedRepoCount = len(targetConfig.SharedRepos)

	// Save configurations
	if err := tcm.saveTeamConfiguration(targetTeamID); err != nil {
		return fmt.Errorf("failed to save target team config: %w", err)
	}

	if err := tcm.saveSharedRepository(sharedRepoKey); err != nil {
		return fmt.Errorf("failed to save shared repository config: %w", err)
	}

	// Log the sharing action
	tcm.structuredLogger.LogAudit(context.Background(), "repository_shared", map[string]interface{}{
		"owner_team_id":  ownerTeamID,
		"target_team_id": targetTeamID,
		"repository_id":  repoID,
		"shared_by":      sharedBy,
		"permissions":    permissions,
	})

	return nil
}

// UnshareRepository removes sharing of a repository with a team
func (tcm *TeamConfigurationManager) UnshareRepository(ownerTeamID, repoID, targetTeamID string, unsharedBy string) error {
	tcm.mu.Lock()
	defer tcm.mu.Unlock()

	sharedRepoKey := fmt.Sprintf("%s/%s", ownerTeamID, repoID)
	sharedRepo := tcm.sharedRepos[sharedRepoKey]

	if sharedRepo == nil {
		return fmt.Errorf("shared repository not found: %s", sharedRepoKey)
	}

	// Remove sharing permissions
	delete(sharedRepo.SharedWithTeams, targetTeamID)
	sharedRepo.UpdatedAt = time.Now()

	// Update target team's shared repos list
	targetConfig := tcm.teamConfigs[targetTeamID]
	if targetConfig != nil {
		targetConfig.SharedRepos = removeString(targetConfig.SharedRepos, sharedRepoKey)
		targetConfig.Metadata.UpdatedAt = time.Now()
		targetConfig.Metadata.LastModifiedBy = unsharedBy
		targetConfig.Metadata.SharedRepoCount = len(targetConfig.SharedRepos)

		if err := tcm.saveTeamConfiguration(targetTeamID); err != nil {
			return fmt.Errorf("failed to save target team config: %w", err)
		}
	}

	// If no teams have access, remove shared repository
	if len(sharedRepo.SharedWithTeams) == 0 {
		delete(tcm.sharedRepos, sharedRepoKey)
		os.Remove(tcm.getSharedRepositoryPath(sharedRepoKey))
	} else {
		if err := tcm.saveSharedRepository(sharedRepoKey); err != nil {
			return fmt.Errorf("failed to save shared repository config: %w", err)
		}
	}

	// Log the unsharing action
	tcm.structuredLogger.LogAudit(context.Background(), "repository_unshared", map[string]interface{}{
		"owner_team_id":  ownerTeamID,
		"target_team_id": targetTeamID,
		"repository_id":  repoID,
		"unshared_by":    unsharedBy,
	})

	return nil
}

// UpdateTeamConfiguration updates a team's configuration
func (tcm *TeamConfigurationManager) UpdateTeamConfiguration(teamID string, updates *TeamConfiguration, updatedBy string) error {
	tcm.mu.Lock()
	defer tcm.mu.Unlock()

	existingConfig := tcm.teamConfigs[teamID]
	if existingConfig == nil {
		return fmt.Errorf("team configuration not found: %s", teamID)
	}

	// Validate updates
	if err := tcm.validateTeamConfiguration(updates); err != nil {
		return fmt.Errorf("invalid team configuration: %w", err)
	}

	// Apply updates while preserving metadata
	updates.Metadata = existingConfig.Metadata
	updates.Metadata.UpdatedAt = time.Now()
	updates.Metadata.LastModifiedBy = updatedBy

	// Check for conflicts and resolve them
	conflicts := tcm.detectConfigurationConflicts(existingConfig, updates)
	if len(conflicts) > 0 {
		if err := tcm.resolveConfigurationConflicts(updates, conflicts, updatedBy); err != nil {
			return fmt.Errorf("failed to resolve configuration conflicts: %w", err)
		}
	}

	// Update configuration
	tcm.teamConfigs[teamID] = updates

	// Save to disk
	if err := tcm.saveTeamConfiguration(teamID); err != nil {
		return fmt.Errorf("failed to save team configuration: %w", err)
	}

	// Log the update
	tcm.structuredLogger.LogAudit(context.Background(), "team_configuration_updated", map[string]interface{}{
		"team_id":    teamID,
		"updated_by": updatedBy,
		"conflicts":  len(conflicts),
	})

	return nil
}

// Helper functions

func (tcm *TeamConfigurationManager) saveTeamConfiguration(teamID string) error {
	teamConfig := tcm.teamConfigs[teamID]
	if teamConfig == nil {
		return fmt.Errorf("team configuration not found: %s", teamID)
	}

	teamDir := filepath.Join(tcm.configStore.configDir, "teams", "shared", teamID)
	if err := os.MkdirAll(teamDir, 0755); err != nil {
		return fmt.Errorf("failed to create team directory: %w", err)
	}

	configFile := filepath.Join(teamDir, "config.json")
	data, err := json.MarshalIndent(teamConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal team config: %w", err)
	}

	return os.WriteFile(configFile, data, 0644)
}

func (tcm *TeamConfigurationManager) loadSharedRepositories() error {
	sharedDir := filepath.Join(tcm.configStore.configDir, "teams", "shared-repos")
	if _, err := os.Stat(sharedDir); os.IsNotExist(err) {
		return nil // No shared repositories yet
	}

	files, err := os.ReadDir(sharedDir)
	if err != nil {
		return fmt.Errorf("failed to read shared repositories directory: %w", err)
	}

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".json") {
			continue
		}

		sharedRepoKey := strings.TrimSuffix(file.Name(), ".json")
		sharedRepoKey = strings.ReplaceAll(sharedRepoKey, "_", "/") // Convert back from filename

		data, err := os.ReadFile(filepath.Join(sharedDir, file.Name()))
		if err != nil {
			continue
		}

		var sharedRepo SharedRepositoryConfig
		if err := json.Unmarshal(data, &sharedRepo); err != nil {
			continue
		}

		tcm.sharedRepos[sharedRepoKey] = &sharedRepo
	}

	return nil
}

func (tcm *TeamConfigurationManager) saveSharedRepository(sharedRepoKey string) error {
	sharedRepo := tcm.sharedRepos[sharedRepoKey]
	if sharedRepo == nil {
		return fmt.Errorf("shared repository not found: %s", sharedRepoKey)
	}

	sharedDir := filepath.Join(tcm.configStore.configDir, "teams", "shared-repos")
	if err := os.MkdirAll(sharedDir, 0755); err != nil {
		return fmt.Errorf("failed to create shared repositories directory: %w", err)
	}

	filename := strings.ReplaceAll(sharedRepoKey, "/", "_") + ".json"
	filePath := filepath.Join(sharedDir, filename)

	data, err := json.MarshalIndent(sharedRepo, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal shared repository config: %w", err)
	}

	return os.WriteFile(filePath, data, 0644)
}

func (tcm *TeamConfigurationManager) getSharedRepositoryPath(sharedRepoKey string) string {
	sharedDir := filepath.Join(tcm.configStore.configDir, "teams", "shared-repos")
	filename := strings.ReplaceAll(sharedRepoKey, "/", "_") + ".json"
	return filepath.Join(sharedDir, filename)
}

func (tcm *TeamConfigurationManager) validateTeamConfiguration(config *TeamConfiguration) error {
	if config.TeamID == "" {
		return fmt.Errorf("team ID is required")
	}

	if config.Name == "" {
		return fmt.Errorf("team name is required")
	}

	if config.Permissions != nil {
		if config.Permissions.MaxRepositories < 0 {
			return fmt.Errorf("max repositories must be non-negative")
		}
		if config.Permissions.MaxSharedRepositories < 0 {
			return fmt.Errorf("max shared repositories must be non-negative")
		}
	}

	return nil
}

func (tcm *TeamConfigurationManager) detectConfigurationConflicts(existing, updated *TeamConfiguration) []ConflictResolution {
	var conflicts []ConflictResolution

	// Check for version conflicts
	if existing.Metadata.Version != updated.Metadata.Version {
		conflicts = append(conflicts, ConflictResolution{
			Timestamp:     time.Now(),
			ConflictType:  "version_mismatch",
			OriginalValue: existing.Metadata.Version,
			NewValue:      updated.Metadata.Version,
		})
	}

	// Check for concurrent modifications
	if updated.Metadata.UpdatedAt.Before(existing.Metadata.UpdatedAt) {
		conflicts = append(conflicts, ConflictResolution{
			Timestamp:     time.Now(),
			ConflictType:  "concurrent_modification",
			OriginalValue: existing.Metadata.UpdatedAt,
			NewValue:      updated.Metadata.UpdatedAt,
		})
	}

	return conflicts
}

func (tcm *TeamConfigurationManager) resolveConfigurationConflicts(config *TeamConfiguration, conflicts []ConflictResolution, resolvedBy string) error {
	for i, conflict := range conflicts {
		switch conflict.ConflictType {
		case "version_mismatch":
			// Use last-writer-wins for version conflicts
			conflict.Resolution = "last_writer_wins"
			conflict.ResolvedBy = resolvedBy
			conflict.Reason = "Automatic resolution using last-writer-wins strategy"

		case "concurrent_modification":
			// Use timestamp comparison
			conflict.Resolution = "timestamp_comparison"
			conflict.ResolvedBy = resolvedBy
			conflict.Reason = "Automatic resolution using timestamp comparison"

		default:
			return fmt.Errorf("unknown conflict type: %s", conflict.ConflictType)
		}

		conflicts[i] = conflict
	}

	// Record conflict resolutions in metadata
	config.Metadata.ConflictResolutions = append(config.Metadata.ConflictResolutions, conflicts...)

	return nil
}

// Utility functions

func removeString(slice []string, item string) []string {
	result := make([]string, 0, len(slice))
	for _, s := range slice {
		if s != item {
			result = append(result, s)
		}
	}
	return result
}
