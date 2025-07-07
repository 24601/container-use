package mcpserver

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"time"
)

// MetricType represents different types of metrics we can track
type MetricType string

const (
	MetricCounter   MetricType = "counter"
	MetricGauge     MetricType = "gauge"
	MetricHistogram MetricType = "histogram"
	MetricUptime    MetricType = "uptime"
)

// Metric represents a single metric data point
type Metric struct {
	Name      string                 `json:"name"`
	Type      MetricType             `json:"type"`
	Value     interface{}            `json:"value"`
	Timestamp time.Time              `json:"timestamp"`
	Labels    map[string]string      `json:"labels,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// ServerMetrics holds various server performance and operational metrics
type ServerMetrics struct {
	StartTime           time.Time     `json:"start_time"`
	Uptime              time.Duration `json:"uptime"`
	RequestCount        int64         `json:"request_count"`
	ErrorCount          int64         `json:"error_count"`
	ErrorRate           float64       `json:"error_rate"`
	MemoryUsageMB       float64       `json:"memory_usage_mb"`
	GoroutineCount      int           `json:"goroutine_count"`
	AuthSuccessCount    int64         `json:"auth_success_count"`
	AuthFailureCount    int64         `json:"auth_failure_count"`
	ToolInvocationCount int64         `json:"tool_invocation_count"`
	AvgRequestDuration  time.Duration `json:"avg_request_duration"`
	CPUUsagePercent     float64       `json:"cpu_usage_percent,omitempty"`
	mu                  sync.RWMutex
}

// AlertRule defines conditions that trigger alerts
type AlertRule struct {
	Name        string        `json:"name"`
	MetricName  string        `json:"metric_name"`
	Operator    string        `json:"operator"` // "gt", "lt", "eq", "ne", "gte", "lte"
	Threshold   float64       `json:"threshold"`
	Duration    time.Duration `json:"duration"` // How long the condition must persist
	Cooldown    time.Duration `json:"cooldown"` // Minimum time between alerts
	Enabled     bool          `json:"enabled"`
	Description string        `json:"description"`
	LastFired   time.Time     `json:"last_fired"`
}

// Alert represents a triggered alert
type Alert struct {
	Rule       *AlertRule             `json:"rule"`
	Value      float64                `json:"value"`
	Message    string                 `json:"message"`
	Timestamp  time.Time              `json:"timestamp"`
	Severity   string                 `json:"severity"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	Resolved   bool                   `json:"resolved"`
	ResolvedAt *time.Time             `json:"resolved_at,omitempty"`
}

// MonitoringConfig holds configuration for the monitoring system
type MonitoringConfig struct {
	Enabled            bool          `json:"enabled"`
	MetricsInterval    time.Duration `json:"metrics_interval"`
	AlertCheckInterval time.Duration `json:"alert_check_interval"`
	RetentionPeriod    time.Duration `json:"retention_period"`
	MaxMetricsHistory  int           `json:"max_metrics_history"`
	Rules              []AlertRule   `json:"rules"`
	WebhookURL         string        `json:"webhook_url,omitempty"`
	EmailConfig        *EmailConfig  `json:"email_config,omitempty"`
}

// EmailConfig holds email alert configuration
type EmailConfig struct {
	SMTPHost    string   `json:"smtp_host"`
	SMTPPort    int      `json:"smtp_port"`
	Username    string   `json:"username"`
	Password    string   `json:"password"`
	FromAddress string   `json:"from_address"`
	ToAddresses []string `json:"to_addresses"`
	UseTLS      bool     `json:"use_tls"`
}

// MonitoringSystem manages metrics collection and alerting
type MonitoringSystem struct {
	config           *MonitoringConfig
	metrics          *ServerMetrics
	metricsHistory   []Metric
	activeAlerts     map[string]*Alert
	alertHistory     []Alert
	structuredLogger *StructuredLogger
	ctx              context.Context
	cancel           context.CancelFunc
	mu               sync.RWMutex
}

