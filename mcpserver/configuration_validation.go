package mcpserver

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
)

// ConfigurationValidator provides comprehensive validation for configuration data
type ConfigurationValidator struct {
	strictMode bool
}

// NewConfigurationValidator creates a new configuration validator
func NewConfigurationValidator(strictMode bool) *ConfigurationValidator {
	return &ConfigurationValidator{
		strictMode: strictMode,
	}
}

// ConfigValidationError represents a validation error with detailed information
type ConfigValidationError struct {
	Field   string      `json:"field"`
	Message string      `json:"message"`
	Code    string      `json:"code"`
	Value   interface{} `json:"value,omitempty"`
}

// ValidationResult contains the results of configuration validation
type ValidationResult struct {
	Valid       bool                    `json:"valid"`
	Errors      []ConfigValidationError `json:"errors,omitempty"`
	Warnings    []ConfigValidationError `json:"warnings,omitempty"`
	Suggestions []string                `json:"suggestions,omitempty"`
}

// ValidateConfiguration performs comprehensive validation of a configuration
func (v *ConfigurationValidator) ValidateConfiguration(config *Configuration) *ValidationResult {
	result := &ValidationResult{
		Valid:       true,
		Errors:      []ConfigValidationError{},
		Warnings:    []ConfigValidationError{},
		Suggestions: []string{},
	}

	// Validate version format
	if err := v.validateVersion(config.Version); err != nil {
		result.addError("version", err.Error(), "INVALID_VERSION", config.Version)
	}

	// Validate global configuration
	if config.Global != nil {
		v.validateGlobalConfig(config.Global, result)
	} else {
		result.addError("global", "Global configuration is required", "MISSING_GLOBAL", nil)
	}

	// Validate repositories
	if config.Repositories != nil {
		v.validateRepositories(config.Repositories, result)
	}

	// Validate roles
	if config.Roles != nil {
		v.validateRoles(config.Roles, result)
	}

	// Validate users
	if config.Users != nil {
		v.validateUsers(config.Users, result)
	}

	// Validate teams
	if config.Teams != nil {
		v.validateTeams(config.Teams, result)
	}

	// Validate metadata
	if config.Metadata != nil {
		v.validateMetadata(config.Metadata, result)
	}

	// Cross-validation checks
	v.performCrossValidation(config, result)

	result.Valid = len(result.Errors) == 0

	return result
}

// validateVersion validates the version format (semver)
func (v *ConfigurationValidator) validateVersion(version string) error {
	if version == "" {
		return fmt.Errorf("version is required")
	}

	// Check semver format (x.y.z)
	versionRegex := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !versionRegex.MatchString(version) {
		return fmt.Errorf("version must be in semver format (x.y.z), got: %s", version)
	}

	return nil
}

// validateGlobalConfig validates global configuration
func (v *ConfigurationValidator) validateGlobalConfig(config *GlobalConfiguration, result *ValidationResult) {
	// Validate MCP servers
	if config.MCPServers != nil {
		v.validateMCPServers(config.MCPServers, result)
	}

	// Validate UI preferences
	if config.UI != nil {
		v.validateUIPreferences(config.UI, result)
	}

	// Validate security settings
	if config.Security != nil {
		v.validateSecuritySettings(config.Security, result)
	}

	// Validate feature flags
	if config.Features != nil {
		v.validateFeatureFlags(config.Features, result)
	}
}

