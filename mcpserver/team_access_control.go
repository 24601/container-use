package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// TeamAccessController handles team-specific access control
type TeamAccessController struct {
	authManager   *AuthManager
	teamConfigMgr *TeamConfigurationManager
	logger        *StructuredLogger
}

// TeamAccessContext represents access context for team operations
type TeamAccessContext struct {
	UserID           string                         `json:"userId"`
	TeamID           string                         `json:"teamId"`
	Roles            []string                       `json:"roles"`
	TeamRoles        []string                       `json:"teamRoles"`
	Permissions      []string                       `json:"permissions"`
	IsTeamAdmin      bool                           `json:"isTeamAdmin"`
	IsSystemAdmin    bool                           `json:"isSystemAdmin"`
	SharedRepoAccess map[string]*SharingPermissions `json:"sharedRepoAccess"`
}

// TeamOperation represents different types of team operations
type TeamOperation string

const (
	// Team-level operations
	TeamOperationRead         TeamOperation = "team.read"
	TeamOperationWrite        TeamOperation = "team.write"
	TeamOperationAdmin        TeamOperation = "team.admin"
	TeamOperationDelete       TeamOperation = "team.delete"
	TeamOperationAddMember    TeamOperation = "team.member.add"
	TeamOperationRemoveMember TeamOperation = "team.member.remove"

	// Repository-level operations
	RepoOperationRead    TeamOperation = "repository.read"
	RepoOperationWrite   TeamOperation = "repository.write"
	RepoOperationCreate  TeamOperation = "repository.create"
	RepoOperationDelete  TeamOperation = "repository.delete"
	RepoOperationShare   TeamOperation = "repository.share"
	RepoOperationUnshare TeamOperation = "repository.unshare"

	// Cross-team operations
	CrossTeamOperationView    TeamOperation = "cross.team.view"
	CrossTeamOperationRequest TeamOperation = "cross.team.request"
	CrossTeamOperationAccess  TeamOperation = "cross.team.access"

	// System operations
	SystemOperationTeamsList  TeamOperation = "system.teams.list"
	SystemOperationTeamsAdmin TeamOperation = "system.teams.admin"
)

// Permission templates for team roles
var TeamRolePermissions = map[string][]TeamOperation{
	"team-admin": {
		TeamOperationRead, TeamOperationWrite, TeamOperationAdmin,
		TeamOperationAddMember, TeamOperationRemoveMember,
		RepoOperationRead, RepoOperationWrite, RepoOperationCreate,
		RepoOperationDelete, RepoOperationShare, RepoOperationUnshare,
		CrossTeamOperationView, CrossTeamOperationRequest,
	},
	"team-developer": {
		TeamOperationRead, TeamOperationWrite,
		RepoOperationRead, RepoOperationWrite, RepoOperationCreate,
		RepoOperationShare, CrossTeamOperationView,
	},
	"team-viewer": {
		TeamOperationRead, RepoOperationRead,
		CrossTeamOperationView,
	},
	"team-member": {
		TeamOperationRead, RepoOperationRead, RepoOperationWrite,
	},
}

// NewTeamAccessController creates a new team access controller
func NewTeamAccessController(authManager *AuthManager, teamConfigMgr *TeamConfigurationManager, logger *StructuredLogger) *TeamAccessController {
	return &TeamAccessController{
		authManager:   authManager,
		teamConfigMgr: teamConfigMgr,
		logger:        logger,
	}
}