// NewMonitoringSystem creates a new monitoring system
func NewMonitoringSystem(config *MonitoringConfig, logger *StructuredLogger) *MonitoringSystem {
	if config == nil {
		config = GetDefaultMonitoringConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())

	ms := &MonitoringSystem{
		config:           config,
		metrics:          &ServerMetrics{StartTime: time.Now()},
		metricsHistory:   make([]Metric, 0, config.MaxMetricsHistory),
		activeAlerts:     make(map[string]*Alert),
		alertHistory:     make([]Alert, 0),
		structuredLogger: logger,
		ctx:              ctx,
		cancel:           cancel,
	}

	if config.Enabled {
		go ms.startMetricsCollection()
		go ms.startAlertMonitoring()
	}

	return ms
}

// GetDefaultMonitoringConfig returns default monitoring configuration
func GetDefaultMonitoringConfig() *MonitoringConfig {
	return &MonitoringConfig{
		Enabled:            true,
		MetricsInterval:    30 * time.Second,
		AlertCheckInterval: 15 * time.Second,
		RetentionPeriod:    24 * time.Hour,
		MaxMetricsHistory:  2880, // 24 hours at 30-second intervals
		Rules: []AlertRule{
			{
				Name:        "high_error_rate",
				MetricName:  "error_rate",
				Operator:    "gt",
				Threshold:   0.05, // 5%
				Duration:    2 * time.Minute,
				Cooldown:    10 * time.Minute,
				Enabled:     true,
				Description: "Alert when error rate exceeds 5% for 2 minutes",
			},
			{
				Name:        "high_memory_usage",
				MetricName:  "memory_usage_mb",
				Operator:    "gt",
				Threshold:   500.0, // 500MB
				Duration:    5 * time.Minute,
				Cooldown:    15 * time.Minute,
				Enabled:     true,
				Description: "Alert when memory usage exceeds 500MB for 5 minutes",
			},
			{
				Name:        "high_goroutine_count",
				MetricName:  "goroutine_count",
				Operator:    "gt",
				Threshold:   1000,
				Duration:    3 * time.Minute,
				Cooldown:    10 * time.Minute,
				Enabled:     true,
				Description: "Alert when goroutine count exceeds 1000 for 3 minutes",
			},
			{
				Name:        "high_auth_failure_rate",
				MetricName:  "auth_failure_rate",
				Operator:    "gt",
				Threshold:   0.10, // 10%
				Duration:    1 * time.Minute,
				Cooldown:    5 * time.Minute,
				Enabled:     true,
				Description: "Alert when authentication failure rate exceeds 10%",
			},
		},
	}
}

// IncrementRequestCount increments the total request counter
func (ms *MonitoringSystem) IncrementRequestCount() {
	ms.metrics.mu.Lock()
	defer ms.metrics.mu.Unlock()
	ms.metrics.RequestCount++
}

// IncrementErrorCount increments the error counter
func (ms *MonitoringSystem) IncrementErrorCount() {
	ms.metrics.mu.Lock()
	defer ms.metrics.mu.Unlock()
	ms.metrics.ErrorCount++
}

// RecordAuthSuccess records a successful authentication
func (ms *MonitoringSystem) RecordAuthSuccess() {
	ms.metrics.mu.Lock()
	defer ms.metrics.mu.Unlock()
	ms.metrics.AuthSuccessCount++
}

// RecordAuthFailure records a failed authentication
func (ms *MonitoringSystem) RecordAuthFailure() {
	ms.metrics.mu.Lock()
	defer ms.metrics.mu.Unlock()
	ms.metrics.AuthFailureCount++
}

// RecordToolInvocation records a tool invocation
func (ms *MonitoringSystem) RecordToolInvocation() {
	ms.metrics.mu.Lock()
	defer ms.metrics.mu.Unlock()
	ms.metrics.ToolInvocationCount++
}

