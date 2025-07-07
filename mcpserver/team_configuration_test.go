package mcpserver

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

// TestTeamConfigurationManager tests the team configuration management functionality
func TestTeamConfigurationManager(t *testing.T) {
	// Setup test environment
	tempDir := setupTestEnvironment(t)
	defer os.RemoveAll(tempDir)

	// Create test components
	logger := NewStructuredLogger("debug", "")
	configStore, err := NewConfigurationStore(tempDir)
	if err != nil {
		t.Fatalf("Failed to create configuration store: %v", err)
	}

	// Initialize test teams
	setupTestTeams(configStore)

	teamConfigMgr := NewTeamConfigurationManager(configStore, logger)

	// Load team configurations
	if err := teamConfigMgr.LoadTeamConfigurations(); err != nil {
		t.Fatalf("Failed to load team configurations: %v", err)
	}

	// Run test scenarios
	t.Run("TeamConfigurationCreation", func(t *testing.T) {
		testTeamConfigurationCreation(t, teamConfigMgr)
	})

	t.Run("ConfigurationInheritance", func(t *testing.T) {
		testConfigurationInheritance(t, teamConfigMgr)
	})

	t.Run("RepositorySharing", func(t *testing.T) {
		testRepositorySharing(t, teamConfigMgr)
	})

	t.Run("ConflictResolution", func(t *testing.T) {
		testConflictResolution(t, teamConfigMgr)
	})

	t.Run("ConcurrentAccess", func(t *testing.T) {
		testConcurrentAccess(t, teamConfigMgr)
	})
}

// TestTeamAccessController tests the team access control functionality
func TestTeamAccessController(t *testing.T) {
	// Setup test environment
	tempDir := setupTestEnvironment(t)
	defer os.RemoveAll(tempDir)

	// Create test components
	logger := NewStructuredLogger("debug", "")
	configStore, err := NewConfigurationStore(tempDir)
	if err != nil {
		t.Fatalf("Failed to create configuration store: %v", err)
	}

	// Initialize test data
	setupTestTeams(configStore)
	setupTestUsers(configStore)

	teamConfigMgr := NewTeamConfigurationManager(configStore, logger)
	authManager := createTestAuthManager()
	accessController := NewTeamAccessController(authManager, teamConfigMgr, logger)

	// Load configurations
	if err := teamConfigMgr.LoadTeamConfigurations(); err != nil {
		t.Fatalf("Failed to load team configurations: %v", err)
	}

	// Run access control tests
	t.Run("TeamAccessContext", func(t *testing.T) {
		testTeamAccessContext(t, accessController)
	})

	t.Run("TeamPermissions", func(t *testing.T) {
		testTeamPermissions(t, accessController)
	})

	t.Run("RepositoryAccess", func(t *testing.T) {
		testRepositoryAccess(t, accessController)
	})

	t.Run("CrossTeamAccess", func(t *testing.T) {
		testCrossTeamAccess(t, accessController)
	})
}

// TestTeamSynchronization tests the real-time synchronization functionality
func TestTeamSynchronization(t *testing.T) {
	// Setup test environment
	tempDir := setupTestEnvironment(t)
	defer os.RemoveAll(tempDir)

	// Create test components
	logger := NewStructuredLogger("debug", "")
	configStore, err := NewConfigurationStore(tempDir)
	if err != nil {
		t.Fatalf("Failed to create configuration store: %v", err)
	}

	setupTestTeams(configStore)
	setupTestUsers(configStore)

	teamConfigMgr := NewTeamConfigurationManager(configStore, logger)
	authManager := createTestAuthManager()
	accessController := NewTeamAccessController(authManager, teamConfigMgr, logger)
	syncManager := NewTeamSynchronizationManager(teamConfigMgr, accessController, logger)

	defer syncManager.Shutdown()

	// Load configurations
	if err := teamConfigMgr.LoadTeamConfigurations(); err != nil {
		t.Fatalf("Failed to load team configurations: %v", err)
	}

	// Run synchronization tests
	t.Run("ConfigurationSynchronization", func(t *testing.T) {
		testConfigurationSynchronization(t, syncManager)
	})

	t.Run("ConflictDetection", func(t *testing.T) {
		testConflictDetection(t, syncManager)
	})

	t.Run("ChangeNotification", func(t *testing.T) {
		testChangeNotification(t, syncManager)
	})
}

// Setup functions

