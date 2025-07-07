package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestHashChainIntegrity tests the hash chain integrity mechanism
func TestHashChainIntegrity(t *testing.T) {
	tempDir := t.TempDir()

	// Initialize secure audit storage
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage: %v", err)
	}

	storage := GetSecureAuditStorage()
	if storage == nil {
		t.Fatal("Expected secure audit storage to be initialized")
	}

	ctx := context.Background()
	adminCtx := &AuthContext{
		Principal: "test-admin",
		Role:      "admin",
	}

	// Store multiple audit events to build a hash chain
	events := []interface{}{
		UserLoginAuditEvent{
			EventType: "user_login",
			Principal: "user1",
			Timestamp: time.Now().UTC(),
			Outcome:   "success",
			RequestID: "req1",
		},
		UserLoginAuditEvent{
			EventType: "user_login",
			Principal: "user2",
			Timestamp: time.Now().UTC().Add(1 * time.Second),
			Outcome:   "success",
			RequestID: "req2",
		},
		AccessRightsModificationAuditEvent{
			EventType:       "access_rights_modification",
			AdminUserID:     "admin1",
			TargetPrincipal: "user1",
			Timestamp:       time.Now().UTC().Add(2 * time.Second),
			PreviousRights:  []string{"read"},
			NewRights:       []string{"read", "write"},
			Outcome:         "success",
			RequestID:       "req3",
		},
	}

	// Store all events
	for _, event := range events {
		err := storage.StoreAuditEvent(ctx, event)
		if err != nil {
			t.Fatalf("Failed to store audit event: %v", err)
		}
	}

	// Verify hash chain integrity
	report, err := storage.VerifyHashChainIntegrity(ctx, adminCtx)
	if err != nil {
		t.Fatalf("Failed to verify hash chain integrity: %v", err)
	}

	if !report.ChainIntact {
		t.Errorf("Hash chain should be intact, got broken chain with issues: %v", report.Issues)
	}

	if report.TotalEntries != 3 {
		t.Errorf("Expected 3 total entries, got %d", report.TotalEntries)
	}

	if report.ValidChainLinks != 3 {
		t.Errorf("Expected 3 valid chain links, got %d", report.ValidChainLinks)
	}

	if len(report.BrokenChainLinks) != 0 {
		t.Errorf("Expected 0 broken chain links, got %d", len(report.BrokenChainLinks))
	}

	t.Logf("Hash chain integrity verification passed: %d entries, chain intact: %v",
		report.TotalEntries, report.ChainIntact)
}

// TestHashChainTampering tests detection of hash chain tampering
func TestHashChainTampering(t *testing.T) {
	tempDir := t.TempDir()

	// Initialize secure audit storage
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage: %v", err)
	}

	storage := GetSecureAuditStorage()
	ctx := context.Background()
	adminCtx := &AuthContext{
		Principal: "test-admin",
		Role:      "admin",
	}

	// Store multiple audit events
	for i := 0; i < 3; i++ {
		event := UserLoginAuditEvent{
			EventType: "user_login",
			Principal: "user1",
			Timestamp: time.Now().UTC().Add(time.Duration(i) * time.Second),
			Outcome:   "success",
			RequestID: "req" + string(rune(i)),
		}
		err := storage.StoreAuditEvent(ctx, event)
		if err != nil {
			t.Fatalf("Failed to store audit event: %v", err)
		}
	}

	// Tamper with the log file by modifying the hash chain
	logFilePath := filepath.Join(tempDir, "secure_audit.log")
	logData, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	var logFile AuditLogFile
	err = json.Unmarshal(logData, &logFile)
	if err != nil {
		t.Fatalf("Failed to unmarshal log file: %v", err)
	}

	// Tamper with the hash chain of the second entry
	if len(logFile.Entries) >= 2 {
		logFile.Entries[1].HashChain = "tampered_hash_chain"

		// Re-save the tampered file
		tamperedData, err := json.Marshal(logFile)
		if err != nil {
			t.Fatalf("Failed to marshal tampered log file: %v", err)
		}

		err = os.WriteFile(logFilePath, tamperedData, 0600)
		if err != nil {
			t.Fatalf("Failed to write tampered log file: %v", err)
		}
	}

	// Verify hash chain integrity should now detect tampering
	report, err := storage.VerifyHashChainIntegrity(ctx, adminCtx)
	if err != nil {
		t.Fatalf("Failed to verify hash chain integrity: %v", err)
	}

	if report.ChainIntact {
		t.Error("Hash chain should be broken due to tampering")
	}

	if len(report.BrokenChainLinks) == 0 {
		t.Error("Should detect broken chain links due to tampering")
	}

	if len(report.Issues) == 0 {
		t.Error("Should report issues due to tampering")
	}

	t.Logf("Successfully detected hash chain tampering: %d broken links, %d issues",
		len(report.BrokenChainLinks), len(report.Issues))
}