// UpdateRequestDuration updates the average request duration
func (ms *MonitoringSystem) UpdateRequestDuration(duration time.Duration) {
	ms.metrics.mu.Lock()
	defer ms.metrics.mu.Unlock()

	// Simple moving average calculation
	// In a production system, you'd want a more sophisticated approach
	if ms.metrics.RequestCount > 0 {
		totalTime := ms.metrics.AvgRequestDuration.Nanoseconds() * (ms.metrics.RequestCount - 1)
		ms.metrics.AvgRequestDuration = time.Duration((totalTime + duration.Nanoseconds()) / ms.metrics.RequestCount)
	} else {
		ms.metrics.AvgRequestDuration = duration
	}
}

// GetCurrentMetrics returns a snapshot of current server metrics
func (ms *MonitoringSystem) GetCurrentMetrics() ServerMetrics {
	ms.metrics.mu.RLock()
	defer ms.metrics.mu.RUnlock()

	// Update calculated metrics
	ms.updateCalculatedMetrics()

	// Create a copy to avoid concurrent access issues
	return ServerMetrics{
		StartTime:           ms.metrics.StartTime,
		Uptime:              ms.metrics.Uptime,
		RequestCount:        ms.metrics.RequestCount,
		ErrorCount:          ms.metrics.ErrorCount,
		ErrorRate:           ms.metrics.ErrorRate,
		MemoryUsageMB:       ms.metrics.MemoryUsageMB,
		GoroutineCount:      ms.metrics.GoroutineCount,
		AuthSuccessCount:    ms.metrics.AuthSuccessCount,
		AuthFailureCount:    ms.metrics.AuthFailureCount,
		ToolInvocationCount: ms.metrics.ToolInvocationCount,
		AvgRequestDuration:  ms.metrics.AvgRequestDuration,
		CPUUsagePercent:     ms.metrics.CPUUsagePercent,
	}
}

// updateCalculatedMetrics updates derived metrics like error rate and uptime
func (ms *MonitoringSystem) updateCalculatedMetrics() {
	// Update uptime
	ms.metrics.Uptime = time.Since(ms.metrics.StartTime)

	// Update error rate
	if ms.metrics.RequestCount > 0 {
		ms.metrics.ErrorRate = float64(ms.metrics.ErrorCount) / float64(ms.metrics.RequestCount)
	}

	// Update memory usage
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	ms.metrics.MemoryUsageMB = float64(m.Alloc) / (1024 * 1024)
	ms.metrics.GoroutineCount = runtime.NumGoroutine()
}

// startMetricsCollection starts the periodic metrics collection
func (ms *MonitoringSystem) startMetricsCollection() {
	ticker := time.NewTicker(ms.config.MetricsInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ms.ctx.Done():
			return
		case <-ticker.C:
			ms.collectMetrics()
		}
	}
}

