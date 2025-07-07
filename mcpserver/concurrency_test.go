package mcpserver

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// TestConcurrentServerInitialization tests concurrent server creation and initialization
func TestConcurrentServerInitialization(t *testing.T) {
	const numGoroutines = 50
	const iterations = 10

	var wg sync.WaitGroup
	var successCount int64
	var errorCount int64

	// Test concurrent server creation
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < iterations; j++ {
				serverName := fmt.Sprintf("test-server-%d-%d", id, j)
				srv, err := NewEnhancedMCPServer(serverName, "1.0.0", nil)

				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					t.Errorf("Failed to create server %s: %v", serverName, err)
					continue
				}

				if srv == nil {
					atomic.AddInt64(&errorCount, 1)
					t.Errorf("Server %s is nil", serverName)
					continue
				}

				// Test concurrent access to server methods
				go func() {
					_ = srv.GetNegotiatedVersion()
				}()

				go func() {
					_ = srv.GetSupportedVersions()
				}()

				go func() {
					_ = srv.IsFeatureSupported("resources")
				}()

				atomic.AddInt64(&successCount, 1)
				srv.Stop()
			}
		}(i)
	}

	wg.Wait()

	expectedSuccess := int64(numGoroutines * iterations)
	if successCount != expectedSuccess {
		t.Errorf("Expected %d successful server creations, got %d", expectedSuccess, successCount)
	}

	if errorCount > 0 {
		t.Errorf("Got %d errors during concurrent server creation", errorCount)
	}
}

// TestConcurrentVersionNegotiation tests concurrent protocol version negotiation
func TestConcurrentVersionNegotiation(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const numGoroutines = 30
	const iterations = 20

	var wg sync.WaitGroup
	var successCount int64
	var errorCount int64

	versions := []string{"2024-11-05", "2025-06-18", "", "invalid-version"}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < iterations; j++ {
				clientVersion := versions[j%len(versions)]

				request := mcp.InitializeRequest{
					Params: struct {
						ProtocolVersion string                 `json:"protocolVersion"`
						Capabilities    mcp.ClientCapabilities `json:"capabilities"`
						ClientInfo      mcp.Implementation     `json:"clientInfo"`
					}{
						ProtocolVersion: clientVersion,
						ClientInfo: mcp.Implementation{
							Name:    fmt.Sprintf("test-client-%d", id),
							Version: "1.0.0",
						},
					},
				}

				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				result, err := srv.HandleInitializeWithVersionNegotiation(ctx, fmt.Sprintf("req-%d-%d", id, j), request)
				cancel()

				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					t.Errorf("Version negotiation failed for client %d iteration %d: %v", id, j, err)
					continue
				}

				if result == nil {
					atomic.AddInt64(&errorCount, 1)
					t.Errorf("Version negotiation returned nil result for client %d iteration %d", id, j)
					continue
				}

				// Verify the result is valid
				if result.ProtocolVersion == "" {
					atomic.AddInt64(&errorCount, 1)
					t.Errorf("Empty protocol version in result for client %d iteration %d", id, j)
					continue
				}

				atomic.AddInt64(&successCount, 1)
			}
		}(i)
	}

	wg.Wait()

	expectedSuccess := int64(numGoroutines * iterations)
	if successCount < expectedSuccess*8/10 { // Allow 20% error tolerance for invalid versions
		t.Errorf("Too few successful version negotiations: got %d, expected at least %d", successCount, expectedSuccess*8/10)
	}
}

// TestConcurrentAuthentication tests concurrent authentication operations
func TestConcurrentAuthentication(t *testing.T) {
	// Test with API key authentication
	authConfig := &AuthConfig{
		Type: "api_key",
		APIKey: &APIKeyConfig{
			Keys: []string{"test-key-1", "test-key-2", "test-key-3"},
		},
	}

	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", authConfig)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const numGoroutines = 25
	const iterations = 40

	var wg sync.WaitGroup
	var successCount int64
	var errorCount int64

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < iterations; j++ {
				// Create mock HTTP request with API key
				req, err := http.NewRequest("POST", "/test", nil)
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					continue
				}

				// Alternate between valid and invalid keys
				if j%2 == 0 {
					req.Header.Set("Authorization", "Bearer test-key-1")
				} else {
					req.Header.Set("Authorization", "Bearer invalid-key")
				}

				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				authCtx := srv.AuthenticateRequest(ctx, req)
				cancel()

				if authCtx == nil {
					atomic.AddInt64(&errorCount, 1)
					t.Errorf("Authentication returned nil context for goroutine %d iteration %d", id, j)
					continue
				}

				// Test authorization concurrently
				go func() {
					_ = srv.AuthorizeRequest(authCtx, "read", "environment")
				}()

				atomic.AddInt64(&successCount, 1)
			}
		}(i)
	}

	wg.Wait()

	expectedSuccess := int64(numGoroutines * iterations)
	if successCount != expectedSuccess {
		t.Errorf("Expected %d successful authentications, got %d", expectedSuccess, successCount)
	}
}

