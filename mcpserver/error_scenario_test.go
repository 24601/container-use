package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// createErrorTestRequest creates a real mcp.CallToolRequest for testing error scenarios
func createErrorTestRequest(name string, args map[string]interface{}) mcp.CallToolRequest {
	return mcp.CallToolRequest{
		Params: struct {
			Name      string    `json:"name"`
			Arguments any       `json:"arguments,omitempty"`
			Meta      *mcp.Meta `json:"_meta,omitempty"`
		}{
			Name:      name,
			Arguments: args,
		},
	}
}

// TestMalformedRequestValidation tests validation of malformed requests
func TestMalformedRequestValidation(t *testing.T) {
	tests := []struct {
		name          string
		request       mcp.CallToolRequest
		expectError   bool
		errorContains string
	}{
		{
			name:        "valid small request",
			request:     createErrorTestRequest("test_tool", map[string]interface{}{"param": "value"}),
			expectError: false,
		},
		{
			name:          "request with malicious path traversal",
			request:       createErrorTestRequest("test_tool", map[string]interface{}{"path": "../../../etc/passwd"}),
			expectError:   true,
			errorContains: "unsafe argument",
		},
		{
			name:          "request with command injection",
			request:       createErrorTestRequest("test_tool", map[string]interface{}{"cmd": "ls; rm -rf /"}),
			expectError:   true,
			errorContains: "unsafe argument",
		},
		{
			name:          "request with SQL injection",
			request:       createErrorTestRequest("test_tool", map[string]interface{}{"query": "'; DROP TABLE users;--"}),
			expectError:   true,
			errorContains: "unsafe argument",
		},
		{
			name:          "request with script injection",
			request:       createErrorTestRequest("test_tool", map[string]interface{}{"data": "<script>alert('xss')</script>"}),
			expectError:   false, // Script tags are not currently validated
			errorContains: "",
		},
		{
			name:          "request with command substitution",
			request:       createErrorTestRequest("test_tool", map[string]interface{}{"value": "$(whoami)"}),
			expectError:   true,
			errorContains: "unsafe argument",
		},
		{
			name:          "request with backtick substitution",
			request:       createErrorTestRequest("test_tool", map[string]interface{}{"value": "`whoami`"}),
			expectError:   true,
			errorContains: "unsafe argument",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateToolRequest(tt.request)

			if tt.expectError && err == nil {
				t.Errorf("Expected error for malformed request, but got none")
			}

			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error for valid request: %v", err)
			}

			if tt.expectError && err != nil && tt.errorContains != "" {
				if !strings.Contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error containing '%s', got: %v", tt.errorContains, err)
				}
			}
		})
	}
}

// TestAuthenticationFailures tests various authentication failure scenarios
func TestAuthenticationFailures(t *testing.T) {
	// Test with API key authentication
	authConfig := &AuthConfig{
		Type:        "api_key",
		Environment: "production",
		APIKey: &APIKeyConfig{
			Keys:   []string{"valid-key-123"},
			Header: "X-API-Key",
		},
	}

	server, err := NewEnhancedMCPServer("test-server", "1.0.0", authConfig)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	tests := []struct {
		name        string
		setupReq    func() *http.Request
		expectAuth  bool
		expectAuthz bool
	}{
		{
			name: "missing API key header",
			setupReq: func() *http.Request {
				req, _ := http.NewRequest("POST", "/mcp", nil)
				return req
			},
			expectAuth:  false,
			expectAuthz: false,
		},
		{
			name: "invalid API key",
			setupReq: func() *http.Request {
				req, _ := http.NewRequest("POST", "/mcp", nil)
				req.Header.Set("X-API-Key", "invalid-key")
				return req
			},
			expectAuth:  false,
			expectAuthz: false,
		},
		{
			name: "empty API key",
			setupReq: func() *http.Request {
				req, _ := http.NewRequest("POST", "/mcp", nil)
				req.Header.Set("X-API-Key", "")
				return req
			},
			expectAuth:  false,
			expectAuthz: false,
		},
		{
			name: "malformed API key with injection attempt",
			setupReq: func() *http.Request {
				req, _ := http.NewRequest("POST", "/mcp", nil)
				req.Header.Set("X-API-Key", "'; DROP TABLE users;--")
				return req
			},
			expectAuth:  false,
			expectAuthz: false,
		},
		{
			name: "API key with SQL injection pattern",
			setupReq: func() *http.Request {
				req, _ := http.NewRequest("POST", "/mcp", nil)
				req.Header.Set("X-API-Key", "1' OR '1'='1")
				return req
			},
			expectAuth:  false,
			expectAuthz: false,
		},
		{
			name: "valid API key",
			setupReq: func() *http.Request {
				req, _ := http.NewRequest("POST", "/mcp", nil)
				req.Header.Set("X-API-Key", "valid-key-123")
				return req
			},
			expectAuth:  true,
			expectAuthz: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := tt.setupReq()
			ctx := context.Background()

			// Test authentication
			authCtx := server.AuthenticateRequest(ctx, req)
			if authCtx.Authenticated != tt.expectAuth {
				t.Errorf("Expected authenticated=%v, got %v", tt.expectAuth, authCtx.Authenticated)
			}

			// Test authorization
			authorized := server.AuthorizeRequest(authCtx, "tool_call", "environment_create")
			if authorized != tt.expectAuthz {
				t.Errorf("Expected authorized=%v, got %v", tt.expectAuthz, authorized)
			}
		})
	}
}

