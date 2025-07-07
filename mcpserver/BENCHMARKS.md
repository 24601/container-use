# MCP Server Performance Benchmarking Suite

This directory contains a comprehensive performance benchmarking suite for the Enhanced MCP Server that measures request latency, throughput, resource consumption, and error rates under various load conditions.

## Overview

The benchmarking suite tests performance across two transport mechanisms:
- **stdio**: Standard input/output communication (typical for command-line tools)
- **HTTP**: HTTP-based communication (typical for web services)

## Features

### Measured Metrics
- **Request Throughput**: Requests per second
- **Latency Statistics**: Average, P95, and P99 latency measurements
- **Resource Usage**: Memory consumption during load testing
- **Error Rates**: Percentage of failed requests
- **Load Scenarios**: Light and heavy load testing for both transports

### Benchmark Scenarios

1. **stdio_light_load**: 10 concurrent clients, 100 requests/client, 1KB payload, 30s duration
2. **stdio_heavy_load**: 50 concurrent clients, 200 requests/client, 10KB payload, 60s duration  
3. **http_light_load**: 10 concurrent clients, 100 requests/client, 1KB payload, 30s duration
4. **http_heavy_load**: 50 concurrent clients, 200 requests/client, 10KB payload, 60s duration

### Performance Baselines

The suite includes predefined performance baselines for validation:

| Scenario | Requests/sec | Avg Latency | P95 Latency | P99 Latency | Memory | Max Error Rate |
|----------|-------------|-------------|-------------|-------------|---------|---------------|
| stdio_light_load | 1000 | 10ms | 50ms | 100ms | 50MB | 1% |
| stdio_heavy_load | 500 | 20ms | 100ms | 200ms | 100MB | 5% |
| http_light_load | 800 | 15ms | 75ms | 150ms | 75MB | 1% |
| http_heavy_load | 400 | 30ms | 150ms | 300ms | 150MB | 5% |

## Running the Benchmarks

### Prerequisites

Ensure you have:
- Go 1.24+ installed
- All project dependencies installed (`go mod download`)
- Sufficient system resources for load testing

### Command Line Options

#### 1. Run Full Benchmark Suite
```bash
cd mcpserver
go test -run TestPerformanceBenchmarkSuite -v
```

#### 2. Run Individual Go Benchmarks
```bash
# Light load stdio benchmark
go test -bench BenchmarkStdioTransportLightLoad -benchmem

# Light load HTTP benchmark  
go test -bench BenchmarkHTTPTransportLightLoad -benchmem

# Run all Go benchmarks
go test -bench . -benchmem
```

#### 3. Skip Benchmarks in Short Mode
```bash
# Benchmarks are automatically skipped when using -short
go test -short
```

### Output and Reports

#### Console Output
The benchmark suite provides detailed console output including:
- Real-time progress updates
- Individual test results with metrics
- Baseline validation results
- Summary statistics

#### Generated Reports
Benchmark results are automatically saved to:
```
.taskmaster/reports/benchmark_report_YYYY-MM-DD_HH-MM-SS.md
```

The report includes:
- Timestamp of benchmark execution
- Detailed metrics for each scenario
- Performance comparison data
- Resource usage statistics

## Understanding Results

### Key Metrics Explained

- **Requests/sec**: Total throughput capacity
- **Average Latency**: Mean response time across all requests
- **P95 Latency**: 95th percentile - 95% of requests complete within this time
- **P99 Latency**: 99th percentile - 99% of requests complete within this time  
- **Memory Usage**: Additional memory consumed during load testing
- **Error Rate**: Percentage of requests that failed

### Performance Analysis

#### Good Performance Indicators
- ✅ Throughput meets or exceeds baseline requirements
- ✅ Latency percentiles remain within acceptable bounds
- ✅ Memory usage scales linearly with load
- ✅ Error rates stay below 5% even under heavy load

#### Performance Warning Signs
- ⚠️ Throughput significantly below baseline (>20% decrease)
- ⚠️ P95/P99 latencies showing high variance
- ⚠️ Memory usage growing exponentially
- ⚠️ Error rates above 5% in light load scenarios

## Customization

### Adding New Scenarios

To add custom benchmark scenarios, modify the `NewBenchmarkSuite()` function:

```go
configs: map[string]BenchmarkConfig{
    "custom_scenario": {
        Duration:          45 * time.Second,
        ConcurrentClients: 25,  
        RequestsPerClient: 150,
        PayloadSize:       5120, // 5KB
        Transport:         "stdio",
    },
}
```

### Adjusting Baselines

Update baseline expectations in the `BaselineBenchmarks` variable:

```go
"custom_scenario": {
    RequestsPerSecond: 600,
    AvgLatencyMs:      25,
    P95LatencyMs:      125,
    P99LatencyMs:      250,
    MemoryUsageMB:     80,
    ErrorRate:         0.03, // 3%
},
```

### Tolerance Levels

The validation tolerance is set to 20% by default. Adjust in `ValidateAgainstBaseline()`:

```go
tolerance := 0.2 // 20% tolerance
```

## Continuous Integration

### Automated Testing

Include benchmarks in CI/CD pipelines:

```yaml
# Example GitHub Actions step
- name: Run Performance Benchmarks
  run: |
    cd mcpserver
    go test -run TestPerformanceBenchmarkSuite -v
    
# Optional: Upload benchmark reports as artifacts
- name: Upload Benchmark Reports
  uses: actions/upload-artifact@v3
  with:
    name: benchmark-reports
    path: .taskmaster/reports/benchmark_report_*.md
```

### Performance Regression Detection

Set up alerts for performance regressions:
- Monitor benchmark report outputs
- Alert on baseline validation failures
- Track performance trends over time

## Troubleshooting

### Common Issues

#### High Error Rates
- Check system resource availability (CPU, memory)
- Verify network connectivity for HTTP tests
- Reduce concurrent clients or payload size

#### Inconsistent Results
- Ensure system is not under other load during testing
- Run multiple iterations and average results
- Consider system-specific performance characteristics

#### Memory Issues
- Monitor system memory during tests
- Adjust benchmark duration or payload sizes
- Check for memory leaks in server implementation

### Environment Considerations

- **Development**: Use lighter load scenarios for faster feedback
- **Staging**: Run full benchmark suite to catch performance issues
- **Production**: Monitor real-world performance metrics alongside benchmarks

## Contributing

When modifying the MCP server implementation:

1. Run benchmarks before and after changes
2. Document any expected performance impacts
3. Update baselines if architectural changes warrant it
4. Include benchmark results in pull request descriptions

## References

- [Go Testing Package](https://golang.org/pkg/testing/)
- [MCP Protocol Specification](https://github.com/mark3labs/mcp-go)
- [Performance Testing Best Practices](https://golang.org/doc/diagnostics.html)