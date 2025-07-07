package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEnterpriseAuditLogging(t *testing.T) {
	// Initialize audit logging for testing
	InitializeAuditLogging("test_server", "1.0.0", "test")

	tests := []struct {
		name             string
		setupRequest     func() *http.Request
		setupAuth        func() *AuthContext
		expectedOutcome  AuditOutcome
		expectedSeverity AuditSeverity
		failureReason    string
	}{
		{
			name: "Successful API Key Login",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest("POST", "/api/login", nil)
				req.Header.Set("X-API-Key", "test-api-key-123")
				req.Header.Set("User-Agent", "TestClient/1.0")
				req.RemoteAddr = "192.168.1.100:12345"
				return req
			},
			setupAuth: func() *AuthContext {
				return &AuthContext{
					Authenticated: true,
					Principal:     "api_key:test-api...",
					Method:        "api_key",
					Role:          "developer",
					Capabilities:  []string{"environment:create", "environment:open", "tool_call"},
				}
			},
			expectedOutcome:  AuditOutcomeSuccess,
			expectedSeverity: AuditSeverityLow,
			failureReason:    "",
		},
		{
			name: "Failed API Key Login - Missing Key",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest("POST", "/api/login", nil)
				req.Header.Set("User-Agent", "TestClient/1.0")
				req.RemoteAddr = "192.168.1.101:12346"
				return req
			},
			setupAuth: func() *AuthContext {
				return &AuthContext{
					Authenticated: false,
					Principal:     "",
					Method:        "api_key",
				}
			},
			expectedOutcome:  AuditOutcomeFailure,
			expectedSeverity: AuditSeverityMedium,
			failureReason:    "api_key_missing",
		},
		{
			name: "Successful Admin Login",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest("POST", "/api/login", nil)
				req.Header.Set("X-API-Key", "admin-api-key-456")
				req.Header.Set("User-Agent", "AdminClient/2.0")
				req.RemoteAddr = "10.0.0.1:54321"
				return req
			},
			setupAuth: func() *AuthContext {
				return &AuthContext{
					Authenticated: true,
					Principal:     "api_key:admin-a...",
					Method:        "api_key",
					Role:          "admin",
					Capabilities:  []string{"system:admin", "environment:delete", "tool_call"},
				}
			},
			expectedOutcome:  AuditOutcomeSuccess,
			expectedSeverity: AuditSeverityHigh, // Admin logins are high severity
			failureReason:    "",
		},
		{
			name: "Failed Invalid API Key",
			setupRequest: func() *http.Request {
				req := httptest.NewRequest("POST", "/api/login", nil)
				req.Header.Set("X-API-Key", "invalid-key-789")
				req.Header.Set("User-Agent", "HackerClient/0.1")
				req.RemoteAddr = "203.0.113.42:9999"
				return req
			},
			setupAuth: func() *AuthContext {
				return &AuthContext{
					Authenticated: false,
					Principal:     "invalid_key:invalid-...",
					Method:        "api_key",
				}
			},
			expectedOutcome:  AuditOutcomeFailure,
			expectedSeverity: AuditSeverityMedium,
			failureReason:    "invalid_api_key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			req := tt.setupRequest()
			authCtx := tt.setupAuth()

			auditLogger := GetAuditLogger()

			// Test that LogUserLogin doesn't panic and handles all inputs correctly
			auditLogger.LogUserLogin(ctx, req, authCtx, tt.expectedOutcome, tt.failureReason)

			// Test IP extraction
			sourceIP := auditLogger.extractSourceIP(req)
			if sourceIP == "" {
				t.Error("Source IP extraction failed")
			}

			// Test severity determination
			severity := auditLogger.determineSeverity(tt.expectedOutcome, authCtx)
			if severity != tt.expectedSeverity {
				t.Errorf("Expected severity %s, got %s", tt.expectedSeverity, severity)
			}
		})
	}
}