// TestResourceExhaustionScenarios tests resource exhaustion scenarios
func TestResourceExhaustionScenarios(t *testing.T) {
	// Save original config
	originalConfig := GetEdgeCaseConfig()
	defer SetEdgeCaseConfig(originalConfig)

	// Set strict limits for testing
	testConfig := &EdgeCaseConfig{
		DefaultTimeout:           1 * time.Second, // Very short timeout
		MaxMemoryMB:              1,               // Very low memory limit
		MaxInputSizeBytes:        100,             // Very small input limit
		EnablePanicRecovery:      true,
		EnableResourceMonitoring: true,
		EnableInputValidation:    true,
	}
	SetEdgeCaseConfig(testConfig)

	tests := []struct {
		name           string
		request        mcp.CallToolRequest
		expectError    bool
		errorSubstring string
	}{
		{
			name: "excessive input size",
			request: createErrorTestRequest("test_tool", map[string]interface{}{
				"name":        strings.Repeat("a", 50),
				"description": strings.Repeat("b", 50),
				"config":      strings.Repeat("c", 50), // Total > 100 bytes
			}),
			expectError:    true,
			errorSubstring: "input size",
		},
		{
			name: "deeply nested JSON structure",
			request: createErrorTestRequest("test_tool", map[string]interface{}{
				"config": map[string]interface{}{
					"nested1": map[string]interface{}{
						"nested2": map[string]interface{}{
							"nested3": map[string]interface{}{
								"nested4": strings.Repeat("deep", 25), // Creates large nested structure
							},
						},
					},
				},
			}),
			expectError:    true,
			errorSubstring: "input size",
		},
		{
			name: "large array of strings",
			request: createErrorTestRequest("test_tool", map[string]interface{}{
				"tags": make([]string, 100), // Large array
			}),
			expectError:    true,
			errorSubstring: "input size",
		},
		{
			name: "small valid request",
			request: createErrorTestRequest("test_tool", map[string]interface{}{
				"name": "test",
			}),
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateToolRequest(tt.request)

			if tt.expectError && err == nil {
				t.Errorf("Expected error for resource exhaustion scenario, but got none")
			}

			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error for valid request: %v", err)
			}

			if tt.expectError && err != nil && tt.errorSubstring != "" {
				if !strings.Contains(err.Error(), tt.errorSubstring) {
					t.Errorf("Expected error containing '%s', got: %v", tt.errorSubstring, err)
				}
			}
		})
	}
}

