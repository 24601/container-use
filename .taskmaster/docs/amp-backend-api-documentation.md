# Amp Configuration Management Backend API Documentation

## Overview

The Amp Configuration Management Backend API provides RESTful endpoints for managing Container Use MCP server configurations. It supports CRUD operations for global settings, repository-specific configurations, user management, role-based access control, and audit logging.

## Base URL

```
http://localhost:8080/api
```

## Authentication

All API endpoints (except `/health`) require authentication. Authentication is handled via the configured authentication method in the MCP server setup.

### Authentication Headers

```http
Authorization: Bearer <token>
```

## Global Endpoints

### Health Check

Check the health status of the API server.

**Endpoint:** `GET /health`  
**Authentication:** Not required

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2024-07-07T14:30:25Z",
  "version": "1.0.0",
  "services": {
    "configuration_store": "healthy",
    "authentication": "healthy"
  }
}
```

### Version Information

Get version information about the API.

**Endpoint:** `GET /api/version`  
**Authentication:** Required

**Response:**
```json
{
  "version": "1.0.0",
  "api_version": "1.0.0",
  "build_time": "2024-07-07T14:30:25Z"
}
```

## Configuration Endpoints

### Get Complete Configuration

Retrieve the complete configuration including global settings, repositories, roles, users, and teams.

**Endpoint:** `GET /api/configuration`  
**Authentication:** Required  
**Permissions:** `config.global.read`

**Response:**
```json
{
  "version": "1.0.0",
  "global": {
    "mcpServers": {
      "container-use": {
        "command": "cu",
        "args": ["stdio"],
        "allowlist": ["environment_*", "list_*", "inspect_*"],
        "timeout": 120,
        "enabled": true
      }
    },
    "ui": {
      "theme": "auto",
      "language": "en",
      "notifications": true,
      "autoSave": true,
      "saveDelay": 5
    },
    "security": {
      "requireAuth": true,
      "sessionTimeout": 3600,
      "maxConcurrentUsers": 100,
      "allowedOrigins": ["*"],
      "rateLimiting": true,
      "auditLogging": true
    },
    "features": {
      "teamSharing": true,
      "advancedEditor": true,
      "realTimeUpdates": true,
      "configurationImport": true,
      "configurationExport": true
    }
  },
  "repositories": {
    "my-repo": {
      "inherit": true,
      "overrides": null,
      "environment": {
        "maxEnvironments": 5,
        "autoCleanup": true,
        "cleanupDelay": 60,
        "isolationLevel": "container"
      },
      "security": {
        "customAllowlist": ["environment_*"],
        "maxTimeout": 120,
        "requireApproval": false
      },
      "metadata": {
        "createdAt": "2024-07-07T14:30:25Z",
        "updatedAt": "2024-07-07T14:30:25Z",
        "lastAccess": "2024-07-07T14:30:25Z",
        "accessCount": 1
      }
    }
  },
  "roles": {
    "admin": {
      "id": "admin",
      "name": "Administrator",
      "description": "Full system access with all permissions",
      "permissions": [
        {
          "id": "config.global.read",
          "name": "Read Global Configuration",
          "description": "View global configuration settings",
          "resource": "configuration",
          "actions": ["read"]
        }
      ],
      "isSystem": true,
      "createdAt": "2024-07-07T14:30:25Z",
      "updatedAt": "2024-07-07T14:30:25Z"
    }
  },
  "users": {
    "user1": {
      "userId": "user1",
      "email": "user1@example.com",
      "name": "User One",
      "roles": ["admin"],
      "status": "active",
      "createdAt": "2024-07-07T14:30:25Z",
      "updatedAt": "2024-07-07T14:30:25Z"
    }
  },
  "teams": {},
  "metadata": {
    "createdAt": "2024-07-07T14:30:25Z",
    "updatedAt": "2024-07-07T14:30:25Z",
    "version": "1.0.0",
    "auditTrail": []
  }
}
```

### Update Complete Configuration

Update the complete configuration.

**Endpoint:** `PUT /api/configuration`  
**Authentication:** Required  
**Permissions:** `config.global.write`

**Request Body:**
```json
{
  "version": "1.0.0",
  "global": { /* GlobalConfiguration object */ },
  "repositories": { /* Repository configurations */ },
  "roles": { /* Role definitions */ },
  "users": { /* User assignments */ },
  "teams": { /* Team configurations */ }
}
```

**Response:**
```json
{
  "success": true,
  "message": "Configuration updated successfully"
}
```

### Get Global Configuration

Retrieve only the global configuration settings.

**Endpoint:** `GET /api/configuration/global`  
**Authentication:** Required  
**Permissions:** `config.global.read`

**Response:**
```json
{
  "mcpServers": {
    "container-use": {
      "command": "cu",
      "args": ["stdio"],
      "allowlist": ["environment_*", "list_*", "inspect_*"],
      "timeout": 120,
      "enabled": true,
      "environment": {}
    }
  },
  "ui": {
    "theme": "auto",
    "language": "en",
    "notifications": true,
    "autoSave": true,
    "saveDelay": 5
  },
  "security": {
    "requireAuth": true,
    "sessionTimeout": 3600,
    "maxConcurrentUsers": 100,
    "allowedOrigins": ["*"],
    "rateLimiting": true,
    "auditLogging": true
  },
  "features": {
    "teamSharing": true,
    "advancedEditor": true,
    "realTimeUpdates": true,
    "configurationImport": true,
    "configurationExport": true
  }
}
```

### Update Global Configuration

Update the global configuration settings.

**Endpoint:** `PUT /api/configuration/global`  
**Authentication:** Required  
**Permissions:** `config.global.write`

**Request Body:**
```json
{
  "mcpServers": {
    "container-use": {
      "command": "cu",
      "args": ["stdio"],
      "allowlist": ["environment_*", "list_*", "inspect_*"],
      "timeout": 180,
      "enabled": true
    }
  },
  "ui": {
    "theme": "dark",
    "language": "en",
    "notifications": true,
    "autoSave": true,
    "saveDelay": 3
  }
}
```

**Response:**
```json
{
  "success": true,
  "message": "Global configuration updated successfully"
}
```

## Repository Configuration Endpoints

### Get Repository Configuration

Retrieve configuration for a specific repository.

**Endpoint:** `GET /api/configuration/repository/{id}`  
**Authentication:** Required  
**Permissions:** `config.repository.read`

**Path Parameters:**
- `id` (string): Repository identifier

**Response:**
```json
{
  "inherit": true,
  "overrides": null,
  "environment": {
    "maxEnvironments": 5,
    "autoCleanup": true,
    "cleanupDelay": 60,
    "isolationLevel": "container"
  },
  "security": {
    "customAllowlist": ["environment_*"],
    "maxTimeout": 120,
    "requireApproval": false
  },
  "metadata": {
    "createdAt": "2024-07-07T14:30:25Z",
    "updatedAt": "2024-07-07T14:30:25Z",
    "lastAccess": "2024-07-07T14:30:25Z",
    "accessCount": 1
  }
}
```

### Update Repository Configuration

Update configuration for a specific repository.

**Endpoint:** `PUT /api/configuration/repository/{id}`  
**Authentication:** Required  
**Permissions:** `config.repository.write`

**Path Parameters:**
- `id` (string): Repository identifier

**Request Body:**
```json
{
  "inherit": false,
  "overrides": {
    "mcpServers": {
      "container-use": {
        "timeout": 300
      }
    }
  },
  "environment": {
    "maxEnvironments": 10,
    "autoCleanup": true,
    "cleanupDelay": 30,
    "isolationLevel": "container"
  },
  "security": {
    "customAllowlist": ["environment_*", "list_*"],
    "maxTimeout": 300,
    "requireApproval": true
  }
}
```

**Response:**
```json
{
  "success": true,
  "message": "Repository configuration updated successfully"
}
```

### Delete Repository Configuration

Delete configuration for a specific repository (revert to global inheritance).

**Endpoint:** `DELETE /api/configuration/repository/{id}`  
**Authentication:** Required  
**Permissions:** `config.repository.delete`

**Path Parameters:**
- `id` (string): Repository identifier

**Response:**
```json
{
  "success": true,
  "message": "Repository configuration deleted successfully"
}
```

## Configuration Testing

### Test Configuration

Test a configuration before applying it.

**Endpoint:** `POST /api/configuration/test`  
**Authentication:** Required  
**Permissions:** `config.test`

**Request Body:**
```json
{
  "version": "1.0.0",
  "global": {
    "mcpServers": {
      "container-use": {
        "command": "cu",
        "args": ["stdio"],
        "allowlist": ["environment_*"],
        "timeout": 120,
        "enabled": true
      }
    }
  }
}
```

**Response:**
```json
{
  "success": true,
  "message": "Configuration test passed",
  "details": {
    "container-use": "OK"
  },
  "errors": []
}
```

**Error Response:**
```json
{
  "success": false,
  "message": "Configuration test failed",
  "details": {},
  "errors": [
    "MCP server container-use: timeout must be positive"
  ]
}
```

## Role Management Endpoints

### Get All Roles

Retrieve all defined roles.

**Endpoint:** `GET /api/roles`  
**Authentication:** Required  
**Permissions:** `roles.read`

**Response:**
```json
{
  "admin": {
    "id": "admin",
    "name": "Administrator",
    "description": "Full system access with all permissions",
    "permissions": [
      {
        "id": "config.global.read",
        "name": "Read Global Configuration",
        "description": "View global configuration settings",
        "resource": "configuration",
        "actions": ["read"]
      }
    ],
    "isSystem": true,
    "createdAt": "2024-07-07T14:30:25Z",
    "updatedAt": "2024-07-07T14:30:25Z"
  }
}
```

### Create Role

Create a new role.

**Endpoint:** `POST /api/roles`  
**Authentication:** Required  
**Permissions:** `roles.create`

**Request Body:**
```json
{
  "id": "custom-role",
  "name": "Custom Role",
  "description": "Custom role with specific permissions",
  "permissions": [
    {
      "id": "config.global.read",
      "name": "Read Global Configuration",
      "description": "View global configuration settings",
      "resource": "configuration",
      "actions": ["read"]
    }
  ]
}
```

**Response:**
```json
{
  "success": true,
  "message": "Role created successfully",
  "roleId": "custom-role"
}
```

### Get Specific Role

Retrieve a specific role by ID.

**Endpoint:** `GET /api/roles/{id}`  
**Authentication:** Required  
**Permissions:** `roles.read`

**Path Parameters:**
- `id` (string): Role identifier

### Update Role

Update an existing role.

**Endpoint:** `PUT /api/roles/{id}`  
**Authentication:** Required  
**Permissions:** `roles.update`

**Path Parameters:**
- `id` (string): Role identifier

### Delete Role

Delete a role (cannot delete system roles).

**Endpoint:** `DELETE /api/roles/{id}`  
**Authentication:** Required  
**Permissions:** `roles.delete`

**Path Parameters:**
- `id` (string): Role identifier

## User Management Endpoints

### Get All Users

Retrieve all users.

**Endpoint:** `GET /api/users`  
**Authentication:** Required  
**Permissions:** `users.read`

**Response:**
```json
{
  "user1": {
    "userId": "user1",
    "email": "user1@example.com",
    "name": "User One",
    "roles": ["admin"],
    "status": "active",
    "createdAt": "2024-07-07T14:30:25Z",
    "updatedAt": "2024-07-07T14:30:25Z"
  }
}
```

### Create User

Create a new user.

**Endpoint:** `POST /api/users`  
**Authentication:** Required  
**Permissions:** `users.create`

**Request Body:**
```json
{
  "userId": "new-user",
  "email": "newuser@example.com",
  "name": "New User",
  "roles": ["developer"],
  "status": "active"
}
```

### Get Specific User

Retrieve a specific user by ID.

**Endpoint:** `GET /api/users/{id}`  
**Authentication:** Required  
**Permissions:** `users.read`

**Path Parameters:**
- `id` (string): User identifier

### Update User

Update an existing user.

**Endpoint:** `PUT /api/users/{id}`  
**Authentication:** Required  
**Permissions:** `users.update`

**Path Parameters:**
- `id` (string): User identifier

### Delete User

Delete a user.

**Endpoint:** `DELETE /api/users/{id}`  
**Authentication:** Required  
**Permissions:** `users.delete`

**Path Parameters:**
- `id` (string): User identifier

## Team Management Endpoints

### Get All Teams

Retrieve all teams.

**Endpoint:** `GET /api/teams`  
**Authentication:** Required  
**Permissions:** `teams.read`

### Create Team

Create a new team.

**Endpoint:** `POST /api/teams`  
**Authentication:** Required  
**Permissions:** `teams.create`

### Get Specific Team

**Endpoint:** `GET /api/teams/{id}`  
**Authentication:** Required  
**Permissions:** `teams.read`

### Update Team

**Endpoint:** `PUT /api/teams/{id}`  
**Authentication:** Required  
**Permissions:** `teams.update`

### Delete Team

**Endpoint:** `DELETE /api/teams/{id}`  
**Authentication:** Required  
**Permissions:** `teams.delete`

## Audit Endpoints

### Get Audit Log

Retrieve audit log entries.

**Endpoint:** `GET /api/audit`  
**Authentication:** Required  
**Permissions:** `audit.read`

**Query Parameters:**
- `start_date` (string, optional): Start date filter (ISO 8601 format)
- `end_date` (string, optional): End date filter (ISO 8601 format)
- `user_id` (string, optional): Filter by user ID
- `action` (string, optional): Filter by action type
- `resource` (string, optional): Filter by resource type
- `limit` (int, optional): Maximum number of entries to return (default: 50)
- `offset` (int, optional): Number of entries to skip (default: 0)

**Response:**
```json
{
  "entries": [
    {
      "id": "audit_1720361425123456789",
      "timestamp": "2024-07-07T14:30:25Z",
      "userId": "user1",
      "action": "configuration.global.update",
      "resource": "global",
      "changes": [
        {
          "path": "ui.theme",
          "oldValue": "light",
          "newValue": "dark",
          "operation": "update"
        }
      ],
      "metadata": {
        "ip_address": "192.168.1.100",
        "user_agent": "Mozilla/5.0..."
      }
    }
  ],
  "total": 1,
  "limit": 50,
  "offset": 0
}
```

### Export Audit Log

Export audit log in various formats.

**Endpoint:** `GET /api/audit/export`  
**Authentication:** Required  
**Permissions:** `audit.export`

**Query Parameters:**
- `format` (string): Export format (`csv` or `json`)
- `start_date` (string, optional): Start date filter
- `end_date` (string, optional): End date filter
- Other filters same as `/api/audit`

**Response:** File download with appropriate Content-Type header

## Utility Endpoints

### Get Available Permissions

Retrieve all available permissions in the system.

**Endpoint:** `GET /api/permissions`  
**Authentication:** Required

**Response:**
```json
[
  {
    "id": "config.global.read",
    "name": "Read Global Configuration",
    "description": "View global configuration settings",
    "resource": "configuration",
    "actions": ["read"]
  },
  {
    "id": "config.global.write",
    "name": "Write Global Configuration",
    "description": "Modify global configuration settings",
    "resource": "configuration",
    "actions": ["write", "update"]
  }
]
```

## Error Responses

All endpoints may return the following error responses:

### 400 Bad Request
```json
{
  "error": "Bad Request",
  "message": "Invalid JSON format",
  "details": "Unexpected token at position 45"
}
```

### 401 Unauthorized
```json
{
  "error": "Unauthorized",
  "message": "Authentication required"
}
```

### 403 Forbidden
```json
{
  "error": "Forbidden",
  "message": "Insufficient permissions",
  "required_permission": "config.global.write"
}
```

### 404 Not Found
```json
{
  "error": "Not Found",
  "message": "Resource not found",
  "resource": "repository",
  "id": "non-existent-repo"
}
```

### 409 Conflict
```json
{
  "error": "Conflict",
  "message": "Role already exists",
  "conflicting_resource": "admin"
}
```

### 422 Unprocessable Entity
```json
{
  "error": "Unprocessable Entity",
  "message": "Validation failed",
  "validation_errors": [
    {
      "field": "timeout",
      "message": "must be positive integer",
      "value": -1
    }
  ]
}
```

### 500 Internal Server Error
```json
{
  "error": "Internal Server Error",
  "message": "Failed to save configuration",
  "request_id": "req_123456789"
}
```

## Rate Limiting

API endpoints are subject to rate limiting when enabled in the global configuration:

- **Rate Limit:** 1000 requests per hour per user
- **Burst Limit:** 100 requests per minute per user

Rate limit information is included in response headers:
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1720365025
```

## CORS Support

The API supports Cross-Origin Resource Sharing (CORS) for browser-based applications. CORS origins can be configured in the global security settings.

## WebSocket Support (Future)

Real-time configuration updates will be supported via WebSocket connections:

```
ws://localhost:8080/api/ws/configuration
```

This will enable live updates to configuration changes across multiple clients.

## API Versioning

The API uses URL-based versioning:
- Current version: `v1` (implicit in `/api/` endpoints)
- Future versions: `/api/v2/`, `/api/v3/`, etc.

## SDK and Client Libraries

Official client libraries are planned for:
- JavaScript/TypeScript (for web applications)
- Go (for Go applications)
- Python (for Python applications)

## OpenAPI Specification

A complete OpenAPI 3.0 specification is available at:
```
GET /api/openapi.json
```

This can be used with tools like Swagger UI, Postman, or code generation tools.