// GetTeamAccessContext builds access context for a user and team
func (tac *TeamAccessController) GetTeamAccessContext(userID, teamID string, authCtx *AuthContext) (*TeamAccessContext, error) {
	// Get team information
	team := tac.teamConfigMgr.configStore.teams[teamID]
	if team == nil {
		return nil, fmt.Errorf("team not found: %s", teamID)
	}

	// Get user information
	user := tac.teamConfigMgr.configStore.users[userID]
	if user == nil {
		return nil, fmt.Errorf("user not found: %s", userID)
	}

	// Check if user is member of the team
	isMember := containsString(team.Members, userID)

	// Determine user's roles in this team
	teamRoles := tac.getUserTeamRoles(userID, teamID, user.Roles)

	// Check if user is team admin
	isTeamAdmin := tac.isUserTeamAdmin(teamRoles)

	// Check if user is system admin
	isSystemAdmin := tac.isUserSystemAdmin(user.Roles)

	// Build permissions list
	permissions := tac.buildUserPermissions(teamRoles, isSystemAdmin)

	// Get shared repository access
	sharedRepoAccess := tac.getSharedRepositoryAccess(userID, teamID)

	accessContext := &TeamAccessContext{
		UserID:           userID,
		TeamID:           teamID,
		Roles:            user.Roles,
		TeamRoles:        teamRoles,
		Permissions:      permissions,
		IsTeamAdmin:      isTeamAdmin,
		IsSystemAdmin:    isSystemAdmin,
		SharedRepoAccess: sharedRepoAccess,
	}

	// Log access context creation
	tac.logger.LogRequest(context.Background(), "team_access_context_created", map[string]interface{}{
		"user_id":         userID,
		"team_id":         teamID,
		"is_member":       isMember,
		"is_team_admin":   isTeamAdmin,
		"is_system_admin": isSystemAdmin,
		"team_roles":      teamRoles,
		"permissions":     len(permissions),
	})

	return accessContext, nil
}

// CheckTeamAccess verifies if user has permission for team operation
func (tac *TeamAccessController) CheckTeamAccess(accessCtx *TeamAccessContext, operation TeamOperation, resourceID string) (bool, error) {
	// System admins have full access
	if accessCtx.IsSystemAdmin {
		return true, nil
	}

	// Check if user has specific permission
	hasPermission := tac.hasPermission(accessCtx.Permissions, string(operation))

	// Additional checks based on operation type
	switch operation {
	case TeamOperationRead, TeamOperationWrite:
		// Team members can read/write their team's configuration
		return hasPermission && tac.isTeamMember(accessCtx.UserID, accessCtx.TeamID), nil

	case TeamOperationAdmin, TeamOperationAddMember, TeamOperationRemoveMember:
		// Only team admins can perform admin operations
		return hasPermission && accessCtx.IsTeamAdmin, nil

	case TeamOperationDelete:
		// Only system admins can delete teams
		return accessCtx.IsSystemAdmin, nil

	case RepoOperationRead:
		// Check repository access (own team + shared repositories)
		return tac.checkRepositoryReadAccess(accessCtx, resourceID), nil

	case RepoOperationWrite, RepoOperationCreate, RepoOperationDelete:
		// Check repository write access
		return tac.checkRepositoryWriteAccess(accessCtx, resourceID), nil

	case RepoOperationShare, RepoOperationUnshare:
		// Check repository sharing permissions
		return tac.checkRepositorySharingAccess(accessCtx, resourceID), nil

	case CrossTeamOperationView:
		// Users can view other teams if cross-team access is allowed
		return tac.checkCrossTeamViewAccess(accessCtx), nil

	case CrossTeamOperationRequest:
		// Users can request access to other teams
		return hasPermission, nil

	case CrossTeamOperationAccess:
		// Access to other team's resources requires explicit permission
		return tac.checkCrossTeamResourceAccess(accessCtx, resourceID), nil

	default:
		return false, fmt.Errorf("unknown team operation: %s", operation)
	}
}

// CheckRepositorySharing verifies if repository can be shared between teams
func (tac *TeamAccessController) CheckRepositorySharing(ownerTeamID, repoID, targetTeamID, userID string) (bool, error) {
	// Get access context for owner team
	ownerAccessCtx, err := tac.GetTeamAccessContext(userID, ownerTeamID, nil)
	if err != nil {
		return false, fmt.Errorf("failed to get owner team access context: %w", err)
	}

	// Check if user can share repositories from owner team
	canShare, err := tac.CheckTeamAccess(ownerAccessCtx, RepoOperationShare, repoID)
	if err != nil || !canShare {
		return false, fmt.Errorf("user cannot share repository from owner team")
	}

	// Get team configurations
	ownerTeamConfig := tac.teamConfigMgr.teamConfigs[ownerTeamID]
	targetTeamConfig := tac.teamConfigMgr.teamConfigs[targetTeamID]

	if ownerTeamConfig == nil || targetTeamConfig == nil {
		return false, fmt.Errorf("team configuration not found")
	}

	// Check team permissions
	if !ownerTeamConfig.Permissions.AllowRepositorySharing {
		return false, fmt.Errorf("repository sharing not allowed for owner team")
	}

	if !targetTeamConfig.Permissions.AllowCrossTeamAccess {
		return false, fmt.Errorf("cross-team access not allowed for target team")
	}

	// Check sharing limits
	if len(targetTeamConfig.SharedRepos) >= targetTeamConfig.Permissions.MaxSharedRepositories {
		return false, fmt.Errorf("target team has reached maximum shared repositories limit")
	}

	return true, nil
}