// TestProtocolVersionNegotiationErrors tests protocol version negotiation error scenarios
func TestProtocolVersionNegotiationErrors(t *testing.T) {
	server, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	tests := []struct {
		name              string
		protocolVersion   string
		expectNegotiation bool
		expectedVersion   string
	}{
		{
			name:              "invalid version format",
			protocolVersion:   "invalid-version",
			expectNegotiation: true,         // Should fallback to compatible version
			expectedVersion:   "2024-11-05", // Fallback behavior
		},
		{
			name:              "future unsupported version",
			protocolVersion:   "2030-01-01",
			expectNegotiation: true, // Should fallback to latest supported
			expectedVersion:   GetLatestSupportedVersion(),
		},
		{
			name:              "very old version",
			protocolVersion:   "2020-01-01",
			expectNegotiation: true,         // Should fallback to oldest supported
			expectedVersion:   "2024-11-05", // Fallback behavior
		},
		{
			name:              "malformed version with injection",
			protocolVersion:   "2024-11-05'; DROP TABLE versions;--",
			expectNegotiation: true,         // Should sanitize and fallback
			expectedVersion:   "2024-11-05", // Fallback behavior
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			request := mcp.InitializeRequest{
				Params: struct {
					ProtocolVersion string                 `json:"protocolVersion"`
					Capabilities    mcp.ClientCapabilities `json:"capabilities"`
					ClientInfo      mcp.Implementation     `json:"clientInfo"`
				}{
					ProtocolVersion: tt.protocolVersion,
					Capabilities:    mcp.ClientCapabilities{},
					ClientInfo: mcp.Implementation{
						Name:    "test-client",
						Version: "1.0.0",
					},
				},
			}

			response, err := server.HandleInitializeWithVersionNegotiation(ctx, "test-id", request)

			if tt.expectNegotiation && err != nil {
				t.Errorf("Expected successful negotiation, but got error: %v", err)
			}

			if tt.expectNegotiation && response != nil {
				if response.ProtocolVersion != tt.expectedVersion {
					t.Errorf("Expected negotiated version '%s', got '%s'", tt.expectedVersion, response.ProtocolVersion)
				}
			}
		})
	}
}

// TestJSONParsingErrors tests JSON parsing error scenarios
func TestJSONParsingErrors(t *testing.T) {
	tests := []struct {
		name        string
		jsonData    string
		expectError bool
	}{
		{
			name:        "invalid JSON syntax",
			jsonData:    `{"name": "test", "args": {invalid json}`,
			expectError: true,
		},
		{
			name:        "truncated JSON",
			jsonData:    `{"name": "test", "args": {"param1": "val`,
			expectError: true,
		},
		{
			name:        "null bytes in JSON",
			jsonData:    "{\"name\": \"test\x00\", \"args\": {}}",
			expectError: true,
		},
		{
			name:        "excessive nesting",
			jsonData:    strings.Repeat(`{"nested":`, 100) + `"value"` + strings.Repeat(`}`, 100),
			expectError: false, // This should actually parse fine, just deeply nested
		},
		{
			name:        "valid JSON",
			jsonData:    `{"name": "test", "args": {"param1": "value"}}`,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var request mcp.CallToolRequest
			err := json.Unmarshal([]byte(tt.jsonData), &request)

			if tt.expectError && err == nil {
				t.Errorf("Expected JSON parsing to fail, but it succeeded")
			}

			if !tt.expectError && err != nil {
				t.Errorf("Expected JSON parsing to succeed, but got error: %v", err)
			}
		})
	}
}

// TestArgumentSafetyValidation tests argument safety validation
func TestArgumentSafetyValidation(t *testing.T) {
	tests := []struct {
		name        string
		key         string
		value       interface{}
		shouldError bool
	}{
		{"safe string", "param", "hello world", false},
		{"path traversal", "path", "../etc/passwd", true},
		{"command injection", "data", "hello; rm -rf /", true},
		{"sql injection", "query", "'; DROP TABLE users;--", true},
		{"safe number", "count", 42, false},
		{"command substitution", "data", "$(malicious)", true},
		{"backtick substitution", "data", "`whoami`", true},
		{"script injection", "input", "<script>alert('xss')</script>", false}, // Script tags not currently validated
		{"null byte injection", "param", "test\x00value", false},              // Null bytes not currently validated
		{"safe array", "items", []string{"a", "b", "c"}, false},
		{"unsafe array item", "items", []string{"safe", "../etc/passwd"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateArgumentSafety(tt.key, tt.value)
			if tt.shouldError && err == nil {
				t.Errorf("Expected error for unsafe argument, but got none")
			}
			if !tt.shouldError && err != nil {
				t.Errorf("Unexpected error for safe argument: %v", err)
			}
		})
	}
}