func TestAccessRightsModificationAudit(t *testing.T) {
	// Initialize audit logging for testing
	InitializeAuditLogging("test_server", "1.0.0", "test")

	auditLogger := GetAuditLogger()
	ctx := context.Background()

	req := httptest.NewRequest("POST", "/api/modify-access", nil)
	req.Header.Set("X-API-Key", "admin-key-123")
	req.Header.Set("User-Agent", "AdminPanel/1.0")
	req.RemoteAddr = "10.0.0.5:8080"

	adminAuthCtx := &AuthContext{
		Authenticated: true,
		Principal:     "api_key:admin-k...",
		Method:        "api_key",
		Role:          "admin",
		Capabilities:  []string{"system:admin"},
	}

	previousRights := []string{"environment:create", "environment:open", "tool_call"}
	newRights := []string{"environment:create", "environment:open", "environment:delete", "tool_call", "system:admin"}

	// Test access rights modification logging
	auditLogger.LogAccessRightsModification(
		ctx, req, adminAuthCtx, "api_key:user-123...",
		"role_upgrade", "developer", "admin",
		previousRights, newRights,
		AuditOutcomeSuccess, "User promoted to admin for project leadership role",
	)

	// Test changed rights calculation
	changedRights := auditLogger.calculateChangedRights(previousRights, newRights)

	if added, exists := changedRights["added"]; exists {
		addedSlice, ok := added.([]string)
		if !ok || len(addedSlice) != 2 {
			t.Errorf("Expected 2 added rights, got %v", added)
		}

		expectedAdded := []string{"environment:delete", "system:admin"}
		for _, expected := range expectedAdded {
			found := false
			for _, actual := range addedSlice {
				if actual == expected {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("Expected to find %s in added rights", expected)
			}
		}
	} else {
		t.Error("Expected to find added rights")
	}
}

func TestTLSInformationExtraction(t *testing.T) {
	auditLogger := NewAuditLogger("test", "1.0.0", "test")

	tests := []struct {
		version      uint16
		expectedName string
	}{
		{0x0304, "TLS 1.3"},
		{0x0303, "TLS 1.2"},
		{0x0302, "TLS 1.1"},
		{0x0301, "TLS 1.0"},
		{0x0300, "SSL 3.0"},
		{0x9999, "Unknown (0x9999)"},
	}

	for _, tt := range tests {
		t.Run(tt.expectedName, func(t *testing.T) {
			result := auditLogger.getTLSVersionString(tt.version)
			if result != tt.expectedName {
				t.Errorf("Expected %s, got %s", tt.expectedName, result)
			}
		})
	}

	// Test cipher suite mapping
	cipherTests := []struct {
		suite        uint16
		expectedName string
	}{
		{0x1301, "TLS_AES_128_GCM_SHA256"},
		{0x1302, "TLS_AES_256_GCM_SHA384"},
		{0x1303, "TLS_CHACHA20_POLY1305_SHA256"},
		{0x9999, "Unknown (0x9999)"},
	}

	for _, tt := range cipherTests {
		t.Run(tt.expectedName, func(t *testing.T) {
			result := auditLogger.getCipherSuiteString(tt.suite)
			if result != tt.expectedName {
				t.Errorf("Expected %s, got %s", tt.expectedName, result)
			}
		})
	}
}

func TestIPExtraction(t *testing.T) {
	auditLogger := NewAuditLogger("test", "1.0.0", "test")

	tests := []struct {
		name     string
		setupReq func() *http.Request
		expected string
	}{
		{
			name: "Direct RemoteAddr",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.RemoteAddr = "192.168.1.100:8080"
				return req
			},
			expected: "192.168.1.100",
		},
		{
			name: "X-Forwarded-For Header",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.Header.Set("X-Forwarded-For", "203.0.113.1, 10.0.0.1")
				req.RemoteAddr = "127.0.0.1:8080"
				return req
			},
			expected: "203.0.113.1",
		},
		{
			name: "X-Real-IP Header",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.Header.Set("X-Real-IP", "203.0.113.2")
				req.RemoteAddr = "127.0.0.1:8080"
				return req
			},
			expected: "203.0.113.2",
		},
		{
			name: "Invalid IP in headers falls back to RemoteAddr",
			setupReq: func() *http.Request {
				req := httptest.NewRequest("GET", "/", nil)
				req.Header.Set("X-Forwarded-For", "invalid-ip")
				req.RemoteAddr = "192.168.1.200:9090"
				return req
			},
			expected: "192.168.1.200",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.setupReq()
			result := auditLogger.extractSourceIP(req)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestAdminCapabilitiesDetection(t *testing.T) {
	auditLogger := NewAuditLogger("test", "1.0.0", "test")

	tests := []struct {
		name         string
		capabilities []string
		expected     bool
	}{
		{
			name:         "System admin capability",
			capabilities: []string{"environment:create", "system:admin", "tool_call"},
			expected:     true,
		},
		{
			name:         "Environment delete capability",
			capabilities: []string{"environment:create", "environment:delete", "tool_call"},
			expected:     true,
		},
		{
			name:         "No admin capabilities",
			capabilities: []string{"environment:create", "environment:open", "tool_call"},
			expected:     false,
		},
		{
			name:         "Empty capabilities",
			capabilities: []string{},
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := auditLogger.hasAdminCapabilities(tt.capabilities)
			if result != tt.expected {
				t.Errorf("Expected %t, got %t", tt.expected, result)
			}
		})
	}
}