// validateMCPServers validates MCP server configurations
func (v *ConfigurationValidator) validateMCPServers(servers map[string]*MCPServerConfig, result *ValidationResult) {
	if len(servers) == 0 && v.strictMode {
		result.addWarning("global.mcpServers", "No MCP servers configured", "EMPTY_SERVERS", nil)
		return
	}

	serverNameRegex := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

	for name, server := range servers {
		prefix := fmt.Sprintf("global.mcpServers.%s", name)

		// Validate server name format
		if !serverNameRegex.MatchString(name) {
			result.addError(prefix, "Server name must start with alphanumeric and contain only letters, numbers, underscore, and hyphen", "INVALID_SERVER_NAME", name)
		}

		// Validate command
		if server.Command == "" {
			result.addError(prefix+".command", "Command is required", "MISSING_COMMAND", nil)
		} else if len(strings.TrimSpace(server.Command)) == 0 {
			result.addError(prefix+".command", "Command cannot be empty or whitespace only", "EMPTY_COMMAND", server.Command)
		}

		// Validate args
		if server.Args == nil || len(server.Args) == 0 {
			result.addError(prefix+".args", "Args array is required and must contain at least one element", "MISSING_ARGS", server.Args)
		}

		// Validate allowlist
		if server.Allowlist == nil || len(server.Allowlist) == 0 {
			result.addError(prefix+".allowlist", "Allowlist is required and must contain at least one item", "EMPTY_ALLOWLIST", server.Allowlist)
		} else {
			v.validateAllowlist(server.Allowlist, prefix+".allowlist", result)
		}

		// Validate timeout
		if server.Timeout <= 0 {
			result.addError(prefix+".timeout", "Timeout must be positive", "INVALID_TIMEOUT", server.Timeout)
		} else if server.Timeout > 3600 {
			result.addWarning(prefix+".timeout", "Timeout is very high (>1 hour), consider reducing", "HIGH_TIMEOUT", server.Timeout)
		}

		// Validate environment variables
		if server.Environment != nil {
			v.validateEnvironmentVariables(server.Environment, prefix+".environment", result)
		}
	}
}

// validateAllowlist validates allowlist entries
func (v *ConfigurationValidator) validateAllowlist(allowlist []string, prefix string, result *ValidationResult) {
	seen := make(map[string]bool)

	for i, item := range allowlist {
		itemPrefix := fmt.Sprintf("%s[%d]", prefix, i)

		if strings.TrimSpace(item) == "" {
			result.addError(itemPrefix, "Allowlist item cannot be empty", "EMPTY_ALLOWLIST_ITEM", item)
			continue
		}

		// Check for duplicates
		if seen[item] {
			result.addWarning(itemPrefix, "Duplicate allowlist item", "DUPLICATE_ALLOWLIST_ITEM", item)
		}
		seen[item] = true

		// Validate wildcard patterns
		if strings.Contains(item, "*") {
			if !v.isValidWildcardPattern(item) {
				result.addError(itemPrefix, "Invalid wildcard pattern", "INVALID_WILDCARD", item)
			}
		}
	}
}

