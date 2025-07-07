package mcpserver

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"time"
)

// PerformanceProfiler handles performance profiling for the MCP server
type PerformanceProfiler struct {
	cpuProfileFile   *os.File
	memProfileFile   *os.File
	profilingEnabled bool
	samplingInterval time.Duration
	baselineMetrics  *BaselineMetrics
}

// BaselineMetrics stores baseline performance metrics
type BaselineMetrics struct {
	StartTime       time.Time
	MemoryUsage     uint64
	GoroutineCount  int
	GCCount         uint32
	ContextRequests int64
	AvgResponseTime time.Duration
	MaxResponseTime time.Duration
	MinResponseTime time.Duration
	ErrorCount      int64
}

// NewPerformanceProfiler creates a new performance profiler
func NewPerformanceProfiler() *PerformanceProfiler {
	return &PerformanceProfiler{
		profilingEnabled: false,
		samplingInterval: 100 * time.Millisecond,
		baselineMetrics:  &BaselineMetrics{},
	}
}

// StartProfiling starts CPU and memory profiling
func (p *PerformanceProfiler) StartProfiling(cpuFile, memFile string) error {
	var err error

	// Start CPU profiling
	p.cpuProfileFile, err = os.Create(cpuFile)
	if err != nil {
		return fmt.Errorf("failed to create CPU profile file: %w", err)
	}

	if err := pprof.StartCPUProfile(p.cpuProfileFile); err != nil {
		p.cpuProfileFile.Close()
		return fmt.Errorf("failed to start CPU profiling: %w", err)
	}

	// Prepare memory profile file
	p.memProfileFile, err = os.Create(memFile)
	if err != nil {
		pprof.StopCPUProfile()
		p.cpuProfileFile.Close()
		return fmt.Errorf("failed to create memory profile file: %w", err)
	}

	p.profilingEnabled = true
	p.baselineMetrics.StartTime = time.Now()

	log.Printf("Performance profiling started - CPU: %s, Memory: %s", cpuFile, memFile)
	return nil
}

// StopProfiling stops CPU and memory profiling
func (p *PerformanceProfiler) StopProfiling() error {
	if !p.profilingEnabled {
		return fmt.Errorf("profiling not enabled")
	}

	// Stop CPU profiling
	pprof.StopCPUProfile()
	if err := p.cpuProfileFile.Close(); err != nil {
		log.Printf("Error closing CPU profile file: %v", err)
	}

	// Write memory profile
	runtime.GC() // Force garbage collection for accurate memory profiling
	if err := pprof.WriteHeapProfile(p.memProfileFile); err != nil {
		log.Printf("Error writing memory profile: %v", err)
	}
	if err := p.memProfileFile.Close(); err != nil {
		log.Printf("Error closing memory profile file: %v", err)
	}

	p.profilingEnabled = false
	log.Println("Performance profiling stopped")
	return nil
}

// CaptureBaselineMetrics captures baseline performance metrics
func (p *PerformanceProfiler) CaptureBaselineMetrics() *BaselineMetrics {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	p.baselineMetrics = &BaselineMetrics{
		StartTime:       time.Now(),
		MemoryUsage:     m.Alloc,
		GoroutineCount:  runtime.NumGoroutine(),
		GCCount:         m.NumGC,
		ContextRequests: 0,
		AvgResponseTime: 0,
		MaxResponseTime: 0,
		MinResponseTime: time.Hour, // Initialize to a large value
		ErrorCount:      0,
	}

	return p.baselineMetrics
}

// UpdateMetrics updates performance metrics with new measurement
func (p *PerformanceProfiler) UpdateMetrics(responseTime time.Duration, isError bool) {
	p.baselineMetrics.ContextRequests++

	if isError {
		p.baselineMetrics.ErrorCount++
	}

	// Update response time statistics
	if responseTime > p.baselineMetrics.MaxResponseTime {
		p.baselineMetrics.MaxResponseTime = responseTime
	}

	if responseTime < p.baselineMetrics.MinResponseTime {
		p.baselineMetrics.MinResponseTime = responseTime
	}

	// Update average response time (simple moving average)
	totalTime := p.baselineMetrics.AvgResponseTime * time.Duration(p.baselineMetrics.ContextRequests-1)
	p.baselineMetrics.AvgResponseTime = (totalTime + responseTime) / time.Duration(p.baselineMetrics.ContextRequests)
}

// GetCurrentMetrics returns current performance metrics
func (p *PerformanceProfiler) GetCurrentMetrics() *BaselineMetrics {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	current := &BaselineMetrics{
		StartTime:       p.baselineMetrics.StartTime,
		MemoryUsage:     m.Alloc,
		GoroutineCount:  runtime.NumGoroutine(),
		GCCount:         m.NumGC,
		ContextRequests: p.baselineMetrics.ContextRequests,
		AvgResponseTime: p.baselineMetrics.AvgResponseTime,
		MaxResponseTime: p.baselineMetrics.MaxResponseTime,
		MinResponseTime: p.baselineMetrics.MinResponseTime,
		ErrorCount:      p.baselineMetrics.ErrorCount,
	}

	return current
}

