package mcpserver

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// AuditKeyManager handles secure key management for audit logging
type AuditKeyManager struct {
	keyStorePath    string
	keySource       string
	encryptionKeyID string
	signingKeyID    string
}

// AuditKeyConfig holds configuration for key management
type AuditKeyConfig struct {
	Source          string `json:"source"`            // "env", "file", "vault", "aws_kms"
	StorePath       string `json:"store_path"`        // Path for file-based key storage
	EncryptionKeyID string `json:"encryption_key_id"` // Key ID for external systems
	SigningKeyID    string `json:"signing_key_id"`    // Signing key ID for external systems
}

// NewAuditKeyManager creates a new audit key manager
func NewAuditKeyManager() (*AuditKeyManager, error) {
	config := loadKeyConfig()

	keyManager := &AuditKeyManager{
		keyStorePath:    config.StorePath,
		keySource:       config.Source,
		encryptionKeyID: config.EncryptionKeyID,
		signingKeyID:    config.SigningKeyID,
	}

	// Ensure key store directory exists for file-based storage
	if config.Source == "file" {
		if err := os.MkdirAll(config.StorePath, 0700); err != nil {
			return nil, fmt.Errorf("failed to create key store directory: %w", err)
		}
	}

	return keyManager, nil
}

// LoadKeys loads encryption and signing keys from the configured source
func (akm *AuditKeyManager) LoadKeys() ([]byte, []byte, error) {
	switch akm.keySource {
	case "env":
		return akm.loadKeysFromEnv()
	case "file":
		return akm.loadOrGenerateKeysFromFile()
	case "vault":
		return akm.loadKeysFromVault()
	case "aws_kms":
		return akm.loadKeysFromAWSKMS()
	default:
		// Fallback to secure file-based storage with key generation if needed
		return akm.loadOrGenerateKeysFromFile()
	}
}

// loadKeysFromEnv loads keys from environment variables
func (akm *AuditKeyManager) loadKeysFromEnv() ([]byte, []byte, error) {
	encryptionKeyHex := os.Getenv("AUDIT_ENCRYPTION_KEY")
	signingKeyHex := os.Getenv("AUDIT_SIGNING_KEY")

	if encryptionKeyHex == "" || signingKeyHex == "" {
		return nil, nil, fmt.Errorf("audit encryption keys not found in environment variables (AUDIT_ENCRYPTION_KEY, AUDIT_SIGNING_KEY)")
	}

	encryptionKey, err := hex.DecodeString(encryptionKeyHex)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid encryption key format: %w", err)
	}

	signingKey, err := hex.DecodeString(signingKeyHex)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid signing key format: %w", err)
	}

	if len(encryptionKey) != 32 {
		return nil, nil, fmt.Errorf("encryption key must be 32 bytes (64 hex characters), got %d bytes", len(encryptionKey))
	}

	if len(signingKey) != 32 {
		return nil, nil, fmt.Errorf("signing key must be 32 bytes (64 hex characters), got %d bytes", len(signingKey))
	}

	return encryptionKey, signingKey, nil
}

// loadKeysFromFile loads keys from secure file storage
func (akm *AuditKeyManager) loadKeysFromFile() ([]byte, []byte, error) {
	encryptionKeyPath := filepath.Join(akm.keyStorePath, "encryption.key")
	signingKeyPath := filepath.Join(akm.keyStorePath, "signing.key")

	encryptionKeyData, err := os.ReadFile(encryptionKeyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read encryption key file: %w", err)
	}

	signingKeyData, err := os.ReadFile(signingKeyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read signing key file: %w", err)
	}

	encryptionKey, err := hex.DecodeString(string(encryptionKeyData))
	if err != nil {
		return nil, nil, fmt.Errorf("invalid encryption key format in file: %w", err)
	}

	signingKey, err := hex.DecodeString(string(signingKeyData))
	if err != nil {
		return nil, nil, fmt.Errorf("invalid signing key format in file: %w", err)
	}

	if len(encryptionKey) != 32 {
		return nil, nil, fmt.Errorf("encryption key must be 32 bytes, got %d bytes", len(encryptionKey))
	}

	if len(signingKey) != 32 {
		return nil, nil, fmt.Errorf("signing key must be 32 bytes, got %d bytes", len(signingKey))
	}

	return encryptionKey, signingKey, nil
}

