package mcpserver

import (
	"testing"
	"time"
)

func TestNewMonitoringSystem(t *testing.T) {
	logger := NewStructuredLogger("test_service", "1.0.0")
	config := GetDefaultMonitoringConfig()

	ms := NewMonitoringSystem(config, logger)

	if ms == nil {
		t.Fatal("Expected monitoring system to be created")
	}

	if ms.config != config {
		t.Error("Expected config to be set correctly")
	}

	if ms.structuredLogger != logger {
		t.Error("Expected logger to be set correctly")
	}

	// Test with nil config - should use defaults
	ms2 := NewMonitoringSystem(nil, logger)
	if ms2 == nil {
		t.Fatal("Expected monitoring system to be created with default config")
	}

	if !ms2.config.Enabled {
		t.Error("Expected default config to be enabled")
	}
}

func TestGetDefaultMonitoringConfig(t *testing.T) {
	config := GetDefaultMonitoringConfig()

	if !config.Enabled {
		t.Error("Expected default config to be enabled")
	}

	if config.MetricsInterval != 30*time.Second {
		t.Error("Expected default metrics interval to be 30 seconds")
	}

	if config.AlertCheckInterval != 15*time.Second {
		t.Error("Expected default alert check interval to be 15 seconds")
	}

	if len(config.Rules) == 0 {
		t.Error("Expected default config to have alert rules")
	}

	// Check that we have expected default rules
	ruleNames := make(map[string]bool)
	for _, rule := range config.Rules {
		ruleNames[rule.Name] = true
	}

	expectedRules := []string{
		"high_error_rate",
		"high_memory_usage",
		"high_goroutine_count",
		"high_auth_failure_rate",
	}

	for _, expected := range expectedRules {
		if !ruleNames[expected] {
			t.Errorf("Expected default rule '%s' to be present", expected)
		}
	}
}

func TestMetricsCollection(t *testing.T) {
	logger := NewStructuredLogger("test_service", "1.0.0")
	config := &MonitoringConfig{
		Enabled:           false, // Disable automatic collection for testing
		MetricsInterval:   100 * time.Millisecond,
		MaxMetricsHistory: 10,
	}

	ms := NewMonitoringSystem(config, logger)

	// Test metric increments
	ms.IncrementRequestCount()
	ms.UpdateRequestDuration(100 * time.Millisecond)
	ms.IncrementRequestCount()
	ms.IncrementErrorCount()
	ms.RecordAuthSuccess()
	ms.RecordAuthFailure()
	ms.RecordToolInvocation()

	metrics := ms.GetCurrentMetrics()

	if metrics.RequestCount != 2 {
		t.Errorf("Expected request count to be 2, got %d", metrics.RequestCount)
	}

	if metrics.ErrorCount != 1 {
		t.Errorf("Expected error count to be 1, got %d", metrics.ErrorCount)
	}

	if metrics.AuthSuccessCount != 1 {
		t.Errorf("Expected auth success count to be 1, got %d", metrics.AuthSuccessCount)
	}

	if metrics.AuthFailureCount != 1 {
		t.Errorf("Expected auth failure count to be 1, got %d", metrics.AuthFailureCount)
	}

	if metrics.ToolInvocationCount != 1 {
		t.Errorf("Expected tool invocation count to be 1, got %d", metrics.ToolInvocationCount)
	}

	if metrics.ErrorRate != 0.5 {
		t.Errorf("Expected error rate to be 0.5, got %f", metrics.ErrorRate)
	}

	if metrics.AvgRequestDuration != 100*time.Millisecond {
		t.Errorf("Expected avg request duration to be 100ms, got %v", metrics.AvgRequestDuration)
	}

	// Test manual metrics collection
	ms.collectMetrics()

	history := ms.GetMetricsHistory()
	if len(history) == 0 {
		t.Error("Expected metrics history to contain entries after collection")
	}
}

func TestAlertRuleEvaluation(t *testing.T) {
	logger := NewStructuredLogger("test_service", "1.0.0")
	config := &MonitoringConfig{
		Enabled:            false,
		AlertCheckInterval: 100 * time.Millisecond,
		Rules: []AlertRule{
			{
				Name:        "test_error_rate",
				MetricName:  "error_rate",
				Operator:    "gt",
				Threshold:   0.1,
				Duration:    1 * time.Second,
				Cooldown:    5 * time.Second,
				Enabled:     true,
				Description: "Test error rate alert",
			},
		},
	}

	ms := NewMonitoringSystem(config, logger)

	// Set up conditions that should trigger an alert
	for i := 0; i < 10; i++ {
		ms.IncrementRequestCount()
	}
	for i := 0; i < 2; i++ {
		ms.IncrementErrorCount()
	}

	// Manually check alerts
	ms.checkAlerts()

	alerts := ms.GetActiveAlerts()
	if len(alerts) != 1 {
		t.Errorf("Expected 1 active alert, got %d", len(alerts))
	}

	if alert, exists := alerts["test_error_rate"]; !exists {
		t.Error("Expected test_error_rate alert to be active")
	} else {
		if alert.Value != 0.2 {
			t.Errorf("Expected alert value to be 0.2, got %f", alert.Value)
		}
		if alert.Severity == "" {
			t.Error("Expected alert to have a severity")
		}
	}

	// Test alert resolution
	ms.ResolveAlert("test_error_rate")
	alerts = ms.GetActiveAlerts()
	if len(alerts) != 0 {
		t.Errorf("Expected 0 active alerts after resolution, got %d", len(alerts))
	}
}

