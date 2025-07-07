package mcpserver

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewContextGatherer(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	assert.NotNil(t, cg)
	assert.Equal(t, logger, cg.structuredLogger)
	assert.Equal(t, 3, cg.maxRetries)
	assert.Equal(t, time.Second, cg.retryDelay)
}

func TestValidateContextRequest(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	tests := []struct {
		name        string
		request     *ContextRequest
		expectError bool
	}{
		{
			name:        "nil request",
			request:     nil,
			expectError: true,
		},
		{
			name: "empty resource type",
			request: &ContextRequest{
				ResourceType: "",
				ResourceID:   "test-id",
			},
			expectError: true,
		},
		{
			name: "empty resource ID",
			request: &ContextRequest{
				ResourceType: "environment",
				ResourceID:   "",
			},
			expectError: true,
		},
		{
			name: "invalid resource type",
			request: &ContextRequest{
				ResourceType: "invalid",
				ResourceID:   "test-id",
			},
			expectError: true,
		},
		{
			name: "valid request",
			request: &ContextRequest{
				ResourceType: "environment",
				ResourceID:   "test-id",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := cg.validateContextRequest(tt.request)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGatherContext_Environment(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	request := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "test-env",
	}

	ctx := context.Background()
	response, err := cg.GatherContext(ctx, request)

	require.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "environment", response.ResourceType)
	assert.Equal(t, "test-env", response.ResourceID)
	assert.Equal(t, "complete", response.Status)
	assert.NotEmpty(t, response.Data)
	assert.Contains(t, response.Data, "id")
	assert.Contains(t, response.Data, "config")
	assert.Contains(t, response.Data, "services")
}

func TestGatherContext_Repository(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	request := &ContextRequest{
		ResourceType: "repository",
		ResourceID:   "/test/repo",
	}

	ctx := context.Background()
	response, err := cg.GatherContext(ctx, request)

	require.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "repository", response.ResourceType)
	assert.Equal(t, "/test/repo", response.ResourceID)
	assert.Equal(t, "complete", response.Status)
	assert.NotEmpty(t, response.Data)
	assert.Contains(t, response.Data, "path")
	assert.Contains(t, response.Data, "type")
	assert.Contains(t, response.Data, "dirty")
	assert.Contains(t, response.Data, "branch")
}

func TestGatherContext_Service(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	request := &ContextRequest{
		ResourceType: "service",
		ResourceID:   "test-service",
	}

	ctx := context.Background()
	response, err := cg.GatherContext(ctx, request)

	require.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "service", response.ResourceType)
	assert.Equal(t, "test-service", response.ResourceID)
	assert.Equal(t, "complete", response.Status)
	assert.NotEmpty(t, response.Data)
	assert.Contains(t, response.Data, "name")
	assert.Contains(t, response.Data, "status")
	assert.Contains(t, response.Data, "endpoints")
}

func TestGatherContext_File(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	request := &ContextRequest{
		ResourceType: "file",
		ResourceID:   "/test/file.txt",
	}

	ctx := context.Background()
	response, err := cg.GatherContext(ctx, request)

	require.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "file", response.ResourceType)
	assert.Equal(t, "/test/file.txt", response.ResourceID)
	assert.Equal(t, "complete", response.Status)
	assert.NotEmpty(t, response.Data)
	assert.Contains(t, response.Data, "path")
	assert.Contains(t, response.Data, "exists")
	assert.Contains(t, response.Data, "size")
}

func TestGatherContext_Command(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	request := &ContextRequest{
		ResourceType: "command",
		ResourceID:   "ls -la",
	}

	ctx := context.Background()
	response, err := cg.GatherContext(ctx, request)

	require.NoError(t, err)
	assert.NotNil(t, response)
	assert.Equal(t, "command", response.ResourceType)
	assert.Equal(t, "ls -la", response.ResourceID)
	assert.Equal(t, "complete", response.Status)
	assert.NotEmpty(t, response.Data)
	assert.Contains(t, response.Data, "command")
	assert.Contains(t, response.Data, "status")
	assert.Contains(t, response.Data, "exit_code")
	assert.Contains(t, response.Data, "stdout")
}

func TestParseMalformedRequest_ValidJSON(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	validJSON := `{"resource_type": "environment", "resource_id": "test-env"}`
	data := []byte(validJSON)

	ctx := context.Background()
	request, err := cg.ParseMalformedRequest(ctx, data)

	require.NoError(t, err)
	assert.NotNil(t, request)
	assert.Equal(t, "environment", request.ResourceType)
	assert.Equal(t, "test-env", request.ResourceID)
}

