# One-Click Installation and Deeplink Requirements Specification

## Overview

This document specifies the requirements and implementation details for one-click installation and deeplink support for Container Use across different coding agents and platforms.

## Current Deeplink Support Analysis

### Existing Implementations

1. **Cursor Deeplink**
   - URL: `https://cursor.com/install-mcp?name=container-use&config=eyJjb21tYW5kIjoiY3Ugc3RkaW8ifQ%3D%3D`
   - Config (base64 decoded): `{"command":"cu stdio"}`
   - Requirements: Cursor and Container Use must be pre-installed
   - Status: **Currently Implemented**

2. **Goose Deeplink**
   - URL: `goose://extension?cmd=cu&arg=stdio&id=container-use&name=container%20use&description=use%20containers%20with%20dagger%20and%20git%20for%20isolated%20environments`
   - Requirements: Goose Desktop must be installed
   - Status: **Currently Implemented**

## Deeplink Requirements and Specifications

### 1. Agent-Specific Deeplink Formats

#### Cursor Deeplinks

**Current Format:**
```
https://cursor.com/install-mcp?name={server-name}&config={base64-encoded-json}
```

**Enhanced Format (Proposed):**
```
https://cursor.com/install-mcp?
  name=container-use&
  config={base64-encoded-config}&
  install_deps=true&
  download_binary=true&
  verify_installation=true
```

**Configuration Schema:**
```json
{
  "command": "cu stdio",
  "auto_install": true,
  "binary_url": "https://github.com/dagger/container-use/releases/latest",
  "dependencies": ["docker", "git"],
  "post_install_actions": [
    "download_rules",
    "verify_installation"
  ]
}
```

#### Goose Deeplinks

**Current Format:**
```
goose://extension?cmd={command}&arg={args}&id={id}&name={name}&description={description}
```

**Enhanced Format (Proposed):**
```
goose://extension?
  cmd=cu&
  arg=stdio&
  id=container-use&
  name=container%20use&
  description={description}&
  auto_install=true&
  install_url=https://install.container-use.com/goose&
  verify_cmd=cu%20version
```

#### Claude Code Deeplinks

**Proposed Format:**
```
claude-mcp://install?
  server=container-use&
  command=cu%20stdio&
  auto_install=true&
  install_method=brew%7Cscript&
  rules_url=https://raw.githubusercontent.com/dagger/container-use/main/rules/agent.md
```

**Alternative HTTP Format:**
```
https://claude.ai/mcp-install?
  server=container-use&
  config={base64-encoded-config}
```

### 2. Universal Installation URLs

#### Web-Based Installation Landing Pages

**Primary URL:** `https://install.container-use.com`

**Agent-Specific URLs:**
- `https://install.container-use.com/cursor`
- `https://install.container-use.com/claude-code`
- `https://install.container-use.com/goose`
- `https://install.container-use.com/vscode`

**Query Parameters:**
- `auto=true` - Attempt automatic installation
- `agent={agent-name}` - Pre-configure for specific agent
- `platform={os}` - Override platform detection
- `method={install-method}` - Prefer specific installation method

#### Example Usage:
```
https://install.container-use.com/cursor?auto=true&method=brew
```

### 3. Platform-Specific Installation Handlers

#### macOS Support

**Homebrew Integration:**
```bash
# Direct installation
brew install dagger/tap/container-use

# With automatic agent setup
brew install dagger/tap/container-use --with-cursor-setup
```

**Custom URL Scheme:**
```
containeruse://install?agent=cursor&method=homebrew
```

#### Linux Support

**Script-Based Installation:**
```bash
curl -fsSL https://install.container-use.com/script | bash -s -- --agent=cursor --auto-setup
```

**Package Manager Integration:**
- Snap: `snap install container-use`
- AppImage: `./container-use.AppImage --install --agent=cursor`

### 4. Installation Flow Requirements

#### Pre-Installation Checks

1. **Platform Compatibility**
   - Verify supported OS (macOS, Linux)
   - Check architecture (amd64, arm64)
   - Validate system requirements

2. **Dependency Verification**
   - Docker installation and running status
   - Git availability and configuration
   - Network connectivity for downloads

3. **Existing Installation Detection**
   - Check for existing Container Use installations
   - Detect version conflicts
   - Identify upgrade opportunities

