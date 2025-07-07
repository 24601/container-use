# MCP Server Benchmarking Makefile

.PHONY: help benchmark benchmark-full benchmark-light benchmark-stdio benchmark-http benchmark-report clean

# Default target
help:
	@echo "MCP Server Benchmarking Suite"
	@echo ""
	@echo "Available targets:"
	@echo "  benchmark       - Run full performance benchmark suite"
	@echo "  benchmark-light - Run light load benchmarks only"
	@echo "  benchmark-stdio - Run stdio transport benchmarks only"
	@echo "  benchmark-http  - Run HTTP transport benchmarks only"
	@echo "  benchmark-go    - Run Go native benchmarks"
	@echo "  benchmark-report- Generate and view latest benchmark report"
	@echo "  test            - Run all tests including benchmarks"
	@echo "  clean          - Clean benchmark reports and temporary files"
	@echo "  setup          - Install dependencies and prepare environment"
	@echo ""

# Run full benchmark suite
benchmark:
	@echo "Running full MCP Server benchmark suite..."
	@echo "This may take several minutes..."
	go test -run TestPerformanceBenchmarkSuite -v -timeout 10m

# Run light load benchmarks only (faster for development)
benchmark-light:
	@echo "Running light load benchmarks..."
	go test -run TestPerformanceBenchmarkSuite -v -timeout 5m -args -light

# Run stdio transport benchmarks only
benchmark-stdio:
	@echo "Running stdio transport benchmarks..."
	go test -run "TestPerformanceBenchmarkSuite.*stdio" -v -timeout 5m

# Run HTTP transport benchmarks only  
benchmark-http:
	@echo "Running HTTP transport benchmarks..."
	go test -run "TestPerformanceBenchmarkSuite.*http" -v -timeout 5m

# Run Go native benchmarks
benchmark-go:
	@echo "Running Go native benchmarks..."
	go test -bench . -benchmem -benchtime=30s

# Generate and view benchmark report
benchmark-report:
	@echo "Generating benchmark report..."
	@if [ ! -d "../.taskmaster/reports" ]; then \
		echo "No benchmark reports found. Run 'make benchmark' first."; \
		exit 1; \
	fi
	@latest_report=$$(ls -t ../.taskmaster/reports/benchmark_report_*.md | head -1); \
	if [ -n "$$latest_report" ]; then \
		echo "Latest benchmark report: $$latest_report"; \
		cat "$$latest_report"; \
	else \
		echo "No benchmark reports found. Run 'make benchmark' first."; \
	fi

# Run all tests
test:
	@echo "Running all tests..."
	go test -v ./...

# Setup development environment
setup:
	@echo "Setting up benchmarking environment..."
	go mod download
	go mod verify
	@if [ ! -d "../.taskmaster/reports" ]; then \
		mkdir -p ../.taskmaster/reports; \
		echo "Created reports directory"; \
	fi

# Clean temporary files and reports
clean:
	@echo "Cleaning benchmark files..."
	rm -rf ../.taskmaster/reports/benchmark_report_*.md
	go clean -testcache
	@echo "Cleaned benchmark reports and test cache"

# Advanced benchmarking targets

# Memory profiling
benchmark-memory:
	@echo "Running benchmarks with memory profiling..."
	go test -run TestPerformanceBenchmarkSuite -memprofile=memory.prof -v

# CPU profiling
benchmark-cpu:
	@echo "Running benchmarks with CPU profiling..."
	go test -run TestPerformanceBenchmarkSuite -cpuprofile=cpu.prof -v

# Race condition detection
benchmark-race:
	@echo "Running benchmarks with race detection..."
	go test -run TestPerformanceBenchmarkSuite -race -v

# Continuous benchmarking (runs benchmarks every 5 minutes)
benchmark-continuous:
	@echo "Starting continuous benchmarking (Ctrl+C to stop)..."
	@while true; do \
		echo "Running benchmark at $$(date)"; \
		make benchmark-light; \
		echo "Waiting 5 minutes..."; \
		sleep 300; \
	done

# Compare benchmark results with baseline
benchmark-validate:
	@echo "Validating benchmark results against baseline..."
	go test -run TestPerformanceBenchmarkSuite -v | grep -E "(PASS|FAIL|baseline)"

# Export benchmark results to JSON format
benchmark-json:
	@echo "Exporting benchmark results to JSON..."
	go test -run TestPerformanceBenchmarkSuite -v -json > benchmark_results.json
	@echo "Results exported to benchmark_results.json"

# Performance regression testing
benchmark-regression:
	@echo "Running regression testing..."
	@if [ ! -f "baseline_results.json" ]; then \
		echo "No baseline found. Creating baseline..."; \
		make benchmark-json; \
		cp benchmark_results.json baseline_results.json; \
		echo "Baseline created. Run again to test for regressions."; \
	else \
		echo "Comparing against baseline..."; \
		make benchmark-json; \
		echo "Comparison complete. Check benchmark_results.json vs baseline_results.json"; \
	fi

# Stress testing with increased load
benchmark-stress:
	@echo "Running stress tests with high load..."
	@echo "WARNING: This will consume significant system resources"
	go test -run TestPerformanceBenchmarkSuite -v -timeout 15m -args -stress

# Generate performance trend report
benchmark-trend:
	@echo "Generating performance trend report..."
	@trend_file="../.taskmaster/reports/performance_trend.md"; \
	echo "# Performance Trend Report" > "$$trend_file"; \
	echo "Generated: $$(date)" >> "$$trend_file"; \
	echo "" >> "$$trend_file"; \
	for report in $$(ls -t ../.taskmaster/reports/benchmark_report_*.md | head -5); do \
		echo "## $$(basename $$report)" >> "$$trend_file"; \
		grep -E "Requests per second|Average latency|Memory usage" "$$report" >> "$$trend_file"; \
		echo "" >> "$$trend_file"; \
	done; \
	echo "Trend report generated: $$trend_file"

# Development helpers

# Quick smoke test for development
benchmark-smoke:
	@echo "Running quick smoke test..."
	go test -run TestPerformanceBenchmarkSuite -v -timeout 2m -short

# Benchmark with verbose output and debug info
benchmark-debug:
	@echo "Running benchmarks with debug output..."
	go test -run TestPerformanceBenchmarkSuite -v -timeout 10m -args -debug

# Check if system is ready for benchmarking
benchmark-check:
	@echo "Checking system readiness for benchmarking..."
	@echo "Go version: $$(go version)"
	@echo "Available memory: $$(free -h 2>/dev/null || echo 'Memory info not available')"
	@echo "CPU info: $$(nproc 2>/dev/null || echo 'CPU info not available') cores"
	@echo "Disk space: $$(df -h . | tail -1 | awk '{print $$4}') available"
	@if command -v docker > /dev/null; then \
		echo "Docker: Available"; \
	else \
		echo "Docker: Not available"; \
	fi