package mcpserver

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"
)

// TestSetupProfilingTools tests the setup of performance profiling tools
func TestSetupProfilingTools(t *testing.T) {
	profiler := NewPerformanceProfiler()

	// Test profiler creation
	if profiler == nil {
		t.Fatal("Failed to create performance profiler")
	}

	// Test baseline metrics capture
	metrics := profiler.CaptureBaselineMetrics()
	if metrics == nil {
		t.Fatal("Failed to capture baseline metrics")
	}

	// Validate baseline metrics
	if metrics.StartTime.IsZero() {
		t.Error("Start time not set in baseline metrics")
	}

	if metrics.GoroutineCount <= 0 {
		t.Error("Invalid goroutine count in baseline metrics")
	}

	t.Logf("Profiling tools setup successful - Goroutines: %d, Memory: %.2f MB",
		metrics.GoroutineCount, float64(metrics.MemoryUsage)/1024/1024)
}

// TestBaselinePerformanceProfiling profiles the baseline performance of context gathering
func TestBaselinePerformanceProfiling(t *testing.T) {
	// Create a structured logger for testing
	logger := NewStructuredLogger("performance-test", "1.0.0")

	// Create a context gatherer
	cg := NewContextGatherer(logger)

	// Create profiler
	profiler := NewPerformanceProfiler()

	// Capture baseline metrics before operations
	baselineMetrics := profiler.CaptureBaselineMetrics()
	t.Logf("Baseline - Memory: %.2f MB, Goroutines: %d",
		float64(baselineMetrics.MemoryUsage)/1024/1024, baselineMetrics.GoroutineCount)

	// Create test context requests representing different scenarios
	testRequests := []*ContextRequest{
		{
			ResourceType: "environment",
			ResourceID:   "test-env-1",
			Fields:       []string{"id", "type", "status", "config", "services"},
			Metadata: map[string]string{
				"size": "large",
				"type": "development",
			},
		},
		{
			ResourceType: "repository",
			ResourceID:   "test-repo-1",
			Fields:       []string{"name", "branch", "commit", "files", "size"},
			Metadata: map[string]string{
				"complexity": "high",
			},
		},
		{
			ResourceType: "service",
			ResourceID:   "test-service-1",
			Fields:       []string{"name", "status", "endpoints", "health", "metrics"},
		},
		{
			ResourceType: "file",
			ResourceID:   "test-file-1",
			Fields:       []string{"path", "size", "content", "metadata"},
		},
		{
			ResourceType: "command",
			ResourceID:   "test-command-1",
			Fields:       []string{"name", "args", "output", "status"},
		},
	}

	ctx := context.Background()
	iterations := 100 // Reduced for testing
	totalRequests := len(testRequests) * iterations

	// Run performance benchmark
	startTime := time.Now()

	for i := 0; i < iterations; i++ {
		for _, req := range testRequests {
			reqStartTime := time.Now()

			response, err := cg.GatherContext(ctx, req)

			responseTime := time.Since(reqStartTime)
			isError := err != nil

			profiler.UpdateMetrics(responseTime, isError)

			// Validate response
			if response == nil {
				t.Errorf("Received nil response for request %s/%s", req.ResourceType, req.ResourceID)
				continue
			}

			if response.Status == "failed" && err == nil {
				t.Logf("Warning: Response marked as failed but no error returned for %s/%s",
					req.ResourceType, req.ResourceID)
			}
		}

		// Log progress every 25 iterations
		if (i+1)%25 == 0 {
			currentMetrics := profiler.GetCurrentMetrics()
			t.Logf("Progress: %d/%d iterations, Avg Response Time: %v, Memory: %.2f MB",
				i+1, iterations, currentMetrics.AvgResponseTime,
				float64(currentMetrics.MemoryUsage)/1024/1024)
		}
	}

	totalTime := time.Since(startTime)
	finalMetrics := profiler.GetCurrentMetrics()

	// Print detailed performance report
	fmt.Printf("\n=== Baseline Performance Report ===\n")
	fmt.Printf("Total Requests: %d\n", totalRequests)
	fmt.Printf("Total Time: %v\n", totalTime)
	fmt.Printf("Requests/Second: %.2f\n", float64(totalRequests)/totalTime.Seconds())
	fmt.Printf("Memory Usage: %.2f MB\n", float64(finalMetrics.MemoryUsage)/1024/1024)
	fmt.Printf("Goroutines: %d\n", finalMetrics.GoroutineCount)
	fmt.Printf("GC Count: %d\n", finalMetrics.GCCount)
	fmt.Printf("Context Requests: %d\n", finalMetrics.ContextRequests)
	fmt.Printf("Error Count: %d\n", finalMetrics.ErrorCount)
	fmt.Printf("Error Rate: %.2f%%\n", float64(finalMetrics.ErrorCount)/float64(finalMetrics.ContextRequests)*100)
	fmt.Printf("Avg Response Time: %v\n", finalMetrics.AvgResponseTime)
	fmt.Printf("Max Response Time: %v\n", finalMetrics.MaxResponseTime)
	fmt.Printf("Min Response Time: %v\n", finalMetrics.MinResponseTime)
	fmt.Printf("==================================\n\n")

	// Log test results
	t.Logf("Baseline profiling complete - %d requests in %v (%.2f req/sec)",
		totalRequests, totalTime, float64(totalRequests)/totalTime.Seconds())

	// Performance assertions
	if finalMetrics.AvgResponseTime > 50*time.Millisecond {
		t.Logf("Warning: Average response time (%v) is higher than expected threshold (50ms)",
			finalMetrics.AvgResponseTime)
	}

	if finalMetrics.ErrorCount > 0 {
		t.Logf("Warning: %d errors occurred during baseline profiling", finalMetrics.ErrorCount)
	}

	// Memory growth check
	memoryIncrease := finalMetrics.MemoryUsage - baselineMetrics.MemoryUsage
	if memoryIncrease > 10*1024*1024 { // 10MB threshold
		t.Logf("Warning: Memory increased by %.2f MB during test",
			float64(memoryIncrease)/1024/1024)
	}
}

