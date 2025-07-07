package mcpserver

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// TestOptimizedContextGathering tests the optimized context gathering with caching
func TestOptimizedContextGathering(t *testing.T) {
	logger := NewStructuredLogger("optimized-test", "1.0.0")

	// Create optimized gatherer with custom cache config
	cacheConfig := &CacheConfig{
		MaxSize:     100,
		DefaultTTL:  30 * time.Second,
		CleanupTick: 5 * time.Second,
	}

	ocg := NewOptimizedContextGatherer(logger, cacheConfig)
	defer ocg.Close()

	ctx := context.Background()
	request := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "test-env-optimized",
		Fields:       []string{"id", "type", "status", "config"},
	}

	// First request - should be cache miss
	startTime := time.Now()
	response1, err := ocg.GatherContext(ctx, request)
	firstRequestTime := time.Since(startTime)

	if err != nil {
		t.Fatalf("First request failed: %v", err)
	}

	if response1 == nil {
		t.Fatal("First response is nil")
	}

	// Second request - should be cache hit
	startTime = time.Now()
	response2, err := ocg.GatherContext(ctx, request)
	secondRequestTime := time.Since(startTime)

	if err != nil {
		t.Fatalf("Second request failed: %v", err)
	}

	if response2 == nil {
		t.Fatal("Second response is nil")
	}

	// Cache hit should be significantly faster
	if secondRequestTime >= firstRequestTime {
		t.Logf("Warning: Cache hit (%v) not faster than cache miss (%v)", secondRequestTime, firstRequestTime)
	}

	// Verify responses are equivalent
	if response1.ResourceType != response2.ResourceType {
		t.Errorf("Response resource type mismatch: %s vs %s", response1.ResourceType, response2.ResourceType)
	}

	if response1.ResourceID != response2.ResourceID {
		t.Errorf("Response resource ID mismatch: %s vs %s", response1.ResourceID, response2.ResourceID)
	}

	t.Logf("Cache performance: First request %v, Second request %v (%.2fx faster)",
		firstRequestTime, secondRequestTime, float64(firstRequestTime)/float64(secondRequestTime))
}

// TestCacheEviction tests cache eviction policies
func TestCacheEviction(t *testing.T) {
	logger := NewStructuredLogger("cache-test", "1.0.0")

	// Small cache for testing eviction
	cacheConfig := &CacheConfig{
		MaxSize:     3,
		DefaultTTL:  10 * time.Second,
		CleanupTick: 1 * time.Second,
	}

	ocg := NewOptimizedContextGatherer(logger, cacheConfig)
	defer ocg.Close()

	ctx := context.Background()

	// Create 5 different requests to test eviction
	requests := []*ContextRequest{}
	for i := 0; i < 5; i++ {
		requests = append(requests, &ContextRequest{
			ResourceType: "environment",
			ResourceID:   fmt.Sprintf("test-env-%d", i),
			Fields:       []string{"id", "type", "status"},
		})
	}

	// Fill cache beyond capacity
	for i, req := range requests {
		_, err := ocg.GatherContext(ctx, req)
		if err != nil {
			t.Errorf("Request %d failed: %v", i, err)
		}
	}

	// Check cache stats
	stats := ocg.GetCacheStats()
	cacheSize := stats["cache_size"].(int)

	if cacheSize > cacheConfig.MaxSize {
		t.Errorf("Cache size %d exceeds max size %d", cacheSize, cacheConfig.MaxSize)
	}

	t.Logf("Cache eviction test: %d items in cache (max %d)", cacheSize, cacheConfig.MaxSize)
}

// TestCacheTTL tests time-to-live functionality
func TestCacheTTL(t *testing.T) {
	logger := NewStructuredLogger("ttl-test", "1.0.0")

	// Short TTL for testing
	cacheConfig := &CacheConfig{
		MaxSize:     10,
		DefaultTTL:  100 * time.Millisecond,
		CleanupTick: 50 * time.Millisecond,
	}

	ocg := NewOptimizedContextGatherer(logger, cacheConfig)
	defer ocg.Close()

	ctx := context.Background()
	request := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "test-env-ttl",
		Fields:       []string{"id", "type", "status"},
	}

	// First request - cache miss
	_, err := ocg.GatherContext(ctx, request)
	if err != nil {
		t.Fatalf("First request failed: %v", err)
	}

	// Immediate second request - should be cache hit
	startTime := time.Now()
	_, err = ocg.GatherContext(ctx, request)
	if err != nil {
		t.Fatalf("Second request failed: %v", err)
	}
	immediateTime := time.Since(startTime)

	// Wait for TTL expiration
	time.Sleep(200 * time.Millisecond)

	// Third request after TTL - should be cache miss again
	startTime = time.Now()
	_, err = ocg.GatherContext(ctx, request)
	if err != nil {
		t.Fatalf("Third request failed: %v", err)
	}
	expiredTime := time.Since(startTime)

	// Expired cache should take longer than immediate cache hit
	if expiredTime <= immediateTime {
		t.Logf("Warning: Expired cache request (%v) not significantly slower than immediate cache hit (%v)",
			expiredTime, immediateTime)
	}

	t.Logf("TTL test: Immediate cache hit %v, Expired cache %v", immediateTime, expiredTime)
}