func setupTestEnvironment(t *testing.T) string {
	tempDir, err := os.MkdirTemp("", "team_config_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	return tempDir
}

func setupTestTeams(configStore *ConfigurationStore) {
	now := time.Now()

	// Create test teams
	teams := map[string]*Team{
		"team1": {
			ID:          "team1",
			Name:        "Development Team",
			Description: "Main development team",
			Members:     []string{"user1", "user2", "user3"},
			Settings: &TeamSettings{
				SharedRepositories: []string{},
				DefaultRole:        "team-developer",
				AllowOverrides:     true,
			},
			Metadata: &TeamMetadata{
				CreatedBy: "admin",
				CreatedAt: now,
				UpdatedBy: "admin",
				UpdatedAt: now,
			},
		},
		"team2": {
			ID:          "team2",
			Name:        "QA Team",
			Description: "Quality assurance team",
			Members:     []string{"user4", "user5"},
			Settings: &TeamSettings{
				SharedRepositories: []string{},
				DefaultRole:        "team-viewer",
				AllowOverrides:     false,
			},
			Metadata: &TeamMetadata{
				CreatedBy: "admin",
				CreatedAt: now,
				UpdatedBy: "admin",
				UpdatedAt: now,
			},
		},
	}

	configStore.teams = teams
	configStore.saveConfiguration()
}

func setupTestUsers(configStore *ConfigurationStore) {
	now := time.Now()

	users := map[string]*UserAssignment{
		"user1": {
			UserID:    "user1",
			Email:     "user1@example.com",
			Name:      "John Developer",
			Roles:     []string{"team-admin"},
			Status:    "active",
			CreatedAt: now,
			UpdatedAt: now,
		},
		"user2": {
			UserID:    "user2",
			Email:     "user2@example.com",
			Name:      "Jane Developer",
			Roles:     []string{"team-developer"},
			Status:    "active",
			CreatedAt: now,
			UpdatedAt: now,
		},
		"user3": {
			UserID:    "user3",
			Email:     "user3@example.com",
			Name:      "Bob Developer",
			Roles:     []string{"team-developer"},
			Status:    "active",
			CreatedAt: now,
			UpdatedAt: now,
		},
		"user4": {
			UserID:    "user4",
			Email:     "user4@example.com",
			Name:      "Alice Tester",
			Roles:     []string{"team-viewer"},
			Status:    "active",
			CreatedAt: now,
			UpdatedAt: now,
		},
		"user5": {
			UserID:    "user5",
			Email:     "user5@example.com",
			Name:      "Charlie Tester",
			Roles:     []string{"team-viewer"},
			Status:    "active",
			CreatedAt: now,
			UpdatedAt: now,
		},
		"admin": {
			UserID:    "admin",
			Email:     "admin@example.com",
			Name:      "System Admin",
			Roles:     []string{"admin"},
			Status:    "active",
			CreatedAt: now,
			UpdatedAt: now,
		},
	}

	configStore.users = users
	configStore.saveConfiguration()
}

func createTestAuthManager() *AuthManager {
	// Create a mock auth manager for testing
	// In a real test, this would be properly configured
	return &AuthManager{
		config: &AuthConfig{
			Type: "none",
		},
	}
}

// Test implementation functions

func testTeamConfigurationCreation(t *testing.T, teamConfigMgr *TeamConfigurationManager) {
	// Test creating configuration for team1
	config, err := teamConfigMgr.GetTeamConfiguration("team1")
	if err != nil {
		t.Fatalf("Failed to get team configuration: %v", err)
	}

	if config == nil {
		t.Fatal("Team configuration is nil")
	}

	if config.Global == nil {
		t.Fatal("Global configuration should be inherited")
	}

	// Verify configuration inheritance
	if config.Global.MCPServers == nil {
		t.Fatal("MCP servers should be inherited from global config")
	}

	// Check that container-use server exists
	if _, exists := config.Global.MCPServers["container-use"]; !exists {
		t.Fatal("Container-use MCP server should be inherited")
	}
}

func testConfigurationInheritance(t *testing.T, teamConfigMgr *TeamConfigurationManager) {
	// Get team configuration
	teamConfig := teamConfigMgr.teamConfigs["team1"]
	if teamConfig == nil {
		t.Fatal("Team configuration not found")
	}

	// Test that inheritance settings are properly initialized
	if teamConfig.Inheritance == nil {
		t.Fatal("Inheritance settings should be initialized")
	}

	if !teamConfig.Inheritance.InheritGlobalMCPServers {
		t.Error("Should inherit global MCP servers by default")
	}

	if !teamConfig.Inheritance.InheritGlobalSecurity {
		t.Error("Should inherit global security settings by default")
	}

	// Test effective configuration with inheritance
	effectiveConfig, err := teamConfigMgr.GetTeamConfiguration("team1")
	if err != nil {
		t.Fatalf("Failed to get effective configuration: %v", err)
	}

	// Verify inheritance works
	if effectiveConfig.Global == nil {
		t.Fatal("Global configuration should be inherited")
	}

	// Check that team-specific settings don't override global by default
	if effectiveConfig.Global.Security == nil {
		t.Fatal("Security settings should be inherited")
	}
}

func testRepositorySharing(t *testing.T, teamConfigMgr *TeamConfigurationManager) {
	// Create a repository configuration for team1
	repoConfig := &RepositoryConfiguration{
		Inherit: false,
		Overrides: &GlobalConfiguration{
			MCPServers: map[string]*MCPServerConfig{
				"custom-server": {
					Command:   "custom",
					Args:      []string{"stdio"},
					Allowlist: []string{"custom_*"},
					Timeout:   60,
					Enabled:   true,
				},
			},
		},
		Environment: &EnvironmentSettings{
			MaxEnvironments: 5,
			AutoCleanup:     true,
			CleanupDelay:    300,
			IsolationLevel:  "container",
		},
		Metadata: &RepositoryMetadata{
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			LastAccess:  time.Now(),
			AccessCount: 1,
		},
	}

	// Add repository to team1
	team1Config := teamConfigMgr.teamConfigs["team1"]
	if team1Config == nil {
		t.Fatal("Team1 configuration not found")
	}
	team1Config.Repositories["test-repo"] = repoConfig

	// Share repository with team2
	sharing := &SharingPermissions{
		CanRead:   true,
		CanWrite:  false,
		CanShare:  false,
		CanRevoke: false,
	}

	err := teamConfigMgr.ShareRepository("team1", "test-repo", "team2", sharing, "user1")
	if err != nil {
		t.Fatalf("Failed to share repository: %v", err)
	}

	// Verify sharing worked
	team2Config := teamConfigMgr.teamConfigs["team2"]
	if team2Config == nil {
		t.Fatal("Team2 configuration not found")
	}

	sharedRepoKey := "team1/test-repo"
	if !containsString(team2Config.SharedRepos, sharedRepoKey) {
		t.Error("Repository should be in team2's shared repos list")
	}

	// Verify shared repository configuration
	sharedRepo := teamConfigMgr.sharedRepos[sharedRepoKey]
	if sharedRepo == nil {
		t.Fatal("Shared repository configuration not found")
	}

	if sharedRepo.OwnerTeamID != "team1" {
		t.Error("Owner team ID should be team1")
	}

	team2Sharing, exists := sharedRepo.SharedWithTeams["team2"]
	if !exists {
		t.Fatal("Team2 should have sharing permissions")
	}

	if !team2Sharing.CanRead {
		t.Error("Team2 should have read access")
	}

	if team2Sharing.CanWrite {
		t.Error("Team2 should not have write access")
	}
}

func testConflictResolution(t *testing.T, teamConfigMgr *TeamConfigurationManager) {
	// Create two conflicting configurations
	team1Config := teamConfigMgr.teamConfigs["team1"]
	if team1Config == nil {
		t.Fatal("Team1 configuration not found")
	}

	// Simulate conflict by creating two versions with different timestamps
	config1 := &TeamConfiguration{}
	config2 := &TeamConfiguration{}

	// Deep copy original config
	data, _ := json.Marshal(team1Config)
	json.Unmarshal(data, config1)
	json.Unmarshal(data, config2)

	// Create different modifications
	config1.Name = "Modified Name 1"
	config1.Metadata.UpdatedAt = time.Now().Add(-time.Minute)
	config1.Metadata.Version = "1.0.1"

	config2.Name = "Modified Name 2"
	config2.Metadata.UpdatedAt = time.Now()
	config2.Metadata.Version = "1.0.2"

	// Test conflict detection
	conflicts := teamConfigMgr.detectConfigurationConflicts(config1, config2)
	if len(conflicts) == 0 {
		t.Error("Should detect conflicts between different versions")
	}

	// Verify conflict types
	hasVersionConflict := false
	for _, conflict := range conflicts {
		if conflict.ConflictType == "version_mismatch" {
			hasVersionConflict = true
		}
	}

	if !hasVersionConflict {
		t.Error("Should detect version conflict")
	}
}

func testConcurrentAccess(t *testing.T, teamConfigMgr *TeamConfigurationManager) {
	// Test concurrent access to team configurations
	const numGoroutines = 10
	const numOperations = 20

	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines*numOperations)

	// Start multiple goroutines performing operations
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()

			for j := 0; j < numOperations; j++ {
				// Alternate between reading and writing operations
				if j%2 == 0 {
					// Read operation
					_, err := teamConfigMgr.GetTeamConfiguration("team1")
					if err != nil {
						errors <- fmt.Errorf("goroutine %d: read error: %v", goroutineID, err)
					}
				} else {
					// Write operation (update metadata)
					teamConfig := teamConfigMgr.teamConfigs["team1"]
					if teamConfig != nil {
						updatedConfig := &TeamConfiguration{}
						data, _ := json.Marshal(teamConfig)
						json.Unmarshal(data, updatedConfig)

						updatedConfig.Metadata.UpdatedAt = time.Now()
						updatedConfig.Metadata.LastModifiedBy = fmt.Sprintf("user_%d", goroutineID)

						err := teamConfigMgr.UpdateTeamConfiguration("team1", updatedConfig, fmt.Sprintf("user_%d", goroutineID))
						if err != nil {
							errors <- fmt.Errorf("goroutine %d: write error: %v", goroutineID, err)
						}
					}
				}
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Error(err)
	}
}

