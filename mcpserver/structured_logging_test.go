package mcpserver

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// TestStructuredLogger creates a test logger with custom handler for verification
func createTestLogger(t *testing.T) (*StructuredLogger, *testHandler) {
	handler := &testHandler{logs: make([]testLogEntry, 0)}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	structuredLogger := NewStructuredLogger("test_service", "1.0.0")
	return structuredLogger, handler
}

// testLogEntry represents a captured log entry
type testLogEntry struct {
	Level   slog.Level
	Message string
	Attrs   map[string]interface{}
}

// testHandler captures log entries for testing
type testHandler struct {
	logs []testLogEntry
}

func (h *testHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h *testHandler) Handle(ctx context.Context, record slog.Record) error {
	entry := testLogEntry{
		Level:   record.Level,
		Message: record.Message,
		Attrs:   make(map[string]interface{}),
	}

	record.Attrs(func(attr slog.Attr) bool {
		entry.Attrs[attr.Key] = attr.Value.Any()
		return true
	})

	h.logs = append(h.logs, entry)
	return nil
}

func (h *testHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *testHandler) WithGroup(name string) slog.Handler {
	return h
}

func (h *testHandler) GetLogs() []testLogEntry {
	return h.logs
}

func (h *testHandler) Reset() {
	h.logs = make([]testLogEntry, 0)
}

func TestRequestIDGeneration(t *testing.T) {
	// Test request ID generation
	id1 := generateRequestID()
	id2 := generateRequestID()

	if id1 == id2 {
		t.Error("Request IDs should be unique")
	}

	if len(id1) != 16 { // 8 bytes = 16 hex chars
		t.Errorf("Request ID should be 16 characters, got %d", len(id1))
	}
}

func TestWithRequestID(t *testing.T) {
	ctx := context.Background()
	ctxWithID := WithRequestID(ctx)

	requestID := GetRequestID(ctxWithID)
	if requestID == "" {
		t.Error("Request ID should not be empty")
	}

	// Test fallback when no request ID in context
	fallbackID := GetRequestID(context.Background())
	if fallbackID == "" {
		t.Error("Should generate fallback request ID")
	}
}

func TestLogRequest(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	details := map[string]interface{}{
		"user_id": "test_user",
		"action":  "test_action",
	}

	logger.LogRequest(ctx, "test_operation", details)

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelInfo {
		t.Errorf("Expected INFO level, got %v", entry.Level)
	}

	if entry.Message != "Request received" {
		t.Errorf("Expected 'Request received', got %s", entry.Message)
	}

	// Verify structured fields
	if entry.Attrs["component"] != "mcp_server" {
		t.Errorf("Expected component 'mcp_server', got %v", entry.Attrs["component"])
	}

	if entry.Attrs["operation"] != "test_operation" {
		t.Errorf("Expected operation 'test_operation', got %v", entry.Attrs["operation"])
	}

	if entry.Attrs["service_name"] != "test_service" {
		t.Errorf("Expected service_name 'test_service', got %v", entry.Attrs["service_name"])
	}
}

func TestLogResponse(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	details := map[string]interface{}{
		"result_count": 5,
	}
	duration := 150 * time.Millisecond

	// Test successful response
	logger.LogResponse(ctx, "test_operation", true, details, duration)

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelInfo {
		t.Errorf("Expected INFO level for success, got %v", entry.Level)
	}

	if entry.Attrs["status"] != "success" {
		t.Errorf("Expected status 'success', got %v", entry.Attrs["status"])
	}

	if entry.Attrs["duration_ms"] != int64(150) {
		t.Errorf("Expected duration_ms 150, got %v", entry.Attrs["duration_ms"])
	}

	// Test error response
	handler.Reset()
	logger.LogResponse(ctx, "test_operation", false, details, duration)

	logs = handler.GetLogs()
	entry = logs[0]
	if entry.Level != slog.LevelError {
		t.Errorf("Expected ERROR level for failure, got %v", entry.Level)
	}

	if entry.Attrs["status"] != "error" {
		t.Errorf("Expected status 'error', got %v", entry.Attrs["status"])
	}
}

