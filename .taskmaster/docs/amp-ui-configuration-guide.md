# Amp UI Configuration Management Guide

## Overview

The Amp UI Configuration Management system provides a comprehensive solution for managing Container Use MCP server settings through a web-based interface. It supports both global and repository-level configurations, role-based access control (RBAC), team sharing, and enterprise-grade features.

## Configuration Schema

### Schema Structure

The configuration follows a hierarchical structure:

```
Configuration Root
├── Global Settings (applies to all repositories)
├── Repository Settings (overrides global settings)
├── Role Definitions (RBAC permissions)
├── User Management (role assignments)
├── Team Management (shared configurations)
└── Metadata (audit and tracking)
```

### Key Features

1. **Multi-Level Configuration**: Global settings with repository-specific overrides
2. **Role-Based Access Control**: Fine-grained permissions system
3. **Team Collaboration**: Shared configurations for enterprise teams
4. **Audit Trail**: Complete tracking of configuration changes
5. **Versioning**: Schema versioning for backward compatibility
6. **Real-Time Updates**: Support for live configuration updates

## Configuration Blocks

### Global Configuration

The global configuration serves as the default for all repositories:

```json
{
  "global": {
    "mcpServers": {
      "container-use": {
        "command": "cu",
        "args": ["stdio"],
        "allowlist": ["environment_*"],
        "timeout": 120
      }
    },
    "ui": {
      "theme": "auto",
      "language": "en"
    },
    "security": {
      "authMethod": "oauth2",
      "sessionTimeout": 3600
    }
  }
}
```

### Repository-Specific Overrides

Repository configurations override global settings:

```json
{
  "repositories": {
    "my-project": {
      "mcpServers": {
        "container-use": {
          "allowlist": ["*"],
          "autoApprove": ["environment_file_read"]
        }
      }
    }
  }
}
```

### MCP Server Configuration

Each MCP server requires:

- **command**: Executable path or command name
- **args**: Command line arguments array
- **allowlist**: Array of allowed tool patterns (supports wildcards)

Optional settings:
- **env**: Environment variables object
- **timeout**: Timeout in seconds (0-3600)
- **disabled**: Boolean to disable the server
- **trust**: Auto-trust server flag
- **autoApprove**: Tools to auto-approve
- **working_directory**: Working directory path
- **start_on_launch**: Auto-start flag

## Role-Based Access Control (RBAC)

### Role Definition

```json
{
  "roles": {
    "admin": {
      "displayName": "Administrator",
      "description": "Full system access",
      "permissions": {
        "canEditGlobal": true,
        "canEditRepos": "*",
        "canManageUsers": true,
        "canViewAuditLogs": true,
        "canManageServers": true
      }
    },
    "developer": {
      "displayName": "Developer",
      "permissions": {
        "canEditGlobal": false,
        "canEditRepos": ["project1", "project2"],
        "canManageUsers": false
      }
    }
  }
}
```

### User Management

```json
{
  "users": {
    "alice@example.com": {
      "email": "alice@example.com",
      "displayName": "Alice Smith",
      "roles": ["admin"],
      "enabled": true
    }
  }
}
```

### Permission Types

- **canEditGlobal**: Edit global configuration
- **canEditRepos**: Edit repository configs (array or "*" for all)
- **canManageUsers**: Manage user accounts and roles
- **canViewAuditLogs**: Access audit logs
- **canManageServers**: Manage MCP server configurations

## Team Management

For enterprise environments with shared configurations:

```json
{
  "teams": {
    "backend-team": {
      "displayName": "Backend Team",
      "description": "Backend development team",
      "members": ["alice@example.com", "bob@example.com"],
      "owners": ["alice@example.com"],
      "sharedConfigs": ["backend-config-1"]
    }
  }
}
```

## UI Configuration Options

### Theme and Appearance

```json
{
  "ui": {
    "theme": "dark",          // "light", "dark", "auto"
    "language": "en-US",      // ISO 639-1 format
    "notifications": {
      "enabled": true,
      "level": "info"         // "error", "warning", "info", "debug"
    },
    "dashboard": {
      "defaultView": "overview",  // "overview", "servers", "environments", "settings"
      "refreshInterval": 30       // Auto-refresh interval in seconds
    }
  }
}
```

### Security Settings

```json
{
  "security": {
    "authMethod": "oauth2",     // "none", "api_key", "oauth2", "mutual_tls"
    "sessionTimeout": 3600,     // Session timeout in seconds
    "requireMFA": false,        // Multi-factor authentication
    "auditLogging": true,       // Enable audit logging
    "ipWhitelist": [            // Allowed IP addresses/CIDR blocks
      "192.168.1.0/24",
      "10.0.0.1"
    ]
  }
}
```