// TestDataStructureAnalysis analyzes data structure usage patterns
func TestDataStructureAnalysis(t *testing.T) {
	// Capture initial state
	initialAnalysis := AnalyzeDataStructureUsage()

	// Create some data structures to analyze
	logger := NewStructuredLogger("analysis-test", "1.0.0")
	cg := NewContextGatherer(logger)

	// Generate some load
	ctx := context.Background()
	req := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "analysis-test",
		Fields:       []string{"id", "type", "status", "config", "services"},
	}

	// Run multiple requests to generate data structure usage
	for i := 0; i < 50; i++ {
		_, err := cg.GatherContext(ctx, req)
		if err != nil {
			t.Logf("Request %d failed: %v", i, err)
		}
	}

	// Analyze final state
	finalAnalysis := AnalyzeDataStructureUsage()

	// Compare and report
	fmt.Printf("\n=== Data Structure Analysis ===\n")
	fmt.Printf("Heap Allocated: %d -> %d bytes (%.2f MB -> %.2f MB)\n",
		initialAnalysis["heap_allocated"], finalAnalysis["heap_allocated"],
		float64(initialAnalysis["heap_allocated"].(uint64))/1024/1024,
		float64(finalAnalysis["heap_allocated"].(uint64))/1024/1024)

	fmt.Printf("Heap Objects: %d -> %d\n",
		initialAnalysis["heap_objects"], finalAnalysis["heap_objects"])

	fmt.Printf("GC Count: %d -> %d\n",
		initialAnalysis["gc_count"], finalAnalysis["gc_count"])

	if finalAnalysis["gc_count"].(uint32) > initialAnalysis["gc_count"].(uint32) {
		fmt.Printf("GC Pause Average: %d ns\n", finalAnalysis["gc_pause_avg"])
	}

	fmt.Printf("Stack In Use: %d -> %d bytes\n",
		initialAnalysis["stack_in_use"], finalAnalysis["stack_in_use"])

	fmt.Printf("==============================\n\n")

	t.Logf("Data structure analysis complete")
}

// TestOptimizationRecommendations tests the recommendation system
func TestOptimizationRecommendations(t *testing.T) {
	// Create test metrics with various scenarios
	testCases := []struct {
		name    string
		metrics *BaselineMetrics
	}{
		{
			name: "High Memory Usage",
			metrics: &BaselineMetrics{
				MemoryUsage:     200 * 1024 * 1024, // 200MB
				AvgResponseTime: 50 * time.Millisecond,
				GoroutineCount:  100,
				ContextRequests: 1000,
				ErrorCount:      10,
			},
		},
		{
			name: "High Response Time",
			metrics: &BaselineMetrics{
				MemoryUsage:     50 * 1024 * 1024, // 50MB
				AvgResponseTime: 200 * time.Millisecond,
				GoroutineCount:  100,
				ContextRequests: 1000,
				ErrorCount:      20,
			},
		},
		{
			name: "High Goroutine Count",
			metrics: &BaselineMetrics{
				MemoryUsage:     50 * 1024 * 1024, // 50MB
				AvgResponseTime: 50 * time.Millisecond,
				GoroutineCount:  1500,
				ContextRequests: 1000,
				ErrorCount:      5,
			},
		},
		{
			name: "High Error Rate",
			metrics: &BaselineMetrics{
				MemoryUsage:     50 * 1024 * 1024, // 50MB
				AvgResponseTime: 50 * time.Millisecond,
				GoroutineCount:  100,
				ContextRequests: 1000,
				ErrorCount:      100, // 10% error rate
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			recommendations := RecommendOptimizations(tc.metrics)

			fmt.Printf("\n=== Recommendations for %s ===\n", tc.name)
			if len(recommendations) == 0 {
				fmt.Printf("No specific recommendations - performance within acceptable thresholds\n")
			} else {
				for i, rec := range recommendations {
					fmt.Printf("%d. %s\n", i+1, rec)
				}
			}
			fmt.Printf("=====================================\n")

			t.Logf("%s: %d recommendations generated", tc.name, len(recommendations))
		})
	}
}

