# Audit Key Management System

## Overview

The Audit Key Management System provides secure, production-ready key management for audit log encryption and signing. It supports multiple key sources and implements security best practices for enterprise environments.

## Key Features

- **Multiple Key Sources**: Environment variables, secure file storage, HashiCorp Vault, AWS KMS
- **Persistent Keys**: Keys persist across server restarts, ensuring audit logs remain readable
- **Key Rotation**: Built-in key rotation with backup and recovery capabilities
- **Security**: AES-256 encryption keys and HMAC-SHA256 signing keys
- **Production Ready**: Designed for enterprise security standards and compliance requirements

## Configuration

### Environment Variables

Configure the key management system using these environment variables:

```bash
# Key source: "env", "file", "vault", "aws_kms" (default: "file")
AUDIT_KEY_SOURCE=file

# Storage path for file-based keys (default: "./.audit_keys")
AUDIT_KEY_STORE_PATH=/secure/path/to/keys

# Key IDs for external key management systems
AUDIT_ENCRYPTION_KEY_ID=audit-encryption-key
AUDIT_SIGNING_KEY_ID=audit-signing-key

# For environment-based keys (64 hex characters each)
AUDIT_ENCRYPTION_KEY=<64-character-hex-string>
AUDIT_SIGNING_KEY=<64-character-hex-string>
```

## Key Sources

### 1. Environment Variables (`env`)

Load keys directly from environment variables. Suitable for containerized environments.

**Configuration:**
```bash
AUDIT_KEY_SOURCE=env
AUDIT_ENCRYPTION_KEY=<64-hex-chars>
AUDIT_SIGNING_KEY=<64-hex-chars>
```

**Pros:**
- Simple configuration
- Good for containers and CI/CD
- No file system dependencies

**Cons:**
- Keys visible in process environment
- Requires secure environment variable management

### 2. Secure File Storage (`file`) [Default]

Store keys in encrypted files with restricted permissions. Keys are automatically generated if they don't exist.

**Configuration:**
```bash
AUDIT_KEY_SOURCE=file
AUDIT_KEY_STORE_PATH=/secure/path/to/keys
```

**Features:**
- Automatic key generation on first run
- Persistent keys across restarts
- File permissions set to 0600 (owner read/write only)
- Backup support for key rotation

**File Structure:**
```
/secure/path/to/keys/
├── encryption.key        # Encryption key (64 hex chars)
├── signing.key          # Signing key (64 hex chars)
├── encryption.key.backup.* # Backup files (after rotation)
└── signing.key.backup.*   # Backup files (after rotation)
```

### 3. HashiCorp Vault (`vault`)

*[Planned - Not yet implemented]*

Integration with HashiCorp Vault for enterprise key management.

### 4. AWS KMS (`aws_kms`)

*[Planned - Not yet implemented]*

Integration with AWS Key Management Service for cloud-native key management.

## Usage

### Basic Usage

The key management system is automatically initialized when the audit logging system starts:

```go
// Initialize audit storage with secure key management
err := InitializeSecureAuditStorage("/path/to/audit/storage")
if err != nil {
    log.Fatal("Failed to initialize audit storage:", err)
}
```

### Key Rotation

Rotate keys for enhanced security:

```go
keyManager, err := NewAuditKeyManager()
if err != nil {
    log.Fatal("Failed to create key manager:", err)
}

// Rotate keys (creates backups of old keys)
err = keyManager.RotateKeys()
if err != nil {
    log.Fatal("Failed to rotate keys:", err)
}
```

### Key Information

Get information about the current key configuration:

```go
keyManager, err := NewAuditKeyManager()
if err != nil {
    log.Fatal("Failed to create key manager:", err)
}

info := keyManager.GetKeyInfo()
fmt.Printf("Key Source: %s\n", info["source"])
fmt.Printf("Store Path: %s\n", info["store_path"])
```

## Security Considerations

### Key Generation

- **Encryption Keys**: 256-bit (32-byte) AES keys generated using crypto/rand
- **Signing Keys**: 256-bit (32-byte) HMAC-SHA256 keys generated using crypto/rand
- **Randomness**: Uses cryptographically secure random number generation

### File Security

- **Permissions**: Key files created with 0600 permissions (owner read/write only)
- **Directory**: Key storage directory created with 0700 permissions
- **Encoding**: Keys stored as hexadecimal strings for safe text handling

### Key Rotation

