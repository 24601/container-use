# Container Use + Amp Integration Troubleshooting Guide

This comprehensive troubleshooting guide covers common issues with Container Use and Sourcegraph Amp integration, organized by symptoms and error codes for quick resolution.

## Table of Contents

1. [Quick Reference](#quick-reference)
2. [Installation Issues](#installation-issues)
3. [MCP Server Issues](#mcp-server-issues)
4. [Amp Integration Issues](#amp-integration-issues)
5. [Authentication & Security Issues](#authentication--security-issues)
6. [Performance Issues](#performance-issues)
7. [Configuration Issues](#configuration-issues)
8. [Network & Connectivity Issues](#network--connectivity-issues)
9. [Environment Management Issues](#environment-management-issues)
10. [Advanced Troubleshooting](#advanced-troubleshooting)

---

## Quick Reference

### Essential Commands

```bash
# Container Use Status
cu version                              # Check version
cu list                                 # List environments
cu logs <environment-id>                # View environment logs

# MCP Server Status
curl http://localhost:8080/health       # Health check
curl http://localhost:8080/metrics      # Metrics
./mcp-server -config config.yaml -validate  # Validate config

# System Diagnostics
docker ps                              # Check running containers
docker system df                       # Check disk usage
netstat -tulpn | grep :8080           # Check port usage
```

### Log Locations

| Component | Location | Description |
|-----------|----------|-------------|
| Container Use | `~/.container-use/logs/` | Main application logs |
| MCP Server | `/var/log/mcp-server/` | MCP server logs |
| Audit Logs | `/var/log/container-use/audit/` | Enterprise audit logs |
| Docker Logs | `docker logs <container-id>` | Container-specific logs |

### Common Error Codes

| Code | Description | Section |
|------|-------------|---------|
| CU001 | Environment creation failed | [Environment Issues](#environment-management-issues) |
| CU002 | MCP connection failed | [MCP Server Issues](#mcp-server-issues) |
| CU003 | Authentication failed | [Auth Issues](#authentication--security-issues) |
| CU004 | Resource exhausted | [Performance Issues](#performance-issues) |
| CU005 | Configuration invalid | [Configuration Issues](#configuration-issues) |

---

## Installation Issues

### Container Use Installation Failed

**Error**: `Installation script failed` or `Binary not found`

**Diagnosis Steps**:
1. Check system requirements:
   ```bash
   docker --version    # Docker 20.10+
   git --version      # Git 2.30+
   uname -a           # Architecture check
   ```

2. Check internet connectivity:
   ```bash
   curl -I https://github.com/dagger/container-use/releases/latest
   ```

3. Verify installation method:
   ```bash
   # For Homebrew
   brew doctor
   brew update
   
   # For shell script
   curl -fsSL https://raw.githubusercontent.com/dagger/container-use/main/install.sh | bash -x
   ```

**Common Solutions**:

| Issue | Cause | Solution |
|-------|-------|----------|
| Permission denied | Insufficient permissions | Run with `sudo` or check user permissions |
| Network timeout | Firewall/proxy issues | Configure proxy settings or check firewall |
| Architecture mismatch | Unsupported platform | Use compatible binary or build from source |
| Path not found | Binary not in PATH | Add to PATH: `export PATH="$PATH:/usr/local/bin"` |

### Docker Integration Issues

**Error**: `Cannot connect to Docker daemon`

**Diagnosis**:
```bash
# Check Docker daemon status
systemctl status docker  # Linux
docker info              # General info
docker version           # Version check
```

**Solutions**:
1. **Start Docker service**:
   ```bash
   # Linux
   sudo systemctl start docker
   sudo systemctl enable docker
   
   # macOS
   open /Applications/Docker.app
   ```

2. **Fix permissions**:
   ```bash
   # Add user to docker group
   sudo usermod -aG docker $USER
   newgrp docker
   ```

3. **Check Docker socket**:
   ```bash
   # Verify socket exists
   ls -la /var/run/docker.sock
   
   # Fix permissions if needed
   sudo chmod 666 /var/run/docker.sock
   ```

---

## MCP Server Issues

### MCP Server Won't Start

**Error Code**: `CU002`
**Symptoms**: 
- Server exits immediately
- Port binding failures
- Configuration errors

**Diagnosis Steps**:

1. **Check configuration**:
   ```bash
   ./mcp-server -config config/amp/config.yaml -validate
   ```

2. **Verify port availability**:
   ```bash
   netstat -tulpn | grep :8080
   lsof -i :8080
   ```

3. **Check logs**:
   ```bash
   ./mcp-server -config config/amp/config.yaml -v
   ```

**Common Solutions**:

| Problem | Symptoms | Solution |
|---------|----------|----------|
| Port in use | "Address already in use" | Change port or kill process: `kill -9 $(lsof -t -i:8080)` |
| Invalid config | YAML parsing errors | Validate YAML syntax: `yq eval '.' config.yaml` |
| Missing secrets | Authentication errors | Generate secrets: `openssl rand -base64 32` |
| Permission denied | Cannot bind to port | Use port > 1024 or run with sudo |

### MCP Protocol Negotiation Failures

**Error**: `Protocol version mismatch` or `Unsupported MCP version`

**Diagnosis**:
```bash
# Check supported versions
curl -H "MCP-Protocol-Version: 2025-06-18" http://localhost:8080/api/tools/list

# Test different versions
for version in "2024-11-05" "2025-03-26" "2025-06-18"; do
  echo "Testing version: $version"
  curl -H "MCP-Protocol-Version: $version" http://localhost:8080/api/tools/list
done
```

**Solutions**:
1. **Update protocol version**:
   ```yaml
   # In config.yaml
   protocol:
     supported_versions:
       - "2024-11-05"
       - "2025-03-26"
       - "2025-06-18"
     default_version: "2025-06-18"
   ```

2. **Check client compatibility**:
   ```bash
   # Verify Amp MCP version
   amp --version
   
   # Check MCP specification compatibility
   curl https://spec.modelcontextprotocol.io/specification/
   ```

### Tool Discovery Issues

**Error**: `No tools available` or `Tool not found`

**Diagnosis**:
```bash
# List available tools
curl -H "Authorization: Bearer your-api-key" \
     http://localhost:8080/api/tools/list

# Check tool registration
./mcp-server -config config.yaml -list-tools
```

**Solutions**:
1. **Verify tool registration**:
   ```go
   // In tools.go
   func RegisterTools() {
       mcp.RegisterTool("environment_create", &EnvironmentCreateTool{})
       mcp.RegisterTool("environment_list", &EnvironmentListTool{})
       // ... other tools
   }
   ```

2. **Check tool permissions**:
   ```yaml
   # In config.yaml
   tools:
     enabled: true
     allowed_tools: ["*"]  # Or specific tool names
   ```

---

## Amp Integration Issues

### Amp Cannot Connect to MCP Server

**Error**: `MCP server unreachable` or `Connection refused`

**Diagnosis Steps**:
1. **Verify MCP server is running**:
   ```bash
   curl http://localhost:8080/health
   ps aux | grep mcp-server
   ```

2. **Check Amp configuration**:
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

3. **Test connectivity**:
   ```bash
   # Test from Amp's perspective
   nc -zv localhost 8080
   telnet localhost 8080
   ```

**Solutions**:
1. **Fix network configuration**:
   ```bash
   # Check firewall rules
   sudo ufw status
   
   # Allow MCP server port
   sudo ufw allow 8080/tcp
   ```

2. **Update MCP server binding**:
   ```yaml
   # In config.yaml - bind to all interfaces
   server:
     host: "0.0.0.0"  # Instead of "127.0.0.1"
     port: 8080
   ```

### Context Gathering Failures

**Error**: `Failed to gather context` or `Context timeout`

**Diagnosis**:
```bash
# Check context gathering settings
curl -H "Authorization: Bearer api-key" \
     http://localhost:8080/api/context/status

# Test context gathering manually
curl -X POST -H "Content-Type: application/json" \
     -d '{"repository": "/path/to/repo"}' \
     http://localhost:8080/api/context/gather
```

**Solutions**:
1. **Increase timeout settings**:
   ```yaml
   # In config.yaml
   amp:
     context_gathering:
       timeout: "60s"
       max_files: 1000
       max_size: "10MB"
   ```

2. **Check repository access**:
   ```bash
   # Verify repository permissions
   ls -la /path/to/repository
   
   # Check Git status
   cd /path/to/repository && git status
   ```

### Amp Tool Invocation Failures

**Error**: `Tool execution failed` or `Tool not accessible`

**Diagnosis**:
```bash
# Test tool invocation directly
curl -X POST -H "Authorization: Bearer api-key" \
     -H "Content-Type: application/json" \
     -d '{"tool": "environment_create", "parameters": {"name": "test"}}' \
     http://localhost:8080/api/tools/invoke

# Check tool permissions
./mcp-server -config config.yaml -check-permissions
```

**Solutions**:
1. **Verify tool capabilities**:
   ```yaml
   # In config.yaml
   capabilities:
     tools:
       - "environment_create"
       - "environment_list"
       - "environment_run_cmd"
   ```

2. **Check authorization**:
   ```yaml
   # In config.yaml
   auth:
     tool_permissions:
       admin: ["*"]
       user: ["environment_*", "file_*"]
   ```

---

## Authentication & Security Issues

### API Key Authentication Failures

**Error Code**: `CU003`
**Error**: `Invalid API key` or `Authentication required`

**Diagnosis**:
```bash
# Test API key
curl -H "Authorization: Bearer your-api-key" \
     http://localhost:8080/api/tools/list

# Check API key format
echo "your-api-key" | base64 -d  # If base64 encoded
```

**Solutions**:
1. **Generate new API keys**:
   ```bash
   # Generate secure API key
   openssl rand -base64 32
   
   # Update configuration
   cat >> config.yaml << EOF
   auth:
     api_keys:
       - "new-secure-api-key"
   EOF
   ```

2. **Verify key format**:
   ```yaml
   # Correct format in config.yaml
   auth:
     enabled: true
     api_keys:
       - key: "your-api-key-here"
         role: "admin"
         description: "Administrator access"
   ```

### OAuth2 Integration Issues

**Error**: `OAuth2 authentication failed` or `Invalid token`

**Diagnosis**:
```bash
# Test OAuth2 endpoint
curl -X POST http://localhost:8080/auth/oauth2/token \
     -d "grant_type=authorization_code&code=auth-code"

# Check OAuth2 configuration
curl http://localhost:8080/.well-known/oauth-authorization-server
```

**Solutions**:
1. **Verify OAuth2 configuration**:
   ```yaml
   # In config.yaml
   auth:
     oauth2:
       enabled: true
       provider: "github"
       client_id: "${GITHUB_CLIENT_ID}"
       client_secret: "${GITHUB_CLIENT_SECRET}"
       redirect_uri: "http://localhost:8080/auth/callback"
       scopes: ["user:email", "read:org"]
   ```

2. **Check provider settings**:
   ```bash
   # Verify environment variables
   echo $GITHUB_CLIENT_ID
   echo $GITHUB_CLIENT_SECRET
   
   # Test provider connectivity
   curl https://api.github.com/user \
        -H "Authorization: token $GITHUB_TOKEN"
   ```

### TLS/SSL Certificate Issues

**Error**: `Certificate verification failed` or `SSL handshake failed`

**Diagnosis**:
```bash
# Check certificate validity
openssl x509 -in tls.crt -text -noout

# Test TLS connection
openssl s_client -connect localhost:8443 -servername localhost

# Check certificate chain
curl -vI https://localhost:8443/health
```

**Solutions**:
1. **Generate new certificates**:
   ```bash
   # Create new certificate
   openssl genrsa -out tls.key 2048
   openssl req -new -key tls.key -out tls.csr \
     -subj "/CN=localhost/O=Container Use"
   openssl x509 -req -days 365 -in tls.csr \
     -signkey tls.key -out tls.crt
   ```

2. **Update certificate configuration**:
   ```yaml
   # In config.yaml
   server:
     tls:
       enabled: true
       cert_file: "/path/to/tls.crt"
       key_file: "/path/to/tls.key"
       min_version: "1.2"
   ```

---

## Performance Issues

### High Response Times

**Error Code**: `CU004`
**Symptoms**: API responses > 500ms, timeouts

**Diagnosis**:
```bash
# Check current performance
curl -w "@curl-format.txt" -o /dev/null -s http://localhost:8080/health

# Monitor resource usage
top -p $(pgrep mcp-server)
docker stats $(docker ps -q)

# Check metrics
curl http://localhost:9090/metrics | grep mcp_http_request_duration
```

**curl-format.txt**:
```
     time_namelookup:  %{time_namelookup}s\n
        time_connect:  %{time_connect}s\n
     time_appconnect:  %{time_appconnect}s\n
    time_pretransfer:  %{time_pretransfer}s\n
       time_redirect:  %{time_redirect}s\n
  time_starttransfer:  %{time_starttransfer}s\n
                     ----------\n
          time_total:  %{time_total}s\n
```

**Performance Optimization**:

1. **Horizontal Scaling**:
   ```yaml
   # In deployment.yaml
   spec:
     replicas: 3  # Increase replicas
     
   # Or use kubectl
   kubectl scale deployment mcp-server --replicas=3
   ```

2. **Vertical Scaling**:
   ```yaml
   resources:
     limits:
       cpu: "2000m"
       memory: "4Gi"
     requests:
       cpu: "1000m"
       memory: "2Gi"
   ```

3. **Enable Caching**:
   ```yaml
   # In config.yaml
   caching:
     enabled: true
     ttl: "5m"
     max_size: "100MB"
     backend: "redis"  # or "memory"
   ```

### Memory Leaks

**Symptoms**: Increasing memory usage, OOMKilled pods

**Diagnosis**:
```bash
# Monitor memory over time
watch -n 5 'ps -o pid,ppid,cmd,%mem,%cpu -p $(pgrep mcp-server)'

# Check for memory leaks
valgrind --tool=memcheck --leak-check=full ./mcp-server

# Docker memory stats
docker stats --no-stream $(docker ps -q)
```

**Solutions**:
1. **Increase memory limits**:
   ```yaml
   resources:
     limits:
       memory: "2Gi"  # Increase from 1Gi
   ```

2. **Enable memory profiling**:
   ```yaml
   # In config.yaml
   profiling:
     enabled: true
     memory_profiling: true
     port: 6060
   ```

3. **Check for goroutine leaks**:
   ```bash
   # Check goroutine count
   curl http://localhost:6060/debug/pprof/goroutine?debug=1
   ```

### Resource Exhaustion

**Error**: `No space left on device` or `Too many open files`

**Diagnosis**:
```bash
# Check disk space
df -h
du -sh /var/lib/docker/

# Check file descriptors
lsof -p $(pgrep mcp-server) | wc -l
ulimit -n

# Check inode usage
df -i
```

**Solutions**:
1. **Clean up disk space**:
   ```bash
   # Clean Docker images
   docker system prune -a
   
   # Clean old logs
   find /var/log -name "*.log" -mtime +7 -delete
   ```

2. **Increase file descriptor limits**:
   ```bash
   # Temporary fix
   ulimit -n 65536
   
   # Permanent fix in /etc/security/limits.conf
   * soft nofile 65536
   * hard nofile 65536
   ```

---

## Configuration Issues

### Invalid Configuration

**Error Code**: `CU005`
**Error**: `Configuration validation failed`

**Diagnosis**:
```bash
# Validate YAML syntax
yq eval '.' config.yaml

# Validate configuration semantics
./mcp-server -config config.yaml -validate

# Check for required fields
./mcp-server -config config.yaml -check-required
```

**Common Configuration Errors**:

| Error | Cause | Solution |
|-------|-------|----------|
| YAML syntax error | Invalid YAML format | Fix indentation and syntax |
| Missing required field | Required field not set | Add missing configuration |
| Invalid port number | Port outside valid range | Use port 1024-65535 |
| Invalid log level | Unknown log level | Use: debug, info, warn, error |

**Configuration Validation Script**:
```bash
#!/bin/bash
# validate-config.sh
CONFIG_FILE=$1

# Check YAML syntax
if ! yq eval '.' "$CONFIG_FILE" > /dev/null 2>&1; then
    echo "ERROR: Invalid YAML syntax"
    exit 1
fi

# Check required fields
REQUIRED_FIELDS=(
    ".server.name"
    ".server.port"
    ".logging.level"
)

for field in "${REQUIRED_FIELDS[@]}"; do
    if ! yq eval "$field" "$CONFIG_FILE" > /dev/null 2>&1; then
        echo "ERROR: Missing required field: $field"
        exit 1
    fi
done

echo "Configuration validation passed"
```

### Environment Variable Issues

**Error**: `Environment variable not found` or `Variable substitution failed`

**Diagnosis**:
```bash
# Check environment variables
env | grep -E "(API_KEY|JWT_SECRET|DB_)"

# Test variable substitution
envsubst < config.yaml.template > config.yaml

# Validate substituted config
./mcp-server -config config.yaml -validate
```

**Solutions**:
1. **Set missing environment variables**:
   ```bash
   # Create .env file
   cat > .env << EOF
   API_ADMIN_KEY=$(openssl rand -base64 32)
   JWT_SECRET=$(openssl rand -base64 64)
   DB_PASSWORD=$(openssl rand -base64 32)
   EOF
   
   # Load environment variables
   source .env
   ```

2. **Use default values**:
   ```yaml
   # In config.yaml
   auth:
     jwt_secret: "${JWT_SECRET:-default-secret-change-me}"
     api_keys:
       - "${API_KEY:-default-api-key}"
   ```

---

## Network & Connectivity Issues

### Port Binding Issues

**Error**: `Address already in use` or `Permission denied`

**Diagnosis**:
```bash
# Check what's using the port
lsof -i :8080
netstat -tulpn | grep :8080

# Check port permissions
ss -tulpn | grep :8080
```

**Solutions**:
1. **Use different port**:
   ```yaml
   # In config.yaml
   server:
     port: 8081  # Use different port
   ```

2. **Kill conflicting process**:
   ```bash
   # Find and kill process
   kill -9 $(lsof -t -i:8080)
   ```

3. **Use port > 1024**:
   ```yaml
   # Avoid privileged ports
   server:
     port: 8080  # Good
     # port: 80  # Requires root
   ```

### Firewall Issues

**Error**: `Connection refused` or `Connection timeout`

**Diagnosis**:
```bash
# Check firewall status
sudo ufw status
sudo iptables -L

# Test connectivity
telnet localhost 8080
nc -zv localhost 8080
```

**Solutions**:
1. **Configure firewall**:
   ```bash
   # Allow MCP server port
   sudo ufw allow 8080/tcp
   
   # Or for specific IP
   sudo ufw allow from 192.168.1.0/24 to any port 8080
   ```

2. **Check Docker networking**:
   ```bash
   # List Docker networks
   docker network ls
   
   # Inspect network
   docker network inspect bridge
   ```

### DNS Resolution Issues

**Error**: `Name resolution failed` or `No such host`

**Diagnosis**:
```bash
# Test DNS resolution
nslookup localhost
dig localhost

# Check /etc/hosts
cat /etc/hosts | grep localhost
```

**Solutions**:
1. **Add to /etc/hosts**:
   ```bash
   echo "127.0.0.1 localhost" >> /etc/hosts
   ```

2. **Use IP addresses**:
   ```yaml
   # In config.yaml
   server:
     host: "127.0.0.1"  # Instead of "localhost"
   ```

---

## Environment Management Issues

### Environment Creation Failures

**Error Code**: `CU001`
**Error**: `Failed to create environment`

**Diagnosis**:
```bash
# Check Docker daemon
docker info

# Test environment creation manually
cu create test-env

# Check available resources
docker system df
df -h
```

**Common Causes & Solutions**:

| Issue | Symptoms | Solution |
|-------|----------|----------|
| Docker daemon down | Cannot connect to Docker | Start Docker service |
| Insufficient disk space | No space left on device | Clean up: `docker system prune` |
| Resource limits exceeded | Memory/CPU limits hit | Increase limits or clean up |
| Permission issues | Permission denied | Fix Docker permissions |

### Git Integration Issues

**Error**: `Git operation failed` or `Repository not found`

**Diagnosis**:
```bash
# Check Git configuration
git config --list

# Test Git operations
git status
git log --oneline -5

# Check repository state
git branch -a
git remote -v
```

**Solutions**:
1. **Fix Git configuration**:
   ```bash
   git config --global user.name "Your Name"
   git config --global user.email "your@email.com"
   ```

2. **Check repository permissions**:
   ```bash
   # Fix repository permissions
   chmod -R 755 .git/
   chown -R $(whoami):$(whoami) .git/
   ```

### Container Lifecycle Issues

**Error**: `Container startup failed` or `Container crashed`

**Diagnosis**:
```bash
# Check container status
docker ps -a

# View container logs
docker logs <container-id>

# Inspect container
docker inspect <container-id>
```

**Solutions**:
1. **Check container health**:
   ```bash
   # Add health check to Dockerfile
   HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
     CMD curl -f http://localhost:8080/health || exit 1
   ```

2. **Fix resource constraints**:
   ```bash
   # Increase container limits
   docker run --memory=2g --cpus=2 <image>
   ```

---

## Advanced Troubleshooting

### Debug Mode

Enable comprehensive debugging:

```yaml
# In config.yaml
server:
  debug: true

logging:
  level: "debug"
  include_caller: true
  
development:
  profiling_enabled: true
  debug_endpoints: true
```

**Debug Endpoints**:
```bash
# Health check with details
curl http://localhost:8080/debug/health

# Configuration dump
curl http://localhost:8080/debug/config

# Runtime statistics
curl http://localhost:8080/debug/stats

# Profiling data
curl http://localhost:6060/debug/pprof/profile?seconds=30
```

### Log Analysis

**Structured Log Analysis**:
```bash
# Filter by error level
cat /var/log/mcp-server.log | jq 'select(.level == "error")'

# Find performance issues
cat /var/log/mcp-server.log | jq 'select(.duration > 1000)'

# Authentication failures
cat /var/log/mcp-server.log | jq 'select(.event == "auth_failed")'
```

**Common Log Patterns**:
```bash
# Connection issues
grep -E "(connection|timeout|refused)" /var/log/mcp-server.log

# Authentication problems
grep -E "(auth|token|unauthorized)" /var/log/mcp-server.log

# Performance issues
grep -E "(slow|timeout|performance)" /var/log/mcp-server.log
```

### Performance Profiling

**CPU Profiling**:
```bash
# Generate CPU profile
curl http://localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof

# Analyze profile
go tool pprof cpu.prof
```

**Memory Profiling**:
```bash
# Generate memory profile
curl http://localhost:6060/debug/pprof/heap > memory.prof

# Analyze memory usage
go tool pprof memory.prof
```

**Goroutine Analysis**:
```bash
# Check goroutine count
curl http://localhost:6060/debug/pprof/goroutine?debug=1

# Detect goroutine leaks
curl http://localhost:6060/debug/pprof/goroutine > goroutines.prof
go tool pprof goroutines.prof
```

### Database Troubleshooting

**Connection Issues**:
```bash
# Test database connection
psql -h localhost -U username -d database_name -c "SELECT 1;"

# Check connection pool
curl http://localhost:8080/debug/db/stats
```

**Performance Issues**:
```bash
# Analyze slow queries
tail -f /var/log/postgresql/postgresql.log | grep "duration:"

# Check database metrics
curl http://localhost:9090/metrics | grep postgres
```

### Container Debugging

**Interactive Debugging**:
```bash
# Debug running container
docker exec -it <container-id> /bin/bash

# Debug with specific tools
docker exec -it <container-id> strace -p 1

# Check container resources
docker exec -it <container-id> top
docker exec -it <container-id> free -h
```

**Container Networking**:
```bash
# Check container networking
docker exec -it <container-id> netstat -tulpn
docker exec -it <container-id> ss -tulpn

# Test connectivity from container
docker exec -it <container-id> curl http://localhost:8080/health
```

---

## Getting Additional Help

### Support Channels

1. **Documentation**: Check the complete documentation at `/docs/`
2. **GitHub Issues**: Report bugs at the project repository
3. **Discord Community**: Join the #container-use channel
4. **Enterprise Support**: Contact support for enterprise customers

### Information to Include

When seeking help, provide:

1. **Environment Details**:
   ```bash
   # System information
   uname -a
   docker version
   cu version
   
   # Configuration (redacted)
   cat config.yaml | yq eval 'del(.auth)'
   ```

2. **Error Details**:
   ```bash
   # Recent logs
   tail -100 /var/log/mcp-server.log
   
   # Error reproduction steps
   # Include exact commands that trigger the issue
   ```

3. **System State**:
   ```bash
   # Resource usage
   free -h
   df -h
   docker system df
   
   # Process information
   ps aux | grep -E "(mcp-server|container-use)"
   ```

### Escalation Process

1. **Level 1**: Check this troubleshooting guide
2. **Level 2**: Search GitHub issues and documentation
3. **Level 3**: Create detailed issue report
4. **Level 4**: Contact enterprise support (if applicable)

---

This troubleshooting guide is continuously updated. Please contribute improvements and additional solutions as you encounter and resolve new issues.