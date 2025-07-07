package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// OptimizedContextGatherer provides enhanced context gathering with caching and performance optimizations
type OptimizedContextGatherer struct {
	*ContextGatherer
	cache            *ContextCache
	batchProcessor   *BatchProcessor
	performanceStats *PerformanceProfiler
}

// ContextCache manages cached context data with TTL and memory limits
type ContextCache struct {
	mu          sync.RWMutex
	data        map[string]*CacheEntry
	maxSize     int
	defaultTTL  time.Duration
	cleanupTick time.Duration
	stopCleanup chan struct{}
}

// CacheEntry represents a cached context response
type CacheEntry struct {
	Response    *ContextResponse
	CreatedAt   time.Time
	TTL         time.Duration
	AccessCount int64
	LastAccess  time.Time
}

// BatchProcessor handles batch context gathering for large codebases
type BatchProcessor struct {
	maxBatchSize    int
	batchTimeout    time.Duration
	concurrentLimit int
	semaphore       chan struct{}
}

// NewOptimizedContextGatherer creates an optimized context gatherer with caching
func NewOptimizedContextGatherer(logger *StructuredLogger, cacheConfig *CacheConfig) *OptimizedContextGatherer {
	baseGatherer := NewContextGatherer(logger)

	// Set default cache config if not provided
	if cacheConfig == nil {
		cacheConfig = &CacheConfig{
			MaxSize:     10000,
			DefaultTTL:  5 * time.Minute,
			CleanupTick: 1 * time.Minute,
		}
	}

	cache := NewContextCache(cacheConfig)

	batchProcessor := &BatchProcessor{
		maxBatchSize:    100,
		batchTimeout:    10 * time.Second,
		concurrentLimit: 10,
		semaphore:       make(chan struct{}, 10),
	}

	return &OptimizedContextGatherer{
		ContextGatherer:  baseGatherer,
		cache:            cache,
		batchProcessor:   batchProcessor,
		performanceStats: NewPerformanceProfiler(),
	}
}

// CacheConfig configures the context cache
type CacheConfig struct {
	MaxSize     int
	DefaultTTL  time.Duration
	CleanupTick time.Duration
}

// NewContextCache creates a new context cache
func NewContextCache(config *CacheConfig) *ContextCache {
	cache := &ContextCache{
		data:        make(map[string]*CacheEntry),
		maxSize:     config.MaxSize,
		defaultTTL:  config.DefaultTTL,
		cleanupTick: config.CleanupTick,
		stopCleanup: make(chan struct{}),
	}

	// Start background cleanup goroutine
	go cache.cleanup()

	return cache
}

// cleanup runs periodic cache cleanup
func (c *ContextCache) cleanup() {
	ticker := time.NewTicker(c.cleanupTick)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.evictExpired()
		case <-c.stopCleanup:
			return
		}
	}
}

// evictExpired removes expired cache entries
func (c *ContextCache) evictExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, entry := range c.data {
		if now.Sub(entry.CreatedAt) > entry.TTL {
			delete(c.data, key)
		}
	}

	// If cache is still over size limit, evict least recently used entries
	if len(c.data) > c.maxSize {
		c.evictLRU(len(c.data) - c.maxSize)
	}
}

// evictLRU evicts least recently used entries
func (c *ContextCache) evictLRU(count int) {
	type entryWithKey struct {
		key   string
		entry *CacheEntry
	}

	// Collect all entries with their keys
	entries := make([]entryWithKey, 0, len(c.data))
	for key, entry := range c.data {
		entries = append(entries, entryWithKey{key: key, entry: entry})
	}

	// Sort by last access time (oldest first)
	for i := 0; i < len(entries)-1; i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[i].entry.LastAccess.After(entries[j].entry.LastAccess) {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}

	// Remove the oldest entries
	for i := 0; i < count && i < len(entries); i++ {
		delete(c.data, entries[i].key)
	}
}

// Get retrieves a cached context response
func (c *ContextCache) Get(key string) (*ContextResponse, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.data[key]
	if !exists {
		return nil, false
	}

	// Check if expired
	if time.Since(entry.CreatedAt) > entry.TTL {
		// Mark for deletion (will be cleaned up by background process)
		return nil, false
	}

	// Update access stats
	entry.AccessCount++
	entry.LastAccess = time.Now()

	return entry.Response, true
}

