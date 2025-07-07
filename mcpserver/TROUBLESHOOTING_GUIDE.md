# MCP Server Troubleshooting Guide

This guide provides detailed troubleshooting procedures for common issues with the MCP server.

## Quick Reference

### Common Commands

```bash
# Check pod status
kubectl get pods -n mcp-production -l app=mcp-server

# View logs
kubectl logs -n mcp-production deployment/mcp-server-production --tail=100 -f

# Check service health
curl -k https://mcp.container-use.dev/health

# Resource usage
kubectl top pods -n mcp-production

# Get detailed pod information
kubectl describe pod <pod-name> -n mcp-production
```

### Log Levels

| Level | Description | When to Use |
|-------|-------------|-------------|
| DEBUG | Detailed debugging info | Development, troubleshooting |
| INFO | General information | Normal operation |
| WARN | Warning conditions | Potential issues |
| ERROR | Error conditions | Problems requiring attention |
| FATAL | Fatal errors | System cannot continue |

---

## Application Issues

### Server Won't Start

**Symptoms**:
- Pods in `CrashLoopBackOff` state
- Container keeps restarting
- Application exits immediately

**Diagnosis**:

1. **Check pod events**:
   ```bash
   kubectl describe pod <pod-name> -n mcp-production
   ```

2. **Review startup logs**:
   ```bash
   kubectl logs <pod-name> -n mcp-production --previous
   ```

3. **Check configuration**:
   ```bash
   kubectl get configmap mcp-config -n mcp-production -o yaml
   ```

**Common Causes & Solutions**:

| Cause | Symptoms | Solution |
|-------|----------|----------|
| Invalid configuration | Config validation errors in logs | Fix configuration values |
| Missing secrets | Authentication/TLS errors | Verify secrets exist and are correct |
| Port conflicts | "Address already in use" errors | Check port configuration |
| Resource limits | OOMKilled status | Increase memory limits |
| Image issues | ImagePullBackOff | Verify image tag and registry access |

**Example Fix for OOM Issues**:
```yaml
# In deployment.yaml
resources:
  limits:
    memory: "1Gi"  # Increase from 512Mi
    cpu: "1000m"   # Increase from 500m
  requests:
    memory: "512Mi"
    cpu: "250m"
```

---

### High Response Times

**Symptoms**:
- API responses taking > 500ms
- Timeouts on client connections
- Performance degradation

**Diagnosis Steps**:

1. **Check current load**:
   ```bash
   kubectl top pods -n mcp-production
   ```

2. **Analyze response time patterns**:
   ```bash
   # Check Prometheus metrics
   curl -s http://prometheus:9090/api/v1/query?query=histogram_quantile\(0.95,rate\(mcp_http_request_duration_seconds_bucket\[5m\]\)\)
   ```

3. **Review application logs**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -E "(slow|timeout|performance)"
   ```

**Performance Optimization**:

1. **Horizontal Scaling**:
   ```bash
   kubectl scale deployment mcp-server-production --replicas=5 -n mcp-production
   ```

2. **Vertical Scaling**:
   ```yaml
   resources:
     limits:
       cpu: "2000m"      # Increase CPU
       memory: "2Gi"     # Increase memory
   ```

3. **Enable Caching**:
   - Review application caching configuration
   - Enable Redis caching if available
   - Optimize database queries

---

### Memory Leaks

**Symptoms**:
- Memory usage continuously increasing
- Frequent OOMKilled restarts
- Pods consuming more memory over time

**Diagnosis**:

1. **Monitor memory patterns**:
   ```bash
   # Watch memory usage over time
   watch kubectl top pods -n mcp-production
   ```

2. **Check for specific memory issues in logs**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "memory\|oom\|gc"
   ```

3. **Generate memory dump** (if Go application):
   ```bash
   kubectl exec -it deployment/mcp-server-production -n mcp-production -- curl http://localhost:6060/debug/pprof/heap > heap.prof
   ```

**Solutions**:
- Review code for memory leaks
- Implement proper garbage collection
- Add memory monitoring and alerts
- Consider implementing memory limits with graceful degradation

---

