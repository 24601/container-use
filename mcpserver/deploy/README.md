# MCP Server Deployment Guide

This directory contains all the necessary files and scripts for deploying the MCP server to staging and production environments.

## Directory Structure

```
deploy/
├── README.md                    # This file
├── environments/
│   ├── staging.yml             # Staging environment configuration
│   └── production.yml          # Production environment configuration
├── scripts/
│   ├── deploy.sh              # Main deployment script
│   └── rollback.sh            # Rollback script
├── secrets/
│   └── secrets-template.yml   # Template for secrets configuration
├── monitoring/
│   ├── prometheus.yml         # Prometheus configuration
│   └── grafana/               # Grafana dashboards and configuration
└── docker-compose.yml        # Local development environment

```

## Prerequisites

Before deploying the MCP server, ensure you have:

1. **Kubernetes cluster access** with appropriate permissions
2. **kubectl** configured and working
3. **Docker** installed for building images
4. **GitHub Container Registry** access for pushing/pulling images
5. **Cert-manager** installed on the cluster (for TLS certificates)
6. **NGINX Ingress Controller** installed on the cluster

## Quick Start

### 1. Local Development

```bash
# Start local development environment
cd mcpserver
docker-compose up -d

# Check logs
docker-compose logs -f mcp-server

# Run tests
docker-compose exec mcp-server go test ./...
```

### 2. Deploy to Staging

```bash
# Deploy latest version to staging
./deploy/scripts/deploy.sh staging

# Deploy specific version to staging
./deploy/scripts/deploy.sh staging v1.2.3

# Dry run deployment
DRY_RUN=true ./deploy/scripts/deploy.sh staging
```

### 3. Deploy to Production

```bash
# Deploy to production (requires confirmation)
./deploy/scripts/deploy.sh production v1.2.3

# Force deployment (skip health checks)
./deploy/scripts/deploy.sh production v1.2.3 true
```

## Environment Configuration

### Staging Environment

- **Namespace**: `mcp-staging`
- **URL**: `https://mcp-staging.container-use.dev`
- **Replicas**: 2
- **Resources**: 256Mi memory, 200m CPU limit
- **Log Level**: debug
- **Monitoring**: Enabled
- **Rate Limiting**: 100 requests/minute

### Production Environment

- **Namespace**: `mcp-production`
- **URL**: `https://mcp.container-use.dev`
- **Replicas**: 3 (with anti-affinity)
- **Resources**: 512Mi memory, 500m CPU limit
- **Log Level**: info
- **Monitoring**: Enabled
- **Rate Limiting**: 1000 requests/minute
- **PodDisruptionBudget**: Minimum 2 pods available

## Secrets Management

### Setting Up Secrets

1. Copy the secrets template:
   ```bash
   cp deploy/secrets/secrets-template.yml deploy/secrets/secrets.yml
   ```

2. Edit the secrets file with actual values:
   ```bash
   # DO NOT commit this file to version control
   vim deploy/secrets/secrets.yml
   ```

3. Apply secrets to the cluster:
   ```bash
   kubectl apply -f deploy/secrets/secrets.yml
   ```

### Required Secrets

- **MCP_API_KEY**: API key for MCP server authentication
- **MCP_JWT_SECRET**: Secret for JWT token signing
- **MCP_OAUTH2_CLIENT_ID/SECRET**: OAuth2 credentials
- **TLS certificates**: If not using cert-manager

## Deployment Process

The deployment process follows these steps:

1. **Security Scan**: Scans code for security vulnerabilities
2. **Build and Test**: Builds container image and runs tests
3. **Deploy to Staging**: Deploys to staging environment
4. **Integration Tests**: Runs integration tests against staging
5. **Deploy to Production**: Deploys to production (manual approval required)
6. **Health Checks**: Verifies deployment health
7. **Smoke Tests**: Runs basic functionality tests
8. **Notifications**: Sends deployment status notifications

## Monitoring and Observability

### Health Checks

The MCP server provides several health check endpoints:

- `GET /health` - Basic health check
- `GET /ready` - Readiness check
- `GET /metrics` - Prometheus metrics

### Monitoring Stack

- **Prometheus**: Metrics collection and alerting
- **Grafana**: Visualization and dashboards
- **Structured Logging**: JSON-formatted logs with correlation IDs

### Key Metrics