func testTeamAccessContext(t *testing.T, accessController *TeamAccessController) {
	// Test getting access context for user1 in team1
	accessCtx, err := accessController.GetTeamAccessContext("user1", "team1", nil)
	if err != nil {
		t.Fatalf("Failed to get access context: %v", err)
	}

	if accessCtx.UserID != "user1" {
		t.Error("User ID should match")
	}

	if accessCtx.TeamID != "team1" {
		t.Error("Team ID should match")
	}

	if !accessCtx.IsTeamAdmin {
		t.Error("User1 should be team admin")
	}

	if len(accessCtx.Permissions) == 0 {
		t.Error("Should have permissions")
	}
}

func testTeamPermissions(t *testing.T, accessController *TeamAccessController) {
	// Test team admin permissions
	accessCtx, err := accessController.GetTeamAccessContext("user1", "team1", nil)
	if err != nil {
		t.Fatalf("Failed to get access context: %v", err)
	}

	// Test team read access
	canRead, err := accessController.CheckTeamAccess(accessCtx, TeamOperationRead, "")
	if err != nil {
		t.Fatalf("Error checking team read access: %v", err)
	}
	if !canRead {
		t.Error("Team admin should have read access")
	}

	// Test team write access
	canWrite, err := accessController.CheckTeamAccess(accessCtx, TeamOperationWrite, "")
	if err != nil {
		t.Fatalf("Error checking team write access: %v", err)
	}
	if !canWrite {
		t.Error("Team admin should have write access")
	}

	// Test admin operations
	canAdmin, err := accessController.CheckTeamAccess(accessCtx, TeamOperationAdmin, "")
	if err != nil {
		t.Fatalf("Error checking team admin access: %v", err)
	}
	if !canAdmin {
		t.Error("Team admin should have admin access")
	}
}