// collectMetrics collects and stores current metrics
func (ms *MonitoringSystem) collectMetrics() {
	currentMetrics := ms.GetCurrentMetrics()
	timestamp := time.Now()

	// Create metric entries
	metrics := []Metric{
		{
			Name:      "uptime_seconds",
			Type:      MetricUptime,
			Value:     currentMetrics.Uptime.Seconds(),
			Timestamp: timestamp,
		},
		{
			Name:      "request_count",
			Type:      MetricCounter,
			Value:     currentMetrics.RequestCount,
			Timestamp: timestamp,
		},
		{
			Name:      "error_count",
			Type:      MetricCounter,
			Value:     currentMetrics.ErrorCount,
			Timestamp: timestamp,
		},
		{
			Name:      "error_rate",
			Type:      MetricGauge,
			Value:     currentMetrics.ErrorRate,
			Timestamp: timestamp,
		},
		{
			Name:      "memory_usage_mb",
			Type:      MetricGauge,
			Value:     currentMetrics.MemoryUsageMB,
			Timestamp: timestamp,
		},
		{
			Name:      "goroutine_count",
			Type:      MetricGauge,
			Value:     currentMetrics.GoroutineCount,
			Timestamp: timestamp,
		},
		{
			Name:      "auth_success_count",
			Type:      MetricCounter,
			Value:     currentMetrics.AuthSuccessCount,
			Timestamp: timestamp,
		},
		{
			Name:      "auth_failure_count",
			Type:      MetricCounter,
			Value:     currentMetrics.AuthFailureCount,
			Timestamp: timestamp,
		},
		{
			Name:      "tool_invocation_count",
			Type:      MetricCounter,
			Value:     currentMetrics.ToolInvocationCount,
			Timestamp: timestamp,
		},
		{
			Name:      "avg_request_duration_ms",
			Type:      MetricGauge,
			Value:     currentMetrics.AvgRequestDuration.Milliseconds(),
			Timestamp: timestamp,
		},
	}

	// Calculate auth failure rate
	totalAuth := currentMetrics.AuthSuccessCount + currentMetrics.AuthFailureCount
	var authFailureRate float64
	if totalAuth > 0 {
		authFailureRate = float64(currentMetrics.AuthFailureCount) / float64(totalAuth)
	}
	metrics = append(metrics, Metric{
		Name:      "auth_failure_rate",
		Type:      MetricGauge,
		Value:     authFailureRate,
		Timestamp: timestamp,
	})

	// Store metrics
	ms.mu.Lock()
	for _, metric := range metrics {
		ms.metricsHistory = append(ms.metricsHistory, metric)
	}

	// Cleanup old metrics
	if len(ms.metricsHistory) > ms.config.MaxMetricsHistory {
		ms.metricsHistory = ms.metricsHistory[len(ms.metricsHistory)-ms.config.MaxMetricsHistory:]
	}
	ms.mu.Unlock()

	// Log metrics
	if ms.structuredLogger != nil {
		ms.structuredLogger.LogSystemEvent(ms.ctx, "metrics_collected", map[string]interface{}{
			"uptime_seconds":          currentMetrics.Uptime.Seconds(),
			"request_count":           currentMetrics.RequestCount,
			"error_count":             currentMetrics.ErrorCount,
			"error_rate":              currentMetrics.ErrorRate,
			"memory_usage_mb":         currentMetrics.MemoryUsageMB,
			"goroutine_count":         currentMetrics.GoroutineCount,
			"auth_success_count":      currentMetrics.AuthSuccessCount,
			"auth_failure_count":      currentMetrics.AuthFailureCount,
			"auth_failure_rate":       authFailureRate,
			"tool_invocation_count":   currentMetrics.ToolInvocationCount,
			"avg_request_duration_ms": currentMetrics.AvgRequestDuration.Milliseconds(),
		})
	}
}

// startAlertMonitoring starts the alert monitoring loop
func (ms *MonitoringSystem) startAlertMonitoring() {
	ticker := time.NewTicker(ms.config.AlertCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ms.ctx.Done():
			return
		case <-ticker.C:
			ms.checkAlerts()
		}
	}
}

// checkAlerts evaluates all alert rules against current metrics
func (ms *MonitoringSystem) checkAlerts() {
	currentMetrics := ms.GetCurrentMetrics()
	now := time.Now()

	for _, rule := range ms.config.Rules {
		if !rule.Enabled {
			continue
		}

		// Skip if still in cooldown period
		if !rule.LastFired.IsZero() && now.Sub(rule.LastFired) < rule.Cooldown {
			continue
		}

		// Get metric value
		value := ms.getMetricValue(rule.MetricName, &currentMetrics)
		if value == nil {
			continue
		}

		// Evaluate alert condition
		if ms.evaluateCondition(*value, rule.Operator, rule.Threshold) {
			alert := &Alert{
				Rule:      &rule,
				Value:     *value,
				Message:   ms.generateAlertMessage(&rule, *value),
				Timestamp: now,
				Severity:  ms.determineSeverity(&rule, *value),
				Metadata: map[string]interface{}{
					"current_metrics": &currentMetrics,
				},
			}

			ms.triggerAlert(alert)

			// Update last fired time
			for i := range ms.config.Rules {
				if ms.config.Rules[i].Name == rule.Name {
					ms.config.Rules[i].LastFired = now
					break
				}
			}
		}
	}
}

