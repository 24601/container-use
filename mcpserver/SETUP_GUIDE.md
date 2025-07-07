# MCP Server Setup Guide

This guide provides comprehensive setup instructions for deploying and configuring the MCP server in various environments.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Local Development Setup](#local-development-setup)
3. [Staging Environment Setup](#staging-environment-setup)
4. [Production Environment Setup](#production-environment-setup)
5. [Configuration Management](#configuration-management)
6. [Security Configuration](#security-configuration)
7. [Monitoring Setup](#monitoring-setup)
8. [Verification and Testing](#verification-and-testing)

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

#### For Local Development:
- Docker Desktop 4.0+
- Docker Compose 2.0+
- Go 1.21+
- Git 2.30+

#### For Kubernetes Deployment:
- kubectl 1.24+
- Kubernetes cluster 1.24+
- Helm 3.8+
- cert-manager (for TLS certificates)
- NGINX Ingress Controller

#### For Monitoring:
- Prometheus 2.30+
- Grafana 8.0+

### Access Requirements

- **GitHub Container Registry**: Push/pull access for container images
- **Kubernetes Cluster**: Admin access for deployments
- **DNS Management**: Ability to configure DNS records
- **Certificate Authority**: For TLS certificate generation

---

## Local Development Setup

### 1. Clone Repository

```bash
# Clone the repository
git clone https://github.com/dagger/container-use.git
cd container-use/mcpserver

# Verify Go version
go version
```

### 2. Install Dependencies

```bash
# Download Go dependencies
go mod download

# Verify dependencies
go mod verify
```

### 3. Development Environment Configuration

Create a local configuration file:

```bash
# Create local config directory
mkdir -p config/local

# Create development configuration
cat > config/local/config.yaml << EOF
server:
  name: "MCP Server (Development)"
  version: "dev"
  port: 8080
  host: "0.0.0.0"

logging:
  level: "debug"
  format: "json"
  output: "stdout"

auth:
  enabled: true
  api_keys:
    - "dev-api-key-123"
  jwt_secret: "dev-jwt-secret-change-in-production"

protocol:
  supported_versions:
    - "2024-11-05"
    - "2025-03-26"
    - "2025-06-18"
  default_version: "2025-06-18"

monitoring:
  metrics_enabled: true
  metrics_port: 9090
  health_check_enabled: true
EOF
```

### 4. Start Development Server

```bash
# Build the application
go build -o mcp-server ./cmd/server

# Run with development configuration
./mcp-server -config config/local/config.yaml

# Alternative: Run with Docker Compose
docker-compose up -d
```

### 5. Verify Local Setup

```bash
# Check health endpoint
curl http://localhost:8080/health

# Check metrics endpoint
curl http://localhost:9090/metrics

# Test authentication
curl -H "Authorization: Bearer dev-api-key-123" http://localhost:8080/api/tools/list
```

---

## Staging Environment Setup

### 1. Prepare Kubernetes Cluster

```bash
# Verify cluster access
kubectl cluster-info

# Create namespace
kubectl create namespace mcp-staging

# Label namespace for monitoring
kubectl label namespace mcp-staging monitoring=enabled
```

### 2. Install Prerequisites

#### Install cert-manager:
```bash
# Add cert-manager repository
helm repo add jetstack https://charts.jetstack.io
helm repo update

# Install cert-manager
helm install cert-manager jetstack/cert-manager \
  --namespace cert-manager \
  --create-namespace \
  --version v1.13.0 \
  --set installCRDs=true

# Verify installation
kubectl get pods -n cert-manager
```

#### Install NGINX Ingress Controller:
```bash
# Add NGINX repository
helm repo add ingress-nginx https://kubernetes.github.io/ingress-nginx
helm repo update

# Install NGINX Ingress Controller
helm install ingress-nginx ingress-nginx/ingress-nginx \
  --namespace ingress-nginx \
  --create-namespace

# Verify installation
kubectl get pods -n ingress-nginx
```

### 3. Configure Secrets

```bash
# Create staging secrets
kubectl create secret generic mcp-staging-secrets \
  --from-literal=api-key="staging-api-key-$(openssl rand -hex 16)" \
  --from-literal=jwt-secret="$(openssl rand -base64 32)" \
  --namespace mcp-staging

# Create OAuth2 secrets (if needed)
kubectl create secret generic mcp-oauth2-secrets \
  --from-literal=client-id="your-oauth2-client-id" \
  --from-literal=client-secret="your-oauth2-client-secret" \
  --namespace mcp-staging
```

### 4. Deploy Application

```bash
# Deploy to staging
./deploy/scripts/deploy.sh staging

# Monitor deployment
kubectl rollout status deployment/mcp-server-staging -n mcp-staging

# Check pods
kubectl get pods -n mcp-staging -l app=mcp-server
```

### 5. Configure DNS and TLS

```bash
# Create ClusterIssuer for Let's Encrypt
cat > cluster-issuer.yaml << EOF
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    email: your-email@example.com
    privateKeySecretRef:
      name: letsencrypt-staging
    solvers:
    - http01:
        ingress:
          class: nginx
EOF

kubectl apply -f cluster-issuer.yaml

# Create ingress with TLS
cat > ingress-staging.yaml << EOF
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: mcp-server-ingress-staging
  namespace: mcp-staging
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-staging
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
spec:
  tls:
  - hosts:
    - mcp-staging.your-domain.com
    secretName: mcp-staging-tls
  rules:
  - host: mcp-staging.your-domain.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: mcp-server-service-staging
            port:
              number: 80
EOF

kubectl apply -f ingress-staging.yaml
```

### 6. Verify Staging Deployment

```bash
# Check certificate status
kubectl get certificates -n mcp-staging

# Test HTTPS endpoint
curl https://mcp-staging.your-domain.com/health

# Run integration tests
./scripts/integration-tests.sh staging
```

---

## Production Environment Setup

### 1. Production Cluster Preparation

```bash
# Switch to production context
kubectl config use-context production-cluster

# Create production namespace
kubectl create namespace mcp-production

# Apply resource quotas
cat > resource-quota.yaml << EOF
apiVersion: v1
kind: ResourceQuota
metadata:
  name: mcp-production-quota
  namespace: mcp-production
spec:
  hard:
    requests.cpu: "4"
    requests.memory: 8Gi
    limits.cpu: "8"
    limits.memory: 16Gi
    pods: "10"
EOF

kubectl apply -f resource-quota.yaml
```

### 2. Production Security Configuration

```bash
# Create production secrets with strong values
kubectl create secret generic mcp-production-secrets \
  --from-literal=api-key="$(openssl rand -base64 32)" \
  --from-literal=jwt-secret="$(openssl rand -base64 64)" \
  --namespace mcp-production

# Create TLS certificates secret (if not using cert-manager)
kubectl create secret tls mcp-production-tls \
  --cert=path/to/production.crt \
  --key=path/to/production.key \
  --namespace mcp-production

# Apply network policies
cat > network-policy.yaml << EOF
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: mcp-server-netpol
  namespace: mcp-production
spec:
  podSelector:
    matchLabels:
      app: mcp-server
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          name: ingress-nginx
    ports:
    - protocol: TCP
      port: 8080
  egress:
  - to: []
    ports:
    - protocol: TCP
      port: 443
    - protocol: TCP
      port: 53
    - protocol: UDP
      port: 53
EOF

kubectl apply -f network-policy.yaml
```

### 3. Production Deployment

```bash
# Deploy to production with specific version
./deploy/scripts/deploy.sh production v1.0.0

# Monitor deployment progress
kubectl rollout status deployment/mcp-server-production -n mcp-production

# Verify all pods are running
kubectl get pods -n mcp-production -l app=mcp-server
```

### 4. Production Monitoring Setup

```bash
# Create ServiceMonitor for Prometheus
cat > service-monitor.yaml << EOF
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: mcp-server-monitor
  namespace: mcp-production
  labels:
    app: mcp-server
spec:
  selector:
    matchLabels:
      app: mcp-server
  endpoints:
  - port: metrics
    interval: 30s
    path: /metrics
EOF

kubectl apply -f service-monitor.yaml

# Create PrometheusRule for alerts
cat > prometheus-rules.yaml << EOF
apiVersion: monitoring.coreos.com/v1
kind: PrometheusRule
metadata:
  name: mcp-server-alerts
  namespace: mcp-production
spec:
  groups:
  - name: mcp-server
    rules:
    - alert: MCPServerDown
      expr: up{job="mcp-server"} == 0
      for: 5m
      labels:
        severity: critical
      annotations:
        summary: "MCP Server is down"
        description: "MCP Server has been down for more than 5 minutes"
    - alert: MCPServerHighResponseTime
      expr: histogram_quantile(0.95, rate(mcp_http_request_duration_seconds_bucket[5m])) > 0.5
      for: 10m
      labels:
        severity: warning
      annotations:
        summary: "MCP Server high response time"
        description: "95th percentile response time is above 500ms"
EOF

kubectl apply -f prometheus-rules.yaml
```

### 5. Production Verification

```bash
# Run comprehensive health checks
./scripts/health-check.sh production

# Run smoke tests
./scripts/smoke-tests.sh production

# Load testing (optional)
./scripts/load-test.sh production
```

---

## Configuration Management

### Environment-Specific Configuration

#### Development (config/dev/config.yaml):
```yaml
server:
  name: "MCP Server (Development)"
  port: 8080
  debug: true

logging:
  level: "debug"
  format: "text"

auth:
  enabled: false  # Disable for local development

monitoring:
  metrics_enabled: true
  health_check_enabled: true
```

#### Staging (config/staging/config.yaml):
```yaml
server:
  name: "MCP Server (Staging)"
  port: 8080
  debug: false

logging:
  level: "info"
  format: "json"

auth:
  enabled: true
  rate_limiting:
    enabled: true
    requests_per_minute: 100

monitoring:
  metrics_enabled: true
  health_check_enabled: true
  tracing_enabled: true
```

#### Production (config/production/config.yaml):
```yaml
server:
  name: "MCP Server (Production)"
  port: 8080
  debug: false

logging:
  level: "warn"
  format: "json"

auth:
  enabled: true
  rate_limiting:
    enabled: true
    requests_per_minute: 1000

monitoring:
  metrics_enabled: true
  health_check_enabled: true
  tracing_enabled: true
  alerting_enabled: true

security:
  tls_enabled: true
  cors_enabled: true
  allowed_origins: ["https://your-domain.com"]
```

### Configuration Validation

```bash
# Create configuration validation script
cat > scripts/validate-config.sh << '#!/bin/bash
CONFIG_FILE=$1

if [ -z "$CONFIG_FILE" ]; then
    echo "Usage: $0 <config-file>"
    exit 1
fi

# Validate YAML syntax
if ! yq eval '.' "$CONFIG_FILE" > /dev/null 2>&1; then
    echo "ERROR: Invalid YAML syntax in $CONFIG_FILE"
    exit 1
fi

# Validate required fields
REQUIRED_FIELDS=(
    ".server.name"
    ".server.port"
    ".logging.level"
    ".auth.enabled"
)

for field in "${REQUIRED_FIELDS[@]}"; do
    if ! yq eval "$field" "$CONFIG_FILE" > /dev/null 2>&1; then
        echo "ERROR: Missing required field: $field"
        exit 1
    fi
done

echo "Configuration validation passed for $CONFIG_FILE"
EOF

chmod +x scripts/validate-config.sh

# Validate all configurations
./scripts/validate-config.sh config/dev/config.yaml
./scripts/validate-config.sh config/staging/config.yaml
./scripts/validate-config.sh config/production/config.yaml
```

---

## Security Configuration

### 1. Authentication Setup

#### API Key Authentication:
```bash
# Generate secure API keys
ADMIN_API_KEY=$(openssl rand -base64 32)
USER_API_KEY=$(openssl rand -base64 32)

# Store in Kubernetes secrets
kubectl create secret generic mcp-api-keys \
  --from-literal=admin-key="$ADMIN_API_KEY" \
  --from-literal=user-key="$USER_API_KEY" \
  --namespace mcp-production
```

#### JWT Configuration:
```bash
# Generate JWT signing key
JWT_SECRET=$(openssl rand -base64 64)

# Store JWT secret
kubectl create secret generic mcp-jwt-secret \
  --from-literal=secret="$JWT_SECRET" \
  --namespace mcp-production
```

#### OAuth2 Setup:
```bash
# Configure OAuth2 provider
kubectl create secret generic mcp-oauth2-config \
  --from-literal=client-id="your-oauth2-client-id" \
  --from-literal=client-secret="your-oauth2-client-secret" \
  --from-literal=provider-url="https://oauth2-provider.com" \
  --namespace mcp-production
```

### 2. TLS Configuration

#### Certificate Generation:
```bash
# Generate private key
openssl genrsa -out mcp-server.key 2048

# Generate certificate signing request
openssl req -new -key mcp-server.key -out mcp-server.csr \
  -subj "/C=US/ST=State/L=City/O=Organization/CN=mcp.your-domain.com"

# Generate self-signed certificate (for testing)
openssl x509 -req -days 365 -in mcp-server.csr -signkey mcp-server.key -out mcp-server.crt

# Create Kubernetes TLS secret
kubectl create secret tls mcp-server-tls \
  --cert=mcp-server.crt \
  --key=mcp-server.key \
  --namespace mcp-production
```

### 3. Security Policies

#### Pod Security Policy:
```yaml
apiVersion: policy/v1beta1
kind: PodSecurityPolicy
metadata:
  name: mcp-server-psp
spec:
  privileged: false
  allowPrivilegeEscalation: false
  requiredDropCapabilities:
    - ALL
  volumes:
    - 'configMap'
    - 'emptyDir'
    - 'projected'
    - 'secret'
    - 'downwardAPI'
    - 'persistentVolumeClaim'
  runAsUser:
    rule: 'MustRunAsNonRoot'
  seLinux:
    rule: 'RunAsAny'
  fsGroup:
    rule: 'RunAsAny'
```

---

## Monitoring Setup

### 1. Prometheus Configuration

```yaml
# prometheus-config.yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

scrape_configs:
  - job_name: 'mcp-server'
    static_configs:
      - targets: ['mcp-server-service:9090']
    metrics_path: /metrics
    scrape_interval: 30s

rule_files:
  - "/etc/prometheus/rules/*.yml"

alerting:
  alertmanagers:
    - static_configs:
        - targets:
          - alertmanager:9093
```

### 2. Grafana Dashboard

```json
{
  "dashboard": {
    "title": "MCP Server Monitoring",
    "panels": [
      {
        "title": "Request Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(mcp_http_requests_total[5m])",
            "legendFormat": "{{method}} {{endpoint}}"
          }
        ]
      },
      {
        "title": "Response Time",
        "type": "graph",
        "targets": [
          {
            "expr": "histogram_quantile(0.95, rate(mcp_http_request_duration_seconds_bucket[5m]))",
            "legendFormat": "95th percentile"
          }
        ]
      },
      {
        "title": "Error Rate",
        "type": "graph",
        "targets": [
          {
            "expr": "rate(mcp_http_requests_total{status=~\"5..\"}[5m]) / rate(mcp_http_requests_total[5m])",
            "legendFormat": "Error Rate"
          }
        ]
      }
    ]
  }
}
```

### 3. Alerting Rules

```yaml
# alerting-rules.yaml
groups:
  - name: mcp-server
    rules:
      - alert: MCPServerDown
        expr: up{job="mcp-server"} == 0
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "MCP Server is down"
          description: "MCP Server has been down for more than 5 minutes"

      - alert: MCPServerHighErrorRate
        expr: rate(mcp_http_requests_total{status=~"5.."}[5m]) / rate(mcp_http_requests_total[5m]) > 0.01
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"
          description: "Error rate is above 1% for the last 10 minutes"

      - alert: MCPServerHighMemoryUsage
        expr: process_resident_memory_bytes / (1024 * 1024) > 500
        for: 15m
        labels:
          severity: warning
        annotations:
          summary: "High memory usage"
          description: "Memory usage is above 500MB for the last 15 minutes"
```

---

## Verification and Testing

### 1. Health Check Tests

```bash
#!/bin/bash
# health-check.sh

ENVIRONMENT=$1
if [ "$ENVIRONMENT" = "production" ]; then
    BASE_URL="https://mcp.your-domain.com"
elif [ "$ENVIRONMENT" = "staging" ]; then
    BASE_URL="https://mcp-staging.your-domain.com"
else
    BASE_URL="http://localhost:8080"
fi

echo "Running health checks for $ENVIRONMENT environment..."

# Basic health check
echo "Testing health endpoint..."
if curl -f "$BASE_URL/health" > /dev/null 2>&1; then
    echo "✓ Health endpoint is accessible"
else
    echo "✗ Health endpoint failed"
    exit 1
fi

# Metrics endpoint
echo "Testing metrics endpoint..."
if curl -f "$BASE_URL/metrics" > /dev/null 2>&1; then
    echo "✓ Metrics endpoint is accessible"
else
    echo "✗ Metrics endpoint failed"
    exit 1
fi

# API endpoints
echo "Testing API endpoints..."
if curl -f "$BASE_URL/api/versions" > /dev/null 2>&1; then
    echo "✓ API versions endpoint is accessible"
else
    echo "✗ API versions endpoint failed"
    exit 1
fi

echo "All health checks passed!"
```

### 2. Integration Tests

```bash
#!/bin/bash
# integration-tests.sh

ENVIRONMENT=$1
API_KEY=$2

if [ -z "$API_KEY" ]; then
    echo "Usage: $0 <environment> <api-key>"
    exit 1
fi

if [ "$ENVIRONMENT" = "production" ]; then
    BASE_URL="https://mcp.your-domain.com"
elif [ "$ENVIRONMENT" = "staging" ]; then
    BASE_URL="https://mcp-staging.your-domain.com"
else
    BASE_URL="http://localhost:8080"
fi

echo "Running integration tests for $ENVIRONMENT environment..."

# Test authentication
echo "Testing authentication..."
RESPONSE=$(curl -s -H "Authorization: Bearer $API_KEY" "$BASE_URL/api/tools/list")
if echo "$RESPONSE" | grep -q "tools"; then
    echo "✓ Authentication working"
else
    echo "✗ Authentication failed"
    exit 1
fi

# Test protocol negotiation
echo "Testing protocol negotiation..."
RESPONSE=$(curl -s -H "MCP-Protocol-Version: 2024-11-05" "$BASE_URL/api/tools/list")
if echo "$RESPONSE" | grep -q "tools"; then
    echo "✓ Protocol negotiation working"
else
    echo "✗ Protocol negotiation failed"
    exit 1
fi

# Test tool invocation
echo "Testing tool invocation..."
TOOL_RESPONSE=$(curl -s -X POST \
  -H "Authorization: Bearer $API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"tool":"test","parameters":{}}' \
  "$BASE_URL/api/tools/invoke")

if echo "$TOOL_RESPONSE" | grep -q "result"; then
    echo "✓ Tool invocation working"
else
    echo "✗ Tool invocation failed"
    exit 1
fi

echo "All integration tests passed!"
```

### 3. Load Testing

```bash
#!/bin/bash
# load-test.sh

ENVIRONMENT=$1
CONCURRENT_USERS=${2:-10}
DURATION=${3:-60}

if [ "$ENVIRONMENT" = "production" ]; then
    BASE_URL="https://mcp.your-domain.com"
elif [ "$ENVIRONMENT" = "staging" ]; then
    BASE_URL="https://mcp-staging.your-domain.com"
else
    BASE_URL="http://localhost:8080"
fi

echo "Running load test against $BASE_URL..."
echo "Concurrent users: $CONCURRENT_USERS"
echo "Duration: ${DURATION}s"

# Install hey if not available
if ! command -v hey &> /dev/null; then
    echo "Installing hey load testing tool..."
    go install github.com/rakyll/hey@latest
fi

# Run load test
hey -n $((CONCURRENT_USERS * DURATION)) \
    -c $CONCURRENT_USERS \
    -t $DURATION \
    -H "Authorization: Bearer test-api-key" \
    "$BASE_URL/api/tools/list"
```

---

## Post-Setup Tasks

### 1. Documentation Updates

- [ ] Update environment-specific documentation
- [ ] Record configuration decisions
- [ ] Document custom modifications
- [ ] Create troubleshooting notes

### 2. Team Training

- [ ] Conduct setup walkthrough
- [ ] Train team on operational procedures
- [ ] Review monitoring and alerting
- [ ] Practice incident response

### 3. Security Review

- [ ] Conduct security audit
- [ ] Review access controls
- [ ] Validate encryption settings
- [ ] Test backup and recovery

### 4. Performance Optimization

- [ ] Baseline performance metrics
- [ ] Optimize resource allocation
- [ ] Configure autoscaling
- [ ] Set up performance monitoring

---

## Support and Troubleshooting

### Getting Help

1. **Documentation**: Check the troubleshooting guide
2. **Logs**: Review application and system logs
3. **Monitoring**: Check metrics and alerts
4. **Team**: Escalate to platform team if needed

### Common Issues

- **Port conflicts**: Check if ports are already in use
- **Permission errors**: Verify file permissions and user access
- **Network issues**: Check firewall rules and DNS resolution
- **Certificate problems**: Verify certificate validity and configuration

### Useful Commands

```bash
# Check service status
systemctl status mcp-server

# View logs
journalctl -u mcp-server -f

# Test connectivity
nc -zv hostname port

# Check certificates
openssl x509 -in certificate.crt -text -noout
```

---

This setup guide should be updated regularly as the system evolves. Always test setup procedures in a non-production environment first.