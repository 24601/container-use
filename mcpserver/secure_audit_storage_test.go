package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSecureAuditStorageInitialization(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "secure_audit_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Test successful initialization
	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)

	// Fill with test data
	for i := range encryptionKey {
		encryptionKey[i] = byte(i)
	}
	for i := range signingKey {
		signingKey[i] = byte(i + 32)
	}

	storage, err := NewSecureAuditStorage(tempDir, encryptionKey, signingKey)
	if err != nil {
		t.Fatalf("Failed to create secure audit storage: %v", err)
	}

	if storage == nil {
		t.Fatal("Storage instance is nil")
	}

	// Verify directory was created
	if _, err := os.Stat(tempDir); os.IsNotExist(err) {
		t.Error("Storage directory was not created")
	}

	// Test invalid key lengths
	shortKey := make([]byte, 16)
	_, err = NewSecureAuditStorage(tempDir, shortKey, signingKey)
	if err == nil {
		t.Error("Expected error for short encryption key")
	}

	_, err = NewSecureAuditStorage(tempDir, encryptionKey, shortKey)
	if err == nil {
		t.Error("Expected error for short signing key")
	}
}

func TestSecureAuditEventStorage(t *testing.T) {
	// Setup
	tempDir, err := os.MkdirTemp("", "secure_audit_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	for i := range encryptionKey {
		encryptionKey[i] = byte(i)
	}
	for i := range signingKey {
		signingKey[i] = byte(i + 32)
	}

	storage, err := NewSecureAuditStorage(tempDir, encryptionKey, signingKey)
	if err != nil {
		t.Fatalf("Failed to create secure audit storage: %v", err)
	}

	ctx := context.Background()

	// Test storing different types of audit events
	testEvents := []interface{}{
		UserLoginAuditEvent{
			EventType:  AuditEventUserLogin,
			Timestamp:  time.Now().UTC(),
			RequestID:  "test-request-1",
			Outcome:    AuditOutcomeSuccess,
			Severity:   AuditSeverityLow,
			Principal:  "test-user",
			AuthMethod: "api_key",
			SourceIP:   "192.168.1.100",
		},
		AccessRightsModificationAuditEvent{
			EventType:        AuditEventAccessRightsModification,
			Timestamp:        time.Now().UTC(),
			RequestID:        "test-request-2",
			Outcome:          AuditOutcomeSuccess,
			Severity:         AuditSeverityHigh,
			AdminPrincipal:   "admin-user",
			TargetPrincipal:  "target-user",
			ModificationType: "role_change",
			PreviousRole:     "user",
			NewRole:          "admin",
		},
	}

	// Store events
	for i, event := range testEvents {
		if err := storage.StoreAuditEvent(ctx, event); err != nil {
			t.Errorf("Failed to store event %d: %v", i, err)
		}
	}

	// Verify log file was created
	logFilePath := filepath.Join(tempDir, "secure_audit.log")
	if _, err := os.Stat(logFilePath); os.IsNotExist(err) {
		t.Error("Log file was not created")
	}

	// Verify file permissions (should be 0600)
	info, err := os.Stat(logFilePath)
	if err != nil {
		t.Fatalf("Failed to stat log file: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("Expected file permissions 0600, got %o", info.Mode().Perm())
	}

	// Load and verify log file structure
	logFile, err := storage.loadLogFile()
	if err != nil {
		t.Fatalf("Failed to load log file: %v", err)
	}

	if len(logFile.Entries) != len(testEvents) {
		t.Errorf("Expected %d entries, got %d", len(testEvents), len(logFile.Entries))
	}

	// Verify each entry has required fields
	for i, entry := range logFile.Entries {
		if entry.ID == "" {
			t.Errorf("Entry %d missing ID", i)
		}
		if entry.EncryptedData == "" {
			t.Errorf("Entry %d missing encrypted data", i)
		}
		if entry.Signature == "" {
			t.Errorf("Entry %d missing signature", i)
		}
		if entry.StorageVersion == "" {
			t.Errorf("Entry %d missing storage version", i)
		}
	}
}

func TestEncryptionAndDecryption(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "secure_audit_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	for i := range encryptionKey {
		encryptionKey[i] = byte(i)
	}
	for i := range signingKey {
		signingKey[i] = byte(i + 32)
	}

	storage, err := NewSecureAuditStorage(tempDir, encryptionKey, signingKey)
	if err != nil {
		t.Fatalf("Failed to create secure audit storage: %v", err)
	}

	// Test data
	testData := []byte(`{"test": "data", "number": 42, "array": [1, 2, 3]}`)

	// Test encryption
	encrypted, err := storage.encryptData(testData)
	if err != nil {
		t.Fatalf("Failed to encrypt data: %v", err)
	}

	if encrypted == "" {
		t.Error("Encrypted data is empty")
	}

	// Test decryption
	decrypted, err := storage.decryptData(encrypted)
	if err != nil {
		t.Fatalf("Failed to decrypt data: %v", err)
	}

	if string(decrypted) != string(testData) {
		t.Errorf("Decrypted data doesn't match original. Expected: %s, Got: %s", testData, decrypted)
	}

	// Test signature verification
	signature := storage.signData(testData)
	if signature == "" {
		t.Error("Signature is empty")
	}

	if !storage.verifySignature(testData, signature) {
		t.Error("Signature verification failed")
	}

	// Test signature verification with tampered data
	tamperedData := []byte(`{"test": "tampered", "number": 42, "array": [1, 2, 3]}`)
	if storage.verifySignature(tamperedData, signature) {
		t.Error("Signature verification should have failed for tampered data")
	}
}