func TestLogError(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	testErr := errors.New("test error message")
	details := map[string]interface{}{
		"context": "test_context",
	}

	logger.LogError(ctx, "test_operation", testErr, details)

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelError {
		t.Errorf("Expected ERROR level, got %v", entry.Level)
	}

	if entry.Attrs["error"] != "test error message" {
		t.Errorf("Expected error 'test error message', got %v", entry.Attrs["error"])
	}

	if entry.Attrs["error_type"] != "*errors.errorString" {
		t.Errorf("Expected error_type '*errors.errorString', got %v", entry.Attrs["error_type"])
	}

	// Verify source file information is included
	details_map, ok := entry.Attrs["details"].(map[string]interface{})
	if !ok {
		t.Error("Details should be a map")
	} else {
		if details_map["source_file"] == nil {
			t.Error("Source file should be included in details")
		}
		if details_map["source_line"] == nil {
			t.Error("Source line should be included in details")
		}
	}
}

func TestLogAuthentication(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	details := map[string]interface{}{
		"role": "admin",
	}

	// Test successful authentication
	logger.LogAuthentication(ctx, "api_key", "test_user", true, details)

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelInfo {
		t.Errorf("Expected INFO level for success, got %v", entry.Level)
	}

	if entry.Attrs["auth_method"] != "api_key" {
		t.Errorf("Expected auth_method 'api_key', got %v", entry.Attrs["auth_method"])
	}

	if entry.Attrs["principal"] != "test_user" {
		t.Errorf("Expected principal 'test_user', got %v", entry.Attrs["principal"])
	}

	if entry.Attrs["success"] != true {
		t.Errorf("Expected success true, got %v", entry.Attrs["success"])
	}

	// Test failed authentication
	handler.Reset()
	logger.LogAuthentication(ctx, "api_key", "test_user", false, details)

	logs = handler.GetLogs()
	entry = logs[0]
	if entry.Level != slog.LevelWarn {
		t.Errorf("Expected WARN level for failure, got %v", entry.Level)
	}
}

func TestLogAuthorization(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	// Test successful authorization
	logger.LogAuthorization(ctx, "test_user", "read", "file.txt", true, "user has read permission")

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelInfo {
		t.Errorf("Expected INFO level for success, got %v", entry.Level)
	}

	if entry.Attrs["principal"] != "test_user" {
		t.Errorf("Expected principal 'test_user', got %v", entry.Attrs["principal"])
	}

	if entry.Attrs["target_operation"] != "read" {
		t.Errorf("Expected target_operation 'read', got %v", entry.Attrs["target_operation"])
	}

	if entry.Attrs["target_resource"] != "file.txt" {
		t.Errorf("Expected target_resource 'file.txt', got %v", entry.Attrs["target_resource"])
	}

	if entry.Attrs["granted"] != true {
		t.Errorf("Expected granted true, got %v", entry.Attrs["granted"])
	}

	// Test failed authorization
	handler.Reset()
	logger.LogAuthorization(ctx, "test_user", "write", "file.txt", false, "insufficient permissions")

	logs = handler.GetLogs()
	entry = logs[0]
	if entry.Level != slog.LevelWarn {
		t.Errorf("Expected WARN level for failure, got %v", entry.Level)
	}
}

func TestLogToolInvocation(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	request := mcp.CallToolRequest{}
	request.Params.Name = "test_tool"
	request.Params.Arguments = map[string]interface{}{
		"param1":   "value1",
		"password": "secret123", // Should be redacted
	}

	startTime := time.Now()
	logger.LogToolInvocation(ctx, "test_tool", request, startTime)

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelInfo {
		t.Errorf("Expected INFO level, got %v", entry.Level)
	}

	if entry.Attrs["tool_name"] != "test_tool" {
		t.Errorf("Expected tool_name 'test_tool', got %v", entry.Attrs["tool_name"])
	}

	// Verify sensitive parameter is redacted
	params, ok := entry.Attrs["tool_params"].(map[string]interface{})
	if !ok {
		t.Error("tool_params should be a map")
	} else {
		if params["param1"] != "value1" {
			t.Errorf("Expected param1 'value1', got %v", params["param1"])
		}
		if params["password"] != "[REDACTED]" {
			t.Errorf("Expected password '[REDACTED]', got %v", params["password"])
		}
	}
}