// loadOrGenerateKeysFromFile loads keys from file, generating them if they don't exist
func (akm *AuditKeyManager) loadOrGenerateKeysFromFile() ([]byte, []byte, error) {
	encryptionKeyPath := filepath.Join(akm.keyStorePath, "encryption.key")
	signingKeyPath := filepath.Join(akm.keyStorePath, "signing.key")

	// Check if keys already exist
	if _, err := os.Stat(encryptionKeyPath); err == nil {
		if _, err := os.Stat(signingKeyPath); err == nil {
			// Keys exist, load them
			return akm.loadKeysFromFile()
		}
	}

	// Keys don't exist, generate them
	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)

	if _, err := rand.Read(encryptionKey); err != nil {
		return nil, nil, fmt.Errorf("failed to generate encryption key: %w", err)
	}

	if _, err := rand.Read(signingKey); err != nil {
		return nil, nil, fmt.Errorf("failed to generate signing key: %w", err)
	}

	// Save keys to files with restricted permissions
	encryptionKeyHex := hex.EncodeToString(encryptionKey)
	signingKeyHex := hex.EncodeToString(signingKey)

	if err := os.WriteFile(encryptionKeyPath, []byte(encryptionKeyHex), 0600); err != nil {
		return nil, nil, fmt.Errorf("failed to save encryption key: %w", err)
	}

	if err := os.WriteFile(signingKeyPath, []byte(signingKeyHex), 0600); err != nil {
		return nil, nil, fmt.Errorf("failed to save signing key: %w", err)
	}

	return encryptionKey, signingKey, nil
}

// loadKeysFromVault loads keys from HashiCorp Vault
func (akm *AuditKeyManager) loadKeysFromVault() ([]byte, []byte, error) {
	// TODO: Implement HashiCorp Vault integration
	// This would use the Vault client to retrieve keys from a secure vault
	return nil, nil, fmt.Errorf("HashiCorp Vault integration not yet implemented")
}

// loadKeysFromAWSKMS loads keys from AWS KMS
func (akm *AuditKeyManager) loadKeysFromAWSKMS() ([]byte, []byte, error) {
	// TODO: Implement AWS KMS integration
	// This would use AWS KMS to generate/retrieve data encryption keys
	return nil, nil, fmt.Errorf("AWS KMS integration not yet implemented")
}

// GenerateKeys generates new encryption and signing keys
func (akm *AuditKeyManager) GenerateKeys() ([]byte, []byte, error) {
	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)

	if _, err := rand.Read(encryptionKey); err != nil {
		return nil, nil, fmt.Errorf("failed to generate encryption key: %w", err)
	}

	if _, err := rand.Read(signingKey); err != nil {
		return nil, nil, fmt.Errorf("failed to generate signing key: %w", err)
	}

	return encryptionKey, signingKey, nil
}

// RotateKeys rotates the encryption and signing keys
func (akm *AuditKeyManager) RotateKeys() error {
	newEncryptionKey, newSigningKey, err := akm.GenerateKeys()
	if err != nil {
		return fmt.Errorf("failed to generate new keys: %w", err)
	}

	// Save old keys as backup before rotation
	if err := akm.backupCurrentKeys(); err != nil {
		return fmt.Errorf("failed to backup current keys: %w", err)
	}

	// Save new keys
	if err := akm.saveKeys(newEncryptionKey, newSigningKey); err != nil {
		return fmt.Errorf("failed to save new keys: %w", err)
	}

	return nil
}