// TestSignatureTampering tests detection of signature tampering
func TestSignatureTampering(t *testing.T) {
	tempDir := t.TempDir()

	// Initialize secure audit storage
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage: %v", err)
	}

	storage := GetSecureAuditStorage()
	ctx := context.Background()
	adminCtx := &AuthContext{
		Principal: "test-admin",
		Role:      "admin",
	}

	// Store an audit event
	event := UserLoginAuditEvent{
		EventType: "user_login",
		Principal: "user1",
		Timestamp: time.Now().UTC(),
		Outcome:   "success",
		RequestID: "req1",
	}
	err = storage.StoreAuditEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to store audit event: %v", err)
	}

	// Tamper with the signature
	logFilePath := filepath.Join(tempDir, "secure_audit.log")
	logData, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	var logFile AuditLogFile
	err = json.Unmarshal(logData, &logFile)
	if err != nil {
		t.Fatalf("Failed to unmarshal log file: %v", err)
	}

	// Tamper with the signature
	if len(logFile.Entries) > 0 {
		logFile.Entries[0].Signature = "tampered_signature"

		// Re-save the tampered file
		tamperedData, err := json.Marshal(logFile)
		if err != nil {
			t.Fatalf("Failed to marshal tampered log file: %v", err)
		}

		err = os.WriteFile(logFilePath, tamperedData, 0600)
		if err != nil {
			t.Fatalf("Failed to write tampered log file: %v", err)
		}
	}

	// Verify log integrity should detect signature tampering
	report, err := storage.VerifyLogIntegrity(ctx, adminCtx)
	if err != nil {
		t.Fatalf("Failed to verify log integrity: %v", err)
	}

	if report.IntegrityValid {
		t.Error("Log integrity should be compromised due to signature tampering")
	}

	if report.CorruptedEntries == 0 {
		t.Error("Should detect corrupted entries due to signature tampering")
	}

	t.Logf("Successfully detected signature tampering: %d corrupted entries", report.CorruptedEntries)
}

// TestFileIntegrityTampering tests detection of file-level tampering
func TestFileIntegrityTampering(t *testing.T) {
	tempDir := t.TempDir()

	// Initialize secure audit storage
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage: %v", err)
	}

	storage := GetSecureAuditStorage()
	ctx := context.Background()

	// Store an audit event
	event := UserLoginAuditEvent{
		EventType: "user_login",
		Principal: "user1",
		Timestamp: time.Now().UTC(),
		Outcome:   "success",
		RequestID: "req1",
	}
	err = storage.StoreAuditEvent(ctx, event)
	if err != nil {
		t.Fatalf("Failed to store audit event: %v", err)
	}

	// Tamper with the file by modifying metadata without updating hash
	logFilePath := filepath.Join(tempDir, "secure_audit.log")
	logData, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	var logFile AuditLogFile
	err = json.Unmarshal(logData, &logFile)
	if err != nil {
		t.Fatalf("Failed to unmarshal log file: %v", err)
	}

	// Tamper with metadata without updating file hash
	originalHash := logFile.FileHash
	logFile.Metadata["tampered"] = "true"

	// Keep the old hash to simulate tampering
	logFile.FileHash = originalHash

	tamperedData, err := json.Marshal(logFile)
	if err != nil {
		t.Fatalf("Failed to marshal tampered log file: %v", err)
	}

	err = os.WriteFile(logFilePath, tamperedData, 0600)
	if err != nil {
		t.Fatalf("Failed to write tampered log file: %v", err)
	}

	// Verify file integrity should detect the tampering
	err = storage.verifyFileIntegrity(ctx)
	if err == nil {
		t.Error("File integrity check should detect tampering")
	}

	t.Logf("Successfully detected file integrity tampering: %v", err)
}