func TestAccessControl(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "secure_audit_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	for i := range encryptionKey {
		encryptionKey[i] = byte(i)
	}
	for i := range signingKey {
		signingKey[i] = byte(i + 32)
	}

	storage, err := NewSecureAuditStorage(tempDir, encryptionKey, signingKey)
	if err != nil {
		t.Fatalf("Failed to create secure audit storage: %v", err)
	}

	ctx := context.Background()

	// Test users with different roles
	adminUser := &AuthContext{
		Principal:    "admin-user",
		Role:         "admin",
		Capabilities: []string{"system:admin"},
	}

	auditorUser := &AuthContext{
		Principal:    "auditor-user",
		Role:         "auditor",
		Capabilities: []string{},
	}

	regularUser := &AuthContext{
		Principal:    "regular-user",
		Role:         "user",
		Capabilities: []string{},
	}

	// Test admin permissions
	if !storage.checkReadPermission(adminUser) {
		t.Error("Admin should have read permission")
	}
	if !storage.checkManageAccessPermission(adminUser) {
		t.Error("Admin should have manage access permission")
	}
	if !storage.checkAnalyzePermission(adminUser) {
		t.Error("Admin should have analyze permission")
	}

	// Test auditor permissions
	if !storage.checkReadPermission(auditorUser) {
		t.Error("Auditor should have read permission")
	}
	if storage.checkManageAccessPermission(auditorUser) {
		t.Error("Auditor should not have manage access permission")
	}
	if !storage.checkAnalyzePermission(auditorUser) {
		t.Error("Auditor should have analyze permission")
	}

	// Test regular user permissions (should be denied)
	if storage.checkReadPermission(regularUser) {
		t.Error("Regular user should not have read permission")
	}
	if storage.checkManageAccessPermission(regularUser) {
		t.Error("Regular user should not have manage access permission")
	}
	if storage.checkAnalyzePermission(regularUser) {
		t.Error("Regular user should not have analyze permission")
	}

	// Test grant and revoke access
	userPermissions := &AuditUserPermissions{
		CanRead:    true,
		CanExport:  false,
		CanAnalyze: true,
	}

	err = storage.GrantAuditAccess(ctx, adminUser, "test-user", userPermissions)
	if err != nil {
		t.Errorf("Failed to grant audit access: %v", err)
	}

	// Test that granted user now has permissions
	testUser := &AuthContext{
		Principal: "test-user",
		Role:      "user",
	}

	if !storage.checkReadPermission(testUser) {
		t.Error("User should have read permission after grant")
	}

	if !storage.checkAnalyzePermission(testUser) {
		t.Error("User should have analyze permission after grant")
	}

	// Test revoke access
	err = storage.RevokeAuditAccess(ctx, adminUser, "test-user")
	if err != nil {
		t.Errorf("Failed to revoke audit access: %v", err)
	}

	// Test that revoked user no longer has permissions
	if storage.checkReadPermission(testUser) {
		t.Error("User should not have read permission after revoke")
	}

	// Test unauthorized grant attempt
	err = storage.GrantAuditAccess(ctx, regularUser, "another-user", userPermissions)
	if err == nil {
		t.Error("Regular user should not be able to grant access")
	}
}