func TestEvaluateCondition(t *testing.T) {
	ms := &MonitoringSystem{}

	testCases := []struct {
		value     float64
		operator  string
		threshold float64
		expected  bool
	}{
		{10.0, "gt", 5.0, true},
		{10.0, "gt", 15.0, false},
		{10.0, "gte", 10.0, true},
		{10.0, "gte", 15.0, false},
		{10.0, "lt", 15.0, true},
		{10.0, "lt", 5.0, false},
		{10.0, "lte", 10.0, true},
		{10.0, "lte", 5.0, false},
		{10.0, "eq", 10.0, true},
		{10.0, "eq", 5.0, false},
		{10.0, "ne", 5.0, true},
		{10.0, "ne", 10.0, false},
		{10.0, "invalid", 5.0, false},
	}

	for _, tc := range testCases {
		result := ms.evaluateCondition(tc.value, tc.operator, tc.threshold)
		if result != tc.expected {
			t.Errorf("evaluateCondition(%f, %s, %f) = %v, expected %v",
				tc.value, tc.operator, tc.threshold, result, tc.expected)
		}
	}
}

func TestGetMetricValue(t *testing.T) {
	ms := &MonitoringSystem{}

	metrics := ServerMetrics{
		ErrorRate:          0.05,
		MemoryUsageMB:      256.0,
		GoroutineCount:     100,
		RequestCount:       1000,
		ErrorCount:         50,
		AuthSuccessCount:   900,
		AuthFailureCount:   100,
		AvgRequestDuration: 50 * time.Millisecond,
		Uptime:             1 * time.Hour,
	}

	testCases := []struct {
		metricName string
		expected   *float64
	}{
		{"error_rate", &[]float64{0.05}[0]},
		{"memory_usage_mb", &[]float64{256.0}[0]},
		{"goroutine_count", &[]float64{100}[0]},
		{"request_count", &[]float64{1000}[0]},
		{"error_count", &[]float64{50}[0]},
		{"auth_failure_rate", &[]float64{0.1}[0]}, // 100/(900+100) = 0.1
		{"uptime_seconds", &[]float64{3600}[0]},   // 1 hour = 3600 seconds
		{"avg_request_duration_ms", &[]float64{50}[0]},
		{"invalid_metric", nil},
	}

	for _, tc := range testCases {
		result := ms.getMetricValue(tc.metricName, &metrics)
		if tc.expected == nil {
			if result != nil {
				t.Errorf("getMetricValue(%s) = %v, expected nil", tc.metricName, result)
			}
		} else {
			if result == nil {
				t.Errorf("getMetricValue(%s) = nil, expected %f", tc.metricName, *tc.expected)
			} else if *result != *tc.expected {
				t.Errorf("getMetricValue(%s) = %f, expected %f", tc.metricName, *result, *tc.expected)
			}
		}
	}
}

func TestHealthStatus(t *testing.T) {
	logger := NewStructuredLogger("test_service", "1.0.0")
	ms := NewMonitoringSystem(nil, logger)

	// Test healthy status (no alerts)
	health := ms.GetHealthStatus()
	if health["status"] != "healthy" {
		t.Errorf("Expected status to be 'healthy', got %v", health["status"])
	}

	// Add a medium severity alert
	ms.activeAlerts["test_alert"] = &Alert{
		Rule:      &AlertRule{Name: "test_alert"},
		Severity:  "medium",
		Timestamp: time.Now(),
	}

	health = ms.GetHealthStatus()
	if health["status"] != "warning" {
		t.Errorf("Expected status to be 'warning' with medium alert, got %v", health["status"])
	}

	// Add a high severity alert
	ms.activeAlerts["high_alert"] = &Alert{
		Rule:      &AlertRule{Name: "high_alert"},
		Severity:  "high",
		Timestamp: time.Now(),
	}

	health = ms.GetHealthStatus()
	if health["status"] != "degraded" {
		t.Errorf("Expected status to be 'degraded' with high alert, got %v", health["status"])
	}

	// Add a critical severity alert
	ms.activeAlerts["critical_alert"] = &Alert{
		Rule:      &AlertRule{Name: "critical_alert"},
		Severity:  "critical",
		Timestamp: time.Now(),
	}

	health = ms.GetHealthStatus()
	if health["status"] != "critical" {
		t.Errorf("Expected status to be 'critical' with critical alert, got %v", health["status"])
	}

	// Verify other health status fields
	if _, ok := health["uptime_seconds"]; !ok {
		t.Error("Expected health status to include uptime_seconds")
	}

	if health["active_alerts"] != 3 {
		t.Errorf("Expected 3 active alerts, got %v", health["active_alerts"])
	}
}