// backupCurrentKeys creates a backup of current keys before rotation
func (akm *AuditKeyManager) backupCurrentKeys() error {
	if akm.keySource != "file" {
		return nil // Only backup file-based keys
	}

	timestamp := fmt.Sprintf("%d", os.Getpid()) // Use process ID for uniqueness
	encryptionKeyPath := filepath.Join(akm.keyStorePath, "encryption.key")
	signingKeyPath := filepath.Join(akm.keyStorePath, "signing.key")

	backupEncryptionPath := filepath.Join(akm.keyStorePath, fmt.Sprintf("encryption.key.backup.%s", timestamp))
	backupSigningPath := filepath.Join(akm.keyStorePath, fmt.Sprintf("signing.key.backup.%s", timestamp))

	// Copy current keys to backup
	if _, err := os.Stat(encryptionKeyPath); err == nil {
		encryptionData, err := os.ReadFile(encryptionKeyPath)
		if err != nil {
			return fmt.Errorf("failed to read encryption key for backup: %w", err)
		}
		if err := os.WriteFile(backupEncryptionPath, encryptionData, 0600); err != nil {
			return fmt.Errorf("failed to create encryption key backup: %w", err)
		}
	}

	if _, err := os.Stat(signingKeyPath); err == nil {
		signingData, err := os.ReadFile(signingKeyPath)
		if err != nil {
			return fmt.Errorf("failed to read signing key for backup: %w", err)
		}
		if err := os.WriteFile(backupSigningPath, signingData, 0600); err != nil {
			return fmt.Errorf("failed to create signing key backup: %w", err)
		}
	}

	return nil
}

// saveKeys saves keys to the configured storage
func (akm *AuditKeyManager) saveKeys(encryptionKey, signingKey []byte) error {
	switch akm.keySource {
	case "file":
		return akm.saveKeysToFile(encryptionKey, signingKey)
	default:
		return fmt.Errorf("key rotation not supported for source: %s", akm.keySource)
	}
}

// saveKeysToFile saves keys to file storage
func (akm *AuditKeyManager) saveKeysToFile(encryptionKey, signingKey []byte) error {
	encryptionKeyPath := filepath.Join(akm.keyStorePath, "encryption.key")
	signingKeyPath := filepath.Join(akm.keyStorePath, "signing.key")

	encryptionKeyHex := hex.EncodeToString(encryptionKey)
	signingKeyHex := hex.EncodeToString(signingKey)

	if err := os.WriteFile(encryptionKeyPath, []byte(encryptionKeyHex), 0600); err != nil {
		return fmt.Errorf("failed to save encryption key: %w", err)
	}

	if err := os.WriteFile(signingKeyPath, []byte(signingKeyHex), 0600); err != nil {
		return fmt.Errorf("failed to save signing key: %w", err)
	}

	return nil
}

// loadKeyConfig loads key management configuration
func loadKeyConfig() AuditKeyConfig {
	config := AuditKeyConfig{
		Source:          "file", // Default to secure file storage
		StorePath:       "./.audit_keys",
		EncryptionKeyID: "audit-encryption-key",
		SigningKeyID:    "audit-signing-key",
	}

	// Override with environment variables if present
	if source := os.Getenv("AUDIT_KEY_SOURCE"); source != "" {
		config.Source = source
	}

	if storePath := os.Getenv("AUDIT_KEY_STORE_PATH"); storePath != "" {
		config.StorePath = storePath
	}

	if encKeyID := os.Getenv("AUDIT_ENCRYPTION_KEY_ID"); encKeyID != "" {
		config.EncryptionKeyID = encKeyID
	}

	if sigKeyID := os.Getenv("AUDIT_SIGNING_KEY_ID"); sigKeyID != "" {
		config.SigningKeyID = sigKeyID
	}

	return config
}

// GetKeyInfo returns information about the current key configuration
func (akm *AuditKeyManager) GetKeyInfo() map[string]interface{} {
	return map[string]interface{}{
		"source":            akm.keySource,
		"store_path":        akm.keyStorePath,
		"encryption_key_id": akm.encryptionKeyID,
		"signing_key_id":    akm.signingKeyID,
	}
}