func TestLogToolCompletion(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.NewTextContent("Test result"),
		},
		IsError: false,
	}

	duration := 200 * time.Millisecond

	// Test successful completion
	logger.LogToolCompletion(ctx, "test_tool", true, duration, result, nil)

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelInfo {
		t.Errorf("Expected INFO level for success, got %v", entry.Level)
	}

	if entry.Attrs["status"] != "success" {
		t.Errorf("Expected status 'success', got %v", entry.Attrs["status"])
	}

	if entry.Attrs["duration_ms"] != int64(200) {
		t.Errorf("Expected duration_ms 200, got %v", entry.Attrs["duration_ms"])
	}

	// Test failed completion
	handler.Reset()
	testErr := errors.New("tool execution failed")
	logger.LogToolCompletion(ctx, "test_tool", false, duration, nil, testErr)

	logs = handler.GetLogs()
	entry = logs[0]
	if entry.Level != slog.LevelError {
		t.Errorf("Expected ERROR level for failure, got %v", entry.Level)
	}

	if entry.Attrs["status"] != "error" {
		t.Errorf("Expected status 'error', got %v", entry.Attrs["status"])
	}

	if entry.Attrs["error"] != "tool execution failed" {
		t.Errorf("Expected error 'tool execution failed', got %v", entry.Attrs["error"])
	}
}

func TestSensitiveParameterDetection(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")

	testCases := []struct {
		key        string
		shouldMask bool
	}{
		{"password", true},
		{"api_key", true},
		{"secret", true},
		{"token", true},
		{"auth_token", true},
		{"private_key", true},
		{"certificate", true},
		{"username", false},
		{"email", false},
		{"name", false},
		{"config", false},
	}

	for _, tc := range testCases {
		result := logger.isSensitiveParameter(tc.key)
		if result != tc.shouldMask {
			t.Errorf("Key '%s': expected %v, got %v", tc.key, tc.shouldMask, result)
		}
	}
}

func TestResultSummarization(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")

	// Test MCP CallToolResult
	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.NewTextContent("Test result"),
		},
		IsError: false,
	}

	summary := logger.summarizeResult(result)
	summaryMap, ok := summary.(map[string]interface{})
	if !ok {
		t.Error("Summary should be a map for CallToolResult")
	} else {
		if summaryMap["is_error"] != false {
			t.Errorf("Expected is_error false, got %v", summaryMap["is_error"])
		}
		if summaryMap["has_content"] != true {
			t.Errorf("Expected has_content true, got %v", summaryMap["has_content"])
		}
		if summaryMap["content_count"] != 1 {
			t.Errorf("Expected content_count 1, got %v", summaryMap["content_count"])
		}
	}

	// Test map with sensitive data
	mapResult := map[string]interface{}{
		"status": "success",
		"secret": "confidential_data",
		"data":   strings.Repeat("x", 200), // Long string
	}

	summary = logger.summarizeResult(mapResult)
	summaryMap, ok = summary.(map[string]interface{})
	if !ok {
		t.Error("Summary should be a map for map input")
	} else {
		if summaryMap["status"] != "success" {
			t.Errorf("Expected status 'success', got %v", summaryMap["status"])
		}
		if summaryMap["secret"] != "[REDACTED]" {
			t.Errorf("Expected secret '[REDACTED]', got %v", summaryMap["secret"])
		}
		dataStr, ok := summaryMap["data"].(string)
		if !ok || !strings.HasSuffix(dataStr, "...[TRUNCATED]") {
			t.Errorf("Expected truncated data, got %v", summaryMap["data"])
		}
	}
}

