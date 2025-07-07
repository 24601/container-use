# Container Use Allowlisting System Guide

This comprehensive guide covers the Container Use allowlisting system implementation, configuration, and usage for secure tool access control in Amp's MCP environment.

## Table of Contents

1. [Overview](#overview)
2. [Quick Start](#quick-start)
3. [Allowlist Configuration](#allowlist-configuration)
4. [Supported Tools](#supported-tools)
5. [Wildcard Patterns](#wildcard-patterns)
6. [Integration Examples](#integration-examples)
7. [Security Considerations](#security-considerations)
8. [Troubleshooting](#troubleshooting)
9. [API Reference](#api-reference)

---

## Overview

The Container Use allowlisting system provides fine-grained access control for MCP server tools, enabling secure integration with Amp's agent environment. It supports both direct tool names and wildcard patterns for flexible configuration management.

### Key Features

- **Comprehensive Tool Support**: All Container Use MCP server tools and CLI commands
- **Wildcard Pattern Matching**: Flexible pattern-based allowlisting (e.g., `environment_*`)
- **Dual Namespacing**: Support for both direct and MCP-prefixed tool identifiers
- **Security Validation**: Robust input validation and injection prevention
- **Schema Validation**: JSON schema-based configuration validation
- **Integration Ready**: Seamless integration with existing Amp configurations

### Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Amp Agent     │◄──►│  Allowlist       │◄──►│  Container Use  │
│   Environment   │    │  Validation      │    │  MCP Server     │
└─────────────────┘    └──────────────────┘    └─────────────────┘
         │                       │                       │
         │              ┌────────▼────────┐             │
         └──────────────►│  Configuration  │◄────────────┘
                        │  Management     │
                        └─────────────────┘
```

---

## Quick Start

### 1. Basic Configuration

Create a basic allowlist configuration in your Amp rule file (e.g., `amp.mdc`):

```yaml
allowlist:
  - "environment_*"
  - "mcp__container-use__environment_*"
  - "cu_*"
  - "list_*"
  - "get_*"
```

### 2. Enable Container Use Tools

Add these specific tools to enable full Container Use functionality:

```yaml
allowlist:
  # Environment Management
  - "environment_create"
  - "environment_open"  
  - "environment_update"
  - "environment_list"
  - "environment_delete"
  
  # File Operations
  - "environment_file_read"
  - "environment_file_write" 
  - "environment_file_list"
  - "environment_file_delete"
  
  # Command Execution
  - "environment_run_cmd"
  - "environment_add_service"
  - "environment_checkpoint"
  
  # CLI Commands
  - "cu_list"
  - "cu_checkout"
  - "cu_delete"
  - "cu_diff"
  - "cu_log"
  - "cu_merge"
  - "cu_watch"
```

### 3. Test Configuration

Verify your allowlist configuration:

```bash
# Test MCP server with allowlist
curl -X POST http://localhost:8080/api/validate-allowlist \
  -H "Content-Type: application/json" \
  -d '{"allowlist": ["environment_*", "cu_*"]}'
```

---

## Allowlist Configuration

### Configuration Format

The allowlist uses a simple array format supporting both exact tool names and wildcard patterns:

```yaml
allowlist:
  - "exact_tool_name"        # Exact match
  - "prefix_*"               # Prefix wildcard
  - "*_suffix"               # Suffix wildcard  
  - "mcp__namespace__*"      # MCP-prefixed tools
```

### Configuration Locations

#### 1. Global Configuration
```bash
~/.amp/config/allowlist.yaml
```

#### 2. Repository Configuration  
```bash
.amp/allowlist.yaml
```

#### 3. Environment Variable
```bash
export AMP_ALLOWLIST="environment_*,cu_*,list_*"
```

### Configuration Validation

All configurations are validated against a JSON schema:

```json
{
  "type": "object",
  "properties": {
    "allowlist": {
      "type": "array",
      "items": {
        "anyOf": [
          {
            "type": "string",
            "pattern": "^[a-zA-Z][a-zA-Z0-9_-]*\\*?$"
          },
          {
            "enum": [
              "environment_create", "environment_open", "environment_update",
              "environment_list", "environment_delete", "environment_file_read",
              "environment_file_write", "environment_file_list", 
              "environment_file_delete", "environment_run_cmd",
              "environment_add_service", "environment_checkpoint"
            ]
          }
        ]
      }
    }
  },
  "required": ["allowlist"]
}
```

---

## Supported Tools

### MCP Server Tools

#### Environment Management
| Tool | Description | Usage |
|------|-------------|-------|
| `environment_create` | Create new environment | `{"name": "myenv", "template": "base"}` |
| `environment_open` | Open existing environment | `{"name": "myenv"}` |
| `environment_update` | Update environment config | `{"name": "myenv", "config": {...}}` |
| `environment_list` | List all environments | `{}` |
| `environment_delete` | Delete environment | `{"name": "myenv"}` |

#### File Operations
| Tool | Description | Usage |
|------|-------------|-------|
| `environment_file_read` | Read file from environment | `{"name": "myenv", "path": "/app/config"}` |
| `environment_file_write` | Write file to environment | `{"name": "myenv", "path": "/app/config", "content": "..."}` |
| `environment_file_list` | List files in environment | `{"name": "myenv", "path": "/app"}` |
| `environment_file_delete` | Delete file from environment | `{"name": "myenv", "path": "/app/temp"}` |

#### Command Execution
| Tool | Description | Usage |
|------|-------------|-------|
| `environment_run_cmd` | Execute command in environment | `{"name": "myenv", "cmd": "npm install"}` |
| `environment_add_service` | Add service to environment | `{"name": "myenv", "service": {...}}` |
| `environment_checkpoint` | Create environment checkpoint | `{"name": "myenv", "description": "..."}` |

### MCP-Prefixed Tools

All tools are also available with MCP namespace prefixes:

```yaml
allowlist:
  - "mcp__container-use__environment_create"
  - "mcp__container-use__environment_open"
  - "mcp__container-use__environment_file_read"
  # ... etc
```

### CLI Commands

| Command | Description | Allowlist Entry |
|---------|-------------|-----------------|
| `cu list` | List environments | `cu_list` |
| `cu checkout <name>` | Switch environment | `cu_checkout` |
| `cu delete <name>` | Delete environment | `cu_delete` |
| `cu diff <name>` | Show environment diff | `cu_diff` |  
| `cu log <name>` | Show environment log | `cu_log` |
| `cu merge <name>` | Merge environment | `cu_merge` |
| `cu watch <name>` | Watch environment | `cu_watch` |

---

## Wildcard Patterns

### Pattern Types

#### 1. Prefix Wildcards
```yaml
allowlist:
  - "environment_*"          # Matches: environment_create, environment_open, etc.
  - "cu_*"                   # Matches: cu_list, cu_checkout, etc.
  - "mcp__container-use__*"  # Matches: all MCP-prefixed tools
```

#### 2. Suffix Wildcards
```yaml
allowlist:
  - "*_create"     # Matches: environment_create, service_create, etc.
  - "*_list"       # Matches: environment_list, cu_list, etc.
```

#### 3. Complex Patterns
```yaml
allowlist:
  - "environment_file_*"     # File operations only
  - "mcp__*__environment_*"  # MCP-prefixed environment tools
```

### Pattern Security

Dangerous patterns are automatically blocked:

```yaml
# ❌ BLOCKED - Security risks
allowlist:
  - ".*"          # Regex wildcards blocked
  - "*.*"         # Multiple wildcards blocked  
  - "*;*"         # Shell metacharacters blocked
  - "*|*"         # Command injection blocked
  - "../*"        # Path traversal blocked
```

### Pattern Validation

All patterns are validated for:
- ✅ Length limits (max 256 characters)
- ✅ Character restrictions (alphanumeric, `_`, `-`, `.`, `:`)
- ✅ Injection prevention (no shell metacharacters)
- ✅ Path traversal prevention (no `../`, `~`)
- ✅ URL scheme blocking (`javascript:`, `data:`, `file://`)

---

## Integration Examples

### Example 1: Basic Amp Integration

**amp.mdc**:
```yaml
name: "Container Use Environment"
description: "Secure Container Use tool access"

allowlist:
  - "environment_*"
  - "cu_*"
  
security:
  timeout: 30
  rate_limit: 100
```

### Example 2: Development Environment

**amp.mdc** (development):
```yaml
name: "Container Use Development"
description: "Full Container Use access for development"

allowlist:
  - "environment_*"
  - "mcp__container-use__environment_*"
  - "cu_*"
  - "list_*"
  - "get_*"
  
security:
  timeout: 60
  debug: true
```

### Example 3: Production Environment

**amp.mdc** (production):
```yaml
name: "Container Use Production"
description: "Restricted Container Use access for production"

allowlist:
  - "environment_open"
  - "environment_list"
  - "environment_file_read"
  - "cu_list"
  - "cu_checkout"
  
security:
  timeout: 15
  rate_limit: 50
  audit_logging: true
```

### Example 4: Team Configuration

**team-config.yaml**:
```yaml
teams:
  developers:
    allowlist:
      - "environment_*"
      - "cu_*"
  
  ops:
    allowlist:
      - "environment_list"
      - "environment_file_read"
      - "cu_list"
  
  admins:
    allowlist:
      - "*"  # Full access (use with caution)
```

---

## Security Considerations

### Input Validation

The allowlisting system implements comprehensive security controls:

```go
// Example validation logic
func isValidWildcardPattern(pattern string) bool {
    // 1. Length validation
    if len(pattern) > 256 {
        return false
    }
    
    // 2. Character validation  
    if !regexp.MustCompile(`^[a-zA-Z0-9_\-.:*]+$`).MatchString(pattern) {
        return false
    }
    
    // 3. Dangerous pattern detection
    dangerousPatterns := []string{
        ".*", "..*", "*.*", "*/*", "*\\*", "*;*", "*|*", "*&*",
        "*$*", "*`*", "*(*", "*)*", "*[*", "*]*", "*{*", "*}*"
    }
    
    for _, dangerous := range dangerousPatterns {
        if strings.Contains(pattern, dangerous) {
            return false
        }
    }
    
    return true
}
```

### Authentication Integration

The allowlist works with existing authentication mechanisms:

```yaml
auth:
  enabled: true
  methods:
    - api_key
    - jwt
    - oauth2
  
allowlist_enforcement: "post_auth"  # Enforce after authentication
```

### Audit Logging

All allowlist decisions are logged for security auditing:

```json
{
  "timestamp": "2025-07-07T14:30:00Z",
  "user": "user123",
  "tool": "environment_create",
  "allowlist_match": "environment_*",
  "action": "allowed",
  "request_id": "req-abc123"
}
```

---

## Troubleshooting

### Common Issues

#### 1. Tool Access Denied

**Error**: `Tool 'environment_create' not allowed`

**Solution**: Add tool to allowlist:
```yaml
allowlist:
  - "environment_create"
  # OR use wildcard
  - "environment_*"
```

#### 2. Wildcard Pattern Not Working

**Error**: `Pattern 'env_*' doesn't match 'environment_create'`

**Solution**: Use correct prefix:
```yaml
allowlist:
  - "environment_*"  # Correct
  # NOT "env_*"
```

#### 3. MCP-Prefixed Tools Blocked

**Error**: `Tool 'mcp__container-use__environment_create' not allowed`

**Solution**: Add MCP-prefixed patterns:
```yaml
allowlist:
  - "environment_*"                    # Direct tools
  - "mcp__container-use__environment_*" # MCP-prefixed tools
```

#### 4. Configuration Validation Failed

**Error**: `Invalid allowlist configuration`

**Solution**: Check pattern syntax:
```yaml
# ✅ Valid patterns
allowlist:
  - "environment_create"
  - "environment_*"
  - "cu_list"

# ❌ Invalid patterns  
allowlist:
  - "env.*"        # Regex not allowed
  - "*environment" # Must start with letter
  - "env;cmd"      # Semicolon not allowed
```

### Debug Mode

Enable debug logging for troubleshooting:

```yaml
logging:
  level: debug
  allowlist_decisions: true
```

Debug output example:
```
DEBUG Evaluating allowlist pattern="environment_*" tool="environment_create" match=true
DEBUG Allowlist decision tool="environment_create" allowed=true reason="matched_pattern:environment_*"
```

### Validation Tools

Use built-in validation tools:

```bash
# Validate allowlist configuration
curl -X POST http://localhost:8080/api/validate-allowlist \
  -H "Content-Type: application/json" \
  -d @allowlist-config.json

# Test tool access
curl -X POST http://localhost:8080/api/test-tool-access \
  -H "Content-Type: application/json" \
  -d '{"tool": "environment_create", "allowlist": ["environment_*"]}'
```

---

## API Reference

### Validation Endpoints

#### POST /api/validate-allowlist
Validate allowlist configuration.

**Request**:
```json
{
  "allowlist": ["environment_*", "cu_*"]
}
```

**Response**:
```json
{
  "valid": true,
  "patterns_tested": 2,
  "invalid_patterns": [],
  "security_warnings": []
}
```

#### POST /api/test-tool-access
Test tool access against allowlist.

**Request**:
```json
{
  "tool": "environment_create",
  "allowlist": ["environment_*"]
}
```

**Response**:
```json
{
  "tool": "environment_create",
  "allowed": true,
  "matched_pattern": "environment_*",
  "reason": "prefix_wildcard_match"
}
```

### Configuration Endpoints

#### GET /api/allowlist/config
Get current allowlist configuration.

**Response**:
```json
{
  "global_allowlist": ["environment_*"],
  "repository_allowlist": ["cu_*"],
  "effective_allowlist": ["environment_*", "cu_*"],
  "source": "merged"
}
```

#### PUT /api/allowlist/config
Update allowlist configuration.

**Request**:
```json
{
  "allowlist": ["environment_*", "cu_*"],
  "scope": "repository"
}
```

**Response**:
```json
{
  "updated": true,
  "validation_result": {
    "valid": true,
    "patterns_count": 2
  }
}
```

### Schema Endpoints

#### GET /api/allowlist/schema
Get JSON schema for allowlist validation.

**Response**:
```json
{
  "schema": {
    "type": "object",
    "properties": {
      "allowlist": {
        "type": "array",
        "items": {...}
      }
    }
  }
}
```

---

## Support and Resources

### Documentation
- [Container Use Documentation](../README.md)
- [MCP Server Setup Guide](./SETUP_GUIDE.md)
- [Security Review Report](./SECURITY_REVIEW_REPORT.md)
- [Troubleshooting Guide](./TROUBLESHOOTING_GUIDE.md)

### API Documentation
- [Configuration API Reference](./configuration_api.go)
- [Validation API Reference](./configuration_validation.go)

### Testing Resources
- [Integration Tests](./allowlist_integration_test.go)
- [Wildcard Validation Tests](./wildcard_validation_test.go)
- [Configuration Tests](./config_validation_test.go)

### Support Channels
- **Issues**: Report bugs and feature requests on GitHub
- **Documentation**: Check existing guides and API references
- **Security**: Report security issues through appropriate channels

---

*This guide covers the Container Use allowlisting system as implemented in Task 6. For additional assistance, refer to the comprehensive test suite and security documentation.*