// TestBatchContextGathering tests batch processing functionality
func TestBatchContextGathering(t *testing.T) {
	logger := NewStructuredLogger("batch-test", "1.0.0")
	ocg := NewOptimizedContextGatherer(logger, nil)
	defer ocg.Close()

	ctx := context.Background()

	// Create batch of requests
	requests := []*ContextRequest{}
	for i := 0; i < 20; i++ {
		requests = append(requests, &ContextRequest{
			ResourceType: "environment",
			ResourceID:   fmt.Sprintf("batch-env-%d", i),
			Fields:       []string{"id", "type", "status"},
		})
	}

	// Test batch processing
	startTime := time.Now()
	responses, err := ocg.GatherContextBatch(ctx, requests)
	batchTime := time.Since(startTime)

	if err != nil {
		t.Fatalf("Batch processing failed: %v", err)
	}

	if len(responses) != len(requests) {
		t.Errorf("Response count mismatch: got %d, expected %d", len(responses), len(requests))
	}

	// Verify all responses are valid
	for i, response := range responses {
		if response == nil {
			t.Errorf("Response %d is nil", i)
			continue
		}

		if response.ResourceType != "environment" {
			t.Errorf("Response %d has wrong resource type: %s", i, response.ResourceType)
		}

		expectedID := fmt.Sprintf("batch-env-%d", i)
		if response.ResourceID != expectedID {
			t.Errorf("Response %d has wrong resource ID: got %s, expected %s",
				i, response.ResourceID, expectedID)
		}
	}

	t.Logf("Batch processing: %d requests in %v (%.2f req/sec)",
		len(requests), batchTime, float64(len(requests))/batchTime.Seconds())
}

// TestCodebaseContextGathering tests codebase-wide context gathering
func TestCodebaseContextGathering(t *testing.T) {
	logger := NewStructuredLogger("codebase-test", "1.0.0")
	ocg := NewOptimizedContextGatherer(logger, nil)
	defer ocg.Close()

	ctx := context.Background()
	codebaseID := "test-codebase"

	options := &CodebaseContextOptions{
		IncludeFiles:        true,
		IncludeServices:     true,
		IncludeEnvironments: true,
		MaxDepth:            5,
		ParallelWorkers:     3,
	}

	startTime := time.Now()
	response, err := ocg.GatherCodebaseContext(ctx, codebaseID, options)
	codebaseTime := time.Since(startTime)

	if err != nil {
		t.Fatalf("Codebase context gathering failed: %v", err)
	}

	if response == nil {
		t.Fatal("Codebase response is nil")
	}

	// Verify response structure
	if response.CodebaseID != codebaseID {
		t.Errorf("Wrong codebase ID: got %s, expected %s", response.CodebaseID, codebaseID)
	}

	if response.Repository == nil {
		t.Error("Repository context is missing")
	}

	if len(response.Environments) == 0 {
		t.Error("No environment contexts found")
	}

	if len(response.Services) == 0 {
		t.Error("No service contexts found")
	}

	if len(response.Files) == 0 {
		t.Error("No file contexts found")
	}

	// Verify metadata
	if response.Metadata == nil {
		t.Error("Metadata is missing")
	} else {
		if totalRequests, ok := response.Metadata["total_requests"].(int); !ok || totalRequests <= 0 {
			t.Error("Invalid total_requests in metadata")
		}

		if totalResponses, ok := response.Metadata["total_responses"].(int); !ok || totalResponses <= 0 {
			t.Error("Invalid total_responses in metadata")
		}

		if durationMs, ok := response.Metadata["duration_ms"].(int64); !ok || durationMs <= 0 {
			t.Error("Invalid duration_ms in metadata")
		}
	}

	t.Logf("Codebase context gathering: %d environments, %d services, %d files in %v",
		len(response.Environments), len(response.Services), len(response.Files), codebaseTime)
}