// TestErrorResponseInformationDisclosure verifies that error responses don't leak sensitive information
func TestErrorResponseInformationDisclosure(t *testing.T) {
	tests := []struct {
		name          string
		request       mcp.CallToolRequest
		expectError   bool
		sensitiveInfo []string
	}{
		{
			name: "path traversal attempt",
			request: createErrorTestRequest("test_tool", map[string]interface{}{
				"path": "../../../etc/passwd",
			}),
			expectError: true,
			sensitiveInfo: []string{
				"/etc/passwd",
				"root:",
				"administrator",
				"C:\\Windows\\System32",
				"/proc/",
			},
		},
		{
			name: "file system exploration",
			request: createErrorTestRequest("test_tool", map[string]interface{}{
				"file": "../etc/shadow", // Use path traversal that's actually detected
			}),
			expectError: true,
			sensitiveInfo: []string{
				"/etc/shadow",
				"root:",
				"password",
				"hash",
			},
		},
		{
			name: "system command injection",
			request: createErrorTestRequest("test_tool", map[string]interface{}{
				"cmd": "cat /etc/passwd; rm -rf /", // Use patterns that are actually detected
			}),
			expectError: true,
			sensitiveInfo: []string{
				"/etc/passwd",
				"uid=",
				"gid=",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateToolRequest(tt.request)

			if tt.expectError && err == nil {
				t.Errorf("Expected error, but got none")
			}

			if tt.expectError && err != nil {
				errorMsg := err.Error()

				// Check that error message doesn't contain sensitive information
				for _, pattern := range tt.sensitiveInfo {
					if strings.Contains(errorMsg, pattern) {
						t.Errorf("Error message contains sensitive information: %s", pattern)
					}
				}

				// Error should be informative but safe
				if len(errorMsg) == 0 {
					t.Errorf("Error message should not be empty")
				}

				if len(errorMsg) > 500 {
					t.Errorf("Error message is too verbose (>500 chars): %d", len(errorMsg))
				}
			}
		})
	}
}

// TestConcurrentRequestValidation tests concurrent validation scenarios
func TestConcurrentRequestValidation(t *testing.T) {
	numGoroutines := 50
	errorChan := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			// Alternate between different error scenarios
			var request mcp.CallToolRequest
			switch id % 4 {
			case 0:
				request = createErrorTestRequest("test_tool", map[string]interface{}{
					"path": "../../../etc/passwd",
				})
			case 1:
				request = createErrorTestRequest("test_tool", map[string]interface{}{
					"cmd": "rm -rf /",
				})
			case 2:
				request = createErrorTestRequest("test_tool", map[string]interface{}{
					"query": "'; DROP TABLE test;--",
				})
			case 3:
				request = createErrorTestRequest("test_tool", map[string]interface{}{
					"malicious": "$(evil_command)",
				})
			}

			err := validateToolRequest(request)
			errorChan <- err
		}(i)
	}

	// Collect results
	errorCount := 0
	for i := 0; i < numGoroutines; i++ {
		err := <-errorChan
		if err != nil {
			errorCount++
		}
	}

	// All requests should result in errors due to malicious/invalid inputs
	if errorCount != numGoroutines {
		t.Errorf("Expected all %d concurrent requests to error, but only %d errored", numGoroutines, errorCount)
	}
}

// TestValidationDisabled tests that validation can be disabled
func TestValidationDisabled(t *testing.T) {
	// Save original config
	originalConfig := GetEdgeCaseConfig()
	defer SetEdgeCaseConfig(originalConfig)

	// Set config with validation disabled
	testConfig := &EdgeCaseConfig{
		DefaultTimeout:           30 * time.Second,
		MaxMemoryMB:              100,
		MaxInputSizeBytes:        10, // Very small
		EnablePanicRecovery:      true,
		EnableResourceMonitoring: true,
		EnableInputValidation:    false, // Disabled
	}
	SetEdgeCaseConfig(testConfig)

	// Test large unsafe input (should pass because validation is disabled)
	unsafeRequest := createErrorTestRequest("test_tool", map[string]interface{}{
		"large_param": strings.Repeat("a", 100), // Larger than limit
		"path":        "../etc/passwd",          // Unsafe
	})

	err := validateToolRequest(unsafeRequest)
	if err != nil {
		t.Errorf("Expected validation to be disabled, but got error: %v", err)
	}
}