// PrintMetrics prints performance metrics to stdout
func (p *PerformanceProfiler) PrintMetrics() {
	metrics := p.GetCurrentMetrics()
	uptime := time.Since(metrics.StartTime)

	fmt.Printf("\n=== Performance Metrics ===\n")
	fmt.Printf("Uptime: %v\n", uptime)
	fmt.Printf("Memory Usage: %.2f MB\n", float64(metrics.MemoryUsage)/1024/1024)
	fmt.Printf("Goroutines: %d\n", metrics.GoroutineCount)
	fmt.Printf("GC Count: %d\n", metrics.GCCount)
	fmt.Printf("Context Requests: %d\n", metrics.ContextRequests)
	fmt.Printf("Error Count: %d\n", metrics.ErrorCount)
	fmt.Printf("Error Rate: %.2f%%\n", float64(metrics.ErrorCount)/float64(metrics.ContextRequests)*100)

	if metrics.ContextRequests > 0 {
		fmt.Printf("Avg Response Time: %v\n", metrics.AvgResponseTime)
		fmt.Printf("Max Response Time: %v\n", metrics.MaxResponseTime)
		fmt.Printf("Min Response Time: %v\n", metrics.MinResponseTime)
		fmt.Printf("Requests/Second: %.2f\n", float64(metrics.ContextRequests)/uptime.Seconds())
	}
	fmt.Printf("=========================\n\n")
}

// BenchmarkContextGathering runs a benchmark for context gathering operations
func BenchmarkContextGathering(cg *ContextGatherer, iterations int) (*BaselineMetrics, error) {
	profiler := NewPerformanceProfiler()
	profiler.CaptureBaselineMetrics()

	// Create test context requests
	testRequests := []*ContextRequest{
		{
			ResourceType: "environment",
			ResourceID:   "test-env-1",
			Fields:       []string{"id", "type", "status", "config"},
		},
		{
			ResourceType: "repository",
			ResourceID:   "test-repo-1",
			Fields:       []string{"name", "branch", "commit"},
		},
		{
			ResourceType: "service",
			ResourceID:   "test-service-1",
			Fields:       []string{"name", "status", "endpoints"},
		},
	}

	ctx := context.Background()

	// Run benchmark iterations
	for i := 0; i < iterations; i++ {
		for _, req := range testRequests {
			startTime := time.Now()

			_, err := cg.GatherContext(ctx, req)

			responseTime := time.Since(startTime)
			isError := err != nil

			profiler.UpdateMetrics(responseTime, isError)
		}
	}

	return profiler.GetCurrentMetrics(), nil
}

// AnalyzeDataStructureUsage analyzes memory usage patterns for data structures
func AnalyzeDataStructureUsage() map[string]interface{} {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	analysis := map[string]interface{}{
		"heap_allocated": m.HeapAlloc,
		"heap_sys":       m.HeapSys,
		"heap_idle":      m.HeapIdle,
		"heap_in_use":    m.HeapInuse,
		"heap_released":  m.HeapReleased,
		"heap_objects":   m.HeapObjects,
		"stack_in_use":   m.StackInuse,
		"stack_sys":      m.StackSys,
		"mspan_in_use":   m.MSpanInuse,
		"mspan_sys":      m.MSpanSys,
		"mcache_in_use":  m.MCacheInuse,
		"mcache_sys":     m.MCacheSys,
		"gc_next":        m.NextGC,
		"gc_last":        m.LastGC,
		"gc_pause_total": m.PauseTotalNs,
		"gc_pause_avg": func() uint64 {
			if m.NumGC > 0 {
				return m.PauseTotalNs / uint64(m.NumGC)
			}
			return 0
		}(),
		"gc_count":        m.NumGC,
		"gc_forced_count": m.NumForcedGC,
	}

	return analysis
}

// RecommendOptimizations provides optimization recommendations based on metrics
func RecommendOptimizations(metrics *BaselineMetrics) []string {
	recommendations := []string{}

	// Memory usage recommendations
	if metrics.MemoryUsage > 100*1024*1024 { // 100MB
		recommendations = append(recommendations, "Consider implementing memory pooling for frequent allocations")
		recommendations = append(recommendations, "Review data structure sizes and consider more compact representations")
	}

	// Response time recommendations
	if metrics.AvgResponseTime > 100*time.Millisecond {
		recommendations = append(recommendations, "Consider implementing caching for frequently accessed data")
		recommendations = append(recommendations, "Analyze database query performance and add indexing if needed")
	}

	// Goroutine count recommendations
	if metrics.GoroutineCount > 1000 {
		recommendations = append(recommendations, "Review goroutine lifecycle - consider using worker pools")
		recommendations = append(recommendations, "Check for goroutine leaks in long-running operations")
	}

	// Error rate recommendations
	errorRate := float64(metrics.ErrorCount) / float64(metrics.ContextRequests) * 100
	if errorRate > 5.0 {
		recommendations = append(recommendations, "High error rate detected - review error handling and retry logic")
		recommendations = append(recommendations, "Consider implementing circuit breaker pattern for external dependencies")
	}

	return recommendations
}