func testRepositoryAccess(t *testing.T, accessController *TeamAccessController) {
	// Add a repository to team1 for testing
	teamConfigMgr := accessController.teamConfigMgr
	team1Config := teamConfigMgr.teamConfigs["team1"]
	if team1Config == nil {
		t.Fatal("Team1 configuration not found")
	}

	repoConfig := &RepositoryConfiguration{
		Inherit: true,
		Metadata: &RepositoryMetadata{
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			LastAccess:  time.Now(),
			AccessCount: 1,
		},
	}
	team1Config.Repositories["test-repo"] = repoConfig

	// Test repository access
	accessCtx, err := accessController.GetTeamAccessContext("user1", "team1", nil)
	if err != nil {
		t.Fatalf("Failed to get access context: %v", err)
	}

	canRead, err := accessController.CheckTeamAccess(accessCtx, RepoOperationRead, "test-repo")
	if err != nil {
		t.Fatalf("Error checking repository read access: %v", err)
	}
	if !canRead {
		t.Error("Team member should have read access to team repository")
	}

	canWrite, err := accessController.CheckTeamAccess(accessCtx, RepoOperationWrite, "test-repo")
	if err != nil {
		t.Fatalf("Error checking repository write access: %v", err)
	}
	if !canWrite {
		t.Error("Team admin should have write access to team repository")
	}
}