// Helper methods

func (tac *TeamAccessController) getUserTeamRoles(userID, teamID string, globalRoles []string) []string {
	var teamRoles []string

	// Check for team-specific role assignments
	team := tac.teamConfigMgr.configStore.teams[teamID]
	if team != nil && team.Settings != nil {
		// Add default role for team members
		if containsString(team.Members, userID) && team.Settings.DefaultRole != "" {
			teamRoles = append(teamRoles, team.Settings.DefaultRole)
		}
	}

	// Add global roles that apply to teams
	for _, role := range globalRoles {
		if strings.HasPrefix(role, "team-") || role == "admin" || role == "developer" {
			teamRoles = append(teamRoles, role)
		}
	}

	return teamRoles
}

func (tac *TeamAccessController) isUserTeamAdmin(teamRoles []string) bool {
	for _, role := range teamRoles {
		if role == "team-admin" || role == "admin" {
			return true
		}
	}
	return false
}

func (tac *TeamAccessController) isUserSystemAdmin(roles []string) bool {
	return containsString(roles, "admin")
}

func (tac *TeamAccessController) buildUserPermissions(teamRoles []string, isSystemAdmin bool) []string {
	var permissions []string
	permissionSet := make(map[string]bool)

	// Add system admin permissions
	if isSystemAdmin {
		permissions = append(permissions, string(SystemOperationTeamsList), string(SystemOperationTeamsAdmin))
		permissionSet[string(SystemOperationTeamsList)] = true
		permissionSet[string(SystemOperationTeamsAdmin)] = true
	}

	// Add role-based permissions
	for _, role := range teamRoles {
		if rolePermissions, exists := TeamRolePermissions[role]; exists {
			for _, perm := range rolePermissions {
				permStr := string(perm)
				if !permissionSet[permStr] {
					permissions = append(permissions, permStr)
					permissionSet[permStr] = true
				}
			}
		}
	}

	return permissions
}

func (tac *TeamAccessController) getSharedRepositoryAccess(userID, teamID string) map[string]*SharingPermissions {
	access := make(map[string]*SharingPermissions)

	// Get team configuration
	teamConfig := tac.teamConfigMgr.teamConfigs[teamID]
	if teamConfig == nil {
		return access
	}

	// Check shared repositories
	for _, sharedRepoKey := range teamConfig.SharedRepos {
		if sharedRepo := tac.teamConfigMgr.sharedRepos[sharedRepoKey]; sharedRepo != nil {
			if sharing, exists := sharedRepo.SharedWithTeams[teamID]; exists {
				access[sharedRepoKey] = sharing
			}
		}
	}

	return access
}

func (tac *TeamAccessController) hasPermission(permissions []string, required string) bool {
	return containsString(permissions, required)
}

func (tac *TeamAccessController) isTeamMember(userID, teamID string) bool {
	team := tac.teamConfigMgr.configStore.teams[teamID]
	if team == nil {
		return false
	}
	return containsString(team.Members, userID)
}

func (tac *TeamAccessController) checkRepositoryReadAccess(accessCtx *TeamAccessContext, repoID string) bool {
	// Check if repository belongs to user's team
	teamConfig := tac.teamConfigMgr.teamConfigs[accessCtx.TeamID]
	if teamConfig != nil {
		if _, exists := teamConfig.Repositories[repoID]; exists {
			return true
		}
	}

	// Check shared repository access
	for sharedRepoKey, permissions := range accessCtx.SharedRepoAccess {
		if strings.Contains(sharedRepoKey, repoID) && permissions.CanRead {
			return true
		}
	}

	return false
}

