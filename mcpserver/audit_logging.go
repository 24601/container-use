package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"
)

// AuditEventType defines the type of audit event
type AuditEventType string

const (
	// Authentication and Authorization Events
	AuditEventUserLogin          AuditEventType = "user_login"
	AuditEventUserLogout         AuditEventType = "user_logout"
	AuditEventAuthenticationFail AuditEventType = "authentication_failure"
	AuditEventAuthorizationFail  AuditEventType = "authorization_failure"
	AuditEventAccessDenied       AuditEventType = "access_denied"

	// Access Rights Management Events
	AuditEventAccessRightsModification AuditEventType = "access_rights_modification"
	AuditEventRoleAssignment           AuditEventType = "role_assignment"
	AuditEventRoleRevocation           AuditEventType = "role_revocation"
	AuditEventCapabilityGrant          AuditEventType = "capability_grant"
	AuditEventCapabilityRevoke         AuditEventType = "capability_revoke"

	// Tool and Resource Access Events
	AuditEventToolInvocation      AuditEventType = "tool_invocation"
	AuditEventResourceAccess      AuditEventType = "resource_access"
	AuditEventDataAccess          AuditEventType = "data_access"
	AuditEventDataModification    AuditEventType = "data_modification"
	AuditEventConfigurationChange AuditEventType = "configuration_change"

	// System Events
	AuditEventSystemStart       AuditEventType = "system_start"
	AuditEventSystemShutdown    AuditEventType = "system_shutdown"
	AuditEventSystemError       AuditEventType = "system_error"
	AuditEventSecurityViolation AuditEventType = "security_violation"
)

// AuditOutcome represents the result of an audited operation
type AuditOutcome string

const (
	AuditOutcomeSuccess AuditOutcome = "success"
	AuditOutcomeFailure AuditOutcome = "failure"
	AuditOutcomeDenied  AuditOutcome = "denied"
	AuditOutcomeError   AuditOutcome = "error"
)

// AuditSeverity indicates the security importance of an audit event
type AuditSeverity string

const (
	AuditSeverityLow      AuditSeverity = "low"
	AuditSeverityMedium   AuditSeverity = "medium"
	AuditSeverityHigh     AuditSeverity = "high"
	AuditSeverityCritical AuditSeverity = "critical"
)

// UserLoginAuditEvent defines the structure for logging user login events
type UserLoginAuditEvent struct {
	// Core event information
	EventType AuditEventType `json:"event_type"`
	Timestamp time.Time      `json:"timestamp"`
	RequestID string         `json:"request_id"`
	Outcome   AuditOutcome   `json:"outcome"`
	Severity  AuditSeverity  `json:"severity"`

	// User and authentication details
	UserID     string `json:"user_id,omitempty"`
	Username   string `json:"username,omitempty"`
	Principal  string `json:"principal"`
	AuthMethod string `json:"auth_method"`
	SessionID  string `json:"session_id,omitempty"`

	// Network and source information
	SourceIP   string `json:"source_ip"`
	UserAgent  string `json:"user_agent,omitempty"`
	RemoteAddr string `json:"remote_addr"`

	// Authentication context
	TLSVersion   string `json:"tls_version,omitempty"`
	CipherSuite  string `json:"cipher_suite,omitempty"`
	ClientCertCN string `json:"client_cert_cn,omitempty"`

	// Authorization information
	AssignedRole        string   `json:"assigned_role,omitempty"`
	GrantedCapabilities []string `json:"granted_capabilities,omitempty"`

	// Additional context
	Details  map[string]interface{} `json:"details,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Failure information (when outcome is failure)
	FailureReason string `json:"failure_reason,omitempty"`
	ErrorCode     string `json:"error_code,omitempty"`
}

// AccessRightsModificationAuditEvent defines the structure for logging access rights changes
type AccessRightsModificationAuditEvent struct {
	// Core event information
	EventType AuditEventType `json:"event_type"`
	Timestamp time.Time      `json:"timestamp"`
	RequestID string         `json:"request_id"`
	Outcome   AuditOutcome   `json:"outcome"`
	Severity  AuditSeverity  `json:"severity"`

	// Administrator/operator information
	AdminUserID    string `json:"admin_user_id"`
	AdminPrincipal string `json:"admin_principal"`
	AdminRole      string `json:"admin_role"`

	// Target user/principal information
	TargetUserID    string `json:"target_user_id,omitempty"`
	TargetPrincipal string `json:"target_principal"`

	// Rights modification details
	ModificationType string                 `json:"modification_type"` // "grant", "revoke", "modify"
	PreviousRole     string                 `json:"previous_role,omitempty"`
	NewRole          string                 `json:"new_role,omitempty"`
	PreviousRights   []string               `json:"previous_rights,omitempty"`
	NewRights        []string               `json:"new_rights,omitempty"`
	ChangedRights    map[string]interface{} `json:"changed_rights,omitempty"`

	// Network and source information
	SourceIP   string `json:"source_ip"`
	UserAgent  string `json:"user_agent,omitempty"`
	RemoteAddr string `json:"remote_addr"`

	// Additional context
	Justification string                 `json:"justification,omitempty"`
	Details       map[string]interface{} `json:"details,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`

	// Policy compliance
	PolicyVersion   string   `json:"policy_version,omitempty"`
	ComplianceFlags []string `json:"compliance_flags,omitempty"`
}

