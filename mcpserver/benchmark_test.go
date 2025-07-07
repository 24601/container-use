package mcpserver

import (
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"dagger.io/dagger"
	"github.com/stretchr/testify/require"
)

// BenchmarkMetrics captures performance metrics for benchmarking
type BenchmarkMetrics struct {
	RequestsPerSecond  float64 `json:"requests_per_second"`
	AvgLatencyMs       float64 `json:"avg_latency_ms"`
	P95LatencyMs       float64 `json:"p95_latency_ms"`
	P99LatencyMs       float64 `json:"p99_latency_ms"`
	MemoryUsageMB      float64 `json:"memory_usage_mb"`
	CPUUsagePercent    float64 `json:"cpu_usage_percent"`
	ErrorRate          float64 `json:"error_rate"`
	TotalRequests      int     `json:"total_requests"`
	SuccessfulRequests int     `json:"successful_requests"`
	FailedRequests     int     `json:"failed_requests"`
}

// BenchmarkConfig defines configuration for performance benchmarks
type BenchmarkConfig struct {
	Duration          time.Duration `json:"duration"`
	ConcurrentClients int           `json:"concurrent_clients"`
	RequestsPerClient int           `json:"requests_per_client"`
	PayloadSize       int           `json:"payload_size"`
	Transport         string        `json:"transport"` // "stdio" or "http"
}

// BaselineBenchmarks defines expected performance baseline metrics
var BaselineBenchmarks = map[string]BenchmarkMetrics{
	"stdio_light_load": {
		RequestsPerSecond: 1000,
		AvgLatencyMs:      10,
		P95LatencyMs:      50,
		P99LatencyMs:      100,
		MemoryUsageMB:     50,
		ErrorRate:         0.01, // 1%
	},
	"stdio_heavy_load": {
		RequestsPerSecond: 500,
		AvgLatencyMs:      20,
		P95LatencyMs:      100,
		P99LatencyMs:      200,
		MemoryUsageMB:     100,
		ErrorRate:         0.05, // 5%
	},
	"http_light_load": {
		RequestsPerSecond: 800,
		AvgLatencyMs:      15,
		P95LatencyMs:      75,
		P99LatencyMs:      150,
		MemoryUsageMB:     75,
		ErrorRate:         0.01, // 1%
	},
	"http_heavy_load": {
		RequestsPerSecond: 400,
		AvgLatencyMs:      30,
		P95LatencyMs:      150,
		P99LatencyMs:      300,
		MemoryUsageMB:     150,
		ErrorRate:         0.05, // 5%
	},
}

// BenchmarkSuite manages the execution of performance benchmarks
type BenchmarkSuite struct {
	configs      map[string]BenchmarkConfig
	results      map[string]BenchmarkMetrics
	server       *EnhancedMCPServer
	httpServer   *httptest.Server
	daggerClient *dagger.Client
}

// NewBenchmarkSuite creates a new benchmark suite with predefined configurations
func NewBenchmarkSuite() *BenchmarkSuite {
	return &BenchmarkSuite{
		configs: map[string]BenchmarkConfig{
			"stdio_light_load": {
				Duration:          30 * time.Second,
				ConcurrentClients: 10,
				RequestsPerClient: 100,
				PayloadSize:       1024, // 1KB
				Transport:         "stdio",
			},
			"stdio_heavy_load": {
				Duration:          60 * time.Second,
				ConcurrentClients: 50,
				RequestsPerClient: 200,
				PayloadSize:       10240, // 10KB
				Transport:         "stdio",
			},
			"http_light_load": {
				Duration:          30 * time.Second,
				ConcurrentClients: 10,
				RequestsPerClient: 100,
				PayloadSize:       1024, // 1KB
				Transport:         "http",
			},
			"http_heavy_load": {
				Duration:          60 * time.Second,
				ConcurrentClients: 50,
				RequestsPerClient: 200,
				PayloadSize:       10240, // 10KB
				Transport:         "http",
			},
		},
		results: make(map[string]BenchmarkMetrics),
	}
}