- **Backup**: Old keys automatically backed up before rotation
- **Atomic**: Key rotation is atomic - either all keys rotate or none do
- **Recovery**: Backup keys available for emergency recovery

## Production Deployment

### Recommended Configuration

For production environments, use file-based storage with a secure, encrypted file system:

```bash
# Production configuration
AUDIT_KEY_SOURCE=file
AUDIT_KEY_STORE_PATH=/etc/audit-keys

# Ensure secure directory permissions
sudo mkdir -p /etc/audit-keys
sudo chmod 0700 /etc/audit-keys
sudo chown audit-service:audit-service /etc/audit-keys
```

### Docker Deployment

For containerized deployments:

```dockerfile
# Create secure directory in container
RUN mkdir -p /app/audit-keys && chmod 0700 /app/audit-keys

# Set environment variables
ENV AUDIT_KEY_SOURCE=file
ENV AUDIT_KEY_STORE_PATH=/app/audit-keys

# Mount external volume for key persistence
VOLUME ["/app/audit-keys"]
```

### Kubernetes Deployment

Use Kubernetes secrets or persistent volumes:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: audit-keys
type: Opaque
data:
  encryption-key: <base64-encoded-key>
  signing-key: <base64-encoded-key>
---
apiVersion: apps/v1
kind: Deployment
spec:
  template:
    spec:
      containers:
      - name: mcp-server
        env:
        - name: AUDIT_KEY_SOURCE
          value: "env"
        - name: AUDIT_ENCRYPTION_KEY
          valueFrom:
            secretKeyRef:
              name: audit-keys
              key: encryption-key
        - name: AUDIT_SIGNING_KEY
          valueFrom:
            secretKeyRef:
              name: audit-keys
              key: signing-key
```

## Monitoring and Alerting

### Key Metrics

Monitor these key management metrics:

- Key rotation frequency
- Key load success/failure rates  
- Key source availability
- File permission violations

### Log Events

The system logs these key management events:

```json
{
  "event": "audit_key_loaded",
  "source": "file",
  "key_id": "audit-encryption-key",
  "timestamp": "2025-07-07T12:00:00Z"
}

{
  "event": "audit_key_rotated", 
  "source": "file",
  "backup_created": true,
  "timestamp": "2025-07-07T12:00:00Z"
}

{
  "event": "audit_key_load_failed",
  "source": "file", 
  "error": "permission denied",
  "timestamp": "2025-07-07T12:00:00Z"
}
```

## Troubleshooting

### Common Issues

**1. Permission Denied**
```
Error: failed to read encryption key file: permission denied
```
Solution: Check file permissions and ownership of key files and directory.

**2. Invalid Key Format**
```
Error: invalid encryption key format: encoding/hex: invalid byte
```
Solution: Verify key files contain valid hexadecimal strings (64 characters each).

**3. Key Length Mismatch**
```
Error: encryption key must be 32 bytes, got 16 bytes
```
Solution: Ensure keys are exactly 32 bytes (64 hex characters).

**4. Missing Environment Variables**
```
Error: audit encryption keys not found in environment variables
```
Solution: Set AUDIT_ENCRYPTION_KEY and AUDIT_SIGNING_KEY environment variables.

### Recovery Procedures

**Key Corruption Recovery:**
1. Stop the service
2. Restore from backup files (*.backup.*)
3. Verify key integrity
4. Restart the service

**Lost Keys Recovery:**
1. If using file storage, check for backup files
2. For environment variables, check your secure configuration management
3. If keys are completely lost, you may need to regenerate (existing audit logs will be unreadable)

## Testing

Run the comprehensive test suite:

```bash
cd mcpserver
go test -v -run TestAuditKeyManager
```

Test coverage includes:
- Key generation and loading
- All key sources (env, file)
- Key rotation and backup
- Error handling and edge cases
- Integration with audit storage system

## Compliance

This key management system is designed to meet:

- **SOC 2 Type II**: Secure key storage and rotation
- **ISO 27001**: Information security management
- **NIST Cybersecurity Framework**: Key management best practices
- **GDPR**: Secure processing of audit data
- **HIPAA**: Technical safeguards for audit logs

## Future Enhancements

Planned features:
- HashiCorp Vault integration
- AWS KMS integration
- Azure Key Vault integration
- Hardware Security Module (HSM) support
- Automated key rotation scheduling
- Key performance monitoring dashboard