func TestAuditEventSerialization(t *testing.T) {
	auditLogger := NewAuditLogger("test", "1.0.0", "test")
	ctx := context.Background()

	event := UserLoginAuditEvent{
		EventType:           AuditEventUserLogin,
		Timestamp:           time.Now().UTC(),
		RequestID:           "test-request-123",
		Outcome:             AuditOutcomeSuccess,
		Severity:            AuditSeverityLow,
		Principal:           "api_key:test-key...",
		AuthMethod:          "api_key",
		SourceIP:            "192.168.1.100",
		UserAgent:           "TestClient/1.0",
		RemoteAddr:          "192.168.1.100:8080",
		AssignedRole:        "developer",
		GrantedCapabilities: []string{"environment:create", "tool_call"},
		Metadata: map[string]interface{}{
			"service_name":    "test",
			"service_version": "1.0.0",
			"environment":     "test",
		},
	}

	// Test that logAuditEvent doesn't panic with various event types
	auditLogger.logAuditEvent(ctx, event)

	// Test with access rights modification event
	accessEvent := AccessRightsModificationAuditEvent{
		EventType:        AuditEventAccessRightsModification,
		Timestamp:        time.Now().UTC(),
		RequestID:        "test-request-456",
		Outcome:          AuditOutcomeSuccess,
		Severity:         AuditSeverityHigh,
		AdminPrincipal:   "api_key:admin...",
		AdminRole:        "admin",
		TargetPrincipal:  "api_key:user...",
		ModificationType: "role_change",
		PreviousRole:     "user",
		NewRole:          "developer",
		PreviousRights:   []string{"tool_call"},
		NewRights:        []string{"environment:create", "tool_call"},
		ChangedRights: map[string]interface{}{
			"added": []string{"environment:create"},
		},
		SourceIP:      "10.0.0.1",
		UserAgent:     "AdminPanel/1.0",
		RemoteAddr:    "10.0.0.1:443",
		Justification: "User needs environment creation access for new project",
		Metadata: map[string]interface{}{
			"service_name":    "test",
			"service_version": "1.0.0",
			"environment":     "test",
		},
	}

	auditLogger.logAuditEvent(ctx, accessEvent)
}

