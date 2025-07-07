# Amp Configuration Schema Requirements

## Overview
This document defines the requirements for the JSON-based configuration schema that will enable Amp's MCP configuration panel to manage Container Use settings.

## Context
Based on the existing agent integrations documentation, Container Use works with various MCP-compatible agents through standardized configuration patterns. Amp needs to support similar configuration management through a unified schema.

## Configuration Structure Requirements

### 1. Top-Level Schema Structure
The configuration must support the standard MCP server configuration format:

```json
{
  "mcpServers": {
    "container-use": {
      // Server configuration
    }
  }
}
```

### 2. Server Configuration Properties

#### Required Fields
- **command**: String - Executable command for the server (e.g., "cu")
- **args**: Array of strings - Arguments for the command (e.g., ["stdio"])
- **allowlist**: Array of strings - List of allowed tools or patterns (security requirement)

#### Optional Fields
- **env**: Object - Environment variables (key-value pairs where keys follow pattern `^[A-Z_][A-Z0-9_]*$`)
- **timeout**: Integer - Timeout in seconds (minimum 0, default varies by agent)
- **disabled**: Boolean - Whether the server is disabled (default false)
- **trust**: Boolean - Whether to trust the server automatically
- **autoApprove**: Array of strings - Tools to auto-approve
- **working_directory**: String - Working directory for the server
- **start_on_launch**: Boolean - Whether to start server on launch

### 3. Allowlist Requirements
Support for Container Use specific tools:
- environment_create
- environment_add_service  
- environment_update
- environment_run_cmd
- environment_open
- environment_file_write
- environment_file_read
- environment_file_list
- environment_file_delete
- environment_checkpoint

### 4. Multi-Level Configuration Support

#### Global Configuration
- System-wide settings that apply to all repositories
- Stored in user's home directory or system config location

#### Repository-Level Configuration  
- Project-specific overrides
- Stored in project root or .amp/ directory
- Inherits from global configuration with ability to override

### 5. Schema Validation Requirements

#### Validation Rules
- Command must be non-empty string
- Args must be array of strings
- Environment variable keys must match pattern `^[A-Z_][A-Z0-9_]*$`
- Timeout must be non-negative integer
- Allowlist must contain valid tool identifiers

#### Error Handling
- Clear error messages for validation failures
- Specific field-level error reporting
- Suggestions for common configuration mistakes

### 6. Versioning Requirements
- Schema version field for future compatibility
- Backward compatibility support
- Migration path for schema updates

### 7. Security Requirements
- Allowlist enforcement for tool access
- Validation of command paths
- Environment variable sanitization
- Prevention of code injection through configuration

### 8. Integration Requirements

#### Amp UI Integration
- Form generation from schema
- Real-time validation feedback
- Configuration preview
- Import/export functionality

#### Backend Integration
- Schema validation on save
- Configuration persistence
- Runtime configuration loading
- Error reporting to UI

### 9. Agent Compatibility
The schema must be compatible with configuration formats used by:
- Claude Code
- Cursor
- VSCode/GitHub Copilot
- Windsurf
- Amazon Q Developer
- Zed
- Goose
- Cline
- And other MCP-compatible agents

### 10. Example Use Cases

#### Basic Configuration
```json
{
  "version": "1.0.0",
  "mcpServers": {
    "container-use": {
      "command": "cu",
      "args": ["stdio"],
      "allowlist": [
        "environment_create",
        "environment_run_cmd",
        "environment_file_read",
        "environment_file_write"
      ]
    }
  }
}
```

#### Advanced Configuration with Environment Variables
```json
{
  "version": "1.0.0", 
  "mcpServers": {
    "container-use": {
      "command": "cu",
      "args": ["stdio"],
      "env": {
        "DAGGER_CLOUD_TOKEN": "${DAGGER_CLOUD_TOKEN}",
        "CONTAINER_USE_DEBUG": "true"
      },
      "timeout": 120,
      "allowlist": ["*"],
      "autoApprove": ["environment_create", "environment_file_read"]
    }
  }
}
```

#### Repository-Specific Override
```json
{
  "version": "1.0.0",
  "mcpServers": {
    "container-use": {
      "timeout": 300,
      "env": {
        "PROJECT_SPECIFIC_VAR": "value"
      },
      "allowlist": [
        "environment_*",
        "custom_tool"
      ]
    }
  }
}
```

## Validation Test Cases

### Valid Configurations
1. Minimal required fields only
2. All optional fields included
3. Environment variables with various patterns
4. Allowlist with wildcards
5. Repository-level overrides

### Invalid Configurations
1. Missing required fields
2. Invalid timeout values (negative)
3. Malformed environment variable keys
4. Empty command string
5. Invalid allowlist patterns
6. Circular dependencies in overrides

## Implementation Notes
- Use JSON Schema draft-07 specification
- Leverage existing validation libraries (Ajv recommended)
- Implement strict validation with descriptive error messages
- Support for IDE integration (auto-completion, validation)
- Consider performance implications for large configurations