## Authentication & Authorization Issues

### Authentication Failures

**Symptoms**:
- 401 Unauthorized responses
- "Invalid API key" errors
- JWT validation failures

**Diagnosis**:

1. **Check authentication logs**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "auth"
   ```

2. **Verify API key configuration**:
   ```bash
   kubectl get secret mcp-api-keys -n mcp-production -o jsonpath='{.data}' | base64 -d
   ```

3. **Test authentication endpoint**:
   ```bash
   curl -H "Authorization: Bearer <token>" https://mcp.container-use.dev/api/test
   ```

**Common Issues**:

| Issue | Cause | Solution |
|-------|-------|----------|
| Expired tokens | Token TTL exceeded | Refresh or reissue tokens |
| Invalid API keys | Key rotation or misconfiguration | Update API keys in secrets |
| JWT signature errors | Wrong signing key | Verify JWT_SECRET configuration |
| OAuth2 failures | Client ID/secret mismatch | Check OAuth2 configuration |

**API Key Rotation Process**:
```bash
# 1. Generate new API key
NEW_KEY=$(openssl rand -hex 32)

# 2. Update secret
kubectl patch secret mcp-api-keys -n mcp-production -p='{"data":{"api-key":"'$(echo -n $NEW_KEY | base64)'"}}'

# 3. Rolling restart to pick up new secret
kubectl rollout restart deployment/mcp-server-production -n mcp-production

# 4. Verify deployment
kubectl rollout status deployment/mcp-server-production -n mcp-production
```

---

### Authorization Issues

**Symptoms**:
- 403 Forbidden responses
- "Insufficient permissions" errors
- Access denied for valid users

**Diagnosis**:

1. **Check authorization logs**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "authz\|permission\|access"
   ```

2. **Review capability configuration**:
   ```bash
   kubectl get configmap mcp-capabilities -n mcp-production -o yaml
   ```

3. **Test specific permissions**:
   ```bash
   curl -H "Authorization: Bearer <token>" https://mcp.container-use.dev/api/tools/list
   ```

**Solutions**:
- Review capability-based access control settings
- Check user role assignments
- Verify tool and resource permissions
- Update authorization policies if needed

---

## Network & Connectivity Issues

### Service Unreachable

**Symptoms**:
- Connection timeouts
- DNS resolution failures
- Service unavailable errors

**Diagnosis**:

1. **Check service status**:
   ```bash
   kubectl get service mcp-server-service-production -n mcp-production
   kubectl describe service mcp-server-service-production -n mcp-production
   ```

2. **Test internal connectivity**:
   ```bash
   kubectl run debug-pod --image=busybox --rm -it --restart=Never -- nslookup mcp-server-service-production.mcp-production.svc.cluster.local
   ```

3. **Check ingress configuration**:
   ```bash
   kubectl get ingress -n mcp-production
   kubectl describe ingress mcp-server-ingress -n mcp-production
   ```

**Common Network Issues**:

| Issue | Diagnosis | Solution |
|-------|-----------|----------|
| DNS resolution | `nslookup` fails | Check service name and namespace |
| Port mismatch | Service endpoints empty | Verify container port matches service port |
| Ingress issues | 404 from ingress controller | Check ingress rules and backend service |
| Network policies | Connection blocked | Review NetworkPolicy configurations |

---

### TLS/SSL Issues

**Symptoms**:
- Certificate errors
- Handshake failures
- "Insecure connection" warnings

**Diagnosis**:

1. **Check certificate status**:
   ```bash
   kubectl get certificates -n mcp-production
   kubectl describe certificate mcp-tls-cert -n mcp-production
   ```

2. **Test SSL connection**:
   ```bash
   openssl s_client -connect mcp.container-use.dev:443 -servername mcp.container-use.dev
   ```

3. **Check certificate expiration**:
   ```bash
   kubectl get secret mcp-tls-secret -n mcp-production -o jsonpath='{.data.tls\.crt}' | base64 -d | openssl x509 -noout -dates
   ```