// AuditLogger provides enterprise-grade audit logging capabilities
type AuditLogger struct {
	structuredLogger *StructuredLogger
	serviceName      string
	serviceVersion   string
	environment      string
}

// NewAuditLogger creates a new audit logger instance
func NewAuditLogger(serviceName, serviceVersion, environment string) *AuditLogger {
	return &AuditLogger{
		structuredLogger: GetStructuredLogger(),
		serviceName:      serviceName,
		serviceVersion:   serviceVersion,
		environment:      environment,
	}
}

// LogUserLogin logs a user login audit event with comprehensive security context
func (al *AuditLogger) LogUserLogin(ctx context.Context, req *http.Request, authCtx *AuthContext, outcome AuditOutcome, failureReason string) {
	if al == nil {
		return // Silently return if audit logger is not initialized
	}
	requestID := GetRequestID(ctx)

	// Extract network information
	sourceIP := al.extractSourceIP(req)
	userAgent := req.Header.Get("User-Agent")
	remoteAddr := req.RemoteAddr

	// Extract TLS information if available
	var tlsVersion, cipherSuite, clientCertCN string
	if req.TLS != nil {
		tlsVersion = al.getTLSVersionString(req.TLS.Version)
		cipherSuite = al.getCipherSuiteString(req.TLS.CipherSuite)
		if len(req.TLS.PeerCertificates) > 0 {
			clientCertCN = req.TLS.PeerCertificates[0].Subject.CommonName
		}
	}

	// Determine severity based on outcome and context
	severity := al.determineSeverity(outcome, authCtx)

	event := UserLoginAuditEvent{
		EventType:           AuditEventUserLogin,
		Timestamp:           time.Now().UTC(),
		RequestID:           requestID,
		Outcome:             outcome,
		Severity:            severity,
		Principal:           authCtx.Principal,
		AuthMethod:          authCtx.Method,
		SourceIP:            sourceIP,
		UserAgent:           userAgent,
		RemoteAddr:          remoteAddr,
		TLSVersion:          tlsVersion,
		CipherSuite:         cipherSuite,
		ClientCertCN:        clientCertCN,
		AssignedRole:        authCtx.Role,
		GrantedCapabilities: authCtx.Capabilities,
		FailureReason:       failureReason,
		Metadata: map[string]interface{}{
			"service_name":    al.serviceName,
			"service_version": al.serviceVersion,
			"environment":     al.environment,
		},
	}

	// Log the audit event
	al.logAuditEvent(ctx, event)
}

