#!/bin/bash

# JSON Schema Test Suite
# Tests the Amp Configuration Schema against various valid and invalid configurations

SCHEMA_FILE=".taskmaster/schemas/amp-configuration-schema.json"
TEST_CASES_DIR=".taskmaster/schemas/test-cases"

echo "Running JSON Schema Test Suite"
echo "Schema: $SCHEMA_FILE"
echo "Test Cases Directory: $TEST_CASES_DIR"
echo "----------------------------------------"

# Track test results
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# Function to run a test case
run_test() {
    local test_file="$1"
    local expected_result="$2"  # "valid" or "invalid"
    local test_name=$(basename "$test_file" .json)
    
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    
    echo -n "Testing $test_name... "
    
    if ajv validate -s "$SCHEMA_FILE" -d "$test_file" --strict=false > /dev/null 2>&1; then
        actual_result="valid"
    else
        actual_result="invalid"
    fi
    
    if [ "$actual_result" = "$expected_result" ]; then
        echo "PASS"
        PASSED_TESTS=$((PASSED_TESTS + 1))
    else
        echo "FAIL (expected: $expected_result, got: $actual_result)"
        FAILED_TESTS=$((FAILED_TESTS + 1))
        
        # Show detailed error for failed tests
        echo "  Detailed error:"
        ajv validate -s "$SCHEMA_FILE" -d "$test_file" --strict=false 2>&1 | sed 's/^/    /'
    fi
}

# Test valid configurations
echo "Testing Valid Configurations:"
for test_file in "$TEST_CASES_DIR"/valid-*.json; do
    if [ -f "$test_file" ]; then
        run_test "$test_file" "valid"
    fi
done

echo ""
echo "Testing Invalid Configurations:"
for test_file in "$TEST_CASES_DIR"/invalid-*.json; do
    if [ -f "$test_file" ]; then
        run_test "$test_file" "invalid"
    fi
done

echo ""
echo "----------------------------------------"
echo "Test Results:"
echo "Total Tests: $TOTAL_TESTS"
echo "Passed: $PASSED_TESTS"
echo "Failed: $FAILED_TESTS"

if [ $FAILED_TESTS -eq 0 ]; then
    echo "All tests passed! ✅"
    exit 0
else
    echo "Some tests failed! ❌"
    exit 1
fi