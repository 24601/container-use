package mcpserver

import (
	"context"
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
