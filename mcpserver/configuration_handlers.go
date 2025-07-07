package mcpserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// ErrorType represents different types of errors
type ErrorType string

const (
	ErrorTypeValidation     ErrorType = "validation"
	ErrorTypeAuthentication ErrorType = "authentication"
	ErrorTypeAuthorization  ErrorType = "authorization"
	ErrorTypeNotFound       ErrorType = "not_found"
	ErrorTypeConflict       ErrorType = "conflict"
	ErrorTypeInternal       ErrorType = "internal"
	ErrorTypeTimeout        ErrorType = "timeout"
	ErrorTypeRateLimit      ErrorType = "rate_limit"
)

// APIError represents a structured API error response
type APIError struct {
	Type        ErrorType   `json:"type"`
	Message     string      `json:"message"`
	Details     interface{} `json:"details,omitempty"`
	Code        string      `json:"code,omitempty"`
	RequestID   string      `json:"requestId,omitempty"`
	Timestamp   time.Time   `json:"timestamp"`
	Suggestions []string    `json:"suggestions,omitempty"`
}

// ValidationError represents field-specific validation errors
type ValidationError struct {
	Field   string `json:"field"`
	Value   string `json:"value"`
	Message string `json:"message"`
	Code    string `json:"code"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	return e.Message
}

// NewAPIError creates a new API error
func NewAPIError(errorType ErrorType, message string, details interface{}) *APIError {
	return &APIError{
		Type:      errorType,
		Message:   message,
		Details:   details,
		Timestamp: time.Now(),
	}
}

// writeErrorResponse writes a structured error response
func (api *ConfigurationAPI) writeErrorResponse(w http.ResponseWriter, r *http.Request, err *APIError, statusCode int) {
	// Add request ID if available
	if requestID := r.Header.Get("X-Request-ID"); requestID != "" {
		err.RequestID = requestID
	}

	// Add helpful suggestions based on error type
	switch err.Type {
	case ErrorTypeValidation:
		err.Suggestions = []string{
			"Check the request body format and required fields",
			"Verify that all values are within valid ranges",
			"Ensure enum values match the expected options",
		}
	case ErrorTypeAuthentication:
		err.Suggestions = []string{
			"Check if authentication token is valid and not expired",
			"Verify the Authorization header is properly formatted",
		}
	case ErrorTypeAuthorization:
		err.Suggestions = []string{
			"Contact an administrator to request the required permissions",
			"Verify you have the correct role assignments",
		}
	case ErrorTypeNotFound:
		err.Suggestions = []string{
			"Check if the resource ID is correct",
			"Verify the resource exists and you have access to it",
		}
	case ErrorTypeConflict:
		err.Suggestions = []string{
			"Check if the resource already exists",
			"Ensure the resource is not in use by other components",
		}
	case ErrorTypeInternal:
		err.Suggestions = []string{
			"Try again in a few moments",
			"Contact support if the issue persists",
		}
	}

	// Log the error
	api.structuredLogger.LogError(r.Context(), "api_error", err, map[string]interface{}{
		"path":        r.URL.Path,
		"method":      r.Method,
		"status_code": statusCode,
		"error_type":  err.Type,
		"user_id":     r.Context().Value("userID"),
	})

	// Write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(err)
}

// Repository Configuration Handlers

// GET /api/configuration/repository/{id}
func (api *ConfigurationAPI) handleGetRepositoryConfiguration(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	repoID := vars["id"]

	if repoID == "" {
		api.writeErrorResponse(w, r, NewAPIError(ErrorTypeValidation, "Repository ID is required", map[string]string{
			"parameter": "id",
			"location":  "path",
		}), http.StatusBadRequest)
		return
	}

	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	config, exists := api.configStore.repoConfigs[repoID]
	if !exists {
		api.writeErrorResponse(w, r, NewAPIError(ErrorTypeNotFound, "Repository configuration not found", map[string]string{
			"repository_id": repoID,
		}), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// PUT /api/configuration/repository/{id}
func (api *ConfigurationAPI) handleUpdateRepositoryConfiguration(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	repoID := vars["id"]

	if repoID == "" {
		api.writeErrorResponse(w, r, NewAPIError(ErrorTypeValidation, "Repository ID is required", map[string]string{
			"parameter": "id",
			"location":  "path",
		}), http.StatusBadRequest)
		return
	}

	var config RepositoryConfiguration
	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		api.writeErrorResponse(w, r, NewAPIError(ErrorTypeValidation, "Invalid JSON in request body", map[string]string{
			"error": err.Error(),
		}), http.StatusBadRequest)
		return
	}

	// Validate repository configuration
	if validationErrors := api.validateRepositoryConfigurationData(repoID, &config); len(validationErrors) > 0 {
		api.writeErrorResponse(w, r, NewAPIError(ErrorTypeValidation, "Configuration validation failed", map[string]interface{}{
			"errors": validationErrors,
		}), http.StatusBadRequest)
		return
	}

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "configuration.repository.update", repoID, map[string]interface{}{
		"repository_id":   repoID,
		"previous_config": api.configStore.repoConfigs[repoID],
		"new_config":      &config,
	})

	// Update metadata
	now := time.Now()
	if config.Metadata == nil {
		config.Metadata = &RepositoryMetadata{}
	}
	config.Metadata.UpdatedAt = now
	if config.Metadata.CreatedAt.IsZero() {
		config.Metadata.CreatedAt = now
	}
	config.Metadata.AccessCount++

	// Update repository configuration
	api.configStore.repoConfigs[repoID] = &config
	api.configStore.metadata.UpdatedAt = now

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id":       userID,
			"repository_id": repoID,
		})
		api.writeErrorResponse(w, r, NewAPIError(ErrorTypeInternal, "Failed to save configuration", map[string]string{
			"repository_id": repoID,
		}), http.StatusInternalServerError)
		return
	}

	// Success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Repository configuration updated successfully",
		"data": map[string]interface{}{
			"repository_id": repoID,
			"updated_at":    time.Now(),
		},
	})
}

// DELETE /api/configuration/repository/{id}
func (api *ConfigurationAPI) handleDeleteRepositoryConfiguration(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	repoID := vars["id"]

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if configuration exists
	if _, exists := api.configStore.repoConfigs[repoID]; !exists {
		http.Error(w, "Repository configuration not found", http.StatusNotFound)
		return
	}

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "configuration.repository.delete", repoID, map[string]interface{}{
		"repository_id":  repoID,
		"deleted_config": api.configStore.repoConfigs[repoID],
	})

	// Delete repository configuration
	delete(api.configStore.repoConfigs, repoID)
	api.configStore.metadata.UpdatedAt = time.Now()

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id":       userID,
			"repository_id": repoID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Repository configuration deleted successfully",
	})
}

// Role Management Handlers

// GET /api/roles
func (api *ConfigurationAPI) handleGetRoles(w http.ResponseWriter, r *http.Request) {
	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.configStore.roles)
}

// POST /api/roles
func (api *ConfigurationAPI) handleCreateRole(w http.ResponseWriter, r *http.Request) {
	var role ConfigRole
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate role
	if err := api.validateRole(&role); err != nil {
		http.Error(w, fmt.Sprintf("Invalid role: %v", err), http.StatusBadRequest)
		return
	}

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if role already exists
	if _, exists := api.configStore.roles[role.ID]; exists {
		http.Error(w, "Role already exists", http.StatusConflict)
		return
	}

	// Set timestamps
	now := time.Now()
	role.CreatedAt = now
	role.UpdatedAt = now
	role.IsSystem = false // User-created roles are not system roles

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "role.create", role.ID, map[string]interface{}{
		"role_id":   role.ID,
		"role_name": role.Name,
		"role":      &role,
	})

	// Add role
	api.configStore.roles[role.ID] = &role
	api.configStore.metadata.UpdatedAt = now

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id": userID,
			"role_id": role.ID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Role created successfully",
		"roleId":  role.ID,
	})
}

// GET /api/roles/{id}
func (api *ConfigurationAPI) handleGetRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roleID := vars["id"]

	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	role, exists := api.configStore.roles[roleID]
	if !exists {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(role)
}

// PUT /api/roles/{id}
func (api *ConfigurationAPI) handleUpdateRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roleID := vars["id"]

	var role ConfigRole
	if err := json.NewDecoder(r.Body).Decode(&role); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Ensure role ID matches URL parameter
	role.ID = roleID

	// Validate role
	if err := api.validateRole(&role); err != nil {
		http.Error(w, fmt.Sprintf("Invalid role: %v", err), http.StatusBadRequest)
		return
	}

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if role exists
	existingRole, exists := api.configStore.roles[roleID]
	if !exists {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	// Prevent modification of system roles
	if existingRole.IsSystem {
		http.Error(w, "Cannot modify system roles", http.StatusForbidden)
		return
	}

	// Preserve system flag and created timestamp
	role.IsSystem = existingRole.IsSystem
	role.CreatedAt = existingRole.CreatedAt
	role.UpdatedAt = time.Now()

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "role.update", roleID, map[string]interface{}{
		"role_id":  roleID,
		"old_role": existingRole,
		"new_role": &role,
	})

	// Update role
	api.configStore.roles[roleID] = &role
	api.configStore.metadata.UpdatedAt = time.Now()

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id": userID,
			"role_id": roleID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Role updated successfully",
	})
}

// DELETE /api/roles/{id}
func (api *ConfigurationAPI) handleDeleteRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roleID := vars["id"]

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if role exists
	role, exists := api.configStore.roles[roleID]
	if !exists {
		http.Error(w, "Role not found", http.StatusNotFound)
		return
	}

	// Prevent deletion of system roles
	if role.IsSystem {
		http.Error(w, "Cannot delete system roles", http.StatusForbidden)
		return
	}

	// Check if role is in use by any users
	for _, user := range api.configStore.users {
		for _, userRole := range user.Roles {
			if userRole == roleID {
				http.Error(w, "Cannot delete role that is assigned to users", http.StatusConflict)
				return
			}
		}
	}

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "role.delete", roleID, map[string]interface{}{
		"role_id":      roleID,
		"deleted_role": role,
	})

	// Delete role
	delete(api.configStore.roles, roleID)
	api.configStore.metadata.UpdatedAt = time.Now()

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id": userID,
			"role_id": roleID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Role deleted successfully",
	})
}

// User Management Handlers

// GET /api/users
func (api *ConfigurationAPI) handleGetUsers(w http.ResponseWriter, r *http.Request) {
	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.configStore.users)
}

// POST /api/users
func (api *ConfigurationAPI) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var user UserAssignment
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate user
	if err := api.validateUser(&user); err != nil {
		http.Error(w, fmt.Sprintf("Invalid user: %v", err), http.StatusBadRequest)
		return
	}

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if user already exists
	if _, exists := api.configStore.users[user.UserID]; exists {
		http.Error(w, "User already exists", http.StatusConflict)
		return
	}

	// Set timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "user.create", user.UserID, map[string]interface{}{
		"created_user_id": user.UserID,
		"user":            &user,
	})

	// Add user
	api.configStore.users[user.UserID] = &user
	api.configStore.metadata.UpdatedAt = now

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id":         userID,
			"created_user_id": user.UserID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "User created successfully",
		"userId":  user.UserID,
	})
}

// GET /api/users/{id}
func (api *ConfigurationAPI) handleGetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	user, exists := api.configStore.users[userID]
	if !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// PUT /api/users/{id}
func (api *ConfigurationAPI) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var user UserAssignment
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Ensure user ID matches URL parameter
	user.UserID = userID

	// Validate user
	if err := api.validateUser(&user); err != nil {
		http.Error(w, fmt.Sprintf("Invalid user: %v", err), http.StatusBadRequest)
		return
	}

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if user exists
	existingUser, exists := api.configStore.users[userID]
	if !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Preserve created timestamp
	user.CreatedAt = existingUser.CreatedAt
	user.UpdatedAt = time.Now()

	// Record audit entry
	requestUserID := r.Context().Value("userID").(string)
	api.recordAuditEntry(requestUserID, "user.update", userID, map[string]interface{}{
		"updated_user_id": userID,
		"old_user":        existingUser,
		"new_user":        &user,
	})

	// Update user
	api.configStore.users[userID] = &user
	api.configStore.metadata.UpdatedAt = time.Now()

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id":         requestUserID,
			"updated_user_id": userID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "User updated successfully",
	})
}

// DELETE /api/users/{id}
func (api *ConfigurationAPI) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if user exists
	user, exists := api.configStore.users[userID]
	if !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Record audit entry
	requestUserID := r.Context().Value("userID").(string)
	api.recordAuditEntry(requestUserID, "user.delete", userID, map[string]interface{}{
		"deleted_user_id": userID,
		"deleted_user":    user,
	})

	// Delete user
	delete(api.configStore.users, userID)
	api.configStore.metadata.UpdatedAt = time.Now()

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id":         requestUserID,
			"deleted_user_id": userID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "User deleted successfully",
	})
}

// Team Management Handlers

// GET /api/teams
func (api *ConfigurationAPI) handleGetTeams(w http.ResponseWriter, r *http.Request) {
	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(api.configStore.teams)
}

// POST /api/teams
func (api *ConfigurationAPI) handleCreateTeam(w http.ResponseWriter, r *http.Request) {
	var team Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Validate team
	if err := api.validateTeam(&team); err != nil {
		http.Error(w, fmt.Sprintf("Invalid team: %v", err), http.StatusBadRequest)
		return
	}

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if team already exists
	if _, exists := api.configStore.teams[team.ID]; exists {
		http.Error(w, "Team already exists", http.StatusConflict)
		return
	}

	// Set metadata
	now := time.Now()
	userID := r.Context().Value("userID").(string)
	if team.Metadata == nil {
		team.Metadata = &TeamMetadata{}
	}
	team.Metadata.CreatedBy = userID
	team.Metadata.CreatedAt = now
	team.Metadata.UpdatedBy = userID
	team.Metadata.UpdatedAt = now

	// Record audit entry
	api.recordAuditEntry(userID, "team.create", team.ID, map[string]interface{}{
		"team_id":   team.ID,
		"team_name": team.Name,
		"team":      &team,
	})

	// Add team
	api.configStore.teams[team.ID] = &team
	api.configStore.metadata.UpdatedAt = now

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id": userID,
			"team_id": team.ID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Team created successfully",
		"teamId":  team.ID,
	})
}

// GET /api/teams/{id}
func (api *ConfigurationAPI) handleGetTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamID := vars["id"]

	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	team, exists := api.configStore.teams[teamID]
	if !exists {
		http.Error(w, "Team not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(team)
}

// PUT /api/teams/{id}
func (api *ConfigurationAPI) handleUpdateTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamID := vars["id"]

	var team Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Ensure team ID matches URL parameter
	team.ID = teamID

	// Validate team
	if err := api.validateTeam(&team); err != nil {
		http.Error(w, fmt.Sprintf("Invalid team: %v", err), http.StatusBadRequest)
		return
	}

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if team exists
	existingTeam, exists := api.configStore.teams[teamID]
	if !exists {
		http.Error(w, "Team not found", http.StatusNotFound)
		return
	}

	// Preserve creation metadata, update modification metadata
	if team.Metadata == nil {
		team.Metadata = &TeamMetadata{}
	}
	team.Metadata.CreatedBy = existingTeam.Metadata.CreatedBy
	team.Metadata.CreatedAt = existingTeam.Metadata.CreatedAt
	team.Metadata.UpdatedBy = r.Context().Value("userID").(string)
	team.Metadata.UpdatedAt = time.Now()

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "team.update", teamID, map[string]interface{}{
		"team_id":  teamID,
		"old_team": existingTeam,
		"new_team": &team,
	})

	// Update team
	api.configStore.teams[teamID] = &team
	api.configStore.metadata.UpdatedAt = time.Now()

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id": userID,
			"team_id": teamID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Team updated successfully",
	})
}

// DELETE /api/teams/{id}
func (api *ConfigurationAPI) handleDeleteTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamID := vars["id"]

	api.configStore.mu.Lock()
	defer api.configStore.mu.Unlock()

	// Check if team exists
	team, exists := api.configStore.teams[teamID]
	if !exists {
		http.Error(w, "Team not found", http.StatusNotFound)
		return
	}

	// Record audit entry
	userID := r.Context().Value("userID").(string)
	api.recordAuditEntry(userID, "team.delete", teamID, map[string]interface{}{
		"team_id":      teamID,
		"deleted_team": team,
	})

	// Delete team
	delete(api.configStore.teams, teamID)
	api.configStore.metadata.UpdatedAt = time.Now()

	// Save to disk
	if err := api.configStore.saveConfiguration(); err != nil {
		api.structuredLogger.LogError(r.Context(), "config_save_error", err, map[string]interface{}{
			"user_id": userID,
			"team_id": teamID,
		})
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Team deleted successfully",
	})
}

// Audit Log Handlers

// GET /api/audit
func (api *ConfigurationAPI) handleGetAuditLog(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	query := r.URL.Query()
	startDate := query.Get("start_date")
	endDate := query.Get("end_date")
	userID := query.Get("user_id")
	action := query.Get("action")
	resource := query.Get("resource")
	limitStr := query.Get("limit")
	offsetStr := query.Get("offset")

	// Parse pagination parameters
	limit := 50
	offset := 0

	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 1000 {
			limit = parsedLimit
		}
	}

	if offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	// Parse date filters
	var startTime, endTime time.Time
	if startDate != "" {
		if parsed, err := time.Parse("2006-01-02", startDate); err == nil {
			startTime = parsed
		} else if parsed, err := time.Parse(time.RFC3339, startDate); err == nil {
			startTime = parsed
		}
	}

	if endDate != "" {
		if parsed, err := time.Parse("2006-01-02", endDate); err == nil {
			endTime = parsed.Add(24 * time.Hour) // Include the entire end date
		} else if parsed, err := time.Parse(time.RFC3339, endDate); err == nil {
			endTime = parsed
		}
	}

	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	auditLog := api.configStore.metadata.AuditTrail

	// Apply filters
	filteredLog := make([]AuditEntry, 0, len(auditLog))
	for _, entry := range auditLog {
		include := true

		// Date filtering
		if !startTime.IsZero() && entry.Timestamp.Before(startTime) {
			include = false
		}
		if !endTime.IsZero() && entry.Timestamp.After(endTime) {
			include = false
		}

		// User filtering
		if userID != "" && entry.UserID != userID {
			include = false
		}

		// Action filtering (supports partial matching)
		if action != "" && !strings.Contains(strings.ToLower(entry.Action), strings.ToLower(action)) {
			include = false
		}

		// Resource filtering (supports partial matching)
		if resource != "" && !strings.Contains(strings.ToLower(entry.Resource), strings.ToLower(resource)) {
			include = false
		}

		if include {
			filteredLog = append(filteredLog, entry)
		}
	}

	// Apply pagination
	total := len(filteredLog)
	start := offset
	end := offset + limit

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	paginatedLog := filteredLog[start:end]

	response := map[string]interface{}{
		"entries": paginatedLog,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
		"filters": map[string]interface{}{
			"start_date": startDate,
			"end_date":   endDate,
			"user_id":    userID,
			"action":     action,
			"resource":   resource,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GET /api/audit/export
func (api *ConfigurationAPI) handleExportAuditLog(w http.ResponseWriter, r *http.Request) {
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "json"
	}

	api.configStore.mu.RLock()
	defer api.configStore.mu.RUnlock()

	auditLog := api.configStore.metadata.AuditTrail

	switch format {
	case "csv":
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", "attachment; filename=audit_log.csv")

		// Write CSV header
		fmt.Fprintf(w, "audit_id,timestamp,user_id,action,resource,changes_count,metadata\n")

		// Apply same filters as the regular audit log endpoint
		query := r.URL.Query()
		startDate := query.Get("start_date")
		endDate := query.Get("end_date")
		userID := query.Get("user_id")
		action := query.Get("action")
		resource := query.Get("resource")

		// Parse date filters
		var startTime, endTime time.Time
		if startDate != "" {
			if parsed, err := time.Parse("2006-01-02", startDate); err == nil {
				startTime = parsed
			} else if parsed, err := time.Parse(time.RFC3339, startDate); err == nil {
				startTime = parsed
			}
		}

		if endDate != "" {
			if parsed, err := time.Parse("2006-01-02", endDate); err == nil {
				endTime = parsed.Add(24 * time.Hour)
			} else if parsed, err := time.Parse(time.RFC3339, endDate); err == nil {
				endTime = parsed
			}
		}

		// Filter and write CSV rows
		for _, entry := range auditLog {
			include := true

			// Apply same filtering logic
			if !startTime.IsZero() && entry.Timestamp.Before(startTime) {
				include = false
			}
			if !endTime.IsZero() && entry.Timestamp.After(endTime) {
				include = false
			}
			if userID != "" && entry.UserID != userID {
				include = false
			}
			if action != "" && !strings.Contains(strings.ToLower(entry.Action), strings.ToLower(action)) {
				include = false
			}
			if resource != "" && !strings.Contains(strings.ToLower(entry.Resource), strings.ToLower(resource)) {
				include = false
			}

			if include {
				// Escape CSV values and format metadata
				metadataStr := ""
				if entry.Metadata != nil {
					if jsonData, err := json.Marshal(entry.Metadata); err == nil {
						metadataStr = strings.ReplaceAll(string(jsonData), "\"", "\"\"") // Escape quotes
					}
				}

				fmt.Fprintf(w, "%s,%s,%s,%s,%s,%d,\"%s\"\n",
					escapeCsvField(entry.ID),
					entry.Timestamp.Format(time.RFC3339),
					escapeCsvField(entry.UserID),
					escapeCsvField(entry.Action),
					escapeCsvField(entry.Resource),
					len(entry.Changes),
					metadataStr)
			}
		}
	case "json":
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", "attachment; filename=audit_log.json")
		json.NewEncoder(w).Encode(auditLog)
	default:
		http.Error(w, "Unsupported format", http.StatusBadRequest)
		return
	}
}

// GET /api/permissions
func (api *ConfigurationAPI) handleGetPermissions(w http.ResponseWriter, r *http.Request) {
	permissions := []Permission{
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
			ID:          "teams.manage",
			Name:        "Manage Teams",
			Description: "Create, update, and delete teams",
			Resource:    "teams",
			Actions:     []string{"create", "read", "update", "delete"},
		},
		{
			ID:          "audit.read",
			Name:        "Read Audit Logs",
			Description: "View audit logs and export them",
			Resource:    "audit",
			Actions:     []string{"read", "export"},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(permissions)
}

// Validation helper methods

func (api *ConfigurationAPI) validateRepositoryConfiguration(config *RepositoryConfiguration) error {
	if config.Environment != nil {
		if config.Environment.MaxEnvironments < 0 {
			return fmt.Errorf("maxEnvironments must be non-negative")
		}
		if config.Environment.CleanupDelay < 0 {
			return fmt.Errorf("cleanupDelay must be non-negative")
		}
	}

	if config.Security != nil {
		if config.Security.MaxTimeout < 0 {
			return fmt.Errorf("maxTimeout must be non-negative")
		}
	}

	return nil
}

func (api *ConfigurationAPI) validateRole(role *ConfigRole) error {
	if role.ID == "" {
		return fmt.Errorf("role ID is required")
	}
	if role.Name == "" {
		return fmt.Errorf("role name is required")
	}

	// Validate permissions
	for _, perm := range role.Permissions {
		if perm.ID == "" {
			return fmt.Errorf("permission ID is required")
		}
		if perm.Resource == "" {
			return fmt.Errorf("permission resource is required")
		}
		if len(perm.Actions) == 0 {
			return fmt.Errorf("permission must have at least one action")
		}
	}

	return nil
}

func (api *ConfigurationAPI) validateUser(user *UserAssignment) error {
	if user.UserID == "" {
		return fmt.Errorf("user ID is required")
	}
	if user.Email == "" {
		return fmt.Errorf("email is required")
	}
	if user.Name == "" {
		return fmt.Errorf("name is required")
	}

	// Validate roles exist
	for _, roleID := range user.Roles {
		if _, exists := api.configStore.roles[roleID]; !exists {
			return fmt.Errorf("role %s does not exist", roleID)
		}
	}

	// Validate status
	validStatuses := []string{"active", "inactive", "pending"}
	statusValid := false
	for _, status := range validStatuses {
		if user.Status == status {
			statusValid = true
			break
		}
	}
	if !statusValid {
		return fmt.Errorf("invalid status: %s", user.Status)
	}

	return nil
}

func (api *ConfigurationAPI) validateTeam(team *Team) error {
	if team.ID == "" {
		return fmt.Errorf("team ID is required")
	}
	if team.Name == "" {
		return fmt.Errorf("team name is required")
	}

	// Validate members exist
	for _, memberID := range team.Members {
		if _, exists := api.configStore.users[memberID]; !exists {
			return fmt.Errorf("user %s does not exist", memberID)
		}
	}

	// Validate default role exists
	if team.Settings != nil && team.Settings.DefaultRole != "" {
		if _, exists := api.configStore.roles[team.Settings.DefaultRole]; !exists {
			return fmt.Errorf("default role %s does not exist", team.Settings.DefaultRole)
		}
	}

	return nil
}

// validateRepositoryConfigurationData validates repository configuration with detailed errors
func (api *ConfigurationAPI) validateRepositoryConfigurationData(repoID string, config *RepositoryConfiguration) []ValidationError {
	var errors []ValidationError

	// Validate environment settings
	if config.Environment != nil {
		if config.Environment.MaxEnvironments <= 0 {
			errors = append(errors, ValidationError{
				Field:   fmt.Sprintf("repositories.%s.environment.maxEnvironments", repoID),
				Value:   strconv.Itoa(config.Environment.MaxEnvironments),
				Message: "Max environments must be positive",
				Code:    "invalid_range",
			})
		}

		validIsolationLevels := []string{"low", "medium", "high"}
		isolationValid := false
		for _, level := range validIsolationLevels {
			if config.Environment.IsolationLevel == level {
				isolationValid = true
				break
			}
		}
		if !isolationValid && config.Environment.IsolationLevel != "" {
			errors = append(errors, ValidationError{
				Field:   fmt.Sprintf("repositories.%s.environment.isolationLevel", repoID),
				Value:   config.Environment.IsolationLevel,
				Message: "Isolation level must be one of: low, medium, high",
				Code:    "invalid_enum",
			})
		}

		if config.Environment.CleanupDelay < 0 {
			errors = append(errors, ValidationError{
				Field:   fmt.Sprintf("repositories.%s.environment.cleanupDelay", repoID),
				Value:   strconv.Itoa(config.Environment.CleanupDelay),
				Message: "Cleanup delay must be non-negative",
				Code:    "invalid_range",
			})
		}
	}

	// Validate security overrides
	if config.Security != nil {
		if config.Security.MaxTimeout != 0 && config.Security.MaxTimeout <= 0 {
			errors = append(errors, ValidationError{
				Field:   fmt.Sprintf("repositories.%s.security.maxTimeout", repoID),
				Value:   strconv.Itoa(config.Security.MaxTimeout),
				Message: "Max timeout must be positive if specified",
				Code:    "invalid_range",
			})
		}

		// Validate custom allowlist patterns
		for i, pattern := range config.Security.CustomAllowlist {
			if pattern == "" {
				errors = append(errors, ValidationError{
					Field:   fmt.Sprintf("repositories.%s.security.customAllowlist[%d]", repoID, i),
					Value:   pattern,
					Message: "Allowlist pattern cannot be empty",
					Code:    "required",
				})
			}
		}
	}

	return errors
}

// Helper function to escape CSV fields containing commas, quotes, or newlines
func escapeCsvField(field string) string {
	if strings.Contains(field, ",") || strings.Contains(field, "\"") || strings.Contains(field, "\n") {
		return "\"" + strings.ReplaceAll(field, "\"", "\"\"") + "\""
	}
	return field
}