func TestAuditEventRetrieval(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "secure_audit_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	for i := range encryptionKey {
		encryptionKey[i] = byte(i)
	}
	for i := range signingKey {
		signingKey[i] = byte(i + 32)
	}

	storage, err := NewSecureAuditStorage(tempDir, encryptionKey, signingKey)
	if err != nil {
		t.Fatalf("Failed to create secure audit storage: %v", err)
	}

	ctx := context.Background()

	// Store test events
	events := []interface{}{
		UserLoginAuditEvent{
			EventType: AuditEventUserLogin,
			Timestamp: time.Now().UTC(),
			RequestID: "test-1",
			Outcome:   AuditOutcomeSuccess,
			Principal: "user1",
		},
		UserLoginAuditEvent{
			EventType: AuditEventUserLogin,
			Timestamp: time.Now().UTC().Add(-1 * time.Hour),
			RequestID: "test-2",
			Outcome:   AuditOutcomeFailure,
			Principal: "user2",
		},
		AccessRightsModificationAuditEvent{
			EventType:       AuditEventAccessRightsModification,
			Timestamp:       time.Now().UTC().Add(-2 * time.Hour),
			RequestID:       "test-3",
			Outcome:         AuditOutcomeSuccess,
			AdminPrincipal:  "admin",
			TargetPrincipal: "user1",
		},
	}

	for _, event := range events {
		if err := storage.StoreAuditEvent(ctx, event); err != nil {
			t.Errorf("Failed to store event: %v", err)
		}
	}

	// Test retrieval with admin permissions
	adminUser := &AuthContext{
		Principal: "admin",
		Role:      "admin",
	}

	// Test retrieving all events
	filter := AuditFilter{}
	retrievedEvents, err := storage.RetrieveAuditEvents(ctx, adminUser, filter)
	if err != nil {
		t.Fatalf("Failed to retrieve events: %v", err)
	}

	if len(retrievedEvents) != len(events) {
		t.Errorf("Expected %d events, got %d", len(events), len(retrievedEvents))
	}

	// Test filtering by event type
	filter = AuditFilter{EventType: string(AuditEventUserLogin)}
	loginEvents, err := storage.RetrieveAuditEvents(ctx, adminUser, filter)
	if err != nil {
		t.Fatalf("Failed to retrieve login events: %v", err)
	}

	expectedLoginEvents := 2
	if len(loginEvents) != expectedLoginEvents {
		t.Errorf("Expected %d login events, got %d", expectedLoginEvents, len(loginEvents))
	}

	// Test time-based filtering - look for events from last few seconds only
	now := time.Now().UTC()
	filter = AuditFilter{
		StartTime: now.Add(-5 * time.Second),
		EndTime:   now.Add(5 * time.Second),
	}
	recentEvents, err := storage.RetrieveAuditEvents(ctx, adminUser, filter)
	if err != nil {
		t.Fatalf("Failed to retrieve recent events: %v", err)
	}

	// All events should be recent since they were just created
	if len(recentEvents) != len(events) {
		t.Errorf("Expected %d recent events, got %d", len(events), len(recentEvents))
	}

	// Test unauthorized access
	regularUser := &AuthContext{
		Principal: "regular-user",
		Role:      "user",
	}

	_, err = storage.RetrieveAuditEvents(ctx, regularUser, AuditFilter{})
	if err == nil {
		t.Error("Regular user should not be able to retrieve events")
	}
}