// isValidWildcardPattern validates wildcard patterns
func (v *ConfigurationValidator) isValidWildcardPattern(pattern string) bool {
	// Handle empty pattern
	if strings.TrimSpace(pattern) == "" {
		return false
	}

	// Special case: single wildcard "*" is allowed and matches anything
	if pattern == "*" {
		return true
	}

	// Check for double wildcards (not supported)
	if strings.Contains(pattern, "**") {
		return false
	}

	// Check for control characters first
	for _, char := range pattern {
		if char < 32 || char == 127 {
			return false
		}
	}

	// Check for excessively long patterns (potential DoS)
	if len(pattern) > 256 {
		return false
	}

	// Check for dangerous patterns first - exact matches
	dangerousPatterns := []string{
		".*",   // Regex-style wildcards
		"..*",  // Hidden file patterns that could be risky
		"*.*",  // Too broad file matching
		"*/*",  // Path traversal-like patterns
		"*\\*", // Windows path separators
		"*;*",  // Command injection separators
		"*|*",  // Pipe separators
		"*&*",  // Command chaining
		"*$*",  // Variable expansion
		"*`*",  // Command substitution
		"*(*",  // Function calls
		"*)*",  // Function calls
		"*[*",  // Bracket expressions
		"*]*",  // Bracket expressions
		"*{*",  // Brace expressions
		"*}*",  // Brace expressions
	}

	for _, dangerous := range dangerousPatterns {
		if pattern == dangerous {
			return false
		}
	}

	// Check for additional dangerous characters anywhere in the pattern
	dangerousChars := []string{";", "|", "&", "$", "`", "(", ")", "[", "]", "{", "}", "\\", "../", "~"}
	for _, dangerousChar := range dangerousChars {
		if strings.Contains(pattern, dangerousChar) {
			return false
		}
	}

	// Check for problematic URL schemes and patterns
	problematicSubstrings := []string{"javascript:", "data:", "file://", "<script", "${", "$(", "/etc/", "/bin/", "/usr/"}
	for _, substring := range problematicSubstrings {
		if strings.Contains(pattern, substring) {
			return false
		}
	}

	// Check for wildcards in invalid positions
	// Split on wildcards to analyze segments
	segments := strings.Split(pattern, "*")

	// If we have exactly 2 segments, we have 1 wildcard
	if len(segments) == 2 {
		before := segments[0]
		after := segments[1]

		// Check if single wildcard is properly positioned
		if before != "" && after != "" {
			// Wildcard in middle - check for proper separation
			lastChar := before[len(before)-1]
			firstChar := after[0]

			validSeparators := []byte{'_', '-', '.', ':'}
			hasValidSeparation := false

			for _, sep := range validSeparators {
				if lastChar == sep || firstChar == sep {
					hasValidSeparation = true
					break
				}
			}

			if !hasValidSeparation {
				return false
			}
		}
	} else if len(segments) > 2 {
		// Multiple wildcards - stricter validation
		for i := 0; i < len(segments)-1; i++ {
			currentSeg := segments[i]
			nextSeg := segments[i+1]

			// Check if wildcard is properly separated
			if currentSeg != "" && nextSeg != "" {
				// Both segments exist, check if they end/start with valid separators
				lastChar := currentSeg[len(currentSeg)-1]
				firstChar := nextSeg[0]

				validSeparators := []byte{'_', '-', '.', ':'}
				currentEndsWithSep := false
				nextStartsWithSep := false

				for _, sep := range validSeparators {
					if lastChar == sep {
						currentEndsWithSep = true
					}
					if firstChar == sep {
						nextStartsWithSep = true
					}
				}

				// At least one side should have a separator
				if !currentEndsWithSep && !nextStartsWithSep {
					return false
				}
			}
		}
	}

	// Additional validation for common MCP tool patterns
	// Allow patterns like "mcp__toolname__*", "environment_*", "cu_*"
	if strings.Contains(pattern, "__") {
		// MCP-style patterns should follow specific format
		if strings.HasPrefix(pattern, "mcp__") {
			// Valid MCP pattern format
			parts := strings.Split(pattern, "__")
			for _, part := range parts {
				if part == "" || strings.TrimSpace(part) == "" {
					return false // Empty parts not allowed
				}
			}
		} else {
			// Double underscore patterns not starting with mcp__ are invalid
			return false
		}
	}

	return true
}

// validateEnvironmentVariables validates environment variable names and values
func (v *ConfigurationValidator) validateEnvironmentVariables(env map[string]string, prefix string, result *ValidationResult) {
	envNameRegex := regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)

	for name, value := range env {
		fieldPrefix := fmt.Sprintf("%s.%s", prefix, name)

		// Validate environment variable name format
		if !envNameRegex.MatchString(name) {
			result.addError(fieldPrefix, "Environment variable name must be uppercase and contain only letters, numbers, and underscores", "INVALID_ENV_NAME", name)
		}

		// Check for empty values
		if strings.TrimSpace(value) == "" {
			result.addWarning(fieldPrefix, "Environment variable has empty value", "EMPTY_ENV_VALUE", value)
		}
	}
}

// validateUIPreferences validates UI configuration
func (v *ConfigurationValidator) validateUIPreferences(ui *UIPreferences, result *ValidationResult) {
	prefix := "global.ui"

	// Validate theme
	validThemes := []string{"light", "dark", "auto"}
	if !v.isValidOption(ui.Theme, validThemes) {
		result.addError(prefix+".theme", fmt.Sprintf("Invalid theme, must be one of: %s", strings.Join(validThemes, ", ")), "INVALID_THEME", ui.Theme)
	}

	// Validate language format (ISO 639-1)
	if ui.Language != "" {
		languageRegex := regexp.MustCompile(`^[a-z]{2}(-[A-Z]{2})?$`)
		if !languageRegex.MatchString(ui.Language) {
			result.addError(prefix+".language", "Language must be in ISO 639-1 format (e.g., 'en', 'en-US')", "INVALID_LANGUAGE", ui.Language)
		}
	}

	// Validate save delay
	if ui.SaveDelay < 0 {
		result.addError(prefix+".saveDelay", "Save delay cannot be negative", "INVALID_SAVE_DELAY", ui.SaveDelay)
	} else if ui.SaveDelay > 60 {
		result.addWarning(prefix+".saveDelay", "Save delay is very high (>60 seconds)", "HIGH_SAVE_DELAY", ui.SaveDelay)
	}
}