func TestParseMalformedRequest_MalformedJSON(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	malformedJSON := `{"resource_type": "environment", "resource_id": "test-env", "bad_json": }`
	data := []byte(malformedJSON)

	ctx := context.Background()
	request, err := cg.ParseMalformedRequest(ctx, data)

	// This should fail as the string parsing fallback won't work for this case
	assert.Error(t, err)
	assert.Nil(t, request)
}

func TestParseMalformedRequest_StringParsing(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	// Simulate malformed JSON that can be parsed with string extraction
	malformedData := `resource_type": "environment" resource_id": "test-env"`
	data := []byte(malformedData)

	ctx := context.Background()
	request, err := cg.ParseMalformedRequest(ctx, data)

	require.NoError(t, err)
	assert.NotNil(t, request)
	assert.Equal(t, "environment", request.ResourceType)
	assert.Equal(t, "test-env", request.ResourceID)
}

func TestHandleMissingData(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	ctx := context.Background()

	tests := []struct {
		resourceType string
		field        string
		expected     interface{}
	}{
		{"environment", "status", "unknown"},
		{"environment", "services", []interface{}{}},
		{"repository", "dirty", false},
		{"repository", "branch", "main"},
		{"service", "status", "unknown"},
		{"service", "endpoints", []interface{}{}},
		{"file", "exists", false},
		{"file", "size", -1},
		{"command", "status", "unknown"},
		{"command", "exit_code", -1},
		{"command", "stdout", ""},
		{"invalid", "field", nil},
	}

	for _, tt := range tests {
		t.Run(tt.resourceType+"_"+tt.field, func(t *testing.T) {
			result := cg.HandleMissingData(ctx, tt.resourceType, tt.field)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetHealthStatus(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	status := cg.GetHealthStatus()

	assert.Equal(t, "context_gatherer", status["service"])
	assert.Equal(t, "healthy", status["status"])
	assert.Equal(t, 3, status["max_retries"])
	assert.Equal(t, time.Second.String(), status["retry_delay"])
}

func TestWithRetry_Success(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	ctx := context.Background()
	callCount := 0

	err := cg.withRetry(ctx, "test_operation", func() error {
		callCount++
		return nil // Success on first attempt
	})

	assert.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

func TestWithRetry_FailureWithRecovery(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)
	cg.retryDelay = time.Millisecond // Speed up test

	ctx := context.Background()
	callCount := 0

	err := cg.withRetry(ctx, "test_operation", func() error {
		callCount++
		if callCount < 2 {
			return assert.AnError // Fail first attempt
		}
		return nil // Success on second attempt
	})

	assert.NoError(t, err)
	assert.Equal(t, 2, callCount)
}

func TestWithRetry_AllAttemptsFailure(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)
	cg.retryDelay = time.Millisecond // Speed up test

	ctx := context.Background()
	callCount := 0

	err := cg.withRetry(ctx, "test_operation", func() error {
		callCount++
		return assert.AnError // Always fail
	})

	assert.Error(t, err)
	assert.Equal(t, 4, callCount) // maxRetries + 1 initial attempt
}

func TestWithRetry_ContextCancellation(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)
	cg.retryDelay = time.Second // Long delay

	ctx, cancel := context.WithCancel(context.Background())
	callCount := 0

	go func() {
		time.Sleep(time.Millisecond * 10)
		cancel()
	}()

	err := cg.withRetry(ctx, "test_operation", func() error {
		callCount++
		return assert.AnError // Always fail to trigger retry
	})

	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
	assert.Equal(t, 1, callCount) // Should only be called once before context cancellation
}

func TestGatherContext_InvalidResourceType(t *testing.T) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	request := &ContextRequest{
		ResourceType: "invalid",
		ResourceID:   "test-id",
	}

	ctx := context.Background()
	_, err := cg.GatherContext(ctx, request)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid resource_type")
}

func TestGatherContext_NilLogger(t *testing.T) {
	cg := &ContextGatherer{
		structuredLogger: nil,
		maxRetries:       3,
		retryDelay:       time.Second,
	}

	request := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "test-env",
	}

	ctx := context.Background()
	_, err := cg.GatherContext(ctx, request)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "structured logger not initialized")
}

// Benchmark tests
func BenchmarkGatherContext_Environment(b *testing.B) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	request := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "test-env",
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := cg.GatherContext(ctx, request)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseMalformedRequest_ValidJSON(b *testing.B) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	validJSON := `{"resource_type": "environment", "resource_id": "test-env"}`
	data := []byte(validJSON)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := cg.ParseMalformedRequest(ctx, data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHandleMissingData(b *testing.B) {
	logger := NewStructuredLogger("test", "1.0.0")
	cg := NewContextGatherer(logger)

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cg.HandleMissingData(ctx, "environment", "status")
	}
}