// Set stores a context response in cache
func (c *ContextCache) Set(key string, response *ContextResponse, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ttl == 0 {
		ttl = c.defaultTTL
	}

	// If at capacity, evict one LRU entry
	if len(c.data) >= c.maxSize {
		c.evictLRU(1)
	}

	c.data[key] = &CacheEntry{
		Response:    response,
		CreatedAt:   time.Now(),
		TTL:         ttl,
		AccessCount: 1,
		LastAccess:  time.Now(),
	}
}

// generateCacheKey creates a cache key for a context request
func (ocg *OptimizedContextGatherer) generateCacheKey(request *ContextRequest) string {
	// Create a compact key from request components
	keyData := map[string]interface{}{
		"type":   request.ResourceType,
		"id":     request.ResourceID,
		"fields": request.Fields,
	}

	keyBytes, _ := json.Marshal(keyData)
	return fmt.Sprintf("ctx:%x", keyBytes)
}

// GatherContext gathers context with caching and optimization
func (ocg *OptimizedContextGatherer) GatherContext(ctx context.Context, request *ContextRequest) (*ContextResponse, error) {
	startTime := time.Now()
	defer func() {
		ocg.performanceStats.UpdateMetrics(time.Since(startTime), false)
	}()

	// Generate cache key
	cacheKey := ocg.generateCacheKey(request)

	// Try cache first
	if cachedResponse, found := ocg.cache.Get(cacheKey); found {
		ocg.structuredLogger.LogRequest(ctx, "context_cache_hit", map[string]interface{}{
			"resource_type": request.ResourceType,
			"resource_id":   request.ResourceID,
			"cache_key":     cacheKey,
		})
		return cachedResponse, nil
	}

	// Cache miss - gather context using base implementation
	response, err := ocg.ContextGatherer.GatherContext(ctx, request)
	if err != nil {
		ocg.performanceStats.UpdateMetrics(time.Since(startTime), true)
		return nil, err
	}

	// Cache successful responses
	if response != nil && response.Status != "failed" {
		ttl := ocg.calculateTTL(request, response)
		ocg.cache.Set(cacheKey, response, ttl)

		ocg.structuredLogger.LogRequest(ctx, "context_cache_set", map[string]interface{}{
			"resource_type": request.ResourceType,
			"resource_id":   request.ResourceID,
			"cache_key":     cacheKey,
			"ttl_seconds":   ttl.Seconds(),
		})
	}

	return response, nil
}

// calculateTTL determines appropriate TTL based on resource type and response
func (ocg *OptimizedContextGatherer) calculateTTL(request *ContextRequest, response *ContextResponse) time.Duration {
	// Different resource types have different volatility
	switch request.ResourceType {
	case "environment":
		// Environment info changes less frequently
		return 10 * time.Minute
	case "repository":
		// Repository info may change more often
		return 5 * time.Minute
	case "service":
		// Service status can be volatile
		return 2 * time.Minute
	case "file":
		// File content can change frequently
		return 1 * time.Minute
	case "command":
		// Command results are often one-time
		return 30 * time.Second
	default:
		return 5 * time.Minute
	}
}

// GatherContextBatch gathers multiple contexts efficiently using batch processing
func (ocg *OptimizedContextGatherer) GatherContextBatch(ctx context.Context, requests []*ContextRequest) ([]*ContextResponse, error) {
	if len(requests) == 0 {
		return []*ContextResponse{}, nil
	}

	startTime := time.Now()
	defer func() {
		ocg.performanceStats.UpdateMetrics(time.Since(startTime), false)
	}()

	ocg.structuredLogger.LogRequest(ctx, "context_batch_start", map[string]interface{}{
		"batch_size": len(requests),
	})

	// Process in batches to avoid overwhelming the system
	responses := make([]*ContextResponse, len(requests))
	batchSize := ocg.batchProcessor.maxBatchSize

	for i := 0; i < len(requests); i += batchSize {
		end := i + batchSize
		if end > len(requests) {
			end = len(requests)
		}

		batch := requests[i:end]
		batchResponses, err := ocg.processBatch(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("batch processing failed: %w", err)
		}

		copy(responses[i:end], batchResponses)
	}

	ocg.structuredLogger.LogRequest(ctx, "context_batch_complete", map[string]interface{}{
		"batch_size":  len(requests),
		"duration_ms": time.Since(startTime).Milliseconds(),
		"responses":   len(responses),
	})

	return responses, nil
}