**Certificate Renewal**:
```bash
# Force certificate renewal with cert-manager
kubectl annotate certificate mcp-tls-cert cert-manager.io/force-renewal=true -n mcp-production

# Check renewal status
kubectl describe certificate mcp-tls-cert -n mcp-production

# Manual certificate update (if not using cert-manager)
kubectl create secret tls mcp-tls-secret \
  --cert=path/to/new-cert.crt \
  --key=path/to/new-key.key \
  --dry-run=client -o yaml | kubectl apply -f -
```

---

## Performance Issues

### High CPU Usage

**Symptoms**:
- CPU throttling
- Slow response times
- High load averages

**Diagnosis**:

1. **Check CPU usage**:
   ```bash
   kubectl top pods -n mcp-production --sort-by=cpu
   ```

2. **Review CPU metrics**:
   ```bash
   # Get CPU usage over time from Prometheus
   curl -s 'http://prometheus:9090/api/v1/query?query=rate(container_cpu_usage_seconds_total[5m])'
   ```

3. **Profile CPU usage**:
   ```bash
   kubectl exec -it deployment/mcp-server-production -n mcp-production -- curl http://localhost:6060/debug/pprof/profile?seconds=30 > cpu.prof
   ```

**Solutions**:
- Increase CPU limits: `cpu: "2000m"`
- Scale horizontally: `kubectl scale deployment --replicas=5`
- Optimize application code
- Enable CPU profiling for analysis

---

### Database Connection Issues

**Symptoms**:
- Connection pool exhausted
- Database timeout errors
- Slow query performance

**Diagnosis**:

1. **Check database connectivity**:
   ```bash
   kubectl exec -it deployment/mcp-server-production -n mcp-production -- nc -zv database-host 5432
   ```

2. **Review connection pool settings**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "database\|connection"
   ```

**Database Troubleshooting**:
- Increase connection pool size
- Optimize database queries
- Check database server health
- Review transaction isolation levels
- Monitor database locks and blocking queries

---

## Protocol & Integration Issues

### Protocol Version Negotiation Failures

**Symptoms**:
- Version mismatch errors
- Client connection failures
- Unsupported protocol messages

**Diagnosis**:

1. **Check version negotiation logs**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "version\|negotiation\|protocol"
   ```

2. **Verify supported versions**:
   ```bash
   curl https://mcp.container-use.dev/api/versions
   ```

3. **Test with specific protocol version**:
   ```bash
   curl -H "MCP-Protocol-Version: 2024-11-05" https://mcp.container-use.dev/api/tools/list
   ```

**Solutions**:
- Update client to supported protocol version
- Enable backward compatibility mode
- Review protocol version registry
- Check transport method compatibility

---

### Tool Invocation Failures

**Symptoms**:
- Tool execution timeouts
- Invalid tool responses
- Resource access errors

**Diagnosis**:

1. **Check tool invocation logs**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "tool\|invoke\|execution"
   ```

2. **Test tool availability**:
   ```bash
   curl https://mcp.container-use.dev/api/tools/list
   ```

3. **Verify tool permissions**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production | grep -i "permission\|access\|denied"
   ```

**Common Tool Issues**:
- Resource access permissions
- Tool timeout configuration
- Invalid tool parameters
- Container security policies
- Network access restrictions

---

## Monitoring & Observability

### Missing Metrics

**Symptoms**:
- Prometheus scraping failures
- Empty dashboards
- Missing alerts

**Diagnosis**:

1. **Check metrics endpoint**:
   ```bash
   curl https://mcp.container-use.dev/metrics
   ```

2. **Verify Prometheus configuration**:
   ```bash
   kubectl get configmap prometheus-config -n monitoring -o yaml
   ```

3. **Check service monitor**:
   ```bash
   kubectl get servicemonitor -n mcp-production
   ```

**Solutions**:
- Verify metrics endpoint is accessible
- Check Prometheus scraping configuration
- Ensure service monitor labels match
- Review network policies for monitoring

---

### Log Aggregation Issues

**Symptoms**:
- Missing logs in central logging
- Log parsing errors
- Incomplete log entries

**Diagnosis**:

1. **Check log output format**:
   ```bash
   kubectl logs -n mcp-production deployment/mcp-server-production --tail=10
   ```