- Request rate and latency
- Error rates by endpoint
- Memory and CPU usage
- Active connections
- Protocol version distribution

## Rollback Procedures

### Automatic Rollback

The deployment pipeline automatically rolls back if:
- Health checks fail after deployment
- Smoke tests fail
- Critical errors are detected

### Manual Rollback

```bash
# Rollback to previous version
./deploy/scripts/rollback.sh production

# Rollback to specific revision
./deploy/scripts/rollback.sh production 5

# Show deployment history
./deploy/scripts/rollback.sh production --history

# Check current status
./deploy/scripts/rollback.sh production --status
```

## Troubleshooting

### Common Issues

1. **Image Pull Errors**
   - Ensure GitHub Container Registry access
   - Check image tag exists
   - Verify secrets are configured

2. **Health Check Failures**
   - Check pod logs: `kubectl logs -n mcp-staging deployment/mcp-server-staging`
   - Verify configuration values
   - Check resource limits

3. **TLS Certificate Issues**
   - Ensure cert-manager is installed
   - Check certificate status: `kubectl get certificates -n mcp-staging`
   - Verify DNS configuration

4. **Authentication Problems**
   - Verify secrets are properly configured
   - Check API key validity
   - Review OAuth2 configuration

### Debugging Commands

```bash
# Check pod status
kubectl get pods -n mcp-staging -l app=mcp-server

# View pod logs
kubectl logs -n mcp-staging deployment/mcp-server-staging -f

# Describe deployment
kubectl describe deployment mcp-server-staging -n mcp-staging

# Check ingress
kubectl get ingress -n mcp-staging

# Port forward for local testing
kubectl port-forward service/mcp-server-service-staging 8080:80 -n mcp-staging
```

## Security Considerations

### Network Security

- All communication encrypted with TLS
- Rate limiting enabled
- Network policies restrict pod-to-pod communication
- Ingress controller with security headers

### Container Security

- Non-root user (UID 65534)
- Read-only root filesystem
- No privileged escalation
- Minimal attack surface (scratch base image)

### Secrets Management

- Kubernetes secrets encrypted at rest
- Secrets rotated regularly
- No secrets in container images
- Least privilege access

## Performance Tuning

### Resource Limits

Adjust resource limits based on load:

```yaml
resources:
  requests:
    memory: "128Mi"
    cpu: "100m"
  limits:
    memory: "512Mi"
    cpu: "500m"
```

### Horizontal Pod Autoscaling

Enable HPA for automatic scaling:

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: mcp-server-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: mcp-server-production
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
```

## Compliance and Auditing

### Audit Logging

All deployment activities are logged with:
- User identity
- Timestamp
- Action performed
- Result status

### Compliance Checks

- Regular security scans
- Dependency vulnerability checks
- Configuration drift detection
- Access control reviews

## Maintenance

### Regular Tasks

1. **Update Dependencies**: Monthly security updates
2. **Certificate Renewal**: Automatic via cert-manager
3. **Secret Rotation**: Quarterly rotation
4. **Backup Verification**: Weekly backup tests
5. **Performance Review**: Monthly performance analysis

### Scheduled Maintenance

- **Staging**: Rolling updates weekly
- **Production**: Rolling updates monthly
- **Security patches**: As needed (emergency deployments)

## Support and Escalation

### Support Channels

1. **Runbooks**: Detailed operational procedures
2. **Monitoring Alerts**: Automated issue detection
3. **Documentation**: Comprehensive troubleshooting guides
4. **Team Escalation**: 24/7 on-call rotation

### Emergency Procedures

1. **Immediate Response**: Rollback to last known good version
2. **Investigation**: Root cause analysis
3. **Communication**: Stakeholder notifications
4. **Resolution**: Permanent fix deployment
5. **Post-mortem**: Lessons learned documentation

## Contributing

When making changes to the deployment configuration:

1. Test changes in staging first
2. Update documentation
3. Validate against security requirements
4. Peer review all changes
5. Monitor deployment metrics

## References

- [MCP Protocol Specification](https://github.com/modelcontextprotocol/specification)
- [Kubernetes Deployment Guide](https://kubernetes.io/docs/concepts/workloads/controllers/deployment/)
- [Docker Best Practices](https://docs.docker.com/develop/dev-best-practices/)
- [Security Best Practices](https://kubernetes.io/docs/concepts/security/)