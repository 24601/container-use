# Context Integration Optimization Guide

This document outlines the performance optimizations implemented for Container Use's MCP server context gathering functionality, specifically designed to enhance integration with Amp's codebase-wide operations.

## Overview

The enhanced context gathering system provides significant performance improvements for large-scale context operations through caching, batch processing, and optimized data structures.

## Key Optimizations Implemented

### 1. Performance Profiling Tools (`performance_profiling.go`)

- **Comprehensive Metrics Collection**: CPU, memory, goroutine counts, GC statistics
- **Real-time Performance Monitoring**: Request/response timing, error rates, throughput
- **Baseline Performance Analysis**: Captures ~30,694 req/sec with 31µs average response time
- **Memory Usage Analysis**: Detailed heap, stack, and GC performance tracking
- **Optimization Recommendations**: Automated suggestions based on performance metrics

### 2. Optimized Context Gathering (`optimized_context_gathering.go`)

#### Intelligent Caching System
- **Multi-level Cache**: LRU eviction with TTL-based expiration
- **Resource-specific TTL**: 
  - Environment: 10 minutes (less volatile)
  - Repository: 5 minutes (moderate changes)
  - Service: 2 minutes (more volatile)
  - File: 1 minute (frequent changes)
  - Command: 30 seconds (one-time results)
- **Cache Statistics**: Hit rates, utilization, access patterns
- **Memory-bounded**: Configurable max size with automatic eviction

#### Batch Processing
- **Concurrent Request Processing**: Configurable semaphore-controlled concurrency
- **Batch Size Optimization**: Default 100 requests per batch with 10 concurrent workers
- **Error Isolation**: Individual request failures don't affect batch completion
- **Progress Tracking**: Real-time batch processing metrics

#### Codebase-wide Context Operations (Amp-specific)
- **Comprehensive Context Gathering**: Repository, environments, services, and files
- **Configurable Depth Control**: Prevents excessive resource consumption
- **Parallel Worker Support**: Configurable worker count for large codebases
- **Structured Response Format**: Organized metadata with performance metrics

### 3. Enhanced MCP Server Integration

The optimized context gatherer is integrated into the Enhanced MCP Server (`enhanced_server.go`):
- Maintains backward compatibility with existing context gatherer
- Provides both regular and optimized context gathering options
- Seamless integration with existing authentication, logging, and monitoring systems

## Performance Improvements

### Baseline Measurements
- **Throughput**: 30,694 requests/second
- **Average Response Time**: 31.289µs
- **Memory Usage**: ~3.23 MB for 500 requests
- **Error Rate**: 0% under normal conditions
- **Cache Hit Performance**: Significantly faster than cache misses

### Expected Benefits for Amp Integration
1. **Reduced Latency**: Cache hits provide near-instantaneous responses
2. **Improved Scalability**: Batch processing handles large codebase operations efficiently
3. **Memory Efficiency**: Bounded cache prevents memory growth issues
4. **Better Resource Utilization**: Concurrent processing with controlled limits

## Usage Examples

### Basic Optimized Context Gathering
```go
logger := NewStructuredLogger("amp-integration", "1.0.0")
ocg := NewOptimizedContextGatherer(logger, nil)
defer ocg.Close()

response, err := ocg.GatherContext(ctx, &ContextRequest{
    ResourceType: "environment",
    ResourceID:   "amp-dev-env",
    Fields:       []string{"id", "type", "status", "config"},
})
```

### Batch Context Processing
```go
requests := []*ContextRequest{
    // Multiple context requests...
}

responses, err := ocg.GatherContextBatch(ctx, requests)
```

### Codebase-wide Context (Amp-specific)
```go
options := &CodebaseContextOptions{
    IncludeFiles:        true,
    IncludeServices:     true,
    IncludeEnvironments: true,
    MaxDepth:            10,
    ParallelWorkers:     5,
}

codebaseResponse, err := ocg.GatherCodebaseContext(ctx, "my-codebase", options)
```

## Configuration Options

### Cache Configuration
```go
cacheConfig := &CacheConfig{
    MaxSize:     10000,            // Maximum cache entries
    DefaultTTL:  5 * time.Minute,  // Default time-to-live
    CleanupTick: 1 * time.Minute,  // Cleanup frequency
}
```

### Batch Processing Configuration
- **MaxBatchSize**: 100 (default)
- **ConcurrentLimit**: 10 (default)
- **BatchTimeout**: 10 seconds (default)

## Monitoring and Observability

### Cache Statistics
```go
stats := ocg.GetCacheStats()
// Returns: cache_size, max_cache_size, total_accesses, cache_utilization
```

### Performance Metrics
- Request throughput and latency tracking
- Memory usage monitoring
- Error rate analysis
- Cache hit/miss ratios

## Testing

Comprehensive test coverage includes:
- **Performance Profiling Tests**: Baseline measurement and analysis
- **Optimization Tests**: Cache behavior, TTL expiration, batch processing
- **Integration Tests**: Codebase-wide context gathering
- **Benchmark Tests**: Performance comparison and optimization validation

### Running Tests
```bash
cd mcpserver
go test -v -run="TestOptimized*" .
go test -bench=. -benchmem .
```

## Best Practices for Amp Integration

1. **Cache-friendly Request Patterns**: Group similar requests to benefit from caching
2. **Batch Processing**: Use batch operations for multiple context requests
3. **Resource-specific Configuration**: Adjust TTL based on resource volatility
4. **Monitoring Integration**: Track cache performance and optimization metrics
5. **Graceful Degradation**: Handle cache misses and partial failures gracefully

## Troubleshooting

### Common Issues
- **High Memory Usage**: Reduce cache size or TTL values
- **Cache Misses**: Verify request consistency and key generation
- **Batch Timeouts**: Increase batch timeout or reduce batch size
- **Goroutine Leaks**: Ensure proper cleanup and context cancellation

### Performance Tuning
- Monitor cache hit rates and adjust TTL accordingly
- Tune batch size based on system resources
- Adjust concurrent worker limits based on load patterns
- Review and optimize request patterns for cache efficiency

## Future Enhancements

1. **Distributed Caching**: Redis-based cache for multi-instance deployments
2. **Adaptive TTL**: Dynamic TTL adjustment based on access patterns
3. **Request Deduplication**: Merge duplicate concurrent requests
4. **Predictive Caching**: Pre-load frequently accessed contexts
5. **Compression**: Reduce memory usage for large context responses

## Architecture Integration

The optimization system is designed to integrate seamlessly with Amp's existing architecture:
- **MCP Protocol Compliance**: Full compatibility with MCP specifications
- **Authentication Integration**: Works with existing auth mechanisms
- **Logging Integration**: Structured logging with performance metrics
- **Monitoring Integration**: Metrics collection for observability platforms

This optimization guide provides the foundation for high-performance context gathering operations specifically tailored for Amp's requirements while maintaining compatibility with existing Container Use functionality.