// BenchmarkContextGatheringPerformance runs Go benchmark for context gathering
func BenchmarkContextGatheringPerformance(b *testing.B) {
	logger := NewStructuredLogger("benchmark", "1.0.0")
	cg := NewContextGatherer(logger)

	req := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "benchmark-env",
		Fields:       []string{"id", "type", "status"},
	}

	ctx := context.Background()

	b.ResetTimer() // Reset timer after setup

	for i := 0; i < b.N; i++ {
		_, err := cg.GatherContext(ctx, req)
		if err != nil {
			b.Errorf("Context gathering failed: %v", err)
		}
	}
}

// TestFullProfilingWorkflow tests the complete profiling workflow
func TestFullProfilingWorkflow(t *testing.T) {
	// Skip this test in short mode to avoid creating profile files
	if testing.Short() {
		t.Skip("Skipping full profiling workflow in short mode")
	}

	profiler := NewPerformanceProfiler()
	logger := NewStructuredLogger("workflow-test", "1.0.0")
	cg := NewContextGatherer(logger)

	// Start profiling
	cpuFile := "/tmp/cpu_profile_test.prof"
	memFile := "/tmp/mem_profile_test.prof"

	if err := profiler.StartProfiling(cpuFile, memFile); err != nil {
		t.Fatalf("Failed to start profiling: %v", err)
	}

	// Run some load
	ctx := context.Background()
	req := &ContextRequest{
		ResourceType: "environment",
		ResourceID:   "workflow-test",
		Fields:       []string{"id", "type", "status", "config"},
	}

	for i := 0; i < 100; i++ {
		_, err := cg.GatherContext(ctx, req)
		if err != nil {
			t.Logf("Request %d failed: %v", i, err)
		}
	}

	// Stop profiling
	if err := profiler.StopProfiling(); err != nil {
		t.Errorf("Failed to stop profiling: %v", err)
	}

	// Verify profile files were created
	if _, err := os.Stat(cpuFile); os.IsNotExist(err) {
		t.Errorf("CPU profile file was not created: %s", cpuFile)
	} else {
		os.Remove(cpuFile) // Cleanup
		t.Logf("CPU profile file created successfully")
	}

	if _, err := os.Stat(memFile); os.IsNotExist(err) {
		t.Errorf("Memory profile file was not created: %s", memFile)
	} else {
		os.Remove(memFile) // Cleanup
		t.Logf("Memory profile file created successfully")
	}

	// Print final metrics
	profiler.PrintMetrics()

	t.Logf("Full profiling workflow completed successfully")
}

// TestProfilingMainFunction demonstrates how to use profiling in main function
func TestProfilingMainFunction(t *testing.T) {
	// This test demonstrates the pattern to use in main()
	profiler := NewPerformanceProfiler()

	// Capture baseline
	baseline := profiler.CaptureBaselineMetrics()
	t.Logf("Application started - Memory: %.2f MB, Goroutines: %d",
		float64(baseline.MemoryUsage)/1024/1024, baseline.GoroutineCount)

	// Simulate application work
	logger := NewStructuredLogger("main-simulation", "1.0.0")
	cg := NewContextGatherer(logger)

	// Simulate periodic profiling
	for round := 0; round < 3; round++ {
		t.Logf("Round %d starting", round+1)

		for i := 0; i < 20; i++ {
			ctx := context.Background()
			req := &ContextRequest{
				ResourceType: "environment",
				ResourceID:   fmt.Sprintf("sim-env-%d", i),
				Fields:       []string{"id", "type", "status"},
			}

			startTime := time.Now()
			_, err := cg.GatherContext(ctx, req)
			responseTime := time.Since(startTime)

			profiler.UpdateMetrics(responseTime, err != nil)
		}

		// Print metrics every round
		current := profiler.GetCurrentMetrics()
		t.Logf("Round %d complete - Requests: %d, Avg Response: %v, Memory: %.2f MB",
			round+1, current.ContextRequests, current.AvgResponseTime,
			float64(current.MemoryUsage)/1024/1024)
	}

	// Final report
	final := profiler.GetCurrentMetrics()
	recommendations := RecommendOptimizations(final)

	log.Printf("Application profiling complete:")
	log.Printf("- Total requests: %d", final.ContextRequests)
	log.Printf("- Average response time: %v", final.AvgResponseTime)
	log.Printf("- Error rate: %.2f%%", float64(final.ErrorCount)/float64(final.ContextRequests)*100)
	log.Printf("- Memory usage: %.2f MB", float64(final.MemoryUsage)/1024/1024)

	if len(recommendations) > 0 {
		log.Printf("Optimization recommendations:")
		for i, rec := range recommendations {
			log.Printf("  %d. %s", i+1, rec)
		}
	}

	t.Logf("Main function profiling simulation completed")
}