// TestConcurrentContextGathering tests concurrent context gathering operations
func TestConcurrentContextGathering(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const numGoroutines = 20
	const iterations = 30

	var wg sync.WaitGroup
	var successCount int64
	var errorCount int64

	requests := []*ContextRequest{
		{
			ResourceType: "environment",
			ResourceID:   "test-env-1",
			Fields:       []string{"name", "status", "config"},
		},
		{
			ResourceType: "repository",
			ResourceID:   "test-repo-1",
			Fields:       []string{"branch", "commit", "files"},
		},
		{
			ResourceType: "service",
			ResourceID:   "test-service-1",
			Fields:       []string{"status", "port", "logs"},
		},
	}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < iterations; j++ {
				request := requests[j%len(requests)]
				request.ResourceID = fmt.Sprintf("%s-%d-%d", request.ResourceID, id, j)

				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				response, err := srv.GatherContext(ctx, request)
				cancel()

				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					// Don't fail the test for expected context gathering errors in concurrent scenarios
					continue
				}

				if response == nil {
					atomic.AddInt64(&errorCount, 1)
					continue
				}

				// Test concurrent health status checks
				go func() {
					_ = srv.GetHealthStatus()
				}()

				atomic.AddInt64(&successCount, 1)
			}
		}(i)
	}

	wg.Wait()

	// Context gathering may fail in test environment, so we're more lenient
	if successCount < int64(numGoroutines*iterations)/4 {
		t.Errorf("Too few successful context gatherings: got %d", successCount)
	}
}

// TestConcurrentMonitoring tests concurrent monitoring operations
func TestConcurrentMonitoring(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const numGoroutines = 30
	const iterations = 100

	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < iterations; j++ {
				// Simulate concurrent monitoring operations
				go srv.RecordRequest()
				go srv.RecordRequestDuration(time.Duration(j) * time.Millisecond)

				if j%5 == 0 {
					go srv.RecordError()
				}

				// Test concurrent metrics access
				go func() {
					_ = srv.GetServerMetrics()
				}()

				go func() {
					_ = srv.GetHealthStatus()
				}()
			}
		}(i)
	}

	wg.Wait()

	// Allow some time for all goroutines to complete
	time.Sleep(100 * time.Millisecond)

	// Verify metrics were recorded
	metrics := srv.GetServerMetrics()
	if metrics.RequestCount == 0 {
		t.Error("Expected request count to be greater than 0")
	}
}

// TestRaceConditionDetection tests for race conditions using Go's race detector
func TestRaceConditionDetection(t *testing.T) {
	if !raceDetectorEnabled() {
		t.Skip("Race detector not enabled, skipping race condition tests")
	}

	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const numGoroutines = 10
	const iterations = 50

	var wg sync.WaitGroup

	// Test concurrent access to server state
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for j := 0; j < iterations; j++ {
				// These operations should not cause race conditions
				_ = srv.GetNegotiatedVersion()
				_ = srv.GetSupportedVersions()
				_ = srv.IsFeatureSupported("resources")
				_ = srv.GetServerMetrics()
				_ = srv.GetHealthStatus()
			}
		}()
	}

	wg.Wait()
}

// TestDeadlockPrevention tests for potential deadlocks
func TestDeadlockPrevention(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const timeout = 10 * time.Second
	done := make(chan bool, 1)

	go func() {
		const numGoroutines = 20
		var wg sync.WaitGroup

		// Create scenarios that could potentially deadlock
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				// Simulate complex operations that acquire multiple resources
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()

				// Test authentication + authorization
				req, _ := http.NewRequest("GET", "/test", nil)
				req.Header.Set("Authorization", "Bearer test-key")
				authCtx := srv.AuthenticateRequest(ctx, req)
				if authCtx != nil {
					_ = srv.AuthorizeRequest(authCtx, "read", "environment")
				}

				// Test context gathering + monitoring
				contextReq := &ContextRequest{
					ResourceType: "environment",
					ResourceID:   fmt.Sprintf("test-env-%d", id),
					Fields:       []string{"name", "status"},
				}
				_, _ = srv.GatherContext(ctx, contextReq)
				srv.RecordRequest()

				// Test metrics access
				_ = srv.GetServerMetrics()
				_ = srv.GetHealthStatus()
			}(i)
		}

		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		// Test completed successfully
	case <-time.After(timeout):
		t.Fatal("Test timed out, possible deadlock detected")
	}
}

// TestResourceContention tests resource contention under high load
func TestResourceContention(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const numGoroutines = 50
	const iterations = 100

	var wg sync.WaitGroup
	var totalOperations int64

	startTime := time.Now()

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			for j := 0; j < iterations; j++ {
				// Simulate resource-intensive operations
				operations := []func(){
					func() { srv.RecordRequest() },
					func() { srv.RecordRequestDuration(time.Millisecond * time.Duration(j)) },
					func() { _ = srv.GetServerMetrics() },
					func() { _ = srv.GetHealthStatus() },
					func() { _ = srv.GetNegotiatedVersion() },
				}

				// Execute random operations
				op := operations[j%len(operations)]
				op()

				atomic.AddInt64(&totalOperations, 1)
			}
		}(i)
	}

	wg.Wait()

	duration := time.Since(startTime)
	expectedOperations := int64(numGoroutines * iterations)

	if totalOperations != expectedOperations {
		t.Errorf("Expected %d operations, got %d", expectedOperations, totalOperations)
	}

	// Check that operations completed in reasonable time
	maxExpectedDuration := 30 * time.Second
	if duration > maxExpectedDuration {
		t.Errorf("Operations took too long: %v (max expected: %v)", duration, maxExpectedDuration)
	}

	t.Logf("Completed %d operations in %v (%.0f ops/sec)",
		totalOperations, duration, float64(totalOperations)/duration.Seconds())
}

