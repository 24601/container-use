package mcpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// RequestIDKey represents the context key for request IDs
type RequestIDKey struct{}

// LogContext contains structured logging context
type LogContext struct {
	RequestID   string                 `json:"request_id"`
	Timestamp   time.Time              `json:"timestamp"`
	Component   string                 `json:"component"`
	Operation   string                 `json:"operation"`
	UserID      string                 `json:"user_id,omitempty"`
	SessionID   string                 `json:"session_id,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Performance *PerformanceMetrics    `json:"performance,omitempty"`
}

// PerformanceMetrics tracks performance data for operations
type PerformanceMetrics struct {
	StartTime      time.Time     `json:"start_time"`
	EndTime        time.Time     `json:"end_time"`
	Duration       time.Duration `json:"duration_ms"`
	MemoryUsage    int64         `json:"memory_usage_bytes,omitempty"`
	GoroutineCount int           `json:"goroutine_count,omitempty"`
}

// StructuredLogger provides enhanced logging capabilities
type StructuredLogger struct {
	logger      *slog.Logger
	serviceName string
	version     string
}

// NewStructuredLogger creates a new structured logger instance
func NewStructuredLogger(serviceName, version string) *StructuredLogger {
	return &StructuredLogger{
		logger:      slog.Default(),
		serviceName: serviceName,
		version:     version,
	}
}

// generateRequestID generates a unique request ID
func generateRequestID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// WithRequestID adds a request ID to the context
func WithRequestID(ctx context.Context) context.Context {
	requestID := generateRequestID()
	return context.WithValue(ctx, RequestIDKey{}, requestID)
}

// GetRequestID extracts the request ID from context
func GetRequestID(ctx context.Context) string {
	if requestID, ok := ctx.Value(RequestIDKey{}).(string); ok {
		return requestID
	}
	return generateRequestID() // fallback to new ID if not found
}

// LogRequest logs an incoming request with structured context
func (sl *StructuredLogger) LogRequest(ctx context.Context, operation string, details map[string]interface{}) {
	requestID := GetRequestID(ctx)

	logCtx := LogContext{
		RequestID: requestID,
		Timestamp: time.Now().UTC(),
		Component: "mcp_server",
		Operation: operation,
		Metadata:  details,
	}

	sl.logger.InfoContext(ctx, "Request received",
		"request_id", logCtx.RequestID,
		"timestamp", logCtx.Timestamp.Format(time.RFC3339),
		"component", logCtx.Component,
		"operation", logCtx.Operation,
		"service_name", sl.serviceName,
		"service_version", sl.version,
		"details", details,
	)
}

// LogResponse logs a response with structured context
func (sl *StructuredLogger) LogResponse(ctx context.Context, operation string, success bool, details map[string]interface{}, duration time.Duration) {
	requestID := GetRequestID(ctx)

	level := slog.LevelInfo
	status := "success"
	if !success {
		level = slog.LevelError
		status = "error"
	}

	sl.logger.Log(ctx, level, "Request completed",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "mcp_server",
		"operation", operation,
		"status", status,
		"duration_ms", duration.Milliseconds(),
		"service_name", sl.serviceName,
		"service_version", sl.version,
		"details", details,
	)
}

// LogError logs an error with structured context
func (sl *StructuredLogger) LogError(ctx context.Context, operation string, err error, details map[string]interface{}) {
	requestID := GetRequestID(ctx)

	// Get caller information
	_, file, line, ok := runtime.Caller(1)
	if ok {
		if details == nil {
			details = make(map[string]interface{})
		}
		details["source_file"] = file
		details["source_line"] = line
	}

	sl.logger.ErrorContext(ctx, "Operation failed",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "mcp_server",
		"operation", operation,
		"error", err.Error(),
		"error_type", fmt.Sprintf("%T", err),
		"service_name", sl.serviceName,
		"service_version", sl.version,
		"details", details,
	)
}

// LogAuthentication logs authentication events
func (sl *StructuredLogger) LogAuthentication(ctx context.Context, method, principal string, success bool, details map[string]interface{}) {
	requestID := GetRequestID(ctx)

	level := slog.LevelInfo
	if !success {
		level = slog.LevelWarn
	}

	sl.logger.Log(ctx, level, "Authentication event",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "authentication",
		"operation", "authenticate",
		"auth_method", method,
		"principal", principal,
		"success", success,
		"service_name", sl.serviceName,
		"service_version", sl.version,
		"details", details,
	)
}

// LogAuthorization logs authorization events
func (sl *StructuredLogger) LogAuthorization(ctx context.Context, principal, operation, resource string, granted bool, reason string) {
	requestID := GetRequestID(ctx)

	level := slog.LevelInfo
	if !granted {
		level = slog.LevelWarn
	}

	sl.logger.Log(ctx, level, "Authorization event",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "authorization",
		"operation", "authorize",
		"principal", principal,
		"target_operation", operation,
		"target_resource", resource,
		"granted", granted,
		"reason", reason,
		"service_name", sl.serviceName,
		"service_version", sl.version,
	)
}

// LogToolInvocation logs MCP tool invocation with detailed context
func (sl *StructuredLogger) LogToolInvocation(ctx context.Context, toolName string, request mcp.CallToolRequest, startTime time.Time) {
	requestID := GetRequestID(ctx)

	// Extract parameters safely using the GetArguments method
	params := make(map[string]interface{})
	if rawArgs := request.GetArguments(); rawArgs != nil {
		// Convert to map while being careful about sensitive data
		for key, value := range rawArgs {
			// Mask sensitive parameters
			if sl.isSensitiveParameter(key) {
				params[key] = "[REDACTED]"
			} else {
				params[key] = value
			}
		}
	}

	sl.logger.InfoContext(ctx, "Tool invocation started",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "tool_execution",
		"operation", "tool_invoke",
		"tool_name", toolName,
		"tool_params", params,
		"start_time", startTime.UTC().Format(time.RFC3339),
		"service_name", sl.serviceName,
		"service_version", sl.version,
	)
}

// LogToolCompletion logs MCP tool completion with performance metrics
func (sl *StructuredLogger) LogToolCompletion(ctx context.Context, toolName string, success bool, duration time.Duration, result interface{}, err error) {
	requestID := GetRequestID(ctx)

	// Get performance metrics
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	perf := PerformanceMetrics{
		Duration:       duration,
		MemoryUsage:    int64(m.Alloc),
		GoroutineCount: runtime.NumGoroutine(),
	}

	level := slog.LevelInfo
	status := "success"
	errorMsg := ""

	if !success || err != nil {
		level = slog.LevelError
		status = "error"
		if err != nil {
			errorMsg = err.Error()
		}
	}

	// Prepare result summary (avoid logging large results)
	var resultSummary interface{}
	if result != nil {
		resultSummary = sl.summarizeResult(result)
	}

	sl.logger.Log(ctx, level, "Tool invocation completed",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "tool_execution",
		"operation", "tool_complete",
		"tool_name", toolName,
		"status", status,
		"duration_ms", duration.Milliseconds(),
		"memory_usage_bytes", perf.MemoryUsage,
		"goroutine_count", perf.GoroutineCount,
		"result_summary", resultSummary,
		"error", errorMsg,
		"service_name", sl.serviceName,
		"service_version", sl.version,
	)
}

// LogProtocolNegotiation logs protocol version negotiation events
func (sl *StructuredLogger) LogProtocolNegotiation(ctx context.Context, clientVersion, serverVersion, negotiatedVersion string, success bool) {
	requestID := GetRequestID(ctx)

	level := slog.LevelInfo
	if !success {
		level = slog.LevelWarn
	}

	sl.logger.Log(ctx, level, "Protocol negotiation",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "protocol",
		"operation", "version_negotiation",
		"client_version", clientVersion,
		"server_version", serverVersion,
		"negotiated_version", negotiatedVersion,
		"success", success,
		"service_name", sl.serviceName,
		"service_version", sl.version,
	)
}

// LogSystemEvent logs system-level events like startup, shutdown, etc.
func (sl *StructuredLogger) LogSystemEvent(ctx context.Context, event string, details map[string]interface{}) {
	requestID := GetRequestID(ctx)

	sl.logger.InfoContext(ctx, "System event",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "system",
		"operation", event,
		"service_name", sl.serviceName,
		"service_version", sl.version,
		"details", details,
	)
}

// isSensitiveParameter checks if a parameter contains sensitive data
func (sl *StructuredLogger) isSensitiveParameter(key string) bool {
	sensitiveKeys := []string{
		"password", "token", "secret", "key", "auth", "credential",
		"private", "cert", "certificate", "tls",
	}

	keyLower := string(key)
	for _, sensitive := range sensitiveKeys {
		if len(keyLower) >= len(sensitive) {
			for i := 0; i <= len(keyLower)-len(sensitive); i++ {
				if keyLower[i:i+len(sensitive)] == sensitive {
					return true
				}
			}
		}
	}
	return false
}

// summarizeResult creates a safe summary of tool results
func (sl *StructuredLogger) summarizeResult(result interface{}) interface{} {
	switch r := result.(type) {
	case *mcp.CallToolResult:
		return map[string]interface{}{
			"is_error":      r.IsError,
			"has_content":   len(r.Content) > 0,
			"content_count": len(r.Content),
		}
	case map[string]interface{}:
		summary := make(map[string]interface{})
		for k, v := range r {
			if sl.isSensitiveParameter(k) {
				summary[k] = "[REDACTED]"
			} else {
				// Limit the size of logged values
				if str, ok := v.(string); ok && len(str) > 100 {
					summary[k] = str[:100] + "...[TRUNCATED]"
				} else {
					summary[k] = v
				}
			}
		}
		return summary
	default:
		return "result_logged_safely"
	}
}

// CreateRequestContext creates a new context with request ID and structured logging
func CreateRequestContext(parent context.Context) context.Context {
	return WithRequestID(parent)
}

// Global structured logger instance
// LogAudit logs audit events with structured context
func (sl *StructuredLogger) LogAudit(ctx context.Context, operation string, details map[string]interface{}) {
	requestID := GetRequestID(ctx)

	logCtx := LogContext{
		RequestID: requestID,
		Timestamp: time.Now().UTC(),
		Component: "audit",
		Operation: operation,
		Metadata:  details,
	}

	sl.logger.InfoContext(ctx, "Audit event",
		"request_id", logCtx.RequestID,
		"timestamp", logCtx.Timestamp.Format(time.RFC3339),
		"component", logCtx.Component,
		"operation", logCtx.Operation,
		"service_name", sl.serviceName,
		"service_version", sl.version,
		"audit_details", details,
	)
}

// LogWarning logs warning events with structured context
func (sl *StructuredLogger) LogWarning(ctx context.Context, operation string, details map[string]interface{}) {
	requestID := GetRequestID(ctx)

	sl.logger.WarnContext(ctx, "Warning event",
		"request_id", requestID,
		"timestamp", time.Now().UTC().Format(time.RFC3339),
		"component", "validation",
		"operation", operation,
		"service_name", sl.serviceName,
		"service_version", sl.version,
		"details", details,
	)
}

var globalStructuredLogger *StructuredLogger

// InitializeStructuredLogging initializes the global structured logger
func InitializeStructuredLogging(serviceName, version string) {
	globalStructuredLogger = NewStructuredLogger(serviceName, version)
}

// GetStructuredLogger returns the global structured logger
func GetStructuredLogger() *StructuredLogger {
	if globalStructuredLogger == nil {
		globalStructuredLogger = NewStructuredLogger("mcp_server", "1.0.0")
	}
	return globalStructuredLogger
}
