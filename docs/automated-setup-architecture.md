# Automated Setup and Discovery Tools - System Architecture

## Overview

This document outlines the architecture for Container Use's automated setup and discovery tools, which enable one-click installation, auto-discovery of installations, and configuration validation.

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    User Interface Layer                        │
├─────────────────────────────────────────────────────────────────┤
│  • One-Click Installation (Deeplinks)                          │
│  • CLI Commands (cu setup, cu discover, cu validate)           │
│  • Web Interface (Optional future enhancement)                 │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                  Core Orchestration Layer                      │
├─────────────────────────────────────────────────────────────────┤
│  • Setup Orchestrator                                          │
│  • Discovery Engine                                            │
│  • Validation Framework                                        │
│  • Cross-Platform Compatibility Manager                       │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Service Layer                               │
├─────────────────┬───────────────────┬───────────────────────────┤
│  Installation   │    Discovery      │    Validation            │
│  Services       │    Services       │    Services              │
│                 │                   │                          │
│ • Package Mgmt  │ • System Scanner  │ • Config Validator       │
│ • Dependency    │ • Container       │ • Health Checker         │
│   Resolution    │   Discovery       │ • Compatibility          │
│ • Agent Config  │ • MCP Detection   │   Verifier               │
│ • Rule Setup    │ • Process Monitor │ • Security Auditor      │
└─────────────────┴───────────────────┴───────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                  Infrastructure Layer                          │
├─────────────────────────────────────────────────────────────────┤
│  • File System Operations                                      │
│  • Process Management                                          │
│  • Network Operations                                          │
│  • Container Runtime Interface                                │
│  • Git Operations                                              │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Platform Layer                              │
├─────────────────────────────────────────────────────────────────┤
│  • macOS Support                                               │
│  • Linux Support                                               │
│  • Container Runtimes (Docker, Podman)                        │
│  • Package Managers (brew, apt, yum, etc.)                    │
└─────────────────────────────────────────────────────────────────┘
```

## Component Specifications

### 1. Setup Orchestrator

**Purpose**: Coordinates the entire installation process from start to finish.

**Key Responsibilities**:
- Platform detection and compatibility verification
- Dependency resolution and installation
- Agent configuration management
- Error handling and rollback capabilities

**Interfaces**:
- `InstallationManager` - handles binary installation
- `DependencyResolver` - manages prerequisites
- `ConfigurationApplier` - sets up agent configurations

### 2. Discovery Engine

**Purpose**: Automatically detects existing Container Use installations and related configurations.

**Key Responsibilities**:
- System scanning for existing installations
- Container environment detection
- MCP server configuration discovery
- Agent integration detection

**Discovery Targets**:
- Container Use binary locations
- Active container environments
- MCP server configurations
- Agent rule files and configurations
- Docker/container runtime status

### 3. Validation Framework

**Purpose**: Ensures all components are correctly configured and operational.

**Validation Scopes**:
- **System Validation**: Dependencies, permissions, platform compatibility
- **Configuration Validation**: MCP server configs, agent rules, JSON schemas
- **Runtime Validation**: Container access, Git operations, network connectivity
- **Integration Validation**: Agent-to-MCP communication, tool availability

### 4. Cross-Platform Compatibility Manager

**Purpose**: Abstracts platform-specific operations and ensures consistent behavior.

**Platform Abstractions**:
- Package management operations
- File system permissions
- Process execution
- Network configuration
- Service management

## Data Flow

### Installation Flow

```
User Trigger → Platform Detection → Dependency Check → Download → 
Install → Configure → Validate → Report Status
```

### Discovery Flow

```
Scan Trigger → System Scan → Container Discovery → Configuration Parse → 
Status Aggregation → Report Generation
```

### Validation Flow

```
Validation Request → Component Enumeration → Individual Validation → 
Result Aggregation → Issue Reporting → Remediation Suggestions
```

## Component Interactions

### Core Dependencies

1. **Setup Orchestrator** depends on:
   - Discovery Engine (for existing installation detection)
   - Validation Framework (for post-installation verification)
   - Platform Compatibility Manager (for OS-specific operations)

2. **Discovery Engine** depends on:
   - File System Operations (for scanning)
   - Container Runtime Interface (for container discovery)
   - Configuration Parsers (for MCP/agent config parsing)

3. **Validation Framework** depends on:
   - Discovery Engine (for component enumeration)
   - All service layers (for comprehensive validation)

## Configuration Management

### Configuration Schema

```json
{
  "setup": {
    "platform": "darwin|linux",
    "installMethod": "brew|script|manual",
    "installLocation": "/path/to/installation",
    "dependencies": ["docker", "git"],
    "agents": ["claude-code", "cursor", "goose"]
  },
  "discovery": {
    "scanPaths": ["/usr/local/bin", "~/.local/bin"],
    "containerRuntimes": ["docker", "podman"],
    "configLocations": ["~/.config", "~/.*"]
  },
  "validation": {
    "checks": ["system", "config", "runtime", "integration"],
    "strictMode": false,
    "skipOptional": false
  }
}
```

### Agent-Specific Configurations

Each supported agent has its own configuration template:

- **Claude Code**: MCP server config, CLAUDE.md rules
- **Cursor**: Deeplink installation, .cursor/rules/*.mdc
- **Goose**: config.yaml, desktop links
- **VSCode**: settings.json, extensions

## Error Handling Strategy

### Error Categories

1. **Platform Errors**: Unsupported OS, missing dependencies
2. **Permission Errors**: Insufficient privileges, read-only file systems
3. **Network Errors**: Download failures, connectivity issues
4. **Configuration Errors**: Invalid JSON, missing required fields
5. **Runtime Errors**: Container failures, process crashes

### Recovery Mechanisms

- **Automatic Retry**: For transient network/permission issues
- **Graceful Degradation**: Skip optional components if they fail
- **Rollback Capability**: Restore previous state on critical failures
- **User Guidance**: Clear error messages with remediation steps

## Security Considerations

### Installation Security

- Checksum verification for all downloads
- Digital signature validation (when available)
- Least-privilege installation (no sudo required when possible)
- Secure temporary file handling

### Discovery Security

- Read-only scanning operations
- No execution of discovered binaries
- Safe parsing of configuration files
- Sandboxed container interactions

### Configuration Security

- Validation of all user inputs
- Secure handling of credentials/tokens
- Protection of sensitive configuration data
- Audit logging of security-relevant operations

## Performance Requirements

### Installation Performance

- Complete installation: < 60 seconds (excluding downloads)
- Dependency resolution: < 10 seconds
- Configuration application: < 5 seconds

### Discovery Performance

- System scan: < 10 seconds
- Container discovery: < 15 seconds
- Configuration parsing: < 5 seconds

### Validation Performance

- Full validation suite: < 30 seconds
- Individual component validation: < 5 seconds
- Real-time health checks: < 2 seconds

## Extension Points

### Plugin Architecture

The system is designed to support future extensions:

- **Custom Installation Methods**: Support for new package managers
- **Additional Agent Support**: Plugin system for new agent integrations
- **Enhanced Discovery**: Custom scanners for specialized environments
- **Validation Plugins**: Custom validation rules and checks

### API Interfaces

All major components expose standardized interfaces:

- REST API for web integrations
- CLI interface for scripting
- Go package API for programmatic access
- Plugin API for extensions

## Implementation Phases

### Phase 1: Core Infrastructure
- Platform detection and compatibility
- Basic installation orchestration
- Simple discovery mechanisms
- Fundamental validation framework

### Phase 2: Agent Integration
- Agent-specific configuration handling
- Deeplink support implementation
- Advanced discovery features
- Comprehensive validation suite

### Phase 3: Enhancement & Polish
- Performance optimization
- Enhanced error handling
- Extended platform support
- Plugin architecture implementation

This architecture provides a robust, extensible foundation for automated Container Use setup and discovery while maintaining security, performance, and cross-platform compatibility.