// getMetricValue extracts a specific metric value from current metrics
func (ms *MonitoringSystem) getMetricValue(metricName string, metrics *ServerMetrics) *float64 {
	var value float64

	switch metricName {
	case "error_rate":
		value = metrics.ErrorRate
	case "memory_usage_mb":
		value = metrics.MemoryUsageMB
	case "goroutine_count":
		value = float64(metrics.GoroutineCount)
	case "auth_failure_rate":
		totalAuth := metrics.AuthSuccessCount + metrics.AuthFailureCount
		if totalAuth > 0 {
			value = float64(metrics.AuthFailureCount) / float64(totalAuth)
		}
	case "uptime_seconds":
		value = metrics.Uptime.Seconds()
	case "request_count":
		value = float64(metrics.RequestCount)
	case "error_count":
		value = float64(metrics.ErrorCount)
	case "avg_request_duration_ms":
		value = float64(metrics.AvgRequestDuration.Milliseconds())
	default:
		return nil
	}

	return &value
}

// evaluateCondition evaluates an alert condition
func (ms *MonitoringSystem) evaluateCondition(value float64, operator string, threshold float64) bool {
	switch operator {
	case "gt":
		return value > threshold
	case "gte":
		return value >= threshold
	case "lt":
		return value < threshold
	case "lte":
		return value <= threshold
	case "eq":
		return value == threshold
	case "ne":
		return value != threshold
	default:
		return false
	}
}

// generateAlertMessage creates a human-readable alert message
func (ms *MonitoringSystem) generateAlertMessage(rule *AlertRule, value float64) string {
	return fmt.Sprintf("Alert: %s - %s is %.2f, threshold is %.2f (%s)",
		rule.Name, rule.MetricName, value, rule.Threshold, rule.Operator)
}

// determineSeverity determines the severity level of an alert
func (ms *MonitoringSystem) determineSeverity(rule *AlertRule, value float64) string {
	// Simple severity determination based on how far the value exceeds threshold
	switch rule.MetricName {
	case "error_rate":
		if value > 0.20 {
			return "critical"
		} else if value > 0.10 {
			return "high"
		}
		return "medium"
	case "memory_usage_mb":
		if value > 1000 {
			return "critical"
		} else if value > 750 {
			return "high"
		}
		return "medium"
	case "goroutine_count":
		if value > 2000 {
			return "critical"
		} else if value > 1500 {
			return "high"
		}
		return "medium"
	default:
		return "medium"
	}
}

// triggerAlert processes a triggered alert
func (ms *MonitoringSystem) triggerAlert(alert *Alert) {
	ms.mu.Lock()
	ms.activeAlerts[alert.Rule.Name] = alert
	ms.alertHistory = append(ms.alertHistory, *alert)
	ms.mu.Unlock()

	// Log the alert
	if ms.structuredLogger != nil {
		ms.structuredLogger.LogSystemEvent(ms.ctx, "alert_triggered", map[string]interface{}{
			"rule_name":   alert.Rule.Name,
			"metric_name": alert.Rule.MetricName,
			"value":       alert.Value,
			"threshold":   alert.Rule.Threshold,
			"severity":    alert.Severity,
			"message":     alert.Message,
		})
	}

	// Send alert notifications (webhook, email, etc.)
	ms.sendAlertNotifications(alert)

	slog.Warn("Alert triggered",
		"rule", alert.Rule.Name,
		"message", alert.Message,
		"severity", alert.Severity)
}

// sendAlertNotifications sends alert notifications via configured channels
func (ms *MonitoringSystem) sendAlertNotifications(alert *Alert) {
	// Webhook notification
	if ms.config.WebhookURL != "" {
		go ms.sendWebhookNotification(alert)
	}

	// Email notification
	if ms.config.EmailConfig != nil {
		go ms.sendEmailNotification(alert)
	}
}