func TestProtocolNegotiationLogging(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	// Test successful negotiation
	logger.LogProtocolNegotiation(ctx, "2024-11-05", "2025-06-18", "2024-11-05", true)

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelInfo {
		t.Errorf("Expected INFO level for success, got %v", entry.Level)
	}

	if entry.Attrs["client_version"] != "2024-11-05" {
		t.Errorf("Expected client_version '2024-11-05', got %v", entry.Attrs["client_version"])
	}

	if entry.Attrs["negotiated_version"] != "2024-11-05" {
		t.Errorf("Expected negotiated_version '2024-11-05', got %v", entry.Attrs["negotiated_version"])
	}

	// Test failed negotiation
	handler.Reset()
	logger.LogProtocolNegotiation(ctx, "unknown", "2025-06-18", "2024-11-05", false)

	logs = handler.GetLogs()
	entry = logs[0]
	if entry.Level != slog.LevelWarn {
		t.Errorf("Expected WARN level for failure, got %v", entry.Level)
	}
}

func TestSystemEventLogging(t *testing.T) {
	logger, handler := createTestLogger(t)
	ctx := WithRequestID(context.Background())

	details := map[string]interface{}{
		"version": "1.0.0",
		"config":  "production",
	}

	logger.LogSystemEvent(ctx, "startup", details)

	logs := handler.GetLogs()
	if len(logs) != 1 {
		t.Fatalf("Expected 1 log entry, got %d", len(logs))
	}

	entry := logs[0]
	if entry.Level != slog.LevelInfo {
		t.Errorf("Expected INFO level, got %v", entry.Level)
	}

	if entry.Message != "System event" {
		t.Errorf("Expected 'System event', got %s", entry.Message)
	}

	if entry.Attrs["component"] != "system" {
		t.Errorf("Expected component 'system', got %v", entry.Attrs["component"])
	}

	if entry.Attrs["operation"] != "startup" {
		t.Errorf("Expected operation 'startup', got %v", entry.Attrs["operation"])
	}
}

func TestGlobalLoggerInitialization(t *testing.T) {
	// Reset global logger
	globalStructuredLogger = nil

	// Test auto-initialization
	logger := GetStructuredLogger()
	if logger == nil {
		t.Error("Global logger should not be nil")
	}

	if logger.serviceName != "mcp_server" {
		t.Errorf("Expected service name 'mcp_server', got %s", logger.serviceName)
	}

	if logger.version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got %s", logger.version)
	}

	// Test explicit initialization
	InitializeStructuredLogging("custom_service", "2.0.0")
	logger = GetStructuredLogger()

	if logger.serviceName != "custom_service" {
		t.Errorf("Expected service name 'custom_service', got %s", logger.serviceName)
	}

	if logger.version != "2.0.0" {
		t.Errorf("Expected version '2.0.0', got %s", logger.version)
	}
}

// Benchmark tests for performance validation
func BenchmarkRequestIDGeneration(b *testing.B) {
	for i := 0; i < b.N; i++ {
		generateRequestID()
	}
}

func BenchmarkStructuredLogging(b *testing.B) {
	logger := NewStructuredLogger("bench_service", "1.0.0")
	ctx := WithRequestID(context.Background())

	details := map[string]interface{}{
		"param1": "value1",
		"param2": 42,
		"param3": true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.LogRequest(ctx, "benchmark_operation", details)
	}
}

func BenchmarkToolInvocationLogging(b *testing.B) {
	logger := NewStructuredLogger("bench_service", "1.0.0")
	ctx := WithRequestID(context.Background())

	request := mcp.CallToolRequest{}
	request.Params.Name = "benchmark_tool"
	request.Params.Arguments = map[string]interface{}{
		"param1": "value1",
		"param2": 42,
	}

	result := &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.NewTextContent("Benchmark result"),
		},
		IsError: false,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.LogToolInvocation(ctx, "benchmark_tool", request, time.Now())
		logger.LogToolCompletion(ctx, "benchmark_tool", true, time.Millisecond, result, nil)
	}
}
