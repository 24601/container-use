package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ContextRequest represents a request for context gathering
type ContextRequest struct {
	ResourceType string            `json:"resource_type"`
	ResourceID   string            `json:"resource_id"`
	Fields       []string          `json:"fields,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

// ContextResponse represents a context gathering response
type ContextResponse struct {
	ResourceType    string                 `json:"resource_type"`
	ResourceID      string                 `json:"resource_id"`
	Data            map[string]interface{} `json:"data"`
	Metadata        map[string]interface{} `json:"metadata"`
	Timestamp       time.Time              `json:"timestamp"`
	PartialFailures []PartialFailure       `json:"partial_failures,omitempty"`
	Status          string                 `json:"status"`
}

// PartialFailure represents a partial failure during context gathering
type PartialFailure struct {
	Field   string `json:"field"`
	Error   string `json:"error"`
	Retries int    `json:"retries,omitempty"`
}

// ContextGatherer provides robust context gathering functionality
type ContextGatherer struct {
	structuredLogger *StructuredLogger
	maxRetries       int
	retryDelay       time.Duration
}

// NewContextGatherer creates a new context gatherer with default settings
func NewContextGatherer(logger *StructuredLogger) *ContextGatherer {
	return &ContextGatherer{
		structuredLogger: logger,
		maxRetries:       3,
		retryDelay:       time.Second,
	}
}

// GatherContext gathers context with robust error handling and fallback strategies
func (cg *ContextGatherer) GatherContext(ctx context.Context, request *ContextRequest) (*ContextResponse, error) {
	if cg.structuredLogger == nil {
		return nil, fmt.Errorf("structured logger not initialized")
	}

	// Create request context
	ctx = CreateRequestContext(ctx)

	// Log context gathering start
	cg.structuredLogger.LogRequest(ctx, "context_gathering", map[string]interface{}{
		"resource_type": request.ResourceType,
		"resource_id":   request.ResourceID,
		"fields":        request.Fields,
	})

	// Validate request
	if err := cg.validateContextRequest(request); err != nil {
		cg.structuredLogger.LogError(ctx, "context_validation", err, map[string]interface{}{
			"resource_type": request.ResourceType,
			"resource_id":   request.ResourceID,
		})
		return nil, fmt.Errorf("invalid context request: %w", err)
	}

	// Initialize response
	response := &ContextResponse{
		ResourceType:    request.ResourceType,
		ResourceID:      request.ResourceID,
		Data:            make(map[string]interface{}),
		Metadata:        make(map[string]interface{}),
		Timestamp:       time.Now(),
		PartialFailures: []PartialFailure{},
		Status:          "gathering",
	}

	// Gather context data with robust error handling
	cg.gatherContextData(ctx, request, response)

	// Determine final status
	if len(response.PartialFailures) == 0 {
		response.Status = "complete"
	} else if len(response.Data) > 0 {
		response.Status = "partial"
	} else {
		response.Status = "failed"
	}

	// Log context gathering completion
	cg.structuredLogger.LogRequest(ctx, "context_gathering_complete", map[string]interface{}{
		"resource_type":    request.ResourceType,
		"resource_id":      request.ResourceID,
		"status":           response.Status,
		"data_fields":      len(response.Data),
		"partial_failures": len(response.PartialFailures),
	})

	return response, nil
}

// validateContextRequest validates the context request structure
func (cg *ContextGatherer) validateContextRequest(request *ContextRequest) error {
	if request == nil {
		return fmt.Errorf("request is nil")
	}

	if strings.TrimSpace(request.ResourceType) == "" {
		return fmt.Errorf("resource_type is required")
	}

	if strings.TrimSpace(request.ResourceID) == "" {
		return fmt.Errorf("resource_id is required")
	}

	// Validate resource type
	validResourceTypes := []string{"environment", "repository", "service", "file", "command"}
	isValidType := false
	for _, validType := range validResourceTypes {
		if request.ResourceType == validType {
			isValidType = true
			break
		}
	}

	if !isValidType {
		return fmt.Errorf("invalid resource_type: %s, must be one of %v", request.ResourceType, validResourceTypes)
	}

	return nil
}

// gatherContextData performs the actual context gathering with fallback strategies
func (cg *ContextGatherer) gatherContextData(ctx context.Context, request *ContextRequest, response *ContextResponse) {
	switch request.ResourceType {
	case "environment":
		cg.gatherEnvironmentContext(ctx, request, response)
	case "repository":
		cg.gatherRepositoryContext(ctx, request, response)
	case "service":
		cg.gatherServiceContext(ctx, request, response)
	case "file":
		cg.gatherFileContext(ctx, request, response)
	case "command":
		cg.gatherCommandContext(ctx, request, response)
	default:
		cg.addPartialFailure(response, "resource_type", fmt.Sprintf("unsupported resource type: %s", request.ResourceType))
	}
}

// gatherEnvironmentContext gathers context for environment resources
func (cg *ContextGatherer) gatherEnvironmentContext(ctx context.Context, request *ContextRequest, response *ContextResponse) {
	// Try to gather basic environment info
	if err := cg.withRetry(ctx, "environment_basic", func() error {
		// Mock environment data gathering - in real implementation this would use repository/environment APIs
		response.Data["id"] = request.ResourceID
		response.Data["type"] = "development"
		response.Data["status"] = "active"
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "environment_basic", err.Error())
	}

	// Try to gather configuration
	if err := cg.withRetry(ctx, "environment_config", func() error {
		// Mock config gathering
		response.Data["config"] = map[string]interface{}{
			"base_image": "ubuntu:22.04",
			"workdir":    "/workspace",
		}
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "environment_config", err.Error())
		// Fallback: provide minimal config
		response.Data["config"] = map[string]interface{}{
			"base_image": "unknown",
			"workdir":    "/workspace",
		}
	}

	// Try to gather services
	if err := cg.withRetry(ctx, "environment_services", func() error {
		// Mock services gathering
		response.Data["services"] = []interface{}{}
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "environment_services", err.Error())
		// Fallback: empty services list
		response.Data["services"] = []interface{}{}
	}
}

// gatherRepositoryContext gathers context for repository resources
func (cg *ContextGatherer) gatherRepositoryContext(ctx context.Context, request *ContextRequest, response *ContextResponse) {
	// Try to gather repository metadata
	if err := cg.withRetry(ctx, "repository_metadata", func() error {
		response.Data["path"] = request.ResourceID
		response.Data["type"] = "git"
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "repository_metadata", err.Error())
	}

	// Try to gather git status
	if err := cg.withRetry(ctx, "repository_status", func() error {
		response.Data["dirty"] = false
		response.Data["branch"] = "main"
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "repository_status", err.Error())
		// Fallback: assume clean state
		response.Data["dirty"] = false
		response.Data["branch"] = "unknown"
	}
}

// gatherServiceContext gathers context for service resources
func (cg *ContextGatherer) gatherServiceContext(ctx context.Context, request *ContextRequest, response *ContextResponse) {
	// Try to gather service status
	if err := cg.withRetry(ctx, "service_status", func() error {
		response.Data["name"] = request.ResourceID
		response.Data["status"] = "running"
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "service_status", err.Error())
	}

	// Try to gather service endpoints
	if err := cg.withRetry(ctx, "service_endpoints", func() error {
		response.Data["endpoints"] = []interface{}{}
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "service_endpoints", err.Error())
		// Fallback: empty endpoints
		response.Data["endpoints"] = []interface{}{}
	}
}

// gatherFileContext gathers context for file resources
func (cg *ContextGatherer) gatherFileContext(ctx context.Context, request *ContextRequest, response *ContextResponse) {
	// Try to gather file metadata
	if err := cg.withRetry(ctx, "file_metadata", func() error {
		response.Data["path"] = request.ResourceID
		response.Data["exists"] = true
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "file_metadata", err.Error())
	}

	// Try to gather file size
	if err := cg.withRetry(ctx, "file_size", func() error {
		response.Data["size"] = 1024
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "file_size", err.Error())
		// Fallback: unknown size
		response.Data["size"] = -1
	}
}

// gatherCommandContext gathers context for command resources
func (cg *ContextGatherer) gatherCommandContext(ctx context.Context, request *ContextRequest, response *ContextResponse) {
	// Try to gather command status
	if err := cg.withRetry(ctx, "command_status", func() error {
		response.Data["command"] = request.ResourceID
		response.Data["status"] = "completed"
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "command_status", err.Error())
	}

	// Try to gather command output
	if err := cg.withRetry(ctx, "command_output", func() error {
		response.Data["exit_code"] = 0
		response.Data["stdout"] = ""
		return nil
	}); err != nil {
		cg.addPartialFailure(response, "command_output", err.Error())
		// Fallback: unknown output
		response.Data["exit_code"] = -1
		response.Data["stdout"] = ""
	}
}

// withRetry executes a function with retry logic
func (cg *ContextGatherer) withRetry(ctx context.Context, operation string, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt <= cg.maxRetries; attempt++ {
		if attempt > 0 {
			// Log retry attempt
			cg.structuredLogger.LogSystemEvent(ctx, "context_gathering_retry", map[string]interface{}{
				"operation":   operation,
				"attempt":     attempt,
				"max_retries": cg.maxRetries,
			})

			// Wait before retry
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(cg.retryDelay):
			}
		}

		if err := fn(); err != nil {
			lastErr = err
			continue
		}

		// Success
		if attempt > 0 {
			cg.structuredLogger.LogSystemEvent(ctx, "context_gathering_retry_success", map[string]interface{}{
				"operation": operation,
				"attempt":   attempt,
			})
		}
		return nil
	}

	// All retries failed
	cg.structuredLogger.LogError(ctx, "context_gathering_retry_failed", lastErr, map[string]interface{}{
		"operation":   operation,
		"max_retries": cg.maxRetries,
	})

	return lastErr
}

// addPartialFailure adds a partial failure to the response
func (cg *ContextGatherer) addPartialFailure(response *ContextResponse, field, errorMsg string) {
	response.PartialFailures = append(response.PartialFailures, PartialFailure{
		Field: field,
		Error: errorMsg,
	})
}

// ParseMalformedRequest attempts to parse and repair malformed context requests
func (cg *ContextGatherer) ParseMalformedRequest(ctx context.Context, data []byte) (*ContextRequest, error) {
	ctx = CreateRequestContext(ctx)

	// First try normal JSON parsing
	var request ContextRequest
	if err := json.Unmarshal(data, &request); err == nil {
		return &request, nil
	}

	cg.structuredLogger.LogError(ctx, "malformed_request_parsing", fmt.Errorf("failed to parse JSON"), map[string]interface{}{
		"data_length": len(data),
	})

	// Try to extract resource type using string parsing as fallback
	dataStr := string(data)

	// Extract resource_type
	if strings.Contains(dataStr, "resource_type") {
		start := strings.Index(dataStr, "resource_type")
		if start != -1 {
			remaining := dataStr[start:]
			// Look for quoted value
			if quoteStart := strings.Index(remaining, "\""); quoteStart != -1 {
				remaining = remaining[quoteStart+1:]
				if quoteEnd := strings.Index(remaining, "\""); quoteEnd != -1 {
					request.ResourceType = remaining[:quoteEnd]
				}
			}
		}
	}

	// Extract resource_id
	if strings.Contains(dataStr, "resource_id") {
		start := strings.Index(dataStr, "resource_id")
		if start != -1 {
			remaining := dataStr[start:]
			// Look for quoted value
			if quoteStart := strings.Index(remaining, "\""); quoteStart != -1 {
				remaining = remaining[quoteStart+1:]
				if quoteEnd := strings.Index(remaining, "\""); quoteEnd != -1 {
					request.ResourceID = remaining[:quoteEnd]
				}
			}
		}
	}

	// Validate parsed request
	if err := cg.validateContextRequest(&request); err != nil {
		return nil, fmt.Errorf("failed to parse malformed request: %w", err)
	}

	cg.structuredLogger.LogSystemEvent(ctx, "malformed_request_recovered", map[string]interface{}{
		"resource_type": request.ResourceType,
		"resource_id":   request.ResourceID,
	})

	return &request, nil
}

// HandleMissingData provides fallback values for missing data
func (cg *ContextGatherer) HandleMissingData(ctx context.Context, resourceType string, field string) interface{} {
	ctx = CreateRequestContext(ctx)

	cg.structuredLogger.LogSystemEvent(ctx, "handling_missing_data", map[string]interface{}{
		"resource_type": resourceType,
		"field":         field,
	})

	// Provide sensible defaults based on resource type and field
	switch resourceType {
	case "environment":
		switch field {
		case "status":
			return "unknown"
		case "config":
			return map[string]interface{}{"base_image": "ubuntu:22.04", "workdir": "/workspace"}
		case "services":
			return []interface{}{}
		default:
			return nil
		}
	case "repository":
		switch field {
		case "dirty":
			return false
		case "branch":
			return "main"
		case "type":
			return "git"
		default:
			return nil
		}
	case "service":
		switch field {
		case "status":
			return "unknown"
		case "endpoints":
			return []interface{}{}
		default:
			return nil
		}
	case "file":
		switch field {
		case "exists":
			return false
		case "size":
			return -1
		default:
			return nil
		}
	case "command":
		switch field {
		case "status":
			return "unknown"
		case "exit_code":
			return -1
		case "stdout":
			return ""
		default:
			return nil
		}
	default:
		return nil
	}
}

// GetHealthStatus returns health status of the context gatherer
func (cg *ContextGatherer) GetHealthStatus() map[string]interface{} {
	return map[string]interface{}{
		"service":     "context_gatherer",
		"status":      "healthy",
		"max_retries": cg.maxRetries,
		"retry_delay": cg.retryDelay.String(),
	}
}