// TestPerformanceComparison compares optimized vs non-optimized performance
func TestPerformanceComparison(t *testing.T) {
	logger := NewStructuredLogger("perf-test", "1.0.0")

	// Create both gatherers
	regularGatherer := NewContextGatherer(logger)
	optimizedGatherer := NewOptimizedContextGatherer(logger, nil)
	defer optimizedGatherer.Close()

	ctx := context.Background()

	// Test with repeated requests to benefit from caching
	requests := []*ContextRequest{}
	for i := 0; i < 10; i++ {
		requests = append(requests, &ContextRequest{
			ResourceType: "environment",
			ResourceID:   fmt.Sprintf("perf-env-%d", i%3), // Repeat some IDs to benefit from cache
			Fields:       []string{"id", "type", "status", "config"},
		})
	}

	// Test regular gatherer
	startTime := time.Now()
	for _, req := range requests {
		_, err := regularGatherer.GatherContext(ctx, req)
		if err != nil {
			t.Errorf("Regular gatherer failed: %v", err)
		}
	}
	regularTime := time.Since(startTime)

	// Test optimized gatherer
	startTime = time.Now()
	for _, req := range requests {
		_, err := optimizedGatherer.GatherContext(ctx, req)
		if err != nil {
			t.Errorf("Optimized gatherer failed: %v", err)
		}
	}
	optimizedTime := time.Since(startTime)

	// Calculate performance improvement
	improvement := float64(regularTime) / float64(optimizedTime)

	t.Logf("Performance comparison:")
	t.Logf("  Regular gatherer: %v", regularTime)
	t.Logf("  Optimized gatherer: %v", optimizedTime)
	t.Logf("  Improvement: %.2fx faster", improvement)

	// Optimized should be faster due to caching
	if optimizedTime >= regularTime {
		t.Logf("Warning: Optimized gatherer (%v) not faster than regular gatherer (%v)",
			optimizedTime, regularTime)
	}
}

// TestCacheStatistics tests cache statistics reporting
func TestCacheStatistics(t *testing.T) {
	logger := NewStructuredLogger("stats-test", "1.0.0")

	cacheConfig := &CacheConfig{
		MaxSize:     5,
		DefaultTTL:  30 * time.Second,
		CleanupTick: 5 * time.Second,
	}

	ocg := NewOptimizedContextGatherer(logger, cacheConfig)
	defer ocg.Close()

	ctx := context.Background()

	// Initial stats
	initialStats := ocg.GetCacheStats()
	t.Logf("Initial cache stats: %+v", initialStats)

	// Add some cache entries
	for i := 0; i < 3; i++ {
		req := &ContextRequest{
			ResourceType: "environment",
			ResourceID:   fmt.Sprintf("stats-env-%d", i),
			Fields:       []string{"id", "type", "status"},
		}

		// Make multiple requests to same resource to increase access count
		for j := 0; j < 2; j++ {
			_, err := ocg.GatherContext(ctx, req)
			if err != nil {
				t.Errorf("Request failed: %v", err)
			}
		}
	}

	// Final stats
	finalStats := ocg.GetCacheStats()
	t.Logf("Final cache stats: %+v", finalStats)

	// Verify stats make sense
	cacheSize := finalStats["cache_size"].(int)
	maxCacheSize := finalStats["max_cache_size"].(int)
	totalAccesses := finalStats["total_accesses"].(int64)
	utilization := finalStats["cache_utilization"].(float64)

	if cacheSize <= 0 {
		t.Error("Cache size should be positive")
	}

	if maxCacheSize != cacheConfig.MaxSize {
		t.Errorf("Max cache size mismatch: got %d, expected %d", maxCacheSize, cacheConfig.MaxSize)
	}

	if totalAccesses <= 0 {
		t.Error("Total accesses should be positive")
	}

	if utilization < 0 || utilization > 1 {
		t.Errorf("Cache utilization should be between 0 and 1, got %.2f", utilization)
	}
}

// BenchmarkOptimizedContextGathering benchmarks the optimized context gathering
func BenchmarkOptimizedContextGathering(b *testing.B) {
	logger := NewStructuredLogger("bench", "1.0.0")
	ocg := NewOptimizedContextGatherer(logger, nil)
	defer ocg.Close()

	req := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "bench-env",
		Fields:       []string{"id", "type", "status"},
	}

	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := ocg.GatherContext(ctx, req)
		if err != nil {
			b.Errorf("Context gathering failed: %v", err)
		}
	}
}

// BenchmarkBatchContextGathering benchmarks batch context gathering
func BenchmarkBatchContextGathering(b *testing.B) {
	logger := NewStructuredLogger("batch-bench", "1.0.0")
	ocg := NewOptimizedContextGatherer(logger, nil)
	defer ocg.Close()

	// Create batch of requests
	requests := make([]*ContextRequest, 10)
	for i := 0; i < 10; i++ {
		requests[i] = &ContextRequest{
			ResourceType: "environment",
			ResourceID:   fmt.Sprintf("batch-bench-env-%d", i),
			Fields:       []string{"id", "type", "status"},
		}
	}

	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := ocg.GatherContextBatch(ctx, requests)
		if err != nil {
			b.Errorf("Batch context gathering failed: %v", err)
		}
	}
}