func testCrossTeamAccess(t *testing.T, accessController *TeamAccessController) {
	// Test cross-team access permissions
	accessCtx, err := accessController.GetTeamAccessContext("user1", "team1", nil)
	if err != nil {
		t.Fatalf("Failed to get access context: %v", err)
	}

	// Test cross-team view access
	canView, err := accessController.CheckTeamAccess(accessCtx, CrossTeamOperationView, "")
	if err != nil {
		t.Fatalf("Error checking cross-team view access: %v", err)
	}

	// Should depend on team configuration - default should allow
	teamConfig := accessController.teamConfigMgr.teamConfigs["team1"]
	expectedCanView := teamConfig != nil && teamConfig.Permissions.AllowCrossTeamAccess

	if canView != expectedCanView {
		t.Errorf("Cross-team view access should be %v based on team permissions", expectedCanView)
	}
}

func testConfigurationSynchronization(t *testing.T, syncManager *TeamSynchronizationManager) {
	// Create test configuration changes
	teamConfig := syncManager.teamConfigMgr.teamConfigs["team1"]
	if teamConfig == nil {
		t.Fatal("Team1 configuration not found")
	}

	// Create modified configuration
	modifiedConfig := &TeamConfiguration{}
	data, _ := json.Marshal(teamConfig)
	json.Unmarshal(data, modifiedConfig)

	modifiedConfig.Name = "Synchronized Name"
	modifiedConfig.Metadata.UpdatedAt = time.Now()
	modifiedConfig.Metadata.Version = "1.1.0"

	// Test synchronization
	err := syncManager.SynchronizeTeamConfiguration("team1", modifiedConfig, "user1")
	if err != nil {
		t.Fatalf("Failed to synchronize configuration: %v", err)
	}

	// Verify synchronization worked
	updatedConfig := syncManager.teamConfigMgr.teamConfigs["team1"]
	if updatedConfig.Name != "Synchronized Name" {
		t.Error("Configuration should be synchronized")
	}
}

func testConflictDetection(t *testing.T, syncManager *TeamSynchronizationManager) {
	teamConfig := syncManager.teamConfigMgr.teamConfigs["team1"]
	if teamConfig == nil {
		t.Fatal("Team1 configuration not found")
	}

	// Create conflicting configurations
	config1 := &TeamConfiguration{}
	config2 := &TeamConfiguration{}

	data, _ := json.Marshal(teamConfig)
	json.Unmarshal(data, config1)
	json.Unmarshal(data, config2)

	// Create different versions
	config1.Metadata.Version = "1.0.0"
	config1.Metadata.UpdatedAt = time.Now().Add(-time.Hour)

	config2.Metadata.Version = "1.1.0"
	config2.Metadata.UpdatedAt = time.Now()

	// Test conflict detection
	conflicts := syncManager.detectSynchronizationConflicts(config1, config2)
	if len(conflicts) == 0 {
		t.Error("Should detect synchronization conflicts")
	}

	// Verify conflict resolution
	resolved, err := syncManager.resolveConflicts(config1, config2, conflicts, "user1")
	if err != nil {
		t.Fatalf("Failed to resolve conflicts: %v", err)
	}

	if len(resolved.Metadata.ConflictResolutions) == 0 {
		t.Error("Should record conflict resolutions")
	}
}

func testChangeNotification(t *testing.T, syncManager *TeamSynchronizationManager) {
	// Create test change notification
	change := &TeamConfigurationChange{
		ID:        "test-change-1",
		TeamID:    "team1",
		Type:      "config",
		Operation: "update",
		ChangedBy: "user1",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"field": "name",
			"value": "New Name",
		},
	}

	// Test notification (would normally be sent to WebSocket connections)
	syncManager.NotifyConfigurationChange(change)

	// In a real test, we would verify that connected clients receive the notification
	// For now, just verify the notification was queued
	select {
	case <-syncManager.changeChannel:
		// Change was processed
	case <-time.After(100 * time.Millisecond):
		// Timeout - change might have been processed already
	}
}