### Feature Flags

```json
{
  "features": {
    "realTimeUpdates": true,      // Live configuration updates
    "advancedMetrics": false,     // Advanced performance metrics
    "experimentalFeatures": false, // Beta features
    "teamSharing": true           // Team-shared configurations
  }
}
```

## Audit and Metadata

All configurations include metadata for tracking:

```json
{
  "metadata": {
    "createdBy": "alice@example.com",
    "updatedBy": "bob@example.com",
    "createdAt": "2025-07-07T06:00:00Z",
    "updatedAt": "2025-07-07T06:55:00Z",
    "configHash": "a1b2c3d4..."  // SHA-256 integrity hash
  }
}
```

## Configuration Inheritance

Settings follow this inheritance hierarchy:

1. **Default Values**: Schema defaults
2. **Global Configuration**: System-wide settings
3. **Repository Configuration**: Project-specific overrides
4. **User Preferences**: Personal UI settings (future)

## Validation Rules

### Required Fields

- `version`: Must follow semantic versioning (x.y.z)
- `global`: Must be present
- `global.mcpServers[].command`: Server executable
- `global.mcpServers[].args`: Arguments array
- `global.mcpServers[].allowlist`: Non-empty tool list

### Format Validation

- **Server Names**: Alphanumeric with hyphens/underscores
- **Environment Variables**: Uppercase with underscores
- **Email Addresses**: Valid email format
- **Version**: Semantic versioning pattern
- **Timeouts**: 0-3600 seconds
- **IP Addresses**: Valid IPv4 with optional CIDR

### Security Constraints

- Allowlists cannot be empty
- Role names must start with letters
- User emails must be valid
- Repository names follow naming conventions

## Best Practices

### Configuration Management

1. **Start Simple**: Begin with basic global settings
2. **Use Inheritance**: Let repositories inherit from global
3. **Minimize Overrides**: Only override when necessary
4. **Document Changes**: Use descriptive commit messages

### Security

1. **Principle of Least Privilege**: Grant minimal required permissions
2. **Regular Audits**: Review role assignments periodically
3. **Secure Defaults**: Use restrictive default settings
4. **Monitor Access**: Enable audit logging

### Team Collaboration

1. **Clear Ownership**: Assign team owners
2. **Shared Standards**: Establish team configuration standards
3. **Version Control**: Track configuration changes
4. **Regular Reviews**: Review shared configurations

## Migration Guide

### From Basic Schema

1. Update version to "1.2.0"
2. Wrap existing config in "global" block
3. Add role definitions if needed
4. Configure UI preferences
5. Test with validation script

### Example Migration

**Before:**
```json
{
  "mcpServers": {
    "container-use": {
      "command": "cu",
      "args": ["stdio"],
      "allowlist": ["environment_create"]
    }
  }
}
```

**After:**
```json
{
  "version": "1.2.0",
  "global": {
    "mcpServers": {
      "container-use": {
        "command": "cu",
        "args": ["stdio"],
        "allowlist": ["environment_create"]
      }
    }
  }
}
```

## Troubleshooting

### Common Issues

1. **Schema Validation Errors**
   - Check version format (must be x.y.z)
   - Ensure allowlist is not empty
   - Verify email formats in user definitions

2. **Permission Issues**
   - Check role assignments
   - Verify repository access permissions
   - Review global edit permissions

3. **UI Not Loading**
   - Check authentication method
   - Verify session timeout settings
   - Review feature flag configurations

### Validation

Use the provided validation script:

```bash
node validate-ui-schema.js
```

This will test the schema against various configuration examples and report any issues.

## API Integration

The configuration schema is designed to work with REST APIs:

- **GET /api/config**: Retrieve current configuration
- **PUT /api/config**: Update configuration (with validation)
- **GET /api/config/validate**: Validate configuration
- **GET /api/config/schema**: Get current schema version

For real-time updates, WebSocket endpoints support:

- **config.updated**: Configuration change notifications
- **config.validated**: Validation result notifications
- **user.permission.changed**: Permission update notifications

## Future Enhancements

Planned features for future versions:

1. **Configuration Templates**: Pre-defined configuration sets
2. **Import/Export**: Bulk configuration management
3. **Configuration Diff**: Visual change comparison
4. **Policy Engine**: Advanced governance rules
5. **Integration APIs**: Third-party system integration

---

For more information, see the [API documentation](./api-reference.md) and [troubleshooting guide](../TROUBLESHOOTING_GUIDE.md).