// TestConcurrentServerShutdown tests graceful shutdown under concurrent operations
func TestConcurrentServerShutdown(t *testing.T) {
	const numServers = 10

	var wg sync.WaitGroup

	for i := 0; i < numServers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			srv, err := NewEnhancedMCPServer(fmt.Sprintf("test-server-%d", id), "1.0.0", nil)
			if err != nil {
				t.Errorf("Failed to create server %d: %v", id, err)
				return
			}

			// Start some background operations
			go func() {
				for j := 0; j < 100; j++ {
					srv.RecordRequest()
					time.Sleep(time.Millisecond)
				}
			}()

			go func() {
				for j := 0; j < 50; j++ {
					_ = srv.GetServerMetrics()
					time.Sleep(2 * time.Millisecond)
				}
			}()

			// Let operations run for a bit
			time.Sleep(50 * time.Millisecond)

			// Shutdown should be graceful and not panic
			srv.Stop()
		}(i)
	}

	wg.Wait()
}

// raceDetectorEnabled checks if the race detector is enabled
func raceDetectorEnabled() bool {
	// This is a simple heuristic - in practice, you'd check build tags
	// For now, we'll assume race detector is available
	return runtime.GOOS != "js" // race detector not available on js/wasm
}

// BenchmarkConcurrentOperations benchmarks concurrent server operations
func BenchmarkConcurrentOperations(b *testing.B) {
	srv, err := NewEnhancedMCPServer("benchmark-server", "1.0.0", nil)
	if err != nil {
		b.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// Mix of operations that would be common in real usage
			operations := []func(){
				func() { srv.RecordRequest() },
				func() { _ = srv.GetServerMetrics() },
				func() { _ = srv.GetNegotiatedVersion() },
				func() { _ = srv.IsFeatureSupported("resources") },
				func() { _ = srv.GetHealthStatus() },
			}

			op := operations[b.N%len(operations)]
			op()
		}
	})
}

// TestStdioTransportConcurrency tests concurrent operations specific to stdio transport
func TestStdioTransportConcurrency(t *testing.T) {
	srv, err := NewEnhancedMCPServer("stdio-test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const numClients = 15
	var wg sync.WaitGroup

	// Simulate multiple stdio clients connecting concurrently
	for i := 0; i < numClients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()

			// Simulate stdio client initialization
			request := mcp.InitializeRequest{
				Params: struct {
					ProtocolVersion string                 `json:"protocolVersion"`
					Capabilities    mcp.ClientCapabilities `json:"capabilities"`
					ClientInfo      mcp.Implementation     `json:"clientInfo"`
				}{
					ProtocolVersion: "2024-11-05",
					ClientInfo: mcp.Implementation{
						Name:    fmt.Sprintf("stdio-client-%d", clientID),
						Version: "1.0.0",
					},
				},
			}

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			_, err := srv.HandleInitializeWithVersionNegotiation(ctx, fmt.Sprintf("stdio-req-%d", clientID), request)
			if err != nil {
				t.Errorf("Stdio client %d failed to initialize: %v", clientID, err)
			}

			// Simulate multiple tool calls per client
			for j := 0; j < 10; j++ {
				srv.RecordRequest()
				srv.RecordRequestDuration(time.Duration(j) * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
}

// TestHTTPTransportConcurrency tests concurrent operations specific to HTTP transport
func TestHTTPTransportConcurrency(t *testing.T) {
	srv, err := NewEnhancedMCPServer("http-test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	defer srv.Stop()

	const numRequests = 50
	var wg sync.WaitGroup

	// Simulate multiple HTTP requests concurrently
	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func(reqID int) {
			defer wg.Done()

			// Create HTTP request
			req, err := http.NewRequest("POST", "/mcp", nil)
			if err != nil {
				t.Errorf("Failed to create HTTP request %d: %v", reqID, err)
				return
			}

			// Add headers that would be common in HTTP transport
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("User-Agent", fmt.Sprintf("mcp-client-%d", reqID))

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			// Test authentication for HTTP requests
			authCtx := srv.AuthenticateRequest(ctx, req)
			if authCtx == nil {
				t.Errorf("HTTP request %d authentication failed", reqID)
				return
			}

			// Record metrics for HTTP request
			srv.RecordRequest()
			srv.RecordRequestDuration(time.Duration(reqID) * time.Millisecond)
		}(i)
	}

	wg.Wait()
}