func TestLogIntegrityVerification(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "secure_audit_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	for i := range encryptionKey {
		encryptionKey[i] = byte(i)
	}
	for i := range signingKey {
		signingKey[i] = byte(i + 32)
	}

	storage, err := NewSecureAuditStorage(tempDir, encryptionKey, signingKey)
	if err != nil {
		t.Fatalf("Failed to create secure audit storage: %v", err)
	}

	ctx := context.Background()

	// Store some test events
	event := UserLoginAuditEvent{
		EventType: AuditEventUserLogin,
		Timestamp: time.Now().UTC(),
		RequestID: "integrity-test",
		Outcome:   AuditOutcomeSuccess,
		Principal: "test-user",
	}

	if err := storage.StoreAuditEvent(ctx, event); err != nil {
		t.Fatalf("Failed to store event: %v", err)
	}

	adminUser := &AuthContext{
		Principal: "admin",
		Role:      "admin",
	}

	// Test integrity verification
	report, err := storage.VerifyLogIntegrity(ctx, adminUser)
	if err != nil {
		t.Fatalf("Failed to verify log integrity: %v", err)
	}

	if report == nil {
		t.Fatal("Integrity report is nil")
	}

	if report.TotalEntries != 1 {
		t.Errorf("Expected 1 total entry, got %d", report.TotalEntries)
	}

	if report.ValidEntries != 1 {
		t.Errorf("Expected 1 valid entry, got %d", report.ValidEntries)
	}

	if report.CorruptedEntries != 0 {
		t.Errorf("Expected 0 corrupted entries, got %d", report.CorruptedEntries)
	}

	if !report.IntegrityValid {
		t.Error("Expected integrity to be valid")
	}

	if len(report.Issues) != 0 {
		t.Errorf("Expected no issues, got %d", len(report.Issues))
	}

	// Test unauthorized integrity check
	regularUser := &AuthContext{
		Principal: "regular-user",
		Role:      "user",
	}

	_, err = storage.VerifyLogIntegrity(ctx, regularUser)
	if err == nil {
		t.Error("Regular user should not be able to verify integrity")
	}
}

func TestSecureAuditStorageIntegration(t *testing.T) {
	// Test integration with existing audit logging
	tempDir, err := os.MkdirTemp("", "secure_audit_integration_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set environment variable for storage path
	os.Setenv("AUDIT_STORAGE_PATH", tempDir)
	defer os.Unsetenv("AUDIT_STORAGE_PATH")

	// Test integration function
	err = IntegrateSecureAuditStorage()
	if err != nil {
		t.Fatalf("Failed to integrate secure audit storage: %v", err)
	}

	// Verify global instance was created
	globalStorage := GetSecureAuditStorage()
	if globalStorage == nil {
		t.Fatal("Global secure audit storage was not initialized")
	}

	// Test that it integrates with audit logging
	InitializeAuditLogging("integration-test", "1.0.0", "test")
	auditLogger := GetAuditLogger()

	ctx := context.Background()
	authCtx := &AuthContext{
		Principal:    "integration-test-user",
		Method:       "test",
		Role:         "user",
		Capabilities: []string{},
	}

	// This should trigger secure storage through the integration
	auditLogger.logAuditEvent(ctx, UserLoginAuditEvent{
		EventType: AuditEventUserLogin,
		Timestamp: time.Now().UTC(),
		RequestID: "integration-test",
		Outcome:   AuditOutcomeSuccess,
		Principal: authCtx.Principal,
	})

	// Verify the event was stored securely
	logFilePath := filepath.Join(tempDir, "secure_audit.log")
	if _, err := os.Stat(logFilePath); os.IsNotExist(err) {
		t.Error("Secure audit log file was not created during integration")
	}
}

// Benchmark tests for performance
func BenchmarkSecureAuditStorage(b *testing.B) {
	tempDir, err := os.MkdirTemp("", "secure_audit_benchmark")
	if err != nil {
		b.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tempDir)

	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	storage, err := NewSecureAuditStorage(tempDir, encryptionKey, signingKey)
	if err != nil {
		b.Fatalf("Failed to create secure audit storage: %v", err)
	}

	ctx := context.Background()
	event := UserLoginAuditEvent{
		EventType: AuditEventUserLogin,
		Timestamp: time.Now().UTC(),
		RequestID: "benchmark",
		Outcome:   AuditOutcomeSuccess,
		Principal: "benchmark-user",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		storage.StoreAuditEvent(ctx, event)
	}
}

func BenchmarkEncryption(b *testing.B) {
	encryptionKey := make([]byte, 32)
	signingKey := make([]byte, 32)
	storage, err := NewSecureAuditStorage("/tmp", encryptionKey, signingKey)
	if err != nil {
		b.Fatalf("Failed to create storage: %v", err)
	}

	data, _ := json.Marshal(UserLoginAuditEvent{
		EventType: AuditEventUserLogin,
		Principal: "benchmark-user",
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		storage.encryptData(data)
	}
}
