# Container Use Configuration Examples

This document provides practical configuration examples for various deployment scenarios and use cases. Each example includes detailed explanations and customization guidance.

## Table of Contents

1. [Basic Configurations](#basic-configurations)
2. [Development Environment](#development-environment)  
3. [Team Collaboration](#team-collaboration)
4. [Enterprise Deployment](#enterprise-deployment)
5. [High Security Environment](#high-security-environment)
6. [Multi-Tenant Setup](#multi-tenant-setup)
7. [Cloud Provider Configurations](#cloud-provider-configurations)
8. [Custom Integration Examples](#custom-integration-examples)

---

## Basic Configurations

### Minimal Local Setup

Perfect for individual developers getting started:

```yaml
# config/local/minimal.yaml
server:
  name: "Container Use - Local Development"
  port: 8080
  host: "127.0.0.1"

logging:
  level: "info"
  format: "text"
  output: "stdout"

auth:
  enabled: false  # Disable for local development

protocol:
  supported_versions: ["2025-06-18"]
  default_version: "2025-06-18"

monitoring:
  health_check_enabled: true
  metrics_enabled: false
```

**Usage:**
```bash
./mcp-server -config config/local/minimal.yaml
```

### Standard Local Development

Includes basic monitoring and debugging:

```yaml
# config/local/standard.yaml
server:
  name: "Container Use - Standard Local"
  port: 8080
  host: "0.0.0.0"
  debug: true

logging:
  level: "debug"
  format: "json"
  output: "stdout"
  structured: true

auth:
  enabled: true
  api_keys:
    - "dev-key-123456"  # Change this!

protocol:
  supported_versions:
    - "2024-11-05"
    - "2025-03-26" 
    - "2025-06-18"
  default_version: "2025-06-18"
  negotiation_timeout: 30

monitoring:
  metrics_enabled: true
  metrics_port: 9090
  health_check_enabled: true
  
amp:
  enabled: true
  context_gathering: true
  tool_discovery: true
```

---

## Development Environment

### Full-Featured Development Setup

Comprehensive setup for active development:

```yaml
# config/dev/comprehensive.yaml
server:
  name: "Container Use - Development"
  port: 8080
  host: "0.0.0.0"
  debug: true
  max_connections: 100
  read_timeout: 30
  write_timeout: 30

logging:
  level: "debug"
  format: "json"
  output: "stdout"
  file_output: "/tmp/container-use.log"
  structured: true
  include_caller: true

auth:
  enabled: true
  api_keys:
    - key: "dev-admin-$(openssl rand -hex 16)"
      role: "admin"
      description: "Development admin access"
    - key: "dev-user-$(openssl rand -hex 16)"  
      role: "user"
      description: "Development user access"
  jwt_secret: "dev-jwt-secret-change-me"
  token_ttl: "24h"

protocol:
  supported_versions:
    - "2024-11-05"
    - "2025-03-26"
    - "2025-06-18"
  default_version: "2025-06-18"
  negotiation_timeout: 30
  max_message_size: 1048576  # 1MB

monitoring:
  metrics_enabled: true
  metrics_port: 9090
  health_check_enabled: true
  performance_tracking: true
  
amp:
  enabled: true
  context_gathering: true
  tool_discovery: true
  automated_setup: true
  cache_enabled: true
  cache_ttl: "1h"

development:
  hot_reload: true
  profiling_enabled: true
  debug_endpoints: true
  cors_enabled: true
  allowed_origins: ["http://localhost:3000", "http://localhost:8080"]
```

### Development with Docker Compose

Complete development stack:

```yaml
# docker-compose.dev.yml
version: '3.8'

services:
  mcp-server:
    build: .
    ports:
      - "8080:8080"
      - "9090:9090"
    volumes:
      - ./config/dev:/config
      - ./logs:/logs
    environment:
      - CONFIG_FILE=/config/comprehensive.yaml
      - LOG_LEVEL=debug
    command: ["./mcp-server", "-config", "/config/comprehensive.yaml"]

  config-ui:
    build: ./web
    ports:
      - "3000:3000"
    environment:
      - REACT_APP_API_URL=http://localhost:8080
      - NODE_ENV=development
    volumes:
      - ./web/src:/app/src
      - ./web/public:/app/public

  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9091:9090"
    volumes:
      - ./monitoring/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--web.console.libraries=/etc/prometheus/console_libraries'
      - '--web.console.templates=/etc/prometheus/consoles'

volumes:
  prometheus_data:
```

---

## Team Collaboration

### Centralized Team Configuration

Shared configuration for development teams:

```yaml
# config/team/shared.yaml
server:
  name: "Container Use - Team Server"
  port: 8080
  host: "0.0.0.0"

logging:
  level: "info"
  format: "json"
  output: "stdout"
  file_output: "/shared/logs/container-use.log"

auth:
  enabled: true
  api_keys:
    - key: "${TEAM_ADMIN_KEY}"
      role: "admin"
      description: "Team administrator"
    - key: "${TEAM_USER_KEY}"
      role: "user" 
      description: "Team member access"
  oauth2:
    enabled: true
    provider: "github"
    client_id: "${GITHUB_CLIENT_ID}"
    client_secret: "${GITHUB_CLIENT_SECRET}"
    allowed_organizations: ["your-org"]

shared_config:
  enabled: true
  storage_path: "/shared/container-use/configs"
  sync_interval: "5m"
  access_control:
    enabled: true
    default_role: "user"
    admin_roles: ["admin", "team-lead"]
    
team_features:
  environment_sharing: true
  collaborative_debugging: true
  shared_templates: true
  team_analytics: true

monitoring:
  metrics_enabled: true
  team_dashboard: true
  usage_tracking: true
```

### Multi-Project Team Setup

Configuration for teams working on multiple projects:

```yaml
# config/team/multi-project.yaml
server:
  name: "Container Use - Multi-Project Team"
  port: 8080

projects:
  - name: "frontend-app"
    path: "/projects/frontend"
    templates: ["react", "vue", "angular"]
    allowed_users: ["frontend-team", "full-stack-team"]
    
  - name: "backend-api"
    path: "/projects/backend" 
    templates: ["node", "python", "go"]
    allowed_users: ["backend-team", "full-stack-team"]
    
  - name: "mobile-app"
    path: "/projects/mobile"
    templates: ["react-native", "flutter"]
    allowed_users: ["mobile-team", "full-stack-team"]

access_control:
  project_isolation: true
  cross_project_access: 
    enabled: true
    requires_approval: true
    approvers: ["team-lead", "architect"]

resource_limits:
  per_user:
    max_environments: 5
    max_cpu: "2"
    max_memory: "4Gi"
  per_project:
    max_environments: 20
    max_storage: "50Gi"
```

---

## Enterprise Deployment

### Production Enterprise Configuration

Full enterprise setup with all security features:

```yaml
# config/production/enterprise.yaml
server:
  name: "Container Use - Enterprise Production"
  port: 8080
  host: "0.0.0.0"
  tls:
    enabled: true
    cert_file: "/certs/tls.crt"
    key_file: "/certs/tls.key"
    port: 8443
  max_connections: 1000
  read_timeout: 60
  write_timeout: 60

logging:
  level: "warn"
  format: "json"
  output: "stdout"
  file_output: "/var/log/container-use/app.log"
  rotation:
    enabled: true
    max_size: "100MB"
    max_files: 10
    max_age: "30d"

auth:
  enabled: true
  oauth2:
    enabled: true
    provider: "okta"
    client_id: "${OKTA_CLIENT_ID}"
    client_secret: "${OKTA_CLIENT_SECRET}"
    issuer_url: "${OKTA_ISSUER_URL}"
    scopes: ["openid", "profile", "email", "groups"]
  api_keys:
    - key: "${ENTERPRISE_ADMIN_KEY}"
      role: "enterprise-admin"
      description: "Enterprise administrator"
  rbac:
    enabled: true
    policy_file: "/config/rbac-policy.yaml"
  mfa:
    enabled: true
    providers: ["totp", "webauthn"]

security:
  allowlist:
    enabled: true
    config_file: "/config/security-allowlist.yaml"
  network_policies:
    enabled: true
    default_deny: true
    allowed_networks: ["10.0.0.0/8", "172.16.0.0/12"]
  encryption:
    at_rest: true
    in_transit: true
    key_rotation: "90d"

audit:
  enabled: true
  storage_path: "/var/log/container-use/audit"
  retention_days: 2555  # 7 years
  tamper_detection: true
  encryption: true
  backup:
    enabled: true
    schedule: "0 2 * * *"
    retention: "2555d"
    storage: "s3://enterprise-backups/container-use"

monitoring:
  metrics_enabled: true
  metrics_port: 9090
  alerting:
    enabled: true
    webhook_url: "${ALERTING_WEBHOOK_URL}"
  sla_monitoring: true
  compliance_reporting: true

enterprise_features:
  multi_tenancy: true
  advanced_analytics: true
  compliance_reporting: true
  custom_branding: true
  priority_support: true
```

### Enterprise RBAC Policy

Role-based access control configuration:

```yaml
# config/production/rbac-policy.yaml
roles:
  enterprise-admin:
    permissions:
      - "*"
    description: "Full system access"
    
  team-lead:
    permissions:
      - "environments:*"
      - "users:read"
      - "analytics:read"
      - "config:team:*"
    description: "Team leadership access"
    
  developer:
    permissions:
      - "environments:create"
      - "environments:read:own"
      - "environments:update:own"
      - "environments:delete:own"
      - "tools:use"
    description: "Standard developer access"
    
  viewer:
    permissions:
      - "environments:read:team"
      - "analytics:read:team"
    description: "Read-only access"

groups:
  frontend-team:
    roles: ["developer"]
    projects: ["frontend-app"]
    
  backend-team:
    roles: ["developer"] 
    projects: ["backend-api"]
    
  architects:
    roles: ["team-lead"]
    projects: ["*"]
    
  security-team:
    roles: ["enterprise-admin"]
    audit_access: true

policies:
  - name: "project-isolation"
    rule: "users can only access environments in their assigned projects"
    enforcement: "strict"
    
  - name: "resource-limits"
    rule: "enforce per-user resource quotas"
    enforcement: "warn"
    
  - name: "audit-compliance"
    rule: "all privileged actions must be audited"
    enforcement: "strict"
```

---

## High Security Environment

### Government/Defense Configuration

Ultra-secure setup for sensitive environments:

```yaml
# config/secure/government.yaml
server:
  name: "Container Use - Secure Government"
  port: 8443
  host: "127.0.0.1"  # Localhost only
  tls:
    enabled: true
    cert_file: "/secure/certs/gov.crt"
    key_file: "/secure/certs/gov.key"
    min_version: "1.3"
    cipher_suites: ["TLS_AES_256_GCM_SHA384"]
  
security:
  fips_mode: true
  crypto_module: "fips-140-2-level-3"
  
  allowlist:
    enabled: true
    default_action: "deny"
    strict_mode: true
    
  network_isolation:
    enabled: true
    allowed_networks: ["127.0.0.1/32"]
    vpn_required: true
    
  data_classification:
    enabled: true
    default_level: "secret"
    encryption_required: true
    
  access_controls:
    multi_factor_required: true
    biometric_required: true
    session_timeout: "15m"
    concurrent_sessions: 1

auth:
  enabled: true
  cac_required: true  # Common Access Card
  pki:
    enabled: true
    ca_cert: "/secure/ca/government-ca.crt"
    crl_check: true
  
  clearance_levels:
    - "confidential"
    - "secret" 
    - "top-secret"
  
audit:
  enabled: true
  level: "verbose"
  storage_path: "/secure/audit"
  encryption: "aes-256-gcm"
  integrity_checking: true
  tamper_detection: true
  immutable_storage: true
  
logging:
  level: "info"
  sensitive_data_masking: true
  security_events_only: true
  
monitoring:
  intrusion_detection: true
  anomaly_detection: true
  threat_intelligence: true
  
compliance:
  frameworks: ["FISMA", "NIST-800-53", "DoD-8500"]
  reporting_enabled: true
  continuous_monitoring: true
```

---

## Multi-Tenant Setup

### SaaS Platform Configuration

Configuration for multi-tenant SaaS deployment:

```yaml
# config/saas/multi-tenant.yaml  
server:
  name: "Container Use - SaaS Platform"
  port: 8080
  multi_tenant: true

tenants:
  isolation_mode: "namespace"  # namespace, database, or hybrid
  
  default_limits:
    environments: 10
    storage: "5GB"
    cpu: "2"
    memory: "4GB"
    concurrent_sessions: 5
    
  billing_integration:
    enabled: true
    provider: "stripe"
    usage_tracking: true
    metering: ["environments", "compute_hours", "storage_gb"]

database:
  multi_tenant: true
  schema_per_tenant: true
  connection_pooling: true
  
  primary:
    host: "${DB_HOST}"
    database: "container_use"
    username: "${DB_USER}"
    password: "${DB_PASSWORD}"
    ssl_mode: "require"
    
  read_replicas:
    - host: "${DB_REPLICA_1}"
    - host: "${DB_REPLICA_2}"

auth:
  per_tenant_config: true
  
  tenant_a:
    oauth2:
      provider: "google"
      client_id: "${TENANT_A_GOOGLE_CLIENT_ID}"
      
  tenant_b:
    oauth2:
      provider: "microsoft"
      client_id: "${TENANT_B_MS_CLIENT_ID}"

monitoring:
  per_tenant_metrics: true
  billing_metrics: true
  usage_analytics: true
  
  dashboards:
    - name: "tenant-overview"
      type: "admin"
    - name: "tenant-usage" 
      type: "tenant-admin"
    - name: "billing-summary"
      type: "billing"
```

### Tenant-Specific Override Example

```yaml
# config/saas/tenants/enterprise-client.yaml
tenant_id: "enterprise-client-123"
  
overrides:
  limits:
    environments: 100
    storage: "500GB"
    cpu: "20"
    memory: "64GB"
    
  features:
    advanced_analytics: true
    custom_branding: true
    dedicated_support: true
    sla_guarantee: "99.9%"
    
  security:
    enhanced_audit: true
    custom_compliance: ["SOX", "PCI-DSS"]
    dedicated_encryption_keys: true
    
  integrations:
    custom_sso:
      enabled: true
      provider: "custom-saml"
      endpoint: "https://enterprise-client.com/saml"
      
    webhook_notifications:
      enabled: true
      endpoints:
        - "https://enterprise-client.com/webhooks/container-use"
```

---

## Cloud Provider Configurations

### AWS Deployment

```yaml
# config/aws/production.yaml
server:
  name: "Container Use - AWS Production"
  
aws:
  region: "us-west-2"
  
  ecs:
    cluster: "container-use-production"
    service: "container-use-mcp-server"
    desired_count: 3
    
  load_balancer:
    type: "application"
    health_check_path: "/health"
    
  storage:
    audit_logs: "s3://company-audit-logs/container-use/"
    configurations: "s3://company-configs/container-use/"
    
  monitoring:
    cloudwatch:
      enabled: true
      log_group: "/aws/ecs/container-use"
      
    xray:
      enabled: true
      tracing_config: "Active"

secrets:
  aws_secrets_manager:
    enabled: true
    region: "us-west-2"
    secrets:
      - name: "container-use/api-keys"
        keys: ["admin_key", "user_key"]
      - name: "container-use/oauth2" 
        keys: ["client_id", "client_secret"]
```

### Google Cloud Platform

```yaml
# config/gcp/production.yaml  
server:
  name: "Container Use - GCP Production"
  
gcp:
  project_id: "company-container-use"
  region: "us-central1"
  
  gke:
    cluster: "container-use-cluster"
    namespace: "container-use"
    
  storage:
    audit_logs: "gs://company-audit-logs/container-use/"
    configurations: "gs://company-configs/container-use/"
    
  monitoring:
    stackdriver:
      enabled: true
      project_id: "company-monitoring"
      
secrets:
  secret_manager:
    enabled: true
    project_id: "company-container-use"
    secrets:
      - name: "container-use-api-keys"
      - name: "container-use-oauth2-config"
```

### Azure Configuration

```yaml
# config/azure/production.yaml
server:
  name: "Container Use - Azure Production"
  
azure:
  subscription_id: "${AZURE_SUBSCRIPTION_ID}"
  resource_group: "container-use-rg"
  region: "eastus"
  
  aks:
    cluster: "container-use-aks"
    namespace: "container-use"
    
  storage:
    account: "companycontaineruse"
    audit_container: "audit-logs"
    config_container: "configurations"
    
  monitoring:
    application_insights:
      enabled: true
      connection_string: "${APP_INSIGHTS_CONNECTION_STRING}"
      
secrets:
  key_vault:
    enabled: true
    vault_name: "container-use-kv"
    secrets:
      - name: "api-keys"
      - name: "oauth2-config"
```

---

## Custom Integration Examples

### CI/CD Pipeline Integration

```yaml
# config/cicd/jenkins.yaml
server:
  name: "Container Use - CI/CD Integration"
  
cicd:
  jenkins:
    enabled: true
    webhook_url: "${JENKINS_WEBHOOK_URL}"
    auth_token: "${JENKINS_AUTH_TOKEN}"
    
  github_actions:
    enabled: true
    webhook_secret: "${GITHUB_WEBHOOK_SECRET}"
    
  gitlab_ci:
    enabled: true
    project_token: "${GITLAB_PROJECT_TOKEN}"

automation:
  environment_lifecycle:
    auto_create_on_pr: true
    auto_destroy_on_merge: true
    cleanup_schedule: "0 2 * * *"
    
  testing:
    run_tests_on_create: true
    test_suites: ["unit", "integration", "security"]
    
  notifications:
    slack:
      webhook_url: "${SLACK_WEBHOOK_URL}"
      channels: ["#development", "#devops"]
```

### Custom Tool Integration

```yaml
# config/custom/extended-tools.yaml
custom_tools:
  database_tools:
    enabled: true
    supported_dbs: ["postgresql", "mysql", "mongodb"]
    connection_pooling: true
    
  monitoring_tools:
    enabled: true
    integrations: ["datadog", "newrelic", "splunk"]
    
  security_scanners:
    enabled: true
    tools: ["snyk", "sonarqube", "checkmarx"]
    auto_scan: true
    
  ai_assistants:
    enabled: true
    providers: ["openai", "anthropic", "cohere"]
    context_sharing: true

plugins:
  directory: "/opt/container-use/plugins"
  auto_discovery: true
  
  custom_plugins:
    - name: "company-deployment-plugin"
      path: "/opt/plugins/deployment.so"
      config: "/opt/plugins/deployment.yaml"
      
    - name: "security-compliance-plugin" 
      path: "/opt/plugins/compliance.so"
      config: "/opt/plugins/compliance.yaml"
```

---

## Environment Variables Reference

All configuration examples support environment variable substitution:

```bash
# Required for all setups
export CONTAINER_USE_CONFIG_PATH="/path/to/config"
export CONTAINER_USE_LOG_LEVEL="info"

# Authentication
export API_ADMIN_KEY="your-admin-key"
export API_USER_KEY="your-user-key"
export JWT_SECRET="your-jwt-secret"

# OAuth2 (if enabled)
export OAUTH2_CLIENT_ID="your-client-id"
export OAUTH2_CLIENT_SECRET="your-client-secret"

# Database (for persistent storage)
export DB_HOST="database-host"
export DB_USER="database-user"
export DB_PASSWORD="database-password"

# Monitoring (if enabled)
export METRICS_ENABLED="true"
export ALERTING_WEBHOOK_URL="your-alerting-webhook"

# Cloud provider specific
export AWS_REGION="us-west-2"
export GCP_PROJECT_ID="your-project"
export AZURE_SUBSCRIPTION_ID="your-subscription"
```

---

## Configuration Validation

Before using any configuration, validate it:

```bash
# Validate syntax
./mcp-server -config config/your-config.yaml -validate

# Test configuration
./mcp-server -config config/your-config.yaml -test

# Dry run with full validation
./mcp-server -config config/your-config.yaml -dry-run
```

Each configuration example can be customized based on your specific requirements. Start with a basic configuration and gradually add features as needed.