2. **Verify log shipping**:
   ```bash
   kubectl get pods -n logging -l app=fluentd
   ```

**Log Format Requirements**:
```json
{
  "timestamp": "2025-07-07T10:30:00Z",
  "level": "INFO",
  "message": "Request processed successfully",
  "request_id": "req-123-456",
  "service": "mcp-server",
  "method": "POST",
  "endpoint": "/api/tools/invoke",
  "duration_ms": 150,
  "status_code": 200
}
```

---

## Emergency Procedures

### Immediate Response Checklist

**For Critical Issues** (complete service outage):

1. **Assess Impact** (0-2 minutes):
   - [ ] Check service availability: `curl https://mcp.container-use.dev/health`
   - [ ] Check pod status: `kubectl get pods -n mcp-production`
   - [ ] Check recent deployments: `kubectl rollout history deployment/mcp-server-production`

2. **Immediate Actions** (2-5 minutes):
   - [ ] If recent deployment, rollback: `./deploy/scripts/rollback.sh production`
   - [ ] If infrastructure issue, scale up: `kubectl scale deployment --replicas=5`
   - [ ] Alert stakeholders and start incident response

3. **Stabilization** (5-15 minutes):
   - [ ] Monitor rollback/scaling progress
   - [ ] Verify service restoration
   - [ ] Begin root cause analysis

### Quick Fixes

**Restart Unresponsive Pods**:
```bash
kubectl delete pod -n mcp-production -l app=mcp-server
```

**Emergency Scaling**:
```bash
kubectl scale deployment mcp-server-production --replicas=10 -n mcp-production
```

**Enable Maintenance Mode**:
```bash
kubectl patch ingress mcp-server-ingress -n mcp-production --patch '{"metadata":{"annotations":{"nginx.ingress.kubernetes.io/default-backend":"maintenance-service"}}}'
```

---

## Knowledge Base

### Error Code Reference

| Error Code | Description | Common Causes | Solution |
|------------|-------------|---------------|----------|
| MCP-001 | Protocol version mismatch | Client using unsupported version | Update client or enable compatibility |
| MCP-002 | Authentication failed | Invalid credentials | Check API keys and tokens |
| MCP-003 | Tool invocation timeout | Resource constraints or slow tools | Increase timeout or optimize tools |
| MCP-004 | Transport layer error | Network or TLS issues | Check connectivity and certificates |
| MCP-005 | Resource exhaustion | High load or memory leaks | Scale resources or fix memory issues |

### Performance Baselines

| Metric | Acceptable | Warning | Critical |
|--------|------------|---------|----------|
| Response Time | < 200ms | 200-500ms | > 500ms |
| Error Rate | < 0.1% | 0.1-1% | > 1% |
| Memory Usage | < 60% | 60-80% | > 80% |
| CPU Usage | < 50% | 50-70% | > 70% |
| Disk Usage | < 70% | 70-85% | > 85% |

### Useful Resources

- **MCP Protocol Specification**: https://github.com/modelcontextprotocol/specification
- **Kubernetes Troubleshooting**: https://kubernetes.io/docs/tasks/debug-application-cluster/
- **Go Performance Tuning**: https://golang.org/doc/diagnostics.html
- **Prometheus Monitoring**: https://prometheus.io/docs/guides/

---

## Troubleshooting Checklist

### Before You Start

- [ ] Identify the severity level
- [ ] Document the issue symptoms
- [ ] Check for recent changes
- [ ] Verify monitoring alerts
- [ ] Prepare rollback plan if needed

### During Troubleshooting

- [ ] Follow the systematic approach
- [ ] Document all commands and results
- [ ] Keep stakeholders informed
- [ ] Escalate if needed
- [ ] Monitor the impact of changes

### After Resolution

- [ ] Verify full functionality
- [ ] Update documentation
- [ ] Conduct post-mortem if needed
- [ ] Implement preventive measures
- [ ] Update monitoring and alerts

---

**Remember**: When in doubt, rollback first, investigate later. Service availability is more important than perfect root cause analysis during an active incident.