// LogAccessRightsModification logs access rights modification events
func (al *AuditLogger) LogAccessRightsModification(
	ctx context.Context,
	req *http.Request,
	adminAuthCtx *AuthContext,
	targetPrincipal string,
	modificationType string,
	previousRole, newRole string,
	previousRights, newRights []string,
	outcome AuditOutcome,
	justification string,
) {
	if al == nil {
		return // Silently return if audit logger is not initialized
	}
	requestID := GetRequestID(ctx)

	// Extract network information
	sourceIP := al.extractSourceIP(req)
	userAgent := req.Header.Get("User-Agent")
	remoteAddr := req.RemoteAddr

	// Calculate changed rights
	changedRights := al.calculateChangedRights(previousRights, newRights)

	event := AccessRightsModificationAuditEvent{
		EventType:        AuditEventAccessRightsModification,
		Timestamp:        time.Now().UTC(),
		RequestID:        requestID,
		Outcome:          outcome,
		Severity:         AuditSeverityHigh, // Access rights changes are always high severity
		AdminPrincipal:   adminAuthCtx.Principal,
		AdminRole:        adminAuthCtx.Role,
		TargetPrincipal:  targetPrincipal,
		ModificationType: modificationType,
		PreviousRole:     previousRole,
		NewRole:          newRole,
		PreviousRights:   previousRights,
		NewRights:        newRights,
		ChangedRights:    changedRights,
		SourceIP:         sourceIP,
		UserAgent:        userAgent,
		RemoteAddr:       remoteAddr,
		Justification:    justification,
		Metadata: map[string]interface{}{
			"service_name":    al.serviceName,
			"service_version": al.serviceVersion,
			"environment":     al.environment,
		},
	}

	// Log the audit event
	al.logAuditEvent(ctx, event)
}

// extractSourceIP safely extracts the source IP address from HTTP request
func (al *AuditLogger) extractSourceIP(req *http.Request) string {
	// Check for forwarded headers (be careful with these in production)
	if xff := req.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP from the chain
		if ips := strings.Split(xff, ","); len(ips) > 0 {
			ip := strings.TrimSpace(ips[0])
			if net.ParseIP(ip) != nil {
				return ip
			}
		}
	}

	if xri := req.Header.Get("X-Real-IP"); xri != "" {
		if net.ParseIP(xri) != nil {
			return xri
		}
	}

	// Fall back to RemoteAddr
	if host, _, err := net.SplitHostPort(req.RemoteAddr); err == nil {
		return host
	}

	return req.RemoteAddr
}

// getTLSVersionString converts TLS version number to readable string
func (al *AuditLogger) getTLSVersionString(version uint16) string {
	switch version {
	case 0x0300:
		return "SSL 3.0"
	case 0x0301:
		return "TLS 1.0"
	case 0x0302:
		return "TLS 1.1"
	case 0x0303:
		return "TLS 1.2"
	case 0x0304:
		return "TLS 1.3"
	default:
		return fmt.Sprintf("Unknown (0x%04x)", version)
	}
}

// getCipherSuiteString converts cipher suite number to readable string
func (al *AuditLogger) getCipherSuiteString(suite uint16) string {
	// This is a simplified mapping - in production you'd have a more comprehensive mapping
	suites := map[uint16]string{
		0x1301: "TLS_AES_128_GCM_SHA256",
		0x1302: "TLS_AES_256_GCM_SHA384",
		0x1303: "TLS_CHACHA20_POLY1305_SHA256",
		0xc02b: "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256",
		0xc02f: "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
		0xc02c: "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384",
		0xc030: "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384",
	}

	if name, exists := suites[suite]; exists {
		return name
	}
	return fmt.Sprintf("Unknown (0x%04x)", suite)
}

// determineSeverity determines the appropriate severity level for an audit event
func (al *AuditLogger) determineSeverity(outcome AuditOutcome, authCtx *AuthContext) AuditSeverity {
	switch outcome {
	case AuditOutcomeSuccess:
		// Successful admin logins are high severity for monitoring
		if authCtx != nil && (authCtx.Role == "admin" || al.hasAdminCapabilities(authCtx.Capabilities)) {
			return AuditSeverityHigh
		}
		return AuditSeverityLow
	case AuditOutcomeFailure, AuditOutcomeDenied:
		return AuditSeverityMedium
	case AuditOutcomeError:
		return AuditSeverityHigh
	default:
		return AuditSeverityMedium
	}
}