// sendWebhookNotification sends an alert via webhook (placeholder implementation)
func (ms *MonitoringSystem) sendWebhookNotification(alert *Alert) {
	// This would implement actual webhook sending logic
	// For now, just log the attempt
	if ms.structuredLogger != nil {
		ms.structuredLogger.LogSystemEvent(ms.ctx, "webhook_notification_sent", map[string]interface{}{
			"rule_name":   alert.Rule.Name,
			"webhook_url": ms.config.WebhookURL,
			"severity":    alert.Severity,
		})
	}
}

// sendEmailNotification sends an alert via email (placeholder implementation)
func (ms *MonitoringSystem) sendEmailNotification(alert *Alert) {
	// This would implement actual email sending logic
	// For now, just log the attempt
	if ms.structuredLogger != nil {
		ms.structuredLogger.LogSystemEvent(ms.ctx, "email_notification_sent", map[string]interface{}{
			"rule_name":  alert.Rule.Name,
			"recipients": ms.config.EmailConfig.ToAddresses,
			"severity":   alert.Severity,
		})
	}
}

// GetActiveAlerts returns all currently active alerts
func (ms *MonitoringSystem) GetActiveAlerts() map[string]*Alert {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	alerts := make(map[string]*Alert)
	for k, v := range ms.activeAlerts {
		alerts[k] = v
	}
	return alerts
}

// GetAlertHistory returns the alert history
func (ms *MonitoringSystem) GetAlertHistory() []Alert {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	history := make([]Alert, len(ms.alertHistory))
	copy(history, ms.alertHistory)
	return history
}

// GetMetricsHistory returns the metrics history
func (ms *MonitoringSystem) GetMetricsHistory() []Metric {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	history := make([]Metric, len(ms.metricsHistory))
	copy(history, ms.metricsHistory)
	return history
}

// ResolveAlert marks an alert as resolved
func (ms *MonitoringSystem) ResolveAlert(ruleName string) {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if alert, exists := ms.activeAlerts[ruleName]; exists {
		now := time.Now()
		alert.Resolved = true
		alert.ResolvedAt = &now
		delete(ms.activeAlerts, ruleName)

		if ms.structuredLogger != nil {
			ms.structuredLogger.LogSystemEvent(ms.ctx, "alert_resolved", map[string]interface{}{
				"rule_name":   ruleName,
				"resolved_at": now,
			})
		}
	}
}

// UpdateConfig updates the monitoring configuration
func (ms *MonitoringSystem) UpdateConfig(config *MonitoringConfig) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.config = config
}

// GetHealthStatus returns overall system health status
func (ms *MonitoringSystem) GetHealthStatus() map[string]interface{} {
	metrics := ms.GetCurrentMetrics()
	activeAlerts := ms.GetActiveAlerts()

	healthStatus := "healthy"
	if len(activeAlerts) > 0 {
		// Determine overall health based on alert severities
		hasCritical := false
		hasHigh := false
		for _, alert := range activeAlerts {
			if alert.Severity == "critical" {
				hasCritical = true
				break
			}
			if alert.Severity == "high" {
				hasHigh = true
			}
		}

		if hasCritical {
			healthStatus = "critical"
		} else if hasHigh {
			healthStatus = "degraded"
		} else {
			healthStatus = "warning"
		}
	}

	return map[string]interface{}{
		"status":          healthStatus,
		"uptime_seconds":  metrics.Uptime.Seconds(),
		"active_alerts":   len(activeAlerts),
		"error_rate":      metrics.ErrorRate,
		"memory_usage_mb": metrics.MemoryUsageMB,
		"goroutine_count": metrics.GoroutineCount,
		"request_count":   metrics.RequestCount,
		"last_check":      time.Now().UTC(),
	}
}

// Stop gracefully stops the monitoring system
func (ms *MonitoringSystem) Stop() {
	if ms.cancel != nil {
		ms.cancel()
	}

	if ms.structuredLogger != nil {
		ms.structuredLogger.LogSystemEvent(context.Background(), "monitoring_stopped", map[string]interface{}{
			"uptime_seconds": time.Since(ms.metrics.StartTime).Seconds(),
		})
	}
}