// TestUserLoginLogRetrieval tests log retrieval for User Login events (Subtask 8)
func TestUserLoginLogRetrieval(t *testing.T) {
	// Initialize audit logging for testing
	InitializeAuditLogging("test_server", "1.0.0", "test")
	auditLogger := GetAuditLogger()

	// Create a mock configuration API to test log retrieval
	configStore := &ConfigurationStore{
		metadata: &ConfigurationMetadata{
			AuditTrail: []AuditEntry{},
		},
	}
	api := &ConfigurationAPI{
		configStore:      configStore,
		structuredLogger: GetStructuredLogger(),
	}

	ctx := context.Background()

	// Test cases for different user login scenarios
	testCases := []struct {
		name          string
		principal     string
		authMethod    string
		role          string
		capabilities  []string
		outcome       AuditOutcome
		failureReason string
		expectedFound bool
	}{
		{
			name:          "Successful Developer Login",
			principal:     "api_key:dev123...",
			authMethod:    "api_key",
			role:          "developer",
			capabilities:  []string{"environment:create", "tool_call"},
			outcome:       AuditOutcomeSuccess,
			failureReason: "",
			expectedFound: true,
		},
		{
			name:          "Successful Admin Login",
			principal:     "api_key:admin456...",
			authMethod:    "api_key",
			role:          "admin",
			capabilities:  []string{"system:admin", "environment:delete"},
			outcome:       AuditOutcomeSuccess,
			failureReason: "",
			expectedFound: true,
		},
		{
			name:          "Failed Login - Invalid Key",
			principal:     "api_key:invalid...",
			authMethod:    "api_key",
			role:          "",
			capabilities:  []string{},
			outcome:       AuditOutcomeFailure,
			failureReason: "invalid_api_key",
			expectedFound: true,
		},
	}

	// Generate audit logs for each test case
	for i, tc := range testCases {
		req := httptest.NewRequest("POST", "/api/login", nil)
		req.Header.Set("X-API-Key", fmt.Sprintf("test-key-%d", i))
		req.Header.Set("User-Agent", "TestClient/1.0")
		req.RemoteAddr = fmt.Sprintf("192.168.1.%d:8080", 100+i)

		authCtx := &AuthContext{
			Authenticated: tc.outcome == AuditOutcomeSuccess,
			Principal:     tc.principal,
			Method:        tc.authMethod,
			Role:          tc.role,
			Capabilities:  tc.capabilities,
		}

		// Log the user login event
		auditLogger.LogUserLogin(ctx, req, authCtx, tc.outcome, tc.failureReason)

		// Add corresponding audit entry to config store for retrieval testing
		auditEntry := AuditEntry{
			ID:        fmt.Sprintf("audit-%d", i),
			UserID:    tc.principal,
			Action:    string(AuditEventUserLogin),
			Resource:  "authentication",
			Timestamp: time.Now(),
			Changes:   []ConfigurationChange{},
			Metadata: map[string]interface{}{
				"outcome":        string(tc.outcome),
				"auth_method":    tc.authMethod,
				"role":           tc.role,
				"capabilities":   tc.capabilities,
				"failure_reason": tc.failureReason,
				"source_ip":      fmt.Sprintf("192.168.1.%d", 100+i),
			},
		}
		configStore.metadata.AuditTrail = append(configStore.metadata.AuditTrail, auditEntry)
	}

	// Test 1: Retrieve all user login audit logs
	t.Run("Retrieve All Login Events", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/audit?action=user_login", nil)
		w := httptest.NewRecorder()

		api.handleGetAuditLog(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		entries, ok := response["entries"].([]interface{})
		if !ok {
			t.Fatal("Expected entries array in response")
		}

		if len(entries) != len(testCases) {
			t.Errorf("Expected %d entries, got %d", len(testCases), len(entries))
		}

		// Verify each entry has required fields
		for i, entryData := range entries {
			entry, ok := entryData.(map[string]interface{})
			if !ok {
				t.Errorf("Entry %d is not a valid object", i)
				continue
			}

			// Check required fields
			requiredFields := []string{"id", "userId", "action", "resource", "timestamp", "metadata"}
			for _, field := range requiredFields {
				if _, exists := entry[field]; !exists {
					t.Errorf("Entry %d missing required field: %s", i, field)
				}
			}

			// Verify action is user_login
			if action, ok := entry["action"].(string); !ok || action != string(AuditEventUserLogin) {
				t.Errorf("Entry %d has incorrect action: %v", i, entry["action"])
			}

			// Verify metadata structure
			if metadata, ok := entry["metadata"].(map[string]interface{}); ok {
				if _, hasOutcome := metadata["outcome"]; !hasOutcome {
					t.Errorf("Entry %d metadata missing outcome", i)
				}
				if _, hasAuthMethod := metadata["auth_method"]; !hasAuthMethod {
					t.Errorf("Entry %d metadata missing auth_method", i)
				}
			} else {
				t.Errorf("Entry %d metadata field is not a valid object", i)
			}
		}
	})

	// Test 2: Test log filtering and integrity
	t.Run("Filter Login Events by Outcome", func(t *testing.T) {
		// Test successful logins only
		req := httptest.NewRequest("GET", "/api/audit?action=user_login", nil)
		w := httptest.NewRecorder()

		api.handleGetAuditLog(w, req)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		entries := response["entries"].([]interface{})
		successCount := 0
		failureCount := 0

		for _, entryData := range entries {
			entry := entryData.(map[string]interface{})
			metadata := entry["metadata"].(map[string]interface{})
			outcome := metadata["outcome"].(string)

			if outcome == string(AuditOutcomeSuccess) {
				successCount++
			} else if outcome == string(AuditOutcomeFailure) {
				failureCount++
			}
		}

		// Verify we have both success and failure events
		if successCount == 0 {
			t.Error("No successful login events found")
		}
		if failureCount == 0 {
			t.Error("No failed login events found")
		}
	})

	// Test 3: Verify log completeness and integrity
	t.Run("Verify Log Completeness and Integrity", func(t *testing.T) {
		for i, tc := range testCases {
			// Search for specific log entry
			req := httptest.NewRequest("GET", fmt.Sprintf("/api/audit?user_id=%s", tc.principal), nil)
			w := httptest.NewRecorder()

			api.handleGetAuditLog(w, req)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)

			entries := response["entries"].([]interface{})
			if len(entries) == 0 {
				t.Errorf("Test case %d: No entries found for principal %s", i, tc.principal)
				continue
			}

			entry := entries[0].(map[string]interface{})
			metadata := entry["metadata"].(map[string]interface{})

			// Verify integrity of specific fields
			if outcome := metadata["outcome"].(string); outcome != string(tc.outcome) {
				t.Errorf("Test case %d: Expected outcome %s, got %s", i, tc.outcome, outcome)
			}

			if authMethod := metadata["auth_method"].(string); authMethod != tc.authMethod {
				t.Errorf("Test case %d: Expected auth_method %s, got %s", i, tc.authMethod, authMethod)
			}

			if role := metadata["role"].(string); role != tc.role {
				t.Errorf("Test case %d: Expected role %s, got %s", i, tc.role, role)
			}

			// Verify timestamp is recent (within last minute)
			if timestampStr, ok := entry["timestamp"].(string); ok {
				if timestamp, err := time.Parse(time.RFC3339, timestampStr); err == nil {
					if time.Since(timestamp) > time.Minute {
						t.Errorf("Test case %d: Timestamp too old: %v", i, timestamp)
					}
				}
			}
		}
	})

	t.Log("✅ User Login audit log retrieval tests completed successfully")
}