// hasAdminCapabilities checks if capabilities include administrative privileges
func (al *AuditLogger) hasAdminCapabilities(capabilities []string) bool {
	adminCapabilities := []string{"system:admin", "environment:delete", "environment:file_delete"}

	for _, cap := range capabilities {
		for _, adminCap := range adminCapabilities {
			if cap == adminCap || cap == "system:admin" {
				return true
			}
		}
	}
	return false
}

// calculateChangedRights compares previous and new rights to identify changes
func (al *AuditLogger) calculateChangedRights(previous, new []string) map[string]interface{} {
	changes := make(map[string]interface{})

	// Create maps for easier comparison
	prevMap := make(map[string]bool)
	newMap := make(map[string]bool)

	for _, right := range previous {
		prevMap[right] = true
	}
	for _, right := range new {
		newMap[right] = true
	}

	// Find added rights
	var added []string
	for right := range newMap {
		if !prevMap[right] {
			added = append(added, right)
		}
	}

	// Find removed rights
	var removed []string
	for right := range prevMap {
		if !newMap[right] {
			removed = append(removed, right)
		}
	}

	if len(added) > 0 {
		changes["added"] = added
	}
	if len(removed) > 0 {
		changes["removed"] = removed
	}

	return changes
}

// logAuditEvent logs an audit event using structured logging and secure storage
func (al *AuditLogger) logAuditEvent(ctx context.Context, event interface{}) {
	// Convert event to JSON for structured logging
	eventJSON, err := json.Marshal(event)
	if err != nil {
		al.structuredLogger.LogError(ctx, "audit_logging", err, map[string]interface{}{
			"component": "audit_logger",
			"error":     "failed_to_marshal_audit_event",
		})
		return
	}

	// Parse back to map for logging
	var eventMap map[string]interface{}
	if err := json.Unmarshal(eventJSON, &eventMap); err != nil {
		al.structuredLogger.LogError(ctx, "audit_logging", err, map[string]interface{}{
			"component": "audit_logger",
			"error":     "failed_to_unmarshal_audit_event",
		})
		return
	}

	// Store in secure audit storage if available
	if secureStorage := GetSecureAuditStorage(); secureStorage != nil {
		if err := secureStorage.StoreAuditEvent(ctx, event); err != nil {
			al.structuredLogger.LogError(ctx, "secure_audit_storage", err, map[string]interface{}{
				"component": "secure_audit_storage",
				"error":     "failed_to_store_secure_audit_event",
			})
			// Continue with regular logging even if secure storage fails
		}
	}

	// Log the audit event with appropriate level based on severity
	severity, _ := eventMap["severity"].(string)
	var level slog.Level

	switch AuditSeverity(severity) {
	case AuditSeverityCritical:
		level = slog.LevelError
	case AuditSeverityHigh:
		level = slog.LevelWarn
	case AuditSeverityMedium, AuditSeverityLow:
		level = slog.LevelInfo
	default:
		level = slog.LevelInfo
	}

	// Use structured logging with audit-specific fields
	al.structuredLogger.logger.Log(ctx, level, "Audit event",
		"audit_event", eventMap,
		"event_type", eventMap["event_type"],
		"timestamp", eventMap["timestamp"],
		"request_id", eventMap["request_id"],
		"outcome", eventMap["outcome"],
		"severity", eventMap["severity"],
		"service_name", al.serviceName,
		"service_version", al.serviceVersion,
		"environment", al.environment,
		"audit_schema_version", "1.0.0",
	)
}

// Global audit logger instance
var globalAuditLogger *AuditLogger

// InitializeAuditLogging initializes the global audit logger
func InitializeAuditLogging(serviceName, serviceVersion, environment string) {
	globalAuditLogger = NewAuditLogger(serviceName, serviceVersion, environment)
}

// GetAuditLogger returns the global audit logger
func GetAuditLogger() *AuditLogger {
	if globalAuditLogger == nil {
		globalAuditLogger = NewAuditLogger("mcp_server", "1.0.0", "development")
	}
	return globalAuditLogger
}