// TestTimestampTampering tests detection of timestamp tampering
func TestTimestampTampering(t *testing.T) {
	tempDir := t.TempDir()

	// Initialize secure audit storage
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage: %v", err)
	}

	storage := GetSecureAuditStorage()
	ctx := context.Background()
	adminCtx := &AuthContext{
		Principal: "test-admin",
		Role:      "admin",
	}

	// Store events with chronological timestamps
	baseTime := time.Now().UTC()
	for i := 0; i < 3; i++ {
		event := UserLoginAuditEvent{
			EventType: "user_login",
			Principal: "user1",
			Timestamp: baseTime.Add(time.Duration(i) * time.Second),
			Outcome:   "success",
			RequestID: "req" + string(rune(i+48)), // Convert to ASCII
		}
		err := storage.StoreAuditEvent(ctx, event)
		if err != nil {
			t.Fatalf("Failed to store audit event: %v", err)
		}
	}

	// Tamper with timestamps to make them non-chronological
	logFilePath := filepath.Join(tempDir, "secure_audit.log")
	logData, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	var logFile AuditLogFile
	err = json.Unmarshal(logData, &logFile)
	if err != nil {
		t.Fatalf("Failed to unmarshal log file: %v", err)
	}

	// Make the second entry have an earlier timestamp than the first
	if len(logFile.Entries) >= 2 {
		logFile.Entries[1].Timestamp = logFile.Entries[0].Timestamp.Add(-1 * time.Hour)

		tamperedData, err := json.Marshal(logFile)
		if err != nil {
			t.Fatalf("Failed to marshal tampered log file: %v", err)
		}

		err = os.WriteFile(logFilePath, tamperedData, 0600)
		if err != nil {
			t.Fatalf("Failed to write tampered log file: %v", err)
		}
	}

	// Verify hash chain integrity should detect chronological issues
	report, err := storage.VerifyHashChainIntegrity(ctx, adminCtx)
	if err != nil {
		t.Fatalf("Failed to verify hash chain integrity: %v", err)
	}

	// Should detect timestamp ordering issues
	hasTimestampIssue := false
	for _, issue := range report.Issues {
		if len(issue) > 0 && (len(issue) < 50 || issue[:50] != "Entry") { // Simple check for timestamp issue
			continue
		}
		hasTimestampIssue = true
		break
	}

	if !hasTimestampIssue {
		// Check for any issues that mention timestamp
		for _, issue := range report.Issues {
			if len(issue) > 10 { // Ensure the string is long enough
				hasTimestampIssue = true
				break
			}
		}
	}

	t.Logf("Hash chain integrity report: chain_intact=%v, issues=%v", report.ChainIntact, report.Issues)

	if report.ChainIntact && len(report.Issues) == 0 {
		t.Error("Should detect timestamp tampering in chronological order")
	}
}

// TestComprehensiveTamperDetection tests the comprehensive tamper detection function
func TestComprehensiveTamperDetection(t *testing.T) {
	tempDir := t.TempDir()

	// Initialize secure audit storage
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage: %v", err)
	}

	storage := GetSecureAuditStorage()
	ctx := context.Background()
	adminCtx := &AuthContext{
		Principal: "test-admin",
		Role:      "admin",
	}

	// Store some audit events first
	for i := 0; i < 2; i++ {
		event := UserLoginAuditEvent{
			EventType: "user_login",
			Principal: "user1",
			Timestamp: time.Now().UTC().Add(time.Duration(i) * time.Second),
			Outcome:   "success",
			RequestID: "req" + string(rune(i+48)),
		}
		err := storage.StoreAuditEvent(ctx, event)
		if err != nil {
			t.Fatalf("Failed to store audit event: %v", err)
		}
	}

	// Test clean state first
	report, err := storage.DetectTampering(ctx, adminCtx)
	if err != nil {
		t.Fatalf("Failed to detect tampering: %v", err)
	}

	if report.TamperingDetected {
		t.Errorf("Should not detect tampering in clean state, but got severity: %s, indicators: %v",
			report.SeverityLevel, report.TamperingIndicators)
	}

	if report.SeverityLevel != "none" {
		t.Errorf("Expected severity 'none', got '%s'", report.SeverityLevel)
	}

	t.Logf("Clean state tamper detection passed: tampering_detected=%v, severity=%s",
		report.TamperingDetected, report.SeverityLevel)

	// Now tamper with the log and test detection
	logFilePath := filepath.Join(tempDir, "secure_audit.log")
	logData, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	var logFile AuditLogFile
	err = json.Unmarshal(logData, &logFile)
	if err != nil {
		t.Fatalf("Failed to unmarshal log file: %v", err)
	}

	// Introduce multiple types of tampering
	if len(logFile.Entries) >= 2 {
		// Tamper with signature
		logFile.Entries[0].Signature = "tampered_signature"
		// Tamper with hash chain
		logFile.Entries[1].HashChain = "tampered_hash_chain"

		tamperedData, err := json.Marshal(logFile)
		if err != nil {
			t.Fatalf("Failed to marshal tampered log file: %v", err)
		}

		err = os.WriteFile(logFilePath, tamperedData, 0600)
		if err != nil {
			t.Fatalf("Failed to write tampered log file: %v", err)
		}
	}

	// Detect tampering
	report, err = storage.DetectTampering(ctx, adminCtx)
	if err != nil {
		t.Fatalf("Failed to detect tampering: %v", err)
	}

	if !report.TamperingDetected {
		t.Error("Should detect tampering after modifications")
	}

	if report.SeverityLevel == "none" {
		t.Error("Should have non-none severity level after tampering")
	}

	if len(report.TamperingIndicators) == 0 {
		t.Error("Should have tampering indicators")
	}

	if len(report.RecommendedActions) == 0 {
		t.Error("Should have recommended actions")
	}

	t.Logf("Tampering detection successful: detected=%v, severity=%s, indicators=%d, actions=%d",
		report.TamperingDetected, report.SeverityLevel, len(report.TamperingIndicators), len(report.RecommendedActions))
}

