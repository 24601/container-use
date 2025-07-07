package mcpserver

import (
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// Simple working tests for edge case functionality

func TestDefaultEdgeCaseConfig(t *testing.T) {
	config := DefaultEdgeCaseConfig()

	if config.DefaultTimeout != 30*time.Second {
		t.Errorf("Expected default timeout of 30s, got %v", config.DefaultTimeout)
	}

	if config.MaxMemoryMB != 100 {
		t.Errorf("Expected max memory of 100MB, got %d", config.MaxMemoryMB)
	}

	if config.MaxInputSizeBytes != 1024*1024 {
		t.Errorf("Expected max input size of 1MB, got %d", config.MaxInputSizeBytes)
	}

	if !config.EnablePanicRecovery {
		t.Error("Expected panic recovery to be enabled by default")
	}

	if !config.EnableResourceMonitoring {
		t.Error("Expected resource monitoring to be enabled by default")
	}

	if !config.EnableInputValidation {
		t.Error("Expected input validation to be enabled by default")
	}
}

func TestSetGetEdgeCaseConfig(t *testing.T) {
	// Save original config
	originalConfig := GetEdgeCaseConfig()
	defer SetEdgeCaseConfig(originalConfig)

	// Create test config
	testConfig := &EdgeCaseConfig{
		DefaultTimeout:           60 * time.Second,
		MaxMemoryMB:              200,
		MaxInputSizeBytes:        2 * 1024 * 1024,
		EnablePanicRecovery:      false,
		EnableResourceMonitoring: false,
		EnableInputValidation:    false,
	}

	// Set and verify
	SetEdgeCaseConfig(testConfig)
	currentConfig := GetEdgeCaseConfig()

	if currentConfig.DefaultTimeout != testConfig.DefaultTimeout {
		t.Errorf("Expected timeout %v, got %v", testConfig.DefaultTimeout, currentConfig.DefaultTimeout)
	}

	if currentConfig.MaxMemoryMB != testConfig.MaxMemoryMB {
		t.Errorf("Expected max memory %d, got %d", testConfig.MaxMemoryMB, currentConfig.MaxMemoryMB)
	}
}

func TestValidateArgumentSafety(t *testing.T) {
	tests := []struct {
		name        string
		key         string
		value       interface{}
		shouldError bool
	}{
		{"safe string", "param", "hello world", false},
		{"path traversal", "path", "../etc/passwd", true},
		{"command injection", "data", "hello; rm -rf /", true},
		{"legitimate command", "command", "ls -la | grep test", false}, // Should be allowed in command context
		{"sql injection", "query", "'; DROP TABLE users;--", true},
		{"safe number", "count", 42, false},
		{"command substitution", "data", "$(malicious)", true},
		{"backtick substitution", "data", "`whoami`", true},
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

// createTestRequest creates a real mcp.CallToolRequest for testing
func createTestRequest(args map[string]interface{}) mcp.CallToolRequest {
	return mcp.CallToolRequest{
		Params: struct {
			Name      string    `json:"name"`
			Arguments any       `json:"arguments,omitempty"`
			Meta      *mcp.Meta `json:"_meta,omitempty"`
		}{
			Name:      "test_tool",
			Arguments: args,
		},
	}
}

func TestValidateToolRequestSize(t *testing.T) {
	// Save original config
	originalConfig := GetEdgeCaseConfig()
	defer SetEdgeCaseConfig(originalConfig)

	// Set test config with small limits
	testConfig := &EdgeCaseConfig{
		DefaultTimeout:           30 * time.Second,
		MaxMemoryMB:              100,
		MaxInputSizeBytes:        50, // Very small for testing
		EnablePanicRecovery:      true,
		EnableResourceMonitoring: true,
		EnableInputValidation:    true,
	}
	SetEdgeCaseConfig(testConfig)

	// Test small input (should pass)
	smallRequest := createTestRequest(map[string]interface{}{
		"param1": "small",
		"param2": "value",
	})

	err := validateToolRequest(smallRequest)
	if err != nil {
		t.Errorf("Expected small input to pass validation, got error: %v", err)
	}

	// Test large input (should fail)
	largeRequest := createTestRequest(map[string]interface{}{
		"param1": strings.Repeat("a", 30),
		"param2": strings.Repeat("b", 30), // Total > 50 bytes
	})

	err = validateToolRequest(largeRequest)
	if err == nil {
		t.Error("Expected large input to fail validation")
	}
	if err != nil && !strings.Contains(err.Error(), "input size") {
		t.Errorf("Expected input size error, got: %v", err)
	}
}

func TestValidateToolRequestSafety(t *testing.T) {
	// Save original config
	originalConfig := GetEdgeCaseConfig()
	defer SetEdgeCaseConfig(originalConfig)

	// Set test config
	testConfig := &EdgeCaseConfig{
		DefaultTimeout:           30 * time.Second,
		MaxMemoryMB:              100,
		MaxInputSizeBytes:        1024 * 1024,
		EnablePanicRecovery:      true,
		EnableResourceMonitoring: true,
		EnableInputValidation:    true,
	}
	SetEdgeCaseConfig(testConfig)

	// Test unsafe input (should fail)
	unsafeRequest := createTestRequest(map[string]interface{}{
		"path": "../../../etc/passwd",
	})

	err := validateToolRequest(unsafeRequest)
	if err == nil {
		t.Error("Expected unsafe input to fail validation")
	}
	if err != nil && !strings.Contains(err.Error(), "unsafe argument") {
		t.Errorf("Expected unsafe argument error, got: %v", err)
	}
}

func TestValidateToolRequestDisabled(t *testing.T) {
	// Save original config
	originalConfig := GetEdgeCaseConfig()
	defer SetEdgeCaseConfig(originalConfig)

	// Set test config with validation disabled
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
	unsafeRequest := createTestRequest(map[string]interface{}{
		"large_param": strings.Repeat("a", 100), // Larger than limit
		"path":        "../etc/passwd",          // Unsafe
	})

	err := validateToolRequest(unsafeRequest)
	if err != nil {
		t.Errorf("Expected validation to be disabled, but got error: %v", err)
	}
}

// Benchmark tests
func BenchmarkInputValidation(b *testing.B) {
	request := createTestRequest(map[string]interface{}{
		"param1": "test value",
		"param2": "another value",
		"param3": []string{"a", "b", "c"},
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = validateToolRequest(request)
	}
}

func BenchmarkArgumentSafetyCheck(b *testing.B) {
	testValue := "this is a test value with no dangerous content"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = validateArgumentSafety("param", testValue)
	}
}