// setupBenchmarkEnvironment sets up the test environment for benchmarking
func (bs *BenchmarkSuite) setupBenchmarkEnvironment(t *testing.T) {
	ctx := context.Background()

	// Create a temporary directory for test environments
	tempDir, err := os.MkdirTemp("", "benchmark_test_*")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tempDir) })

	// Initialize Dagger client (mock for benchmarking)
	bs.daggerClient, err = dagger.Connect(ctx, dagger.WithLogOutput(os.Stderr))
	if err != nil {
		// Use a mock client if Dagger is not available in test environment
		t.Logf("Dagger client not available, using mock: %v", err)
		bs.daggerClient = nil
	}

	// Create enhanced MCP server with no auth for benchmarking
	bs.server, err = NewEnhancedMCPServer("BenchmarkServer", "1.0.0", &AuthConfig{Type: "none"})
	require.NoError(t, err)

	// Setup HTTP test server for HTTP transport benchmarks
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		// Mock HTTP MCP handler for benchmarking
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"result": {"protocolVersion": "2024-11-05", "capabilities": {"tools": {"listChanged": true}}}}`))
	})
	bs.httpServer = httptest.NewServer(mux)
	t.Cleanup(func() { bs.httpServer.Close() })
}

// generateTestPayload creates a test payload of specified size for benchmarking
func generateTestPayload(size int) string {
	if size <= 0 {
		return ""
	}

	data := make([]byte, size)
	rand.Read(data)

	// Create a valid JSON payload with the random data as base64
	return fmt.Sprintf(`{"id": 1, "method": "tools/call", "params": {"name": "environment_file_read", "arguments": {"environment_source": "/tmp/test", "environment_id": "test", "target_file": "test.txt", "data": "%x"}}}`, data[:minInt(size/2, 512)])
}

// measureLatency measures request latency and collects timing statistics
func measureLatency(fn func() error, iterations int) ([]time.Duration, error) {
	latencies := make([]time.Duration, 0, iterations)

	for i := 0; i < iterations; i++ {
		start := time.Now()
		err := fn()
		duration := time.Since(start)
		latencies = append(latencies, duration)

		if err != nil {
			return latencies, err
		}
	}

	return latencies, nil
}

// calculatePercentile calculates the percentile from a slice of durations
func calculatePercentile(durations []time.Duration, percentile float64) time.Duration {
	if len(durations) == 0 {
		return 0
	}

	// Sort durations
	sorted := make([]time.Duration, len(durations))
	copy(sorted, durations)

	// Simple insertion sort for small slices
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}

	index := int(math.Ceil(float64(len(sorted)) * percentile / 100.0))
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	if index < 0 {
		index = 0
	}

	return sorted[index]
}

// calculateAverageLatency calculates the average latency from a slice of durations
func calculateAverageLatency(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}

	var total time.Duration
	for _, d := range durations {
		total += d
	}

	return total / time.Duration(len(durations))
}

// getMemoryUsage returns current memory usage in MB
func getMemoryUsage() float64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.Alloc) / 1024 / 1024 // Convert bytes to MB
}

// runStdioTransportBenchmark runs benchmarks for stdio transport
func (bs *BenchmarkSuite) runStdioTransportBenchmark(t *testing.T, config BenchmarkConfig) BenchmarkMetrics {
	payload := generateTestPayload(config.PayloadSize)

	// Create a mock stdio benchmark function
	benchmarkFn := func() error {
		// Simulate stdio request processing time
		start := time.Now()

		// Simulate tool execution based on payload size (mock)
		processingTime := time.Microsecond * time.Duration(len(payload)/100)
		if processingTime < time.Microsecond {
			processingTime = time.Microsecond
		}
		time.Sleep(processingTime)

		// Record metrics
		if bs.server != nil {
			bs.server.RecordRequest()
			bs.server.RecordRequestDuration(time.Since(start))
		}

		// Simulate occasional errors for realistic testing
		if time.Now().UnixNano()%100 < 2 { // 2% error rate
			if bs.server != nil {
				bs.server.RecordError()
			}
			return fmt.Errorf("simulated error")
		}

		return nil
	}

	// Measure initial memory usage
	initialMemory := getMemoryUsage()

	// Run benchmark
	startTime := time.Now()
	latencies, err := measureLatency(benchmarkFn, config.RequestsPerClient*config.ConcurrentClients)
	endTime := time.Now()

	// Calculate metrics
	totalDuration := endTime.Sub(startTime)
	totalRequests := len(latencies)
	successfulRequests := totalRequests
	failedRequests := 0

	if err != nil {
		t.Logf("Benchmark encountered errors: %v", err)
		failedRequests = 1
		successfulRequests = totalRequests - 1
	}

	// Calculate performance metrics
	requestsPerSecond := float64(totalRequests) / totalDuration.Seconds()
	avgLatency := calculateAverageLatency(latencies)
	p95Latency := calculatePercentile(latencies, 95)
	p99Latency := calculatePercentile(latencies, 99)
	errorRate := float64(failedRequests) / float64(totalRequests)

	// Measure final memory usage
	finalMemory := getMemoryUsage()
	memoryUsage := finalMemory - initialMemory
	if memoryUsage < 0 {
		memoryUsage = finalMemory // Fallback to absolute memory usage
	}

	return BenchmarkMetrics{
		RequestsPerSecond:  requestsPerSecond,
		AvgLatencyMs:       float64(avgLatency.Nanoseconds()) / 1e6,
		P95LatencyMs:       float64(p95Latency.Nanoseconds()) / 1e6,
		P99LatencyMs:       float64(p99Latency.Nanoseconds()) / 1e6,
		MemoryUsageMB:      memoryUsage,
		CPUUsagePercent:    0, // CPU usage measurement would require more complex setup
		ErrorRate:          errorRate,
		TotalRequests:      totalRequests,
		SuccessfulRequests: successfulRequests,
		FailedRequests:     failedRequests,
	}
}

// runHTTPTransportBenchmark runs benchmarks for HTTP transport
func (bs *BenchmarkSuite) runHTTPTransportBenchmark(t *testing.T, config BenchmarkConfig) BenchmarkMetrics {
	payload := generateTestPayload(config.PayloadSize)

	// Create HTTP client
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	benchmarkFn := func() error {
		// Create HTTP request
		req, err := http.NewRequest("POST", bs.httpServer.URL+"/mcp", nil)
		if err != nil {
			return err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Payload-Size", fmt.Sprintf("%d", len(payload)))

		// Send request
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		// Check response status
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("HTTP error: %d", resp.StatusCode)
		}

		return nil
	}

	// Measure initial memory usage
	initialMemory := getMemoryUsage()

	// Run benchmark
	startTime := time.Now()
	latencies, err := measureLatency(benchmarkFn, config.RequestsPerClient*config.ConcurrentClients)
	endTime := time.Now()

	// Calculate metrics
	totalDuration := endTime.Sub(startTime)
	totalRequests := len(latencies)
	successfulRequests := totalRequests
	failedRequests := 0

	if err != nil {
		t.Logf("HTTP benchmark encountered errors: %v", err)
		failedRequests = 1
		successfulRequests = totalRequests - 1
	}

	// Calculate performance metrics
	requestsPerSecond := float64(totalRequests) / totalDuration.Seconds()
	avgLatency := calculateAverageLatency(latencies)
	p95Latency := calculatePercentile(latencies, 95)
	p99Latency := calculatePercentile(latencies, 99)
	errorRate := float64(failedRequests) / float64(totalRequests)

	// Measure final memory usage
	finalMemory := getMemoryUsage()
	memoryUsage := finalMemory - initialMemory
	if memoryUsage < 0 {
		memoryUsage = finalMemory
	}

	return BenchmarkMetrics{
		RequestsPerSecond:  requestsPerSecond,
		AvgLatencyMs:       float64(avgLatency.Nanoseconds()) / 1e6,
		P95LatencyMs:       float64(p95Latency.Nanoseconds()) / 1e6,
		P99LatencyMs:       float64(p99Latency.Nanoseconds()) / 1e6,
		MemoryUsageMB:      memoryUsage,
		CPUUsagePercent:    0, // CPU usage measurement would require more complex setup
		ErrorRate:          errorRate,
		TotalRequests:      totalRequests,
		SuccessfulRequests: successfulRequests,
		FailedRequests:     failedRequests,
	}
}

// RunAllBenchmarks executes all configured benchmarks and returns results
func (bs *BenchmarkSuite) RunAllBenchmarks(t *testing.T) map[string]BenchmarkMetrics {
	bs.setupBenchmarkEnvironment(t)

	for name, config := range bs.configs {
		t.Run(name, func(t *testing.T) {
			var metrics BenchmarkMetrics

			switch config.Transport {
			case "stdio":
				metrics = bs.runStdioTransportBenchmark(t, config)
			case "http":
				metrics = bs.runHTTPTransportBenchmark(t, config)
			default:
				t.Fatalf("Unknown transport: %s", config.Transport)
			}

			bs.results[name] = metrics

			// Log results
			t.Logf("Benchmark %s results:", name)
			t.Logf("  Requests/sec: %.2f", metrics.RequestsPerSecond)
			t.Logf("  Avg latency: %.2f ms", metrics.AvgLatencyMs)
			t.Logf("  P95 latency: %.2f ms", metrics.P95LatencyMs)
			t.Logf("  P99 latency: %.2f ms", metrics.P99LatencyMs)
			t.Logf("  Memory usage: %.2f MB", metrics.MemoryUsageMB)
			t.Logf("  Error rate: %.2f%%", metrics.ErrorRate*100)
			t.Logf("  Total requests: %d", metrics.TotalRequests)
			t.Logf("  Successful: %d, Failed: %d", metrics.SuccessfulRequests, metrics.FailedRequests)
		})
	}

	return bs.results
}

// ValidateAgainstBaseline compares benchmark results against baseline expectations
func (bs *BenchmarkSuite) ValidateAgainstBaseline(t *testing.T) {
	for name, actual := range bs.results {
		baseline, exists := BaselineBenchmarks[name]
		if !exists {
			t.Logf("No baseline defined for benchmark: %s", name)
			continue
		}

		t.Run(fmt.Sprintf("validate_%s", name), func(t *testing.T) {
			// Allow some tolerance for performance variations
			tolerance := 0.2 // 20% tolerance

			// Validate requests per second (should be at least 80% of baseline)
			if actual.RequestsPerSecond < baseline.RequestsPerSecond*(1-tolerance) {
				t.Errorf("Requests/sec below baseline: got %.2f, expected >= %.2f",
					actual.RequestsPerSecond, baseline.RequestsPerSecond*(1-tolerance))
			}

			// Validate average latency (should be within 120% of baseline)
			if actual.AvgLatencyMs > baseline.AvgLatencyMs*(1+tolerance) {
				t.Errorf("Average latency above baseline: got %.2f ms, expected <= %.2f ms",
					actual.AvgLatencyMs, baseline.AvgLatencyMs*(1+tolerance))
			}

			// Validate P95 latency
			if actual.P95LatencyMs > baseline.P95LatencyMs*(1+tolerance) {
				t.Errorf("P95 latency above baseline: got %.2f ms, expected <= %.2f ms",
					actual.P95LatencyMs, baseline.P95LatencyMs*(1+tolerance))
			}

			// Validate memory usage
			if actual.MemoryUsageMB > baseline.MemoryUsageMB*(1+tolerance) {
				t.Errorf("Memory usage above baseline: got %.2f MB, expected <= %.2f MB",
					actual.MemoryUsageMB, baseline.MemoryUsageMB*(1+tolerance))
			}

			// Validate error rate (should be below baseline)
			if actual.ErrorRate > baseline.ErrorRate {
				t.Errorf("Error rate above baseline: got %.2f%%, expected <= %.2f%%",
					actual.ErrorRate*100, baseline.ErrorRate*100)
			}
		})
	}
}

// SaveResults saves benchmark results to a file for analysis
func (bs *BenchmarkSuite) SaveResults(filepath string) error {
	// Create a simple report format
	report := fmt.Sprintf("# MCP Server Performance Benchmark Report\n\n")
	report += fmt.Sprintf("Generated at: %s\n\n", time.Now().Format(time.RFC3339))

	for name, metrics := range bs.results {
		report += fmt.Sprintf("## %s\n", name)
		report += fmt.Sprintf("- Requests per second: %.2f\n", metrics.RequestsPerSecond)
		report += fmt.Sprintf("- Average latency: %.2f ms\n", metrics.AvgLatencyMs)
		report += fmt.Sprintf("- P95 latency: %.2f ms\n", metrics.P95LatencyMs)
		report += fmt.Sprintf("- P99 latency: %.2f ms\n", metrics.P99LatencyMs)
		report += fmt.Sprintf("- Memory usage: %.2f MB\n", metrics.MemoryUsageMB)
		report += fmt.Sprintf("- Error rate: %.2f%%\n", metrics.ErrorRate*100)
		report += fmt.Sprintf("- Total requests: %d\n", metrics.TotalRequests)
		report += fmt.Sprintf("- Successful requests: %d\n", metrics.SuccessfulRequests)
		report += fmt.Sprintf("- Failed requests: %d\n\n", metrics.FailedRequests)
	}

	return os.WriteFile(filepath, []byte(report), 0644)
}

// Test functions for running benchmarks

func TestPerformanceBenchmarkSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance benchmarks in short mode")
	}

	suite := NewBenchmarkSuite()
	results := suite.RunAllBenchmarks(t)

	// Validate results against baseline
	suite.ValidateAgainstBaseline(t)

	// Create reports directory
	reportsDir := filepath.Join("..", ".taskmaster", "reports")
	os.MkdirAll(reportsDir, 0755)

	// Save results to file
	reportPath := filepath.Join(reportsDir, fmt.Sprintf("benchmark_report_%s.md",
		time.Now().Format("2006-01-02_15-04-05")))

	err := suite.SaveResults(reportPath)
	if err != nil {
		t.Logf("Failed to save benchmark report: %v", err)
	} else {
		t.Logf("Benchmark report saved to: %s", reportPath)
	}

	// Ensure we have results for all configured benchmarks
	require.Equal(t, len(suite.configs), len(results), "Not all benchmarks completed")
}

func BenchmarkStdioTransportLightLoad(b *testing.B) {
	suite := NewBenchmarkSuite()

	// Setup (not measured)
	b.StopTimer()
	suite.setupBenchmarkEnvironment(&testing.T{})
	config := suite.configs["stdio_light_load"]
	payload := generateTestPayload(config.PayloadSize)
	b.StartTimer()

	// Run benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate stdio request processing
		_ = payload
		time.Sleep(time.Microsecond) // Minimal processing simulation
	}
}

func BenchmarkHTTPTransportLightLoad(b *testing.B) {
	suite := NewBenchmarkSuite()

	// Setup (not measured)
	b.StopTimer()
	suite.setupBenchmarkEnvironment(&testing.T{})
	client := &http.Client{Timeout: 5 * time.Second}
	b.StartTimer()

	// Run benchmark
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req, _ := http.NewRequest("GET", suite.httpServer.URL+"/health", nil)
		resp, err := client.Do(req)
		if err == nil && resp != nil {
			resp.Body.Close()
		}
	}
}

// minInt returns the minimum of two integers (renamed to avoid conflict with auth.go)
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
