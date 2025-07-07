package mcpserver

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestNewAuditKeyManager(t *testing.T) {
	// Create temporary directory for test
	tempDir := t.TempDir()

	// Set environment for file-based storage
	os.Setenv("AUDIT_KEY_SOURCE", "file")
	os.Setenv("AUDIT_KEY_STORE_PATH", tempDir)
	defer func() {
		os.Unsetenv("AUDIT_KEY_SOURCE")
		os.Unsetenv("AUDIT_KEY_STORE_PATH")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	if keyManager.keySource != "file" {
		t.Errorf("Expected key source 'file', got '%s'", keyManager.keySource)
	}

	if keyManager.keyStorePath != tempDir {
		t.Errorf("Expected store path '%s', got '%s'", tempDir, keyManager.keyStorePath)
	}
}

func TestLoadKeysFromEnv(t *testing.T) {
	// Generate test keys
	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	for i := range encryptionKey {
		encryptionKey[i] = byte(i)
		signingKey[i] = byte(i + 32)
	}

	encryptionKeyHex := hex.EncodeToString(encryptionKey)
	signingKeyHex := hex.EncodeToString(signingKey)

	// Set environment variables
	os.Setenv("AUDIT_ENCRYPTION_KEY", encryptionKeyHex)
	os.Setenv("AUDIT_SIGNING_KEY", signingKeyHex)
	os.Setenv("AUDIT_KEY_SOURCE", "env")
	defer func() {
		os.Unsetenv("AUDIT_ENCRYPTION_KEY")
		os.Unsetenv("AUDIT_SIGNING_KEY")
		os.Unsetenv("AUDIT_KEY_SOURCE")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	loadedEncKey, loadedSigKey, err := keyManager.LoadKeys()
	if err != nil {
		t.Fatalf("Failed to load keys from environment: %v", err)
	}

	if len(loadedEncKey) != 32 {
		t.Errorf("Expected encryption key length 32, got %d", len(loadedEncKey))
	}

	if len(loadedSigKey) != 32 {
		t.Errorf("Expected signing key length 32, got %d", len(loadedSigKey))
	}

	// Verify keys match what we set
	for i := range encryptionKey {
		if loadedEncKey[i] != encryptionKey[i] {
			t.Errorf("Encryption key mismatch at position %d", i)
			break
		}
	}

	for i := range signingKey {
		if loadedSigKey[i] != signingKey[i] {
			t.Errorf("Signing key mismatch at position %d", i)
			break
		}
	}
}

func TestLoadKeysFromEnvInvalidFormat(t *testing.T) {
	// Set invalid key format
	os.Setenv("AUDIT_ENCRYPTION_KEY", "invalid_hex")
	os.Setenv("AUDIT_SIGNING_KEY", "also_invalid_hex")
	os.Setenv("AUDIT_KEY_SOURCE", "env")
	defer func() {
		os.Unsetenv("AUDIT_ENCRYPTION_KEY")
		os.Unsetenv("AUDIT_SIGNING_KEY")
		os.Unsetenv("AUDIT_KEY_SOURCE")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	_, _, err = keyManager.LoadKeys()
	if err == nil {
		t.Error("Expected error for invalid key format, got none")
	}
}

func TestLoadKeysFromEnvWrongLength(t *testing.T) {
	// Set keys with wrong length (16 bytes instead of 32)
	shortKey := make([]byte, 16)
	shortKeyHex := hex.EncodeToString(shortKey)

	os.Setenv("AUDIT_ENCRYPTION_KEY", shortKeyHex)
	os.Setenv("AUDIT_SIGNING_KEY", shortKeyHex)
	os.Setenv("AUDIT_KEY_SOURCE", "env")
	defer func() {
		os.Unsetenv("AUDIT_ENCRYPTION_KEY")
		os.Unsetenv("AUDIT_SIGNING_KEY")
		os.Unsetenv("AUDIT_KEY_SOURCE")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	_, _, err = keyManager.LoadKeys()
	if err == nil {
		t.Error("Expected error for wrong key length, got none")
	}
}

func TestLoadOrGenerateKeysFromFile(t *testing.T) {
	tempDir := t.TempDir()

	os.Setenv("AUDIT_KEY_SOURCE", "file")
	os.Setenv("AUDIT_KEY_STORE_PATH", tempDir)
	defer func() {
		os.Unsetenv("AUDIT_KEY_SOURCE")
		os.Unsetenv("AUDIT_KEY_STORE_PATH")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	// First load should generate keys
	encKey1, sigKey1, err := keyManager.LoadKeys()
	if err != nil {
		t.Fatalf("Failed to load/generate keys: %v", err)
	}

	if len(encKey1) != 32 {
		t.Errorf("Expected encryption key length 32, got %d", len(encKey1))
	}

	if len(sigKey1) != 32 {
		t.Errorf("Expected signing key length 32, got %d", len(sigKey1))
	}

	// Verify key files were created
	encKeyPath := filepath.Join(tempDir, "encryption.key")
	sigKeyPath := filepath.Join(tempDir, "signing.key")

	if _, err := os.Stat(encKeyPath); os.IsNotExist(err) {
		t.Error("Encryption key file was not created")
	}

	if _, err := os.Stat(sigKeyPath); os.IsNotExist(err) {
		t.Error("Signing key file was not created")
	}

	// Second load should use existing keys
	encKey2, sigKey2, err := keyManager.LoadKeys()
	if err != nil {
		t.Fatalf("Failed to load existing keys: %v", err)
	}

	// Keys should be identical
	for i := range encKey1 {
		if encKey1[i] != encKey2[i] {
			t.Error("Encryption keys don't match between loads")
			break
		}
	}

	for i := range sigKey1 {
		if sigKey1[i] != sigKey2[i] {
			t.Error("Signing keys don't match between loads")
			break
		}
	}
}

func TestLoadKeysFromFile(t *testing.T) {
	tempDir := t.TempDir()

	// Create test keys
	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	for i := range encryptionKey {
		encryptionKey[i] = byte(i)
		signingKey[i] = byte(i + 64)
	}

	// Write keys to files
	encKeyPath := filepath.Join(tempDir, "encryption.key")
	sigKeyPath := filepath.Join(tempDir, "signing.key")

	encKeyHex := hex.EncodeToString(encryptionKey)
	sigKeyHex := hex.EncodeToString(signingKey)

	if err := os.WriteFile(encKeyPath, []byte(encKeyHex), 0600); err != nil {
		t.Fatalf("Failed to write encryption key file: %v", err)
	}

	if err := os.WriteFile(sigKeyPath, []byte(sigKeyHex), 0600); err != nil {
		t.Fatalf("Failed to write signing key file: %v", err)
	}

	// Set up key manager for file-based loading
	os.Setenv("AUDIT_KEY_SOURCE", "file")
	os.Setenv("AUDIT_KEY_STORE_PATH", tempDir)
	defer func() {
		os.Unsetenv("AUDIT_KEY_SOURCE")
		os.Unsetenv("AUDIT_KEY_STORE_PATH")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	// Load keys from files
	loadedEncKey, loadedSigKey, err := keyManager.LoadKeys()
	if err != nil {
		t.Fatalf("Failed to load keys from files: %v", err)
	}

	// Verify keys match
	for i := range encryptionKey {
		if loadedEncKey[i] != encryptionKey[i] {
			t.Error("Encryption key mismatch")
			break
		}
	}

	for i := range signingKey {
		if loadedSigKey[i] != signingKey[i] {
			t.Error("Signing key mismatch")
			break
		}
	}
}

func TestRotateKeys(t *testing.T) {
	tempDir := t.TempDir()

	os.Setenv("AUDIT_KEY_SOURCE", "file")
	os.Setenv("AUDIT_KEY_STORE_PATH", tempDir)
	defer func() {
		os.Unsetenv("AUDIT_KEY_SOURCE")
		os.Unsetenv("AUDIT_KEY_STORE_PATH")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	// Load initial keys (this will generate them)
	encKey1, sigKey1, err := keyManager.LoadKeys()
	if err != nil {
		t.Fatalf("Failed to load initial keys: %v", err)
	}

	// Rotate keys
	if err := keyManager.RotateKeys(); err != nil {
		t.Fatalf("Failed to rotate keys: %v", err)
	}

	// Load new keys
	encKey2, sigKey2, err := keyManager.LoadKeys()
	if err != nil {
		t.Fatalf("Failed to load rotated keys: %v", err)
	}

	// Keys should be different
	keysMatch := true
	for i := range encKey1 {
		if encKey1[i] != encKey2[i] {
			keysMatch = false
			break
		}
	}

	if keysMatch {
		t.Error("Encryption keys should be different after rotation")
	}

	keysMatch = true
	for i := range sigKey1 {
		if sigKey1[i] != sigKey2[i] {
			keysMatch = false
			break
		}
	}

	if keysMatch {
		t.Error("Signing keys should be different after rotation")
	}

	// Verify backup files were created
	backupFiles, err := filepath.Glob(filepath.Join(tempDir, "*.backup.*"))
	if err != nil {
		t.Fatalf("Failed to check for backup files: %v", err)
	}

	if len(backupFiles) < 2 {
		t.Errorf("Expected at least 2 backup files, found %d", len(backupFiles))
	}
}

func TestGenerateKeys(t *testing.T) {
	keyManager := &AuditKeyManager{}

	encKey1, sigKey1, err := keyManager.GenerateKeys()
	if err != nil {
		t.Fatalf("Failed to generate keys: %v", err)
	}

	if len(encKey1) != 32 {
		t.Errorf("Expected encryption key length 32, got %d", len(encKey1))
	}

	if len(sigKey1) != 32 {
		t.Errorf("Expected signing key length 32, got %d", len(sigKey1))
	}

	// Generate second set of keys to ensure they're different
	encKey2, sigKey2, err := keyManager.GenerateKeys()
	if err != nil {
		t.Fatalf("Failed to generate second set of keys: %v", err)
	}

	// Keys should be different
	keysMatch := true
	for i := range encKey1 {
		if encKey1[i] != encKey2[i] {
			keysMatch = false
			break
		}
	}

	if keysMatch {
		t.Error("Generated encryption keys should be different")
	}

	keysMatch = true
	for i := range sigKey1 {
		if sigKey1[i] != sigKey2[i] {
			keysMatch = false
			break
		}
	}

	if keysMatch {
		t.Error("Generated signing keys should be different")
	}
}

func TestGetKeyInfo(t *testing.T) {
	tempDir := t.TempDir()

	os.Setenv("AUDIT_KEY_SOURCE", "file")
	os.Setenv("AUDIT_KEY_STORE_PATH", tempDir)
	os.Setenv("AUDIT_ENCRYPTION_KEY_ID", "test-enc-key")
	os.Setenv("AUDIT_SIGNING_KEY_ID", "test-sig-key")
	defer func() {
		os.Unsetenv("AUDIT_KEY_SOURCE")
		os.Unsetenv("AUDIT_KEY_STORE_PATH")
		os.Unsetenv("AUDIT_ENCRYPTION_KEY_ID")
		os.Unsetenv("AUDIT_SIGNING_KEY_ID")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	info := keyManager.GetKeyInfo()

	if info["source"] != "file" {
		t.Errorf("Expected source 'file', got '%v'", info["source"])
	}

	if info["store_path"] != tempDir {
		t.Errorf("Expected store_path '%s', got '%v'", tempDir, info["store_path"])
	}

	if info["encryption_key_id"] != "test-enc-key" {
		t.Errorf("Expected encryption_key_id 'test-enc-key', got '%v'", info["encryption_key_id"])
	}

	if info["signing_key_id"] != "test-sig-key" {
		t.Errorf("Expected signing_key_id 'test-sig-key', got '%v'", info["signing_key_id"])
	}
}

func TestUnsupportedKeySources(t *testing.T) {
	tempDir := t.TempDir()

	// Test Vault source
	os.Setenv("AUDIT_KEY_SOURCE", "vault")
	os.Setenv("AUDIT_KEY_STORE_PATH", tempDir)
	defer func() {
		os.Unsetenv("AUDIT_KEY_SOURCE")
		os.Unsetenv("AUDIT_KEY_STORE_PATH")
	}()

	keyManager, err := NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	_, _, err = keyManager.LoadKeys()
	if err == nil {
		t.Error("Expected error for Vault source, got none")
	}

	// Test AWS KMS source
	os.Setenv("AUDIT_KEY_SOURCE", "aws_kms")

	keyManager, err = NewAuditKeyManager()
	if err != nil {
		t.Fatalf("Failed to create key manager: %v", err)
	}

	_, _, err = keyManager.LoadKeys()
	if err == nil {
		t.Error("Expected error for AWS KMS source, got none")
	}
}

// Test integration with SecureAuditStorage
func TestKeyManagerIntegration(t *testing.T) {
	tempDir := t.TempDir()

	os.Setenv("AUDIT_KEY_SOURCE", "file")
	os.Setenv("AUDIT_KEY_STORE_PATH", tempDir)
	defer func() {
		os.Unsetenv("AUDIT_KEY_SOURCE")
		os.Unsetenv("AUDIT_KEY_STORE_PATH")
	}()

	// Test that InitializeSecureAuditStorage works with key manager
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage with key manager: %v", err)
	}

	storage := GetSecureAuditStorage()
	if storage == nil {
		t.Fatal("Expected secure audit storage to be initialized")
	}

	// Verify that keys are persistent across restarts
	err = InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to reinitialize secure audit storage: %v", err)
	}

	storage2 := GetSecureAuditStorage()
	if storage2 == nil {
		t.Fatal("Expected secure audit storage to be reinitialized")
	}
}