#### Installation Steps

1. **Binary Installation**
   - Download appropriate binary for platform/architecture
   - Verify checksums and signatures
   - Install to appropriate location (`/usr/local/bin`, `~/.local/bin`)
   - Set executable permissions

2. **Agent Configuration**
   - Detect installed agents automatically
   - Apply agent-specific configurations
   - Download and install rule files
   - Verify MCP server integration

3. **Post-Installation Validation**
   - Verify binary execution (`cu version`)
   - Test MCP server startup (`cu stdio`)
   - Validate agent integration
   - Run basic functionality tests

#### Error Handling and Fallbacks

1. **Network Issues**
   - Retry downloads with exponential backoff
   - Provide offline installation options
   - Cache downloads for retry scenarios

2. **Permission Issues**
   - Fallback to user-local installations
   - Provide alternative installation locations
   - Guide users through permission fixes

3. **Dependency Issues**
   - Clear instructions for missing dependencies
   - Alternative installation methods
   - Link to detailed troubleshooting guides

### 5. Security Requirements

#### Download Security

1. **Cryptographic Verification**
   - SHA256 checksum verification for all downloads
   - GPG signature verification (when available)
   - TLS certificate validation for all HTTPS connections

2. **Safe Execution**
   - No automatic privilege escalation
   - Sandboxed installation processes
   - User confirmation for system-level changes

#### Configuration Security

1. **Input Validation**
   - Sanitize all URL parameters
   - Validate JSON configurations
   - Prevent injection attacks

2. **Safe Defaults**
   - Minimal required permissions
   - Secure configuration templates
   - Optional security hardening

### 6. User Experience Requirements

#### Progress Indication

1. **Installation Progress**
   - Real-time progress indicators
   - Clear step descriptions
   - Estimated time remaining
   - Detailed logging for troubleshooting

2. **Success Confirmation**
   - Clear success/failure messaging
   - Next steps guidance
   - Quick start tutorial links

#### Accessibility

1. **Multi-Modal Support**
   - GUI installation wizards
   - Command-line interfaces
   - Web-based installers
   - Terminal-based progress indicators

2. **Documentation**
   - Step-by-step installation guides
   - Video tutorials
   - Troubleshooting documentation
   - Agent-specific setup guides

### 7. Implementation Phases

#### Phase 1: Enhanced Existing Deeplinks
- Improve current Cursor and Goose deeplinks
- Add error handling and validation
- Implement installation verification

#### Phase 2: Universal Installation System
- Create install.container-use.com landing pages
- Implement agent detection and auto-configuration
- Add comprehensive platform support

#### Phase 3: Advanced Features
- Claude Code deeplink support
- Custom URL scheme handlers
- Offline installation packages
- Enterprise deployment tools

### 8. Testing Requirements

#### Functional Testing
- Test all deeplink formats across supported agents
- Validate installation on all supported platforms
- Verify error handling and recovery scenarios

#### Integration Testing
- Test agent-to-MCP communication post-installation
- Validate rule file installation and application
- Test upgrade and uninstallation scenarios

#### User Acceptance Testing
- Test with real users across different technical skill levels
- Validate documentation clarity and completeness
- Gather feedback on installation experience

### 9. Monitoring and Analytics

#### Installation Metrics
- Track installation success/failure rates
- Monitor popular installation methods
- Identify common error scenarios

#### Usage Analytics
- Track agent usage patterns post-installation
- Monitor feature adoption rates
- Identify areas for improvement

### 10. Fallback Mechanisms

#### Manual Installation Support
- Maintain comprehensive manual installation guides
- Provide downloadable installation packages
- Support offline installation scenarios

#### Legacy Support
- Maintain backward compatibility with existing deeplinks
- Support manual MCP server configuration
- Provide migration tools for existing users

## Success Criteria

1. **Installation Success Rate**: >95% successful installations
2. **Time to Install**: <60 seconds for automated installations
3. **User Satisfaction**: >90% positive feedback on installation experience
4. **Documentation Quality**: <5% of users require support for installation
5. **Platform Coverage**: Support for all documented agent integrations

This specification provides a comprehensive foundation for implementing one-click installation and deeplink functionality that enhances the Container Use setup experience across all supported coding agents and platforms.