// TestAccessRightsModificationLogRetrieval tests log retrieval for Access Rights Modification events (Subtask 9)
func TestAccessRightsModificationLogRetrieval(t *testing.T) {
	// Initialize audit logging for testing
	InitializeAuditLogging("test_server", "1.0.0", "test")
	auditLogger := GetAuditLogger()

	// Create a mock configuration API to test log retrieval
	configStore := &ConfigurationStore{
		metadata: &ConfigurationMetadata{
			AuditTrail: []AuditEntry{},
		},
	}
	api := &ConfigurationAPI{
		configStore:      configStore,
		structuredLogger: GetStructuredLogger(),
	}

	ctx := context.Background()

	// Test cases for different access rights modification scenarios
	testCases := []struct {
		name             string
		adminPrincipal   string
		targetPrincipal  string
		modificationType string
		previousRole     string
		newRole          string
		previousRights   []string
		newRights        []string
		outcome          AuditOutcome
		justification    string
	}{
		{
			name:             "Role Upgrade - Developer to Admin",
			adminPrincipal:   "api_key:admin123...",
			targetPrincipal:  "api_key:user456...",
			modificationType: "role_upgrade",
			previousRole:     "developer",
			newRole:          "admin",
			previousRights:   []string{"environment:create", "tool_call"},
			newRights:        []string{"environment:create", "environment:delete", "system:admin", "tool_call"},
			outcome:          AuditOutcomeSuccess,
			justification:    "User promoted to admin for project leadership",
		},
		{
			name:             "Role Downgrade - Admin to Developer",
			adminPrincipal:   "api_key:admin123...",
			targetPrincipal:  "api_key:user789...",
			modificationType: "role_downgrade",
			previousRole:     "admin",
			newRole:          "developer",
			previousRights:   []string{"environment:create", "environment:delete", "system:admin", "tool_call"},
			newRights:        []string{"environment:create", "tool_call"},
			outcome:          AuditOutcomeSuccess,
			justification:    "Role reduced after project completion",
		},
		{
			name:             "Permission Grant - Add Delete Rights",
			adminPrincipal:   "api_key:admin123...",
			targetPrincipal:  "api_key:user101...",
			modificationType: "permission_grant",
			previousRole:     "developer",
			newRole:          "developer",
			previousRights:   []string{"environment:create", "tool_call"},
			newRights:        []string{"environment:create", "environment:delete", "tool_call"},
			outcome:          AuditOutcomeSuccess,
			justification:    "Grant delete permissions for cleanup tasks",
		},
		{
			name:             "Failed Rights Modification - Unauthorized",
			adminPrincipal:   "api_key:user999...",
			targetPrincipal:  "api_key:user888...",
			modificationType: "permission_grant",
			previousRole:     "user",
			newRole:          "admin",
			previousRights:   []string{"tool_call"},
			newRights:        []string{"system:admin", "tool_call"},
			outcome:          AuditOutcomeFailure,
			justification:    "Unauthorized access rights modification attempt",
		},
	}

	// Generate audit logs for each test case
	for i, tc := range testCases {
		req := httptest.NewRequest("POST", "/api/modify-access", nil)
		req.Header.Set("X-API-Key", fmt.Sprintf("admin-key-%d", i))
		req.Header.Set("User-Agent", "AdminPanel/1.0")
		req.RemoteAddr = fmt.Sprintf("10.0.0.%d:443", 10+i)

		adminAuthCtx := &AuthContext{
			Authenticated: true,
			Principal:     tc.adminPrincipal,
			Method:        "api_key",
			Role:          "admin",
			Capabilities:  []string{"system:admin"},
		}

		// Log the access rights modification event
		auditLogger.LogAccessRightsModification(
			ctx, req, adminAuthCtx, tc.targetPrincipal,
			tc.modificationType, tc.previousRole, tc.newRole,
			tc.previousRights, tc.newRights, tc.outcome, tc.justification,
		)

		// Add corresponding audit entry to config store for retrieval testing
		auditEntry := AuditEntry{
			ID:        fmt.Sprintf("access-audit-%d", i),
			UserID:    tc.adminPrincipal,
			Action:    string(AuditEventAccessRightsModification),
			Resource:  tc.targetPrincipal,
			Timestamp: time.Now(),
			Changes:   []ConfigurationChange{},
			Metadata: map[string]interface{}{
				"outcome":           string(tc.outcome),
				"admin_principal":   tc.adminPrincipal,
				"target_principal":  tc.targetPrincipal,
				"modification_type": tc.modificationType,
				"previous_role":     tc.previousRole,
				"new_role":          tc.newRole,
				"previous_rights":   tc.previousRights,
				"new_rights":        tc.newRights,
				"justification":     tc.justification,
				"source_ip":         fmt.Sprintf("10.0.0.%d", 10+i),
			},
		}
		configStore.metadata.AuditTrail = append(configStore.metadata.AuditTrail, auditEntry)
	}

	// Test 1: Retrieve all access rights modification audit logs
	t.Run("Retrieve All Access Rights Modification Events", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/audit?action=access_rights_modification", nil)
		w := httptest.NewRecorder()

		api.handleGetAuditLog(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		var response map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatalf("Failed to parse response: %v", err)
		}

		entries, ok := response["entries"].([]interface{})
		if !ok {
			t.Fatal("Expected entries array in response")
		}

		if len(entries) != len(testCases) {
			t.Errorf("Expected %d entries, got %d", len(testCases), len(entries))
		}

		// Verify each entry has required fields
		for i, entryData := range entries {
			entry, ok := entryData.(map[string]interface{})
			if !ok {
				t.Errorf("Entry %d is not a valid object", i)
				continue
			}

			// Check required fields
			requiredFields := []string{"id", "userId", "action", "resource", "timestamp", "metadata"}
			for _, field := range requiredFields {
				if _, exists := entry[field]; !exists {
					t.Errorf("Entry %d missing required field: %s", i, field)
				}
			}

			// Verify action is access_rights_modification
			if action, ok := entry["action"].(string); !ok || action != string(AuditEventAccessRightsModification) {
				t.Errorf("Entry %d has incorrect action: %v", i, entry["action"])
			}

			// Verify metadata structure for access rights modification
			if metadata, ok := entry["metadata"].(map[string]interface{}); ok {
				requiredMetadataFields := []string{"outcome", "admin_principal", "target_principal", "modification_type", "previous_role", "new_role"}
				for _, field := range requiredMetadataFields {
					if _, exists := metadata[field]; !exists {
						t.Errorf("Entry %d metadata missing required field: %s", i, field)
					}
				}
			} else {
				t.Errorf("Entry %d metadata field is not a valid object", i)
			}
		}
	})

	// Test 2: Test log filtering by admin user
	t.Run("Filter Access Rights Events by Admin User", func(t *testing.T) {
		adminPrincipal := "api_key:admin123..."
		req := httptest.NewRequest("GET", fmt.Sprintf("/api/audit?action=access_rights_modification&user_id=%s", adminPrincipal), nil)
		w := httptest.NewRecorder()

		api.handleGetAuditLog(w, req)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		entries := response["entries"].([]interface{})

		// Count entries by this admin
		adminEntries := 0
		for _, tc := range testCases {
			if tc.adminPrincipal == adminPrincipal {
				adminEntries++
			}
		}

		if len(entries) != adminEntries {
			t.Errorf("Expected %d entries for admin %s, got %d", adminEntries, adminPrincipal, len(entries))
		}

		// Verify all entries are by the correct admin
		for i, entryData := range entries {
			entry := entryData.(map[string]interface{})
			metadata := entry["metadata"].(map[string]interface{})

			if adminPrincipalFromEntry := metadata["admin_principal"].(string); adminPrincipalFromEntry != adminPrincipal {
				t.Errorf("Entry %d has wrong admin principal: expected %s, got %s", i, adminPrincipal, adminPrincipalFromEntry)
			}
		}
	})

	// Test 3: Verify log completeness and integrity for access rights changes
	t.Run("Verify Access Rights Log Completeness and Integrity", func(t *testing.T) {
		for i, tc := range testCases {
			// Search for specific log entry by target principal
			req := httptest.NewRequest("GET", fmt.Sprintf("/api/audit?resource=%s", tc.targetPrincipal), nil)
			w := httptest.NewRecorder()

			api.handleGetAuditLog(w, req)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)

			entries := response["entries"].([]interface{})
			if len(entries) == 0 {
				t.Errorf("Test case %d: No entries found for target principal %s", i, tc.targetPrincipal)
				continue
			}

			entry := entries[0].(map[string]interface{})
			metadata := entry["metadata"].(map[string]interface{})

			// Verify integrity of specific fields
			if outcome := metadata["outcome"].(string); outcome != string(tc.outcome) {
				t.Errorf("Test case %d: Expected outcome %s, got %s", i, tc.outcome, outcome)
			}

			if modificationType := metadata["modification_type"].(string); modificationType != tc.modificationType {
				t.Errorf("Test case %d: Expected modification_type %s, got %s", i, tc.modificationType, modificationType)
			}

			if previousRole := metadata["previous_role"].(string); previousRole != tc.previousRole {
				t.Errorf("Test case %d: Expected previous_role %s, got %s", i, tc.previousRole, previousRole)
			}

			if newRole := metadata["new_role"].(string); newRole != tc.newRole {
				t.Errorf("Test case %d: Expected new_role %s, got %s", i, tc.newRole, newRole)
			}

			// Verify arrays are correctly stored and retrieved
			if previousRightsInterface, ok := metadata["previous_rights"]; ok {
				previousRightsArray, ok := previousRightsInterface.([]interface{})
				if !ok {
					t.Errorf("Test case %d: previous_rights is not an array", i)
				} else if len(previousRightsArray) != len(tc.previousRights) {
					t.Errorf("Test case %d: Expected %d previous rights, got %d", i, len(tc.previousRights), len(previousRightsArray))
				}
			}

			if newRightsInterface, ok := metadata["new_rights"]; ok {
				newRightsArray, ok := newRightsInterface.([]interface{})
				if !ok {
					t.Errorf("Test case %d: new_rights is not an array", i)
				} else if len(newRightsArray) != len(tc.newRights) {
					t.Errorf("Test case %d: Expected %d new rights, got %d", i, len(tc.newRights), len(newRightsArray))
				}
			}

			// Verify justification is preserved
			if justification := metadata["justification"].(string); justification != tc.justification {
				t.Errorf("Test case %d: Expected justification '%s', got '%s'", i, tc.justification, justification)
			}

			// Verify timestamp is recent (within last minute)
			if timestampStr, ok := entry["timestamp"].(string); ok {
				if timestamp, err := time.Parse(time.RFC3339, timestampStr); err == nil {
					if time.Since(timestamp) > time.Minute {
						t.Errorf("Test case %d: Timestamp too old: %v", i, timestamp)
					}
				}
			}
		}
	})

	// Test 4: Test date range filtering
	t.Run("Test Date Range Filtering", func(t *testing.T) {
		now := time.Now()
		yesterday := now.Add(-24 * time.Hour)
		tomorrow := now.Add(24 * time.Hour)

		// Test with date range that should include all logs
		req := httptest.NewRequest("GET", fmt.Sprintf("/api/audit?start_date=%s&end_date=%s",
			yesterday.Format("2006-01-02"), tomorrow.Format("2006-01-02")), nil)
		w := httptest.NewRecorder()

		api.handleGetAuditLog(w, req)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)

		entries := response["entries"].([]interface{})
		if len(entries) == 0 {
			t.Error("Expected entries within date range, got none")
		}

		// Test with date range that should exclude all logs
		pastDate := now.Add(-48 * time.Hour)
		req = httptest.NewRequest("GET", fmt.Sprintf("/api/audit?start_date=%s&end_date=%s",
			pastDate.Format("2006-01-02"), yesterday.Format("2006-01-02")), nil)
		w = httptest.NewRecorder()

		api.handleGetAuditLog(w, req)

		json.Unmarshal(w.Body.Bytes(), &response)
		entries = response["entries"].([]interface{})
		if len(entries) != 0 {
			t.Errorf("Expected no entries outside date range, got %d", len(entries))
		}
	})

	t.Log("✅ Access Rights Modification audit log retrieval tests completed successfully")
}

// Benchmark tests to ensure audit logging doesn't significantly impact performance
func BenchmarkAuditLogging(b *testing.B) {
	InitializeAuditLogging("benchmark_server", "1.0.0", "test")
	auditLogger := GetAuditLogger()

	ctx := context.Background()
	req := httptest.NewRequest("POST", "/api/login", nil)
	req.Header.Set("X-API-Key", "benchmark-key")
	req.Header.Set("User-Agent", "BenchmarkClient/1.0")
	req.RemoteAddr = "192.168.1.100:8080"

	authCtx := &AuthContext{
		Authenticated: true,
		Principal:     "api_key:benchmark...",
		Method:        "api_key",
		Role:          "developer",
		Capabilities:  []string{"environment:create", "tool_call"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		auditLogger.LogUserLogin(ctx, req, authCtx, AuditOutcomeSuccess, "")
	}
}