func TestDetermineSeverity(t *testing.T) {
	ms := &MonitoringSystem{}

	testCases := []struct {
		rule     AlertRule
		value    float64
		expected string
	}{
		{AlertRule{MetricName: "error_rate"}, 0.25, "critical"},
		{AlertRule{MetricName: "error_rate"}, 0.15, "high"},
		{AlertRule{MetricName: "error_rate"}, 0.08, "medium"},
		{AlertRule{MetricName: "memory_usage_mb"}, 1200, "critical"},
		{AlertRule{MetricName: "memory_usage_mb"}, 800, "high"},
		{AlertRule{MetricName: "memory_usage_mb"}, 600, "medium"},
		{AlertRule{MetricName: "goroutine_count"}, 2500, "critical"},
		{AlertRule{MetricName: "goroutine_count"}, 1700, "high"},
		{AlertRule{MetricName: "goroutine_count"}, 1200, "medium"},
		{AlertRule{MetricName: "unknown_metric"}, 100, "medium"},
	}

	for _, tc := range testCases {
		result := ms.determineSeverity(&tc.rule, tc.value)
		if result != tc.expected {
			t.Errorf("determineSeverity(%s, %f) = %s, expected %s",
				tc.rule.MetricName, tc.value, result, tc.expected)
		}
	}
}

func TestGenerateAlertMessage(t *testing.T) {
	ms := &MonitoringSystem{}

	rule := &AlertRule{
		Name:       "test_rule",
		MetricName: "error_rate",
		Operator:   "gt",
		Threshold:  0.05,
	}

	message := ms.generateAlertMessage(rule, 0.08)
	expected := "Alert: test_rule - error_rate is 0.08, threshold is 0.05 (gt)"

	if message != expected {
		t.Errorf("generateAlertMessage() = %s, expected %s", message, expected)
	}
}

func TestMonitoringSystemStop(t *testing.T) {
	logger := NewStructuredLogger("test_service", "1.0.0")
	config := &MonitoringConfig{
		Enabled:            true,
		MetricsInterval:    100 * time.Millisecond,
		AlertCheckInterval: 50 * time.Millisecond,
	}

	ms := NewMonitoringSystem(config, logger)

	// Wait a bit to ensure goroutines are running
	time.Sleep(200 * time.Millisecond)

	// Stop the monitoring system
	ms.Stop()

	// The context should be cancelled
	select {
	case <-ms.ctx.Done():
		// Expected
	case <-time.After(1 * time.Second):
		t.Error("Expected context to be cancelled after Stop()")
	}
}

func TestAlertCooldown(t *testing.T) {
	logger := NewStructuredLogger("test_service", "1.0.0")
	config := &MonitoringConfig{
		Enabled:            false,
		AlertCheckInterval: 10 * time.Millisecond,
		Rules: []AlertRule{
			{
				Name:        "test_cooldown",
				MetricName:  "error_rate",
				Operator:    "gt",
				Threshold:   0.1,
				Duration:    1 * time.Millisecond,
				Cooldown:    1 * time.Second,
				Enabled:     true,
				Description: "Test cooldown",
				LastFired:   time.Now(), // Set last fired to now
			},
		},
	}

	ms := NewMonitoringSystem(config, logger)

	// Set up conditions that should trigger an alert
	for i := 0; i < 10; i++ {
		ms.IncrementRequestCount()
	}
	for i := 0; i < 2; i++ {
		ms.IncrementErrorCount()
	}

	// Check alerts - should not trigger due to cooldown
	ms.checkAlerts()

	alerts := ms.GetActiveAlerts()
	if len(alerts) != 0 {
		t.Errorf("Expected 0 alerts due to cooldown, got %d", len(alerts))
	}

	// Update the rule to have an old last fired time
	ms.config.Rules[0].LastFired = time.Now().Add(-2 * time.Second)

	// Check alerts again - should trigger now
	ms.checkAlerts()

	alerts = ms.GetActiveAlerts()
	if len(alerts) != 1 {
		t.Errorf("Expected 1 alert after cooldown expired, got %d", len(alerts))
	}
}