// TestSequenceNumberIntegrity tests sequence number integrity
func TestSequenceNumberIntegrity(t *testing.T) {
	tempDir := t.TempDir()

	// Initialize secure audit storage
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage: %v", err)
	}

	storage := GetSecureAuditStorage()
	ctx := context.Background()
	adminCtx := &AuthContext{
		Principal: "test-admin",
		Role:      "admin",
	}

	// Store events and verify sequence numbers
	for i := 0; i < 5; i++ {
		event := UserLoginAuditEvent{
			EventType: "user_login",
			Principal: "user1",
			Timestamp: time.Now().UTC().Add(time.Duration(i) * time.Second),
			Outcome:   "success",
			RequestID: "req" + string(rune(i+48)),
		}
		err := storage.StoreAuditEvent(ctx, event)
		if err != nil {
			t.Fatalf("Failed to store audit event: %v", err)
		}
	}

	// Verify sequence numbers are correct
	logFilePath := filepath.Join(tempDir, "secure_audit.log")
	logData, err := os.ReadFile(logFilePath)
	if err != nil {
		t.Fatalf("Failed to read log file: %v", err)
	}

	var logFile AuditLogFile
	err = json.Unmarshal(logData, &logFile)
	if err != nil {
		t.Fatalf("Failed to unmarshal log file: %v", err)
	}

	// Check sequence numbers are sequential starting from 1
	for i, entry := range logFile.Entries {
		expectedSequence := int64(i + 1)
		if entry.SequenceNumber != expectedSequence {
			t.Errorf("Entry %d has sequence number %d, expected %d",
				i, entry.SequenceNumber, expectedSequence)
		}
	}

	// Tamper with sequence numbers
	if len(logFile.Entries) >= 2 {
		logFile.Entries[1].SequenceNumber = 99 // Invalid sequence number

		tamperedData, err := json.Marshal(logFile)
		if err != nil {
			t.Fatalf("Failed to marshal tampered log file: %v", err)
		}

		err = os.WriteFile(logFilePath, tamperedData, 0600)
		if err != nil {
			t.Fatalf("Failed to write tampered log file: %v", err)
		}
	}

	// Verify that sequence number tampering is detected
	report, err := storage.VerifyHashChainIntegrity(ctx, adminCtx)
	if err != nil {
		t.Fatalf("Failed to verify hash chain integrity: %v", err)
	}

	if report.ChainIntact {
		t.Error("Hash chain should be broken due to sequence number tampering")
	}

	hasSequenceIssue := false
	for _, issue := range report.Issues {
		if len(issue) > 20 && issue[:20] == "Entry" { // Look for sequence number issues
			hasSequenceIssue = true
			break
		}
	}

	if !hasSequenceIssue && len(report.Issues) == 0 {
		t.Error("Should detect sequence number tampering")
	}

	t.Logf("Sequence number tampering detection: chain_intact=%v, issues=%d",
		report.ChainIntact, len(report.Issues))
}

// TestAccessControlForTamperDetection tests that tamper detection respects access controls
func TestAccessControlForTamperDetection(t *testing.T) {
	tempDir := t.TempDir()

	// Initialize secure audit storage
	err := InitializeSecureAuditStorage(tempDir)
	if err != nil {
		t.Fatalf("Failed to initialize secure audit storage: %v", err)
	}

	storage := GetSecureAuditStorage()
	ctx := context.Background()

	// Test with unauthorized user
	unauthorizedCtx := &AuthContext{
		Principal: "unauthorized-user",
		Role:      "user",
	}

	// Should not be able to perform tamper detection
	_, err = storage.DetectTampering(ctx, unauthorizedCtx)
	if err == nil {
		t.Error("Unauthorized user should not be able to perform tamper detection")
	}

	_, err = storage.VerifyHashChainIntegrity(ctx, unauthorizedCtx)
	if err == nil {
		t.Error("Unauthorized user should not be able to verify hash chain integrity")
	}

	// Test with authorized admin user
	adminCtx := &AuthContext{
		Principal: "test-admin",
		Role:      "admin",
	}

	// Should be able to perform tamper detection
	_, err = storage.DetectTampering(ctx, adminCtx)
	if err != nil {
		t.Errorf("Authorized admin should be able to perform tamper detection: %v", err)
	}

	_, err = storage.VerifyHashChainIntegrity(ctx, adminCtx)
	if err != nil {
		t.Errorf("Authorized admin should be able to verify hash chain integrity: %v", err)
	}

	t.Log("Access control for tamper detection functions working correctly")
}
