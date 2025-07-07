# MCP Server Operational Runbooks

This document provides detailed operational procedures for managing the MCP server in production environments.

## Table of Contents

1. [Setup Runbooks](#setup-runbooks)
2. [Monitoring Runbooks](#monitoring-runbooks)
3. [Troubleshooting Runbooks](#troubleshooting-runbooks)
4. [Incident Response Runbooks](#incident-response-runbooks)
5. [Maintenance Runbooks](#maintenance-runbooks)
6. [Emergency Procedures](#emergency-procedures)

---

## Setup Runbooks

### Initial Server Setup

**Objective**: Set up a new MCP server instance from scratch

**Prerequisites**:
- Access to target environment (staging/production)
- Required credentials and certificates
- kubectl access configured
- Docker registry access

**Steps**:

1. **Environment Preparation**
   ```bash
   # Verify cluster access
   kubectl cluster-info
   
   # Create namespace if needed
   kubectl create namespace mcp-production
   
   # Apply RBAC configuration
   kubectl apply -f deploy/rbac.yml
   ```

2. **Secrets Configuration**
   ```bash
   # Copy and configure secrets
   cp deploy/secrets/secrets-template.yml deploy/secrets/secrets.yml
   
   # Edit secrets with actual values (DO NOT commit this file)
   vim deploy/secrets/secrets.yml
   
   # Apply secrets to cluster
   kubectl apply -f deploy/secrets/secrets.yml
   ```

3. **Deploy Server**
   ```bash
   # Deploy to production
   ./deploy/scripts/deploy.sh production v1.0.0
   
   # Wait for deployment completion
   kubectl rollout status deployment/mcp-server-production -n mcp-production
   ```

4. **Verification**
   ```bash
   # Check pod status
   kubectl get pods -n mcp-production -l app=mcp-server
   
   # Test health endpoint
   curl -k https://mcp.container-use.dev/health
   
   # Verify metrics endpoint
   curl -k https://mcp.container-use.dev/metrics
   ```

**Success Criteria**:
- All pods running and ready
- Health checks passing
- Metrics endpoint accessible
- Authentication working correctly

**Rollback Plan**:
- If deployment fails, run: `./deploy/scripts/rollback.sh production`

---

### SSL/TLS Certificate Setup

**Objective**: Configure SSL/TLS certificates for secure communication

**Steps**:

1. **Using Cert-Manager (Recommended)**
   ```bash
   # Verify cert-manager is installed
   kubectl get pods -n cert-manager
   
   # Check certificate status
   kubectl get certificates -n mcp-production
   
   # Force certificate renewal if needed
   kubectl delete secret mcp-tls-secret -n mcp-production
   ```

2. **Manual Certificate Configuration**
   ```bash
   # Create TLS secret manually
   kubectl create secret tls mcp-tls-secret \
     --cert=path/to/tls.crt \
     --key=path/to/tls.key \
     -n mcp-production
   ```

**Verification**:
```bash
# Test SSL certificate
openssl s_client -connect mcp.container-use.dev:443 -servername mcp.container-use.dev

# Check certificate expiration
kubectl get secret mcp-tls-secret -n mcp-production -o jsonpath='{.data.tls\.crt}' | base64 -d | openssl x509 -noout -dates
```

---

## Monitoring Runbooks

### Health Check Monitoring

**Objective**: Monitor server health and respond to failures

**Key Metrics**:
- HTTP response time < 200ms (95th percentile)
- Error rate < 1%
- Memory usage < 80%
- CPU usage < 70%

**Monitoring Commands**:
```bash
# Check current resource usage
kubectl top pods -n mcp-production -l app=mcp-server

# View recent logs
kubectl logs -n mcp-production deployment/mcp-server-production --tail=100

# Check service status
kubectl get service mcp-server-service-production -n mcp-production
```

**Alert Thresholds**:
- **Critical**: Health check failures for > 2 minutes
- **Warning**: Response time > 500ms for > 5 minutes
- **Info**: Memory usage > 60%

---

### Performance Monitoring

**Objective**: Monitor and optimize server performance

**Key Performance Indicators**:
- Request throughput (requests/second)
- Average response time
- P95/P99 response times
- Active connections
- Protocol version distribution

**Monitoring Queries** (Prometheus):
```promql
# Request rate
rate(mcp_http_requests_total[5m])

# Response time percentiles
histogram_quantile(0.95, rate(mcp_http_request_duration_seconds_bucket[5m]))

# Error rate
rate(mcp_http_requests_total{status=~"5.."}[5m]) / rate(mcp_http_requests_total[5m])

# Memory usage
process_resident_memory_bytes / (1024 * 1024)
```

**Performance Troubleshooting**:
1. High response times → Check resource limits and scaling
2. High error rates → Review logs for specific errors
3. Memory leaks → Analyze heap dumps and restart if needed
4. CPU throttling → Increase CPU limits or scale horizontally

---

### Log Monitoring

**Objective**: Monitor application logs for errors and anomalies

**Key Log Patterns to Watch**:
- Authentication failures
- Protocol negotiation errors
- Tool invocation failures
- Resource exhaustion warnings
- Security violations

**Log Analysis Commands**:
```bash
# Search for authentication errors
kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "auth.*error"

# Check for protocol errors
kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "protocol.*error"

# Monitor error patterns
kubectl logs -n mcp-production deployment/mcp-server-production --since=1h | grep -i error | sort | uniq -c | sort -nr
```

---

## Troubleshooting Runbooks

### Server Not Starting

**Symptoms**: Pods in CrashLoopBackOff or Failed state

**Diagnosis Steps**:
1. Check pod events:
   ```bash
   kubectl describe pod <pod-name> -n mcp-production
   ```

2. Review container logs:
   ```bash
   kubectl logs <pod-name> -n mcp-production --previous
   ```

3. Check resource availability:
   ```bash
   kubectl top nodes
   kubectl describe node <node-name>
   ```

**Common Causes & Solutions**:
- **OOMKilled**: Increase memory limits in deployment
- **ImagePullBackOff**: Check image tag and registry access
- **Config errors**: Validate configuration files and secrets
- **Resource constraints**: Scale cluster or adjust resource requests

---

### High Memory Usage

**Symptoms**: Memory usage consistently above 80%

**Immediate Actions**:
1. Check current memory usage:
   ```bash
   kubectl top pods -n mcp-production --sort-by=memory
   ```

2. Analyze memory patterns:
   ```bash
   # Get detailed metrics
   kubectl exec -n mcp-production deployment/mcp-server-production -- ps aux
   ```

3. **If critical (>95% usage)**:
   ```bash
   # Restart pod to free memory
   kubectl rollout restart deployment/mcp-server-production -n mcp-production
   ```

**Root Cause Analysis**:
- Review application logs for memory leaks
- Check for resource-intensive operations
- Analyze request patterns and volumes
- Consider horizontal scaling

---

### Authentication Failures

**Symptoms**: Increased 401/403 error rates

**Diagnosis**:
1. Check authentication logs:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "auth.*fail"
   ```

2. Verify secret configuration:
   ```bash
   kubectl get secrets -n mcp-production
   kubectl describe secret mcp-api-keys -n mcp-production
   ```

3. Test authentication endpoints:
   ```bash
   curl -H "Authorization: Bearer <token>" https://mcp.container-use.dev/api/test
   ```

**Common Solutions**:
- Rotate expired API keys
- Check OAuth2 configuration
- Verify JWT secret configuration
- Review access control policies

---

### Protocol Negotiation Issues

**Symptoms**: Client connection failures, version mismatch errors

**Diagnosis**:
1. Check version negotiation logs:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "version.*negotiation"
   ```

2. Verify supported protocol versions:
   ```bash
   curl https://mcp.container-use.dev/api/versions
   ```

**Solutions**:
- Update client to supported protocol version
- Enable backward compatibility mode
- Review protocol version registry
- Check transport method compatibility

---

## Incident Response Runbooks

### High Severity Incident Response

**Definition**: Service completely unavailable or major security breach

**Immediate Response** (within 5 minutes):
1. **Assess Impact**:
   ```bash
   # Check service availability
   curl -I https://mcp.container-use.dev/health
   
   # Check all pods status
   kubectl get pods -n mcp-production -l app=mcp-server
   ```

2. **Initiate Emergency Response**:
   ```bash
   # If all pods down, perform emergency rollback
   ./deploy/scripts/rollback.sh production
   
   # Scale up if needed
   kubectl scale deployment mcp-server-production --replicas=5 -n mcp-production
   ```

3. **Communication**:
   - Alert stakeholders via incident management system
   - Post status update on status page
   - Notify on-call team

**Investigation** (within 15 minutes):
1. Collect diagnostic data:
   ```bash
   # Export logs
   kubectl logs -n mcp-production deployment/mcp-server-production --since=30m > incident-logs.txt
   
   # Capture cluster state
   kubectl get all -n mcp-production > cluster-state.txt
   ```

2. Identify root cause
3. Implement temporary fix if needed

---

### Medium Severity Incident Response

**Definition**: Degraded performance or partial service unavailability

**Response Process**:
1. **Acknowledge** incident within 10 minutes
2. **Investigate** root cause within 30 minutes
3. **Mitigate** impact within 1 hour
4. **Resolve** within 4 hours

**Common Mitigation Strategies**:
- Scale horizontally: `kubectl scale deployment mcp-server-production --replicas=X`
- Restart unhealthy pods: `kubectl delete pod <unhealthy-pod>`
- Apply resource limit adjustments
- Enable rate limiting if overloaded

---

### Security Incident Response

**Definition**: Suspected security breach or vulnerability exploitation

**Immediate Actions**:
1. **Isolate** affected components:
   ```bash
   # Block suspicious traffic at ingress level
   kubectl patch ingress mcp-server-ingress -n mcp-production --patch '{"spec":{"rules":[]}}'
   ```

2. **Preserve Evidence**:
   ```bash
   # Export all logs for forensic analysis
   kubectl logs -n mcp-production deployment/mcp-server-production --since=24h > security-incident-logs.txt
   
   # Capture network policies
   kubectl get networkpolicies -n mcp-production -o yaml > network-policies.yaml
   ```

3. **Assess Impact**:
   - Check authentication logs for unusual patterns
   - Review access control violations
   - Analyze network traffic for data exfiltration

4. **Containment**:
   - Rotate all secrets and API keys
   - Update firewall rules
   - Apply security patches immediately

---

## Maintenance Runbooks

### Routine Maintenance

**Weekly Tasks**:
1. **Update Dependencies**:
   ```bash
   # Check for security updates
   go list -m -u all
   
   # Update dependencies
   go get -u ./...
   go mod tidy
   ```

2. **Certificate Rotation**:
   ```bash
   # Check certificate expiry dates
   kubectl get certificates -n mcp-production
   
   # Force renewal if needed
   kubectl annotate certificate mcp-tls-cert cert-manager.io/force-renewal=true -n mcp-production
   ```

3. **Log Cleanup**:
   ```bash
   # Clean up old logs (if not using log rotation)
   kubectl exec -n mcp-production deployment/mcp-server-production -- find /var/log -name "*.log" -mtime +7 -delete
   ```

**Monthly Tasks**:
1. **Security Audit**:
   - Review access control policies
   - Check for unused secrets and API keys
   - Audit network policies
   - Run vulnerability scans

2. **Performance Review**:
   - Analyze performance trends
   - Review resource utilization
   - Optimize resource limits
   - Plan capacity adjustments

---

### Planned Maintenance Windows

**Pre-Maintenance Checklist**:
- [ ] Schedule maintenance window with stakeholders
- [ ] Prepare rollback plan
- [ ] Test changes in staging environment
- [ ] Backup current configuration
- [ ] Notify users of planned downtime

**During Maintenance**:
1. **Start Maintenance**:
   ```bash
   # Set maintenance mode
   kubectl annotate ingress mcp-server-ingress maintenance="true" -n mcp-production
   ```

2. **Apply Changes**:
   ```bash
   # Deploy updated version
   ./deploy/scripts/deploy.sh production v1.1.0
   
   # Monitor deployment progress
   watch kubectl get pods -n mcp-production
   ```

3. **Validation**:
   ```bash
   # Run smoke tests
   ./scripts/smoke-tests.sh production
   
   # Verify all endpoints
   curl https://mcp.container-use.dev/health
   ```

**Post-Maintenance**:
- Remove maintenance mode
- Monitor system for 1 hour
- Update documentation
- Send completion notification

---

## Emergency Procedures

### Complete Service Outage

**Immediate Actions** (0-5 minutes):
1. Check if it's a infrastructure issue:
   ```bash
   # Check cluster health
   kubectl get nodes
   kubectl get pods --all-namespaces | grep -v Running
   ```

2. If application issue, rollback immediately:
   ```bash
   ./deploy/scripts/rollback.sh production
   ```

3. If infrastructure issue, escalate to platform team

**Communication Template**:
```
INCIDENT: MCP Server Complete Outage
Status: Investigating
Impact: All MCP server functionality unavailable
ETA: TBD
Actions: Emergency rollback initiated
```

---

### Data Corruption Detection

**Response Process**:
1. **Immediate Isolation**:
   ```bash
   # Stop all write operations
   kubectl scale deployment mcp-server-production --replicas=0 -n mcp-production
   ```

2. **Assessment**:
   - Identify scope of corruption
   - Determine recovery point objective (RPO)
   - Calculate recovery time objective (RTO)

3. **Recovery**:
   - Restore from last known good backup
   - Verify data integrity
   - Resume operations gradually

---

### Performance Degradation

**Response Levels**:

**Level 1** (Response time > 500ms):
- Monitor for 10 minutes
- Check resource utilization
- Scale if needed

**Level 2** (Response time > 1s):
- Immediate horizontal scaling
- Investigate root cause
- Consider temporary rate limiting

**Level 3** (Response time > 5s):
- Emergency scaling to maximum capacity
- Implement aggressive rate limiting
- Consider maintenance mode if necessary

---

## Runbook Maintenance

### Regular Updates

**Monthly Review**:
- Validate all procedures are current
- Test emergency procedures in staging
- Update contact information
- Review and improve based on recent incidents

**Documentation Standards**:
- Keep procedures step-by-step and clear
- Include rollback steps for every action
- Provide success criteria for verification
- Include estimated time for each procedure

### Testing and Validation

**Quarterly Runbook Testing**:
- Execute critical procedures in staging
- Validate monitoring and alerting
- Test communication channels
- Update procedures based on test results

---

## Contact Information

### Escalation Matrix

| Severity | Response Time | Contact |
|----------|---------------|---------|
| Critical | 5 minutes | On-call engineer |
| High | 30 minutes | Platform team lead |
| Medium | 2 hours | Development team |
| Low | Next business day | Team backlog |

### Emergency Contacts

- **On-Call Engineer**: [Set up in incident management system]
- **Platform Team**: [Contact details]
- **Security Team**: [Contact details]
- **Management**: [Contact details]

---

## Revision History

| Version | Date | Changes | Author |
|---------|------|---------|--------|
| 1.0 | 2025-07-07 | Initial runbook creation | MCP Team |

---

**Note**: This runbook should be regularly updated and tested. All team members should be familiar with these procedures and know where to find this documentation during an incident.