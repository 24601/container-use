# Container Use with Sourcegraph Amp - Complete Setup Guide

This guide provides step-by-step instructions for setting up Container Use with Sourcegraph Amp integration, including MCP server deployment, configuration management, and enterprise features.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Quick Start](#quick-start)
3. [Amp Integration Setup](#amp-integration-setup)
4. [Enterprise Configuration](#enterprise-configuration)
5. [Security Setup](#security-setup)
6. [Verification and Testing](#verification-and-testing)
7. [Next Steps](#next-steps)

---

## Prerequisites

### System Requirements

| Component | Minimum | Recommended |
|-----------|---------|-------------|
| CPU | 2 cores | 4 cores |
| Memory | 4GB | 8GB |
| Storage | 20GB | 50GB |
| Network | 1Gbps | 10Gbps |

### Required Software

**For Container Use:**
- Docker Desktop 4.0+ or Docker Engine 20.10+
- Git 2.30+
- Go 1.21+ (for building from source)

**For Amp Integration:**
- Sourcegraph Amp (enterprise AI coding assistant)
- Node.js 18+ (for configuration UI)
- Python 3.8+ (for MCP server)

**For Kubernetes Deployment (Optional):**
- kubectl 1.24+
- Kubernetes cluster 1.24+
- Helm 3.8+

### Access Requirements

- **GitHub Access**: Repository access for container-use
- **Sourcegraph Amp**: Enterprise license and access
- **Docker Registry**: Push/pull access (if using private registry)

---

## Quick Start

### 1. Install Container Use

Choose your preferred installation method:

<details>
<summary><strong>Homebrew (macOS) - Recommended</strong></summary>

```bash
# Install Container Use
brew install dagger/tap/container-use

# Verify installation
cu version
```

Shell completions are installed automatically.
</details>

<details>
<summary><strong>Shell Script (All Platforms)</strong></summary>

```bash
# Universal installer
curl -fsSL https://raw.githubusercontent.com/dagger/container-use/main/install.sh | bash

# Verify installation
cu version

# Follow provided instructions for shell completions
```
</details>

<details>
<summary><strong>Build from Source</strong></summary>

```bash
# Clone repository
git clone https://github.com/dagger/container-use.git
cd container-use

# Build binary
go build -o cu ./cmd/cu

# Install to PATH
sudo mv cu /usr/local/bin/

# Verify installation
cu version
```
</details>

### 2. Basic Setup Test

```bash
# Create test directory
mkdir container-use-test
cd container-use-test

# Initialize git repository
git init
touch README.md
git add README.md
git commit -m "initial commit"

# Test basic functionality
cu --help
```

---

## Amp Integration Setup

### 1. MCP Server Installation

The MCP server enables integration between Container Use and Sourcegraph Amp:

```bash
# Navigate to the MCP server directory
cd mcpserver

# Install dependencies
go mod download

# Build the MCP server
go build -o mcp-server ./cmd/server
```

### 2. MCP Server Configuration

Create a configuration file for the MCP server:

```bash
# Create config directory
mkdir -p config/amp

# Create Amp-specific configuration
cat > config/amp/config.yaml << EOF
server:
  name: "Container Use MCP Server (Amp Integration)"
  version: "1.0.0"
  port: 8080
  host: "0.0.0.0"

logging:
  level: "info"
  format: "json"
  output: "stdout"

auth:
  enabled: true
  api_keys:
    - "amp-integration-key-$(openssl rand -hex 16)"
  jwt_secret: "$(openssl rand -base64 32)"

protocol:
  supported_versions:
    - "2024-11-05"
    - "2025-03-26" 
    - "2025-06-18"
  default_version: "2025-06-18"

amp:
  enabled: true
  context_gathering: true
  tool_discovery: true
  automated_setup: true

monitoring:
  metrics_enabled: true
  metrics_port: 9090
  health_check_enabled: true
  audit_logging: true
EOF
```

### 3. Start MCP Server

```bash
# Start the MCP server with Amp configuration
./mcp-server -config config/amp/config.yaml

# Verify server is running
curl http://localhost:8080/health
```

### 4. Configure Sourcegraph Amp

Add Container Use as an MCP server in your Sourcegraph Amp configuration:

```json
{
  "mcpServers": {
    "container-use": {
      "command": "cu",
      "args": ["stdio"],
      "env": {
        "MCP_SERVER_URL": "http://localhost:8080"
      }
    }
  }
}
```

### 5. Verify Amp Integration

Test the integration:

```bash
# Check MCP server logs for Amp connections
tail -f /var/log/mcp-server.log

# Test tool discovery
curl -H "Authorization: Bearer your-api-key" \
     http://localhost:8080/api/tools/list
```

---

## Enterprise Configuration

### 1. Configuration Management UI

The web-based configuration UI provides enterprise-grade configuration management:

```bash
# Navigate to web UI directory
cd mcpserver/web

# Install dependencies
npm install

# Build the UI
npm run build

# Start the configuration server
npm run start
```

Access the UI at: http://localhost:3000

### 2. Team-Shared Configuration

Set up shared configuration storage:

```bash
# Create shared config directory
mkdir -p /shared/container-use/configs

# Set permissions for team access
chmod 775 /shared/container-use/configs
chgrp team-group /shared/container-use/configs

# Configure shared storage in config.yaml
cat >> config/amp/config.yaml << EOF

shared_config:
  enabled: true
  storage_path: "/shared/container-use/configs"
  access_control:
    enabled: true
    default_role: "user"
    admin_roles: ["admin", "team-lead"]
EOF
```

### 3. Audit Logging

Enable comprehensive audit logging for enterprise compliance:

```bash
# Configure audit logging
cat >> config/amp/config.yaml << EOF

audit:
  enabled: true
  storage_path: "/var/log/container-use/audit"
  retention_days: 365
  tamper_detection: true
  encryption: true
  backup:
    enabled: true
    schedule: "0 2 * * *"  # Daily at 2 AM
    retention: "30d"
EOF

# Create audit log directory
sudo mkdir -p /var/log/container-use/audit
sudo chown $(whoami):$(whoami) /var/log/container-use/audit
```

---

## Security Setup

### 1. Authentication Configuration

#### API Key Authentication

```bash
# Generate secure API keys
ADMIN_API_KEY=$(openssl rand -base64 32)
USER_API_KEY=$(openssl rand -base64 32)

# Update configuration
cat >> config/amp/config.yaml << EOF

auth:
  api_keys:
    - key: "$ADMIN_API_KEY"
      role: "admin"
      description: "Administrator access"
    - key: "$USER_API_KEY"
      role: "user"
      description: "Standard user access"
EOF

# Store keys securely
echo "Admin API Key: $ADMIN_API_KEY" > .env.local
echo "User API Key: $USER_API_KEY" >> .env.local
chmod 600 .env.local
```

#### OAuth2 Integration

```bash
# Configure OAuth2 for enterprise SSO
cat >> config/amp/config.yaml << EOF

auth:
  oauth2:
    enabled: true
    provider: "okta"  # or "azure", "google", etc.
    client_id: "your-client-id"
    client_secret: "your-client-secret"
    redirect_url: "http://localhost:8080/auth/callback"
    scopes: ["openid", "profile", "email"]
EOF
```

### 2. TLS Configuration

```bash
# Generate TLS certificates
openssl genrsa -out tls.key 2048
openssl req -new -key tls.key -out tls.csr \
  -subj "/C=US/ST=State/L=City/O=Organization/CN=localhost"
openssl x509 -req -days 365 -in tls.csr -signkey tls.key -out tls.crt

# Update configuration for HTTPS
cat >> config/amp/config.yaml << EOF

server:
  tls:
    enabled: true
    cert_file: "tls.crt"
    key_file: "tls.key"
    port: 8443
EOF
```

### 3. Security Allowlisting

Configure security allowlisting for enterprise environments:

```bash
# Create allowlist configuration
cat > config/amp/allowlist.yaml << EOF
allowlist:
  enabled: true
  default_action: "deny"
  
  commands:
    allowed:
      - "docker"
      - "git"
      - "npm"
      - "pip"
      - "go"
    denied:
      - "rm -rf"
      - "sudo"
      - "chmod 777"
  
  networks:
    allowed_hosts:
      - "github.com"
      - "registry.hub.docker.com"
      - "*.npmjs.org"
    blocked_hosts:
      - "malicious-site.com"
  
  file_operations:
    restricted_paths:
      - "/etc"
      - "/usr/bin"
      - "/var/lib"
    allowed_extensions:
      - ".py"
      - ".js"
      - ".go"
      - ".md"
EOF
```

---

## Verification and Testing

### 1. Integration Tests

```bash
# Run comprehensive integration tests
cd mcpserver
go test ./... -v

# Test Amp integration specifically
go test -run TestAmpIntegration ./integration_test.go -v

# Test authentication
curl -H "Authorization: Bearer $USER_API_KEY" \
     https://localhost:8443/api/tools/list
```

### 2. Load Testing

```bash
# Install load testing tool
go install github.com/rakyll/hey@latest

# Run load test
hey -n 1000 -c 10 \
    -H "Authorization: Bearer $USER_API_KEY" \
    https://localhost:8443/api/tools/list
```

### 3. Security Validation

```bash
# Test security allowlisting
./scripts/security-test.sh

# Verify audit logging
tail -f /var/log/container-use/audit/audit.log

# Check TLS configuration
openssl s_client -connect localhost:8443 -servername localhost
```

### 4. End-to-End Testing

```bash
# Create test environment
mkdir amp-integration-test
cd amp-integration-test

# Initialize test project
git init
echo "# Amp Integration Test" > README.md
git add README.md
git commit -m "initial commit"

# Test with Amp (requires Amp access)
# Ask Amp to: "Create a simple Python web app using Flask"
# Verify the app is created in isolated environment
# Check audit logs for all activities
```

---

## Next Steps

### 1. Production Deployment

For production environments, consider:

- **Kubernetes Deployment**: Use the provided Helm charts
- **High Availability**: Deploy multiple MCP server instances
- **Monitoring**: Set up Prometheus and Grafana dashboards
- **Backup**: Configure automated backups of configurations and audit logs

### 2. Team Onboarding

- **Training**: Conduct setup walkthrough with team members
- **Documentation**: Share this guide with development teams
- **Best Practices**: Establish team guidelines for Container Use + Amp

### 3. Advanced Features

- **Custom Tools**: Develop custom MCP tools for your workflow
- **Automation**: Set up automated environment provisioning
- **Integration**: Connect with existing CI/CD pipelines

### 4. Support and Community

- **Documentation**: Keep this guide updated as you customize
- **Issues**: Report issues on GitHub
- **Community**: Join Discord for support and discussions

---

## Troubleshooting

### Common Issues

**MCP Server Won't Start:**
- Check port availability: `netstat -an | grep 8080`
- Verify configuration syntax: `./mcp-server -config config/amp/config.yaml -validate`
- Check logs: `journalctl -u mcp-server -f`

**Amp Can't Connect:**
- Verify MCP server is accessible: `curl http://localhost:8080/health`
- Check Amp configuration for correct MCP server URL
- Review authentication credentials

**Permission Errors:**
- Verify file permissions: `ls -la config/`
- Check user/group access: `groups`
- Ensure proper directory ownership

For detailed troubleshooting, see the [Troubleshooting Guide](TROUBLESHOOTING_GUIDE.md).

---

This setup guide provides the foundation for integrating Container Use with Sourcegraph Amp. The configuration can be customized based on your specific enterprise requirements and security policies.