// validateSecuritySettings validates security configuration
func (v *ConfigurationValidator) validateSecuritySettings(security *SecuritySettings, result *ValidationResult) {
	prefix := "global.security"

	// Validate session timeout
	if security.SessionTimeout <= 0 {
		result.addError(prefix+".sessionTimeout", "Session timeout must be positive", "INVALID_SESSION_TIMEOUT", security.SessionTimeout)
	} else if security.SessionTimeout < 300 {
		result.addWarning(prefix+".sessionTimeout", "Session timeout is very low (<5 minutes), consider increasing for better UX", "LOW_SESSION_TIMEOUT", security.SessionTimeout)
	} else if security.SessionTimeout > 86400 {
		result.addWarning(prefix+".sessionTimeout", "Session timeout is very high (>24 hours), consider reducing for better security", "HIGH_SESSION_TIMEOUT", security.SessionTimeout)
	}

	// Validate max concurrent users
	if security.MaxConcurrentUsers <= 0 {
		result.addError(prefix+".maxConcurrentUsers", "Max concurrent users must be positive", "INVALID_MAX_USERS", security.MaxConcurrentUsers)
	} else if security.MaxConcurrentUsers > 10000 {
		result.addWarning(prefix+".maxConcurrentUsers", "Max concurrent users is very high, ensure your system can handle the load", "HIGH_MAX_USERS", security.MaxConcurrentUsers)
	}

	// Validate allowed origins
	if security.AllowedOrigins != nil {
		for i, origin := range security.AllowedOrigins {
			if origin != "*" && !v.isValidURL(origin) {
				result.addError(fmt.Sprintf("%s.allowedOrigins[%d]", prefix, i), "Invalid origin URL format", "INVALID_ORIGIN", origin)
			}
		}
	}
}

// validateFeatureFlags validates feature flag configuration
func (v *ConfigurationValidator) validateFeatureFlags(features *FeatureFlags, result *ValidationResult) {
	// Feature flags are boolean values, so no specific validation needed
	// Could add warnings for deprecated features in the future
}

// validateRepositories validates repository configurations
func (v *ConfigurationValidator) validateRepositories(repos map[string]*RepositoryConfiguration, result *ValidationResult) {
	repoNameRegex := regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

	for name, repo := range repos {
		prefix := fmt.Sprintf("repositories.%s", name)

		// Validate repository name format
		if !repoNameRegex.MatchString(name) {
			result.addError(prefix, "Repository name must start with alphanumeric character", "INVALID_REPO_NAME", name)
		}

		// Validate overrides if present
		if repo.Overrides != nil {
			v.validateGlobalConfig(repo.Overrides, result)
		}

		// Validate environment settings
		if repo.Environment != nil {
			v.validateEnvironmentSettings(repo.Environment, prefix+".environment", result)
		}

		// Validate security overrides
		if repo.Security != nil {
			v.validateSecurityOverrides(repo.Security, prefix+".security", result)
		}
	}
}

// validateEnvironmentSettings validates environment configuration
func (v *ConfigurationValidator) validateEnvironmentSettings(env *EnvironmentSettings, prefix string, result *ValidationResult) {
	if env.MaxEnvironments <= 0 {
		result.addError(prefix+".maxEnvironments", "Max environments must be positive", "INVALID_MAX_ENVIRONMENTS", env.MaxEnvironments)
	} else if env.MaxEnvironments > 100 {
		result.addWarning(prefix+".maxEnvironments", "Max environments is very high, consider reducing for better resource management", "HIGH_MAX_ENVIRONMENTS", env.MaxEnvironments)
	}

	if env.CleanupDelay < 0 {
		result.addError(prefix+".cleanupDelay", "Cleanup delay cannot be negative", "INVALID_CLEANUP_DELAY", env.CleanupDelay)
	}

	validIsolationLevels := []string{"none", "process", "container", "vm"}
	if env.IsolationLevel != "" && !v.isValidOption(env.IsolationLevel, validIsolationLevels) {
		result.addError(prefix+".isolationLevel", fmt.Sprintf("Invalid isolation level, must be one of: %s", strings.Join(validIsolationLevels, ", ")), "INVALID_ISOLATION_LEVEL", env.IsolationLevel)
	}
}

