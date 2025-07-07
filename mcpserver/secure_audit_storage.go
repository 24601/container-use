package mcpserver

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// SecureAuditStorage provides secure storage for audit logs with encryption and tamper detection
type SecureAuditStorage struct {
	mu               sync.RWMutex
	storagePath      string
	encryptionKey    []byte
	signingKey       []byte
	accessControl    *AuditAccessControl
	structuredLogger *StructuredLogger
}

// AuditAccessControl manages access permissions for audit log operations
type AuditAccessControl struct {
	mu                sync.RWMutex
	authorizedUsers   map[string]*AuditUserPermissions
	authorizedRoles   map[string]*AuditRolePermissions
	complianceLogging bool
	auditLogRetention time.Duration
}

// AuditUserPermissions defines what audit operations a user can perform
type AuditUserPermissions struct {
	UserID     string     `json:"user_id"`
	CanRead    bool       `json:"can_read"`
	CanExport  bool       `json:"can_export"`
	CanAnalyze bool       `json:"can_analyze"`
	GrantedBy  string     `json:"granted_by"`
	GrantedAt  time.Time  `json:"granted_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// AuditRolePermissions defines audit permissions for roles
type AuditRolePermissions struct {
	RoleID         string   `json:"role_id"`
	CanRead        bool     `json:"can_read"`
	CanExport      bool     `json:"can_export"`
	CanAnalyze     bool     `json:"can_analyze"`
	AllowedActions []string `json:"allowed_actions"`
}

// SecureAuditEntry represents an audit log entry with security metadata
type SecureAuditEntry struct {
	ID             string                 `json:"id"`
	Timestamp      time.Time              `json:"timestamp"`
	EventType      AuditEventType         `json:"event_type"`
	EncryptedData  string                 `json:"encrypted_data"`
	Signature      string                 `json:"signature"`
	Metadata       map[string]interface{} `json:"metadata"`
	StorageVersion string                 `json:"storage_version"`
	HashChain      string                 `json:"hash_chain,omitempty"`
}

// AuditLogFile represents a secure audit log file with integrity verification
type AuditLogFile struct {
	Version    string                 `json:"version"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
	EntryCount int                    `json:"entry_count"`
	FileHash   string                 `json:"file_hash"`
	Entries    []SecureAuditEntry     `json:"entries"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// NewSecureAuditStorage creates a new secure audit storage instance
func NewSecureAuditStorage(storagePath string, encryptionKey, signingKey []byte) (*SecureAuditStorage, error) {
	if len(encryptionKey) != 32 {
		return nil, fmt.Errorf("encryption key must be 32 bytes for AES-256")
	}
	if len(signingKey) != 32 {
		return nil, fmt.Errorf("signing key must be 32 bytes")
	}

	// Ensure storage directory exists
	if err := os.MkdirAll(storagePath, 0700); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	accessControl := &AuditAccessControl{
		authorizedUsers:   make(map[string]*AuditUserPermissions),
		authorizedRoles:   make(map[string]*AuditRolePermissions),
		complianceLogging: true,
		auditLogRetention: 7 * 365 * 24 * time.Hour, // 7 years default retention
	}

	// Initialize default admin role with full permissions
	accessControl.authorizedRoles["admin"] = &AuditRolePermissions{
		RoleID:         "admin",
		CanRead:        true,
		CanExport:      true,
		CanAnalyze:     true,
		AllowedActions: []string{"read", "export", "analyze", "manage_access"},
	}

	// Initialize auditor role with read and export permissions
	accessControl.authorizedRoles["auditor"] = &AuditRolePermissions{
		RoleID:         "auditor",
		CanRead:        true,
		CanExport:      true,
		CanAnalyze:     true,
		AllowedActions: []string{"read", "export", "analyze"},
	}

	return &SecureAuditStorage{
		storagePath:      storagePath,
		encryptionKey:    encryptionKey,
		signingKey:       signingKey,
		accessControl:    accessControl,
		structuredLogger: GetStructuredLogger(),
	}, nil
}

// StoreAuditEvent securely stores an audit event with encryption and integrity protection
func (sas *SecureAuditStorage) StoreAuditEvent(ctx context.Context, event interface{}) error {
	sas.mu.Lock()
	defer sas.mu.Unlock()

	// Generate unique ID for the entry
	entryID := generateAuditEntryID()

	// Serialize the event
	eventData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal audit event: %w", err)
	}

	// Encrypt the event data
	encryptedData, err := sas.encryptData(eventData)
	if err != nil {
		return fmt.Errorf("failed to encrypt audit event: %w", err)
	}

	// Create signature for integrity verification
	signature := sas.signData(eventData)

	// Create secure audit entry
	secureEntry := SecureAuditEntry{
		ID:             entryID,
		Timestamp:      time.Now().UTC(),
		EventType:      sas.extractEventType(event),
		EncryptedData:  encryptedData,
		Signature:      signature,
		StorageVersion: "1.0.0",
		Metadata: map[string]interface{}{
			"encrypted_at": time.Now().UTC(),
			"key_version":  "1",
		},
	}

	// Store the entry
	if err := sas.appendToLogFile(ctx, secureEntry); err != nil {
		return fmt.Errorf("failed to store audit entry: %w", err)
	}

	// Log the storage operation itself for compliance
	if sas.accessControl.complianceLogging {
		sas.structuredLogger.LogAudit(ctx, "audit_log_stored", map[string]interface{}{
			"entry_id":   entryID,
			"event_type": secureEntry.EventType,
			"timestamp":  secureEntry.Timestamp,
			"encrypted":  true,
			"signed":     true,
		})
	}

	return nil
}

// RetrieveAuditEvents retrieves and decrypts audit events with access control
func (sas *SecureAuditStorage) RetrieveAuditEvents(ctx context.Context, userCtx *AuthContext, filter AuditFilter) ([]interface{}, error) {
	// Check access permissions
	if !sas.checkReadPermission(userCtx) {
		sas.logAccessDenied(ctx, userCtx.Principal, "retrieve_audit_events")
		return nil, fmt.Errorf("access denied: insufficient permissions to read audit logs")
	}

	sas.mu.RLock()
	defer sas.mu.RUnlock()

	logFile, err := sas.loadLogFile()
	if err != nil {
		return nil, fmt.Errorf("failed to load audit log file: %w", err)
	}

	var events []interface{}
	for _, entry := range logFile.Entries {
		// Apply filters
		if !sas.matchesFilter(entry, filter) {
			continue
		}

		// Decrypt and verify the entry
		event, err := sas.decryptAndVerifyEntry(entry)
		if err != nil {
			sas.structuredLogger.LogError(ctx, "audit_entry_verification_failed", err, map[string]interface{}{
				"entry_id":  entry.ID,
				"timestamp": entry.Timestamp,
			})
			continue // Skip corrupted entries but continue processing
		}

		events = append(events, event)
	}

	// Log the retrieval operation for compliance
	sas.structuredLogger.LogAudit(ctx, "audit_logs_retrieved", map[string]interface{}{
		"user_id":           userCtx.Principal,
		"retrieved_count":   len(events),
		"filter_applied":    filter,
		"access_granted_at": time.Now().UTC(),
	})

	return events, nil
}

// GrantAuditAccess grants audit log access permissions to a user
func (sas *SecureAuditStorage) GrantAuditAccess(ctx context.Context, adminCtx *AuthContext, userID string, permissions *AuditUserPermissions) error {
	if !sas.checkManageAccessPermission(adminCtx) {
		sas.logAccessDenied(ctx, adminCtx.Principal, "grant_audit_access")
		return fmt.Errorf("access denied: insufficient permissions to manage audit access")
	}

	sas.accessControl.mu.Lock()
	defer sas.accessControl.mu.Unlock()

	permissions.UserID = userID
	permissions.GrantedBy = adminCtx.Principal
	permissions.GrantedAt = time.Now().UTC()

	sas.accessControl.authorizedUsers[userID] = permissions

	// Log the access grant for compliance
	sas.structuredLogger.LogAudit(ctx, "audit_access_granted", map[string]interface{}{
		"granted_to":  userID,
		"granted_by":  adminCtx.Principal,
		"permissions": permissions,
		"granted_at":  permissions.GrantedAt,
	})

	return nil
}

// RevokeAuditAccess revokes audit log access permissions from a user
func (sas *SecureAuditStorage) RevokeAuditAccess(ctx context.Context, adminCtx *AuthContext, userID string) error {
	if !sas.checkManageAccessPermission(adminCtx) {
		sas.logAccessDenied(ctx, adminCtx.Principal, "revoke_audit_access")
		return fmt.Errorf("access denied: insufficient permissions to manage audit access")
	}

	sas.accessControl.mu.Lock()
	defer sas.accessControl.mu.Unlock()

	delete(sas.accessControl.authorizedUsers, userID)

	// Log the access revocation for compliance
	sas.structuredLogger.LogAudit(ctx, "audit_access_revoked", map[string]interface{}{
		"revoked_from": userID,
		"revoked_by":   adminCtx.Principal,
		"revoked_at":   time.Now().UTC(),
	})

	return nil
}

// VerifyLogIntegrity verifies the integrity of stored audit logs
func (sas *SecureAuditStorage) VerifyLogIntegrity(ctx context.Context, userCtx *AuthContext) (*AuditIntegrityReport, error) {
	if !sas.checkAnalyzePermission(userCtx) {
		sas.logAccessDenied(ctx, userCtx.Principal, "verify_log_integrity")
		return nil, fmt.Errorf("access denied: insufficient permissions to analyze audit logs")
	}

	sas.mu.RLock()
	defer sas.mu.RUnlock()

	logFile, err := sas.loadLogFile()
	if err != nil {
		return nil, fmt.Errorf("failed to load audit log file: %w", err)
	}

	report := &AuditIntegrityReport{
		VerifiedAt:   time.Now().UTC(),
		TotalEntries: len(logFile.Entries),
		VerifiedBy:   userCtx.Principal,
		Issues:       []string{},
	}

	for _, entry := range logFile.Entries {
		if _, err := sas.decryptAndVerifyEntry(entry); err != nil {
			report.CorruptedEntries++
			report.Issues = append(report.Issues, fmt.Sprintf("Entry %s failed verification: %v", entry.ID, err))
		} else {
			report.ValidEntries++
		}
	}

	report.IntegrityValid = (report.CorruptedEntries == 0)

	// Log the integrity check for compliance
	sas.structuredLogger.LogAudit(ctx, "audit_integrity_verified", map[string]interface{}{
		"verified_by":       userCtx.Principal,
		"total_entries":     report.TotalEntries,
		"valid_entries":     report.ValidEntries,
		"corrupted_entries": report.CorruptedEntries,
		"integrity_valid":   report.IntegrityValid,
	})

	return report, nil
}

// Helper methods

func (sas *SecureAuditStorage) encryptData(data []byte) (string, error) {
	block, err := aes.NewCipher(sas.encryptionKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (sas *SecureAuditStorage) decryptData(encryptedData string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encryptedData)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(sas.encryptionKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

func (sas *SecureAuditStorage) signData(data []byte) string {
	h := hmac.New(sha256.New, sas.signingKey)
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func (sas *SecureAuditStorage) verifySignature(data []byte, signature string) bool {
	expectedSignature := sas.signData(data)
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

func (sas *SecureAuditStorage) checkReadPermission(userCtx *AuthContext) bool {
	sas.accessControl.mu.RLock()
	defer sas.accessControl.mu.RUnlock()

	// Check user-specific permissions
	if userPerms, exists := sas.accessControl.authorizedUsers[userCtx.Principal]; exists {
		if userPerms.ExpiresAt != nil && time.Now().After(*userPerms.ExpiresAt) {
			return false // Permission expired
		}
		return userPerms.CanRead
	}

	// Check role-based permissions
	if rolePerms, exists := sas.accessControl.authorizedRoles[userCtx.Role]; exists {
		return rolePerms.CanRead
	}

	return false
}

func (sas *SecureAuditStorage) checkManageAccessPermission(userCtx *AuthContext) bool {
	sas.accessControl.mu.RLock()
	defer sas.accessControl.mu.RUnlock()

	// Only admin role can manage access by default
	if rolePerms, exists := sas.accessControl.authorizedRoles[userCtx.Role]; exists {
		for _, action := range rolePerms.AllowedActions {
			if action == "manage_access" {
				return true
			}
		}
	}

	return false
}

func (sas *SecureAuditStorage) checkAnalyzePermission(userCtx *AuthContext) bool {
	sas.accessControl.mu.RLock()
	defer sas.accessControl.mu.RUnlock()

	// Check user-specific permissions
	if userPerms, exists := sas.accessControl.authorizedUsers[userCtx.Principal]; exists {
		if userPerms.ExpiresAt != nil && time.Now().After(*userPerms.ExpiresAt) {
			return false // Permission expired
		}
		return userPerms.CanAnalyze
	}

	// Check role-based permissions
	if rolePerms, exists := sas.accessControl.authorizedRoles[userCtx.Role]; exists {
		return rolePerms.CanAnalyze
	}

	return false
}

func (sas *SecureAuditStorage) extractEventType(event interface{}) AuditEventType {
	if eventMap, ok := event.(map[string]interface{}); ok {
		if eventType, ok := eventMap["event_type"].(string); ok {
			return AuditEventType(eventType)
		}
	}

	// Try to extract from struct using reflection
	eventJSON, _ := json.Marshal(event)
	var eventMap map[string]interface{}
	json.Unmarshal(eventJSON, &eventMap)
	if eventType, ok := eventMap["event_type"].(string); ok {
		return AuditEventType(eventType)
	}

	return "unknown"
}

func (sas *SecureAuditStorage) decryptAndVerifyEntry(entry SecureAuditEntry) (interface{}, error) {
	// Decrypt the data
	decryptedData, err := sas.decryptData(entry.EncryptedData)
	if err != nil {
		return nil, fmt.Errorf("decryption failed: %w", err)
	}

	// Verify signature
	if !sas.verifySignature(decryptedData, entry.Signature) {
		return nil, fmt.Errorf("signature verification failed")
	}

	// Parse the decrypted data
	var event interface{}
	if err := json.Unmarshal(decryptedData, &event); err != nil {
		return nil, fmt.Errorf("failed to unmarshal decrypted data: %w", err)
	}

	return event, nil
}

func (sas *SecureAuditStorage) appendToLogFile(ctx context.Context, entry SecureAuditEntry) error {
	logFilePath := filepath.Join(sas.storagePath, "secure_audit.log")

	var logFile *AuditLogFile
	if _, err := os.Stat(logFilePath); os.IsNotExist(err) {
		// Create new log file
		logFile = &AuditLogFile{
			Version:   "1.0.0",
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			Entries:   []SecureAuditEntry{},
			Metadata:  map[string]interface{}{},
		}
	} else {
		// Load existing log file
		var err error
		logFile, err = sas.loadLogFile()
		if err != nil {
			return err
		}
	}

	// Add the new entry
	logFile.Entries = append(logFile.Entries, entry)
	logFile.EntryCount = len(logFile.Entries)
	logFile.UpdatedAt = time.Now().UTC()

	// Save the updated log file
	return sas.saveLogFile(logFile)
}

func (sas *SecureAuditStorage) loadLogFile() (*AuditLogFile, error) {
	logFilePath := filepath.Join(sas.storagePath, "secure_audit.log")

	data, err := os.ReadFile(logFilePath)
	if err != nil {
		return nil, err
	}

	var logFile AuditLogFile
	if err := json.Unmarshal(data, &logFile); err != nil {
		return nil, err
	}

	return &logFile, nil
}

func (sas *SecureAuditStorage) saveLogFile(logFile *AuditLogFile) error {
	logFilePath := filepath.Join(sas.storagePath, "secure_audit.log")

	// Calculate file hash for integrity
	logFileData, err := json.Marshal(logFile)
	if err != nil {
		return err
	}

	hash := sha256.Sum256(logFileData)
	logFile.FileHash = hex.EncodeToString(hash[:])

	// Re-serialize with hash
	logFileData, err = json.Marshal(logFile)
	if err != nil {
		return err
	}

	// Write with restricted permissions (owner read/write only)
	return os.WriteFile(logFilePath, logFileData, 0600)
}

func (sas *SecureAuditStorage) matchesFilter(entry SecureAuditEntry, filter AuditFilter) bool {
	// Implement filtering logic based on AuditFilter
	if filter.EventType != "" && entry.EventType != AuditEventType(filter.EventType) {
		return false
	}

	if !filter.StartTime.IsZero() && entry.Timestamp.Before(filter.StartTime) {
		return false
	}

	if !filter.EndTime.IsZero() && entry.Timestamp.After(filter.EndTime) {
		return false
	}

	return true
}

func (sas *SecureAuditStorage) logAccessDenied(ctx context.Context, principal, operation string) {
	sas.structuredLogger.LogWarning(ctx, "audit_access_denied", map[string]interface{}{
		"principal": principal,
		"operation": operation,
		"timestamp": time.Now().UTC(),
		"reason":    "insufficient_permissions",
	})
}

// Support structures

type AuditFilter struct {
	EventType string
	StartTime time.Time
	EndTime   time.Time
	UserID    string
}

type AuditIntegrityReport struct {
	VerifiedAt       time.Time `json:"verified_at"`
	VerifiedBy       string    `json:"verified_by"`
	TotalEntries     int       `json:"total_entries"`
	ValidEntries     int       `json:"valid_entries"`
	CorruptedEntries int       `json:"corrupted_entries"`
	IntegrityValid   bool      `json:"integrity_valid"`
	Issues           []string  `json:"issues"`
}

// generateAuditEntryID generates a unique ID for an audit entry
func generateAuditEntryID() string {
	timestamp := time.Now().UnixNano()
	randomBytes := make([]byte, 8)
	rand.Read(randomBytes)
	return fmt.Sprintf("audit_%d_%x", timestamp, randomBytes)
}

// Global secure audit storage instance
var globalSecureAuditStorage *SecureAuditStorage

// InitializeSecureAuditStorage initializes the global secure audit storage with proper keys
func InitializeSecureAuditStorage(storagePath string) error {
	// Generate secure keys for encryption and signing
	// In production, these should be loaded from a secure key management system
	encryptionKey := make([]byte, 32) // AES-256 requires 32 bytes
	signingKey := make([]byte, 32)    // HMAC-SHA256 key

	// Generate random keys - in production, use proper key management
	if _, err := rand.Read(encryptionKey); err != nil {
		return fmt.Errorf("failed to generate encryption key: %w", err)
	}
	if _, err := rand.Read(signingKey); err != nil {
		return fmt.Errorf("failed to generate signing key: %w", err)
	}

	// Initialize secure audit storage
	var err error
	globalSecureAuditStorage, err = NewSecureAuditStorage(storagePath, encryptionKey, signingKey)
	if err != nil {
		return fmt.Errorf("failed to initialize secure audit storage: %w", err)
	}

	return nil
}

// GetSecureAuditStorage returns the global secure audit storage instance
func GetSecureAuditStorage() *SecureAuditStorage {
	return globalSecureAuditStorage
}

// IntegrateSecureAuditStorage integrates secure storage with the existing audit logger
func IntegrateSecureAuditStorage() error {
	// Set default storage path
	storagePath := os.Getenv("AUDIT_STORAGE_PATH")
	if storagePath == "" {
		storagePath = "./.audit_logs"
	}

	// Initialize secure audit storage
	if err := InitializeSecureAuditStorage(storagePath); err != nil {
		return fmt.Errorf("failed to integrate secure audit storage: %w", err)
	}

	return nil
}