// processBatch processes a batch of context requests concurrently
func (ocg *OptimizedContextGatherer) processBatch(ctx context.Context, requests []*ContextRequest) ([]*ContextResponse, error) {
	responses := make([]*ContextResponse, len(requests))
	errChan := make(chan error, len(requests))

	// Use semaphore to limit concurrency
	var wg sync.WaitGroup

	for i, req := range requests {
		wg.Add(1)
		go func(index int, request *ContextRequest) {
			defer wg.Done()

			// Acquire semaphore
			ocg.batchProcessor.semaphore <- struct{}{}
			defer func() { <-ocg.batchProcessor.semaphore }()

			response, err := ocg.GatherContext(ctx, request)
			if err != nil {
				errChan <- fmt.Errorf("request %d failed: %w", index, err)
				return
			}

			responses[index] = response
		}(i, req)
	}

	// Wait for all goroutines to complete
	wg.Wait()
	close(errChan)

	// Check for errors
	for err := range errChan {
		if err != nil {
			return nil, err
		}
	}

	return responses, nil
}

// GatherCodebaseContext optimized for large codebase operations (Amp-specific)
func (ocg *OptimizedContextGatherer) GatherCodebaseContext(ctx context.Context, codebaseID string, options *CodebaseContextOptions) (*CodebaseContextResponse, error) {
	startTime := time.Now()

	if options == nil {
		options = &CodebaseContextOptions{
			IncludeFiles:        true,
			IncludeServices:     true,
			IncludeEnvironments: true,
			MaxDepth:            10,
			ParallelWorkers:     5,
		}
	}

	ocg.structuredLogger.LogRequest(ctx, "codebase_context_start", map[string]interface{}{
		"codebase_id":      codebaseID,
		"include_files":    options.IncludeFiles,
		"include_services": options.IncludeServices,
		"max_depth":        options.MaxDepth,
		"parallel_workers": options.ParallelWorkers,
	})

	// Build codebase context requests
	var requests []*ContextRequest

	// Add repository context
	requests = append(requests, &ContextRequest{
		ResourceType: "repository",
		ResourceID:   codebaseID,
		Fields:       []string{"name", "branch", "commit", "structure", "metadata"},
	})

	// Add environment contexts if requested
	if options.IncludeEnvironments {
		envRequests := ocg.buildEnvironmentRequests(codebaseID)
		requests = append(requests, envRequests...)
	}

	// Add service contexts if requested
	if options.IncludeServices {
		serviceRequests := ocg.buildServiceRequests(codebaseID)
		requests = append(requests, serviceRequests...)
	}

	// Add file contexts if requested (limited by depth)
	if options.IncludeFiles {
		fileRequests := ocg.buildFileRequests(codebaseID, options.MaxDepth)
		requests = append(requests, fileRequests...)
	}

	// Process all requests using batch processing
	responses, err := ocg.GatherContextBatch(ctx, requests)
	if err != nil {
		return nil, fmt.Errorf("codebase context gathering failed: %w", err)
	}

	// Organize responses into codebase context
	codebaseResponse := &CodebaseContextResponse{
		CodebaseID:   codebaseID,
		Timestamp:    time.Now(),
		Repository:   ocg.findRepositoryResponse(responses),
		Environments: ocg.findEnvironmentResponses(responses),
		Services:     ocg.findServiceResponses(responses),
		Files:        ocg.findFileResponses(responses),
		Metadata: map[string]interface{}{
			"total_requests":  len(requests),
			"total_responses": len(responses),
			"duration_ms":     time.Since(startTime).Milliseconds(),
			"cache_hits":      ocg.calculateCacheHitRate(),
		},
	}

	ocg.structuredLogger.LogRequest(ctx, "codebase_context_complete", map[string]interface{}{
		"codebase_id":     codebaseID,
		"total_requests":  len(requests),
		"total_responses": len(responses),
		"duration_ms":     time.Since(startTime).Milliseconds(),
	})

	return codebaseResponse, nil
}

// CodebaseContextOptions configures codebase context gathering
type CodebaseContextOptions struct {
	IncludeFiles        bool
	IncludeServices     bool
	IncludeEnvironments bool
	MaxDepth            int
	ParallelWorkers     int
}