// validateSecurityOverrides validates security override configuration
func (v *ConfigurationValidator) validateSecurityOverrides(security *SecurityOverrides, prefix string, result *ValidationResult) {
	if security.CustomAllowlist != nil {
		v.validateAllowlist(security.CustomAllowlist, prefix+".customAllowlist", result)
	}

	if security.MaxTimeout <= 0 {
		result.addError(prefix+".maxTimeout", "Max timeout must be positive", "INVALID_MAX_TIMEOUT", security.MaxTimeout)
	}
}

// validateRoles validates role configurations
func (v *ConfigurationValidator) validateRoles(roles map[string]*ConfigRole, result *ValidationResult) {
	roleNameRegex := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)

	for name, role := range roles {
		prefix := fmt.Sprintf("roles.%s", name)

		// Validate role name format
		if !roleNameRegex.MatchString(name) {
			result.addError(prefix, "Role name must start with a letter", "INVALID_ROLE_NAME", name)
		}

		// Validate display name
		if strings.TrimSpace(role.Name) == "" {
			result.addError(prefix+".displayName", "Role display name is required", "MISSING_DISPLAY_NAME", role.Name)
		}

		// Validate permissions
		if role.Permissions == nil || len(role.Permissions) == 0 {
			result.addError(prefix+".permissions", "Role must have at least one permission", "EMPTY_PERMISSIONS", role.Permissions)
		} else {
			v.validatePermissions(role.Permissions, prefix+".permissions", result)
		}
	}
}

// validatePermissions validates permission configurations
func (v *ConfigurationValidator) validatePermissions(permissions []Permission, prefix string, result *ValidationResult) {
	seen := make(map[string]bool)

	for i, perm := range permissions {
		permPrefix := fmt.Sprintf("%s[%d]", prefix, i)

		// Check for duplicate permission IDs
		if seen[perm.ID] {
			result.addError(permPrefix+".id", "Duplicate permission ID", "DUPLICATE_PERMISSION_ID", perm.ID)
		}
		seen[perm.ID] = true

		// Validate required fields
		if strings.TrimSpace(perm.ID) == "" {
			result.addError(permPrefix+".id", "Permission ID is required", "MISSING_PERMISSION_ID", perm.ID)
		}

		if strings.TrimSpace(perm.Name) == "" {
			result.addError(permPrefix+".name", "Permission name is required", "MISSING_PERMISSION_NAME", perm.Name)
		}

		if strings.TrimSpace(perm.Resource) == "" {
			result.addError(permPrefix+".resource", "Permission resource is required", "MISSING_PERMISSION_RESOURCE", perm.Resource)
		}

		if len(perm.Actions) == 0 {
			result.addError(permPrefix+".actions", "Permission must have at least one action", "EMPTY_PERMISSION_ACTIONS", perm.Actions)
		}
	}
}

// validateUsers validates user configurations
func (v *ConfigurationValidator) validateUsers(users map[string]*UserAssignment, result *ValidationResult) {
	for userID, user := range users {
		prefix := fmt.Sprintf("users.%s", userID)

		// Validate email format
		if _, err := mail.ParseAddress(user.Email); err != nil {
			result.addError(prefix+".email", "Invalid email format", "INVALID_EMAIL", user.Email)
		}

		// Validate roles
		if len(user.Roles) == 0 {
			result.addError(prefix+".roles", "User must have at least one role", "EMPTY_USER_ROLES", user.Roles)
		}

		// Validate display name
		if strings.TrimSpace(user.Name) == "" {
			result.addWarning(prefix+".displayName", "User display name is empty", "EMPTY_DISPLAY_NAME", user.Name)
		}
	}
}