func (tac *TeamAccessController) checkRepositoryWriteAccess(accessCtx *TeamAccessContext, repoID string) bool {
	// Check if repository belongs to user's team
	teamConfig := tac.teamConfigMgr.teamConfigs[accessCtx.TeamID]
	if teamConfig != nil {
		if _, exists := teamConfig.Repositories[repoID]; exists {
			return tac.hasPermission(accessCtx.Permissions, string(RepoOperationWrite))
		}
	}

	// Check shared repository write access
	for sharedRepoKey, permissions := range accessCtx.SharedRepoAccess {
		if strings.Contains(sharedRepoKey, repoID) && permissions.CanWrite {
			return true
		}
	}

	return false
}

func (tac *TeamAccessController) checkRepositorySharingAccess(accessCtx *TeamAccessContext, repoID string) bool {
	// Must be team admin or have sharing permission
	if !accessCtx.IsTeamAdmin && !tac.hasPermission(accessCtx.Permissions, string(RepoOperationShare)) {
		return false
	}

	// Check if repository belongs to user's team
	teamConfig := tac.teamConfigMgr.teamConfigs[accessCtx.TeamID]
	if teamConfig != nil {
		if _, exists := teamConfig.Repositories[repoID]; exists {
			return teamConfig.Permissions.AllowRepositorySharing
		}
	}

	return false
}

func (tac *TeamAccessController) checkCrossTeamViewAccess(accessCtx *TeamAccessContext) bool {
	// Check if cross-team access is allowed for the user's team
	teamConfig := tac.teamConfigMgr.teamConfigs[accessCtx.TeamID]
	if teamConfig != nil {
		return teamConfig.Permissions.AllowCrossTeamAccess
	}

	return false
}

func (tac *TeamAccessController) checkCrossTeamResourceAccess(accessCtx *TeamAccessContext, resourceID string) bool {
	// Cross-team resource access requires explicit shared repository permissions
	for sharedRepoKey, permissions := range accessCtx.SharedRepoAccess {
		if strings.Contains(sharedRepoKey, resourceID) {
			return permissions.CanRead
		}
	}

	return false
}

// Audit logging for team access

// LogTeamAccess logs team access attempts for audit purposes
func (tac *TeamAccessController) LogTeamAccess(userID, teamID string, operation TeamOperation, resourceID, result string, metadata map[string]interface{}) {
	if metadata == nil {
		metadata = make(map[string]interface{})
	}

	metadata["user_id"] = userID
	metadata["team_id"] = teamID
	metadata["operation"] = string(operation)
	metadata["resource_id"] = resourceID
	metadata["result"] = result
	metadata["timestamp"] = time.Now()

	tac.logger.LogAudit(context.Background(), "team_access_attempt", metadata)
}

// LogTeamPermissionChange logs changes to team permissions
func (tac *TeamAccessController) LogTeamPermissionChange(userID, teamID, changedBy string, oldPermissions, newPermissions *TeamPermissions) {
	metadata := map[string]interface{}{
		"user_id":         userID,
		"team_id":         teamID,
		"changed_by":      changedBy,
		"old_permissions": oldPermissions,
		"new_permissions": newPermissions,
		"timestamp":       time.Now(),
	}

	tac.logger.LogAudit(context.Background(), "team_permissions_changed", metadata)
}

// LogRepositorySharing logs repository sharing operations
func (tac *TeamAccessController) LogRepositorySharing(ownerTeamID, repoID, targetTeamID, sharedBy, action string, permissions *SharingPermissions) {
	metadata := map[string]interface{}{
		"owner_team_id":  ownerTeamID,
		"repository_id":  repoID,
		"target_team_id": targetTeamID,
		"shared_by":      sharedBy,
		"action":         action, // "shared" or "unshared"
		"permissions":    permissions,
		"timestamp":      time.Now(),
	}

	tac.logger.LogAudit(context.Background(), "repository_sharing_changed", metadata)
}