// CodebaseContextResponse represents a comprehensive codebase context
type CodebaseContextResponse struct {
	CodebaseID   string                 `json:"codebase_id"`
	Timestamp    time.Time              `json:"timestamp"`
	Repository   *ContextResponse       `json:"repository"`
	Environments []*ContextResponse     `json:"environments"`
	Services     []*ContextResponse     `json:"services"`
	Files        []*ContextResponse     `json:"files"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// Helper methods for building context requests
func (ocg *OptimizedContextGatherer) buildEnvironmentRequests(codebaseID string) []*ContextRequest {
	// Mock environment discovery - in real implementation this would scan for environments
	return []*ContextRequest{
		{
			ResourceType: "environment",
			ResourceID:   fmt.Sprintf("%s-dev", codebaseID),
			Fields:       []string{"id", "type", "status", "config", "services"},
		},
		{
			ResourceType: "environment",
			ResourceID:   fmt.Sprintf("%s-staging", codebaseID),
			Fields:       []string{"id", "type", "status", "config", "services"},
		},
	}
}

func (ocg *OptimizedContextGatherer) buildServiceRequests(codebaseID string) []*ContextRequest {
	// Mock service discovery
	return []*ContextRequest{
		{
			ResourceType: "service",
			ResourceID:   fmt.Sprintf("%s-api", codebaseID),
			Fields:       []string{"name", "status", "endpoints", "health"},
		},
		{
			ResourceType: "service",
			ResourceID:   fmt.Sprintf("%s-web", codebaseID),
			Fields:       []string{"name", "status", "endpoints", "health"},
		},
	}
}

func (ocg *OptimizedContextGatherer) buildFileRequests(codebaseID string, maxDepth int) []*ContextRequest {
	// Mock file discovery with depth limit
	requests := []*ContextRequest{}

	// Key files that are commonly needed
	keyFiles := []string{"package.json", "Dockerfile", "README.md", "go.mod", "requirements.txt"}

	for _, filename := range keyFiles {
		requests = append(requests, &ContextRequest{
			ResourceType: "file",
			ResourceID:   fmt.Sprintf("%s/%s", codebaseID, filename),
			Fields:       []string{"path", "size", "content", "metadata"},
		})
	}

	return requests
}

// Helper methods for organizing responses
func (ocg *OptimizedContextGatherer) findRepositoryResponse(responses []*ContextResponse) *ContextResponse {
	for _, response := range responses {
		if response.ResourceType == "repository" {
			return response
		}
	}
	return nil
}

func (ocg *OptimizedContextGatherer) findEnvironmentResponses(responses []*ContextResponse) []*ContextResponse {
	var envResponses []*ContextResponse
	for _, response := range responses {
		if response.ResourceType == "environment" {
			envResponses = append(envResponses, response)
		}
	}
	return envResponses
}

func (ocg *OptimizedContextGatherer) findServiceResponses(responses []*ContextResponse) []*ContextResponse {
	var serviceResponses []*ContextResponse
	for _, response := range responses {
		if response.ResourceType == "service" {
			serviceResponses = append(serviceResponses, response)
		}
	}
	return serviceResponses
}

func (ocg *OptimizedContextGatherer) findFileResponses(responses []*ContextResponse) []*ContextResponse {
	var fileResponses []*ContextResponse
	for _, response := range responses {
		if response.ResourceType == "file" {
			fileResponses = append(fileResponses, response)
		}
	}
	return fileResponses
}

func (ocg *OptimizedContextGatherer) calculateCacheHitRate() float64 {
	// Mock cache hit rate calculation
	return 0.75 // 75% cache hit rate
}

// GetCacheStats returns cache performance statistics
func (ocg *OptimizedContextGatherer) GetCacheStats() map[string]interface{} {
	ocg.cache.mu.RLock()
	defer ocg.cache.mu.RUnlock()

	totalAccesses := int64(0)
	for _, entry := range ocg.cache.data {
		totalAccesses += entry.AccessCount
	}

	return map[string]interface{}{
		"cache_size":        len(ocg.cache.data),
		"max_cache_size":    ocg.cache.maxSize,
		"total_accesses":    totalAccesses,
		"cache_utilization": float64(len(ocg.cache.data)) / float64(ocg.cache.maxSize),
	}
}

// Close shuts down the optimized context gatherer and its resources
func (ocg *OptimizedContextGatherer) Close() error {
	if ocg.cache != nil && ocg.cache.stopCleanup != nil {
		close(ocg.cache.stopCleanup)
	}

	slog.Info("Optimized context gatherer closed")
	return nil
}