// validateTeams validates team configurations
func (v *ConfigurationValidator) validateTeams(teams map[string]*Team, result *ValidationResult) {
	teamNameRegex := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*$`)

	for name, team := range teams {
		prefix := fmt.Sprintf("teams.%s", name)

		// Validate team name format
		if !teamNameRegex.MatchString(name) {
			result.addError(prefix, "Team name must start with a letter", "INVALID_TEAM_NAME", name)
		}

		// Validate display name
		if strings.TrimSpace(team.Name) == "" {
			result.addError(prefix+".displayName", "Team display name is required", "MISSING_TEAM_DISPLAY_NAME", team.Name)
		}

		// Validate members
		if len(team.Members) == 0 {
			result.addWarning(prefix+".members", "Team has no members", "EMPTY_TEAM_MEMBERS", team.Members)
		}
	}
}

// validateMetadata validates metadata configuration
func (v *ConfigurationValidator) validateMetadata(metadata *ConfigurationMetadata, result *ValidationResult) {
	prefix := "metadata"

	// Validate timestamps
	if metadata.CreatedAt.IsZero() {
		result.addWarning(prefix+".createdAt", "Created timestamp is not set", "MISSING_CREATED_AT", metadata.CreatedAt)
	}

	if metadata.UpdatedAt.IsZero() {
		result.addWarning(prefix+".updatedAt", "Updated timestamp is not set", "MISSING_UPDATED_AT", metadata.UpdatedAt)
	}

	// Validate version
	if err := v.validateVersion(metadata.Version); err != nil {
		result.addError(prefix+".version", err.Error(), "INVALID_METADATA_VERSION", metadata.Version)
	}
}

// performCrossValidation performs cross-validation checks
func (v *ConfigurationValidator) performCrossValidation(config *Configuration, result *ValidationResult) {
	// Validate user role references
	if config.Users != nil && config.Roles != nil {
		for userID, user := range config.Users {
			for _, roleID := range user.Roles {
				if _, exists := config.Roles[roleID]; !exists {
					result.addError(fmt.Sprintf("users.%s.roles", userID), fmt.Sprintf("Referenced role '%s' does not exist", roleID), "INVALID_ROLE_REFERENCE", roleID)
				}
			}
		}
	}

	// Validate team member references
	if config.Teams != nil && config.Users != nil {
		for teamID, team := range config.Teams {
			for _, memberID := range team.Members {
				if _, exists := config.Users[memberID]; !exists {
					result.addError(fmt.Sprintf("teams.%s.members", teamID), fmt.Sprintf("Referenced user '%s' does not exist", memberID), "INVALID_USER_REFERENCE", memberID)
				}
			}
		}
	}
}

// Helper methods
func (v *ConfigurationValidator) isValidOption(value string, validOptions []string) bool {
	for _, option := range validOptions {
		if value == option {
			return true
		}
	}
	return false
}

func (v *ConfigurationValidator) isValidURL(url string) bool {
	// Simple URL validation
	return strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://")
}

// ValidationResult helper methods
func (result *ValidationResult) addError(field, message, code string, value interface{}) {
	result.Errors = append(result.Errors, ConfigValidationError{
		Field:   field,
		Message: message,
		Code:    code,
		Value:   value,
	})
}

func (result *ValidationResult) addWarning(field, message, code string, value interface{}) {
	result.Warnings = append(result.Warnings, ConfigValidationError{
		Field:   field,
		Message: message,
		Code:    code,
		Value:   value,
	})
}

func (result *ValidationResult) addSuggestion(suggestion string) {
	result.Suggestions = append(result.Suggestions, suggestion)
}

// ValidateJSON validates configuration from JSON data
func (v *ConfigurationValidator) ValidateJSON(jsonData []byte) (*ValidationResult, error) {
	var config Configuration
	if err := json.Unmarshal(jsonData, &config); err != nil {
		return &ValidationResult{
			Valid: false,
			Errors: []ConfigValidationError{
				{
					Field:   "root",
					Message: fmt.Sprintf("Invalid JSON format: %v", err),
					Code:    "INVALID_JSON",
				},
			},
		}, nil
	}

	return v.ValidateConfiguration(&config), nil
}
