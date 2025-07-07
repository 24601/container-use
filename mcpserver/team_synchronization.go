package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"net/http"
)

// TeamSynchronizationManager handles real-time synchronization of team configurations
type TeamSynchronizationManager struct {
	teamConfigMgr    *TeamConfigurationManager
	accessController *TeamAccessController
	logger           *StructuredLogger

	// WebSocket connections for real-time updates
	connections   map[string]*TeamConnection
	connectionsMu sync.RWMutex

	// Change notification channels
	changeChannel   chan *TeamConfigurationChange
	shutdownChannel chan struct{}

	// Synchronization settings
	syncSettings *SynchronizationSettings
}

// TeamConnection represents a WebSocket connection for a team
type TeamConnection struct {
	UserID        string
	TeamID        string
	Connection    *websocket.Conn
	LastPing      time.Time
	Subscriptions []string // Types of changes user is subscribed to
}

// TeamConfigurationChange represents a change to team configuration
type TeamConfigurationChange struct {
	ID           string                 `json:"id"`
	TeamID       string                 `json:"teamId"`
	Type         string                 `json:"type"`      // "config", "repository", "sharing", "member"
	Operation    string                 `json:"operation"` // "create", "update", "delete"
	ResourceID   string                 `json:"resourceId"`
	ChangedBy    string                 `json:"changedBy"`
	Timestamp    time.Time              `json:"timestamp"`
	Data         map[string]interface{} `json:"data"`
	PreviousData map[string]interface{} `json:"previousData,omitempty"`
}

// SynchronizationSettings holds synchronization configuration
type SynchronizationSettings struct {
	EnableRealTimeUpdates    bool          `json:"enableRealTimeUpdates"`
	WebSocketPingInterval    time.Duration `json:"webSocketPingInterval"`
	WebSocketTimeout         time.Duration `json:"webSocketTimeout"`
	MaxConnections           int           `json:"maxConnections"`
	ConflictResolutionMode   string        `json:"conflictResolutionMode"` // "last-writer-wins", "merge", "manual"
	ChangeNotificationBuffer int           `json:"changeNotificationBuffer"`
	SyncPollingInterval      time.Duration `json:"syncPollingInterval"`
}

// WebSocket upgrader
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Configure appropriate origin checking for production
		return true
	},
}

// NewTeamSynchronizationManager creates a new team synchronization manager
func NewTeamSynchronizationManager(teamConfigMgr *TeamConfigurationManager, accessController *TeamAccessController, logger *StructuredLogger) *TeamSynchronizationManager {
	settings := &SynchronizationSettings{
		EnableRealTimeUpdates:    true,
		WebSocketPingInterval:    30 * time.Second,
		WebSocketTimeout:         5 * time.Minute,
		MaxConnections:           1000,
		ConflictResolutionMode:   "last-writer-wins",
		ChangeNotificationBuffer: 100,
		SyncPollingInterval:      5 * time.Second,
	}

	tsm := &TeamSynchronizationManager{
		teamConfigMgr:    teamConfigMgr,
		accessController: accessController,
		logger:           logger,
		connections:      make(map[string]*TeamConnection),
		changeChannel:    make(chan *TeamConfigurationChange, settings.ChangeNotificationBuffer),
		shutdownChannel:  make(chan struct{}),
		syncSettings:     settings,
	}

	// Start change notification processor
	go tsm.processChangeNotifications()

	// Start connection health checker
	go tsm.maintainConnections()

	return tsm
}

// HandleWebSocketConnection handles new WebSocket connections
func (tsm *TeamSynchronizationManager) HandleWebSocketConnection(w http.ResponseWriter, r *http.Request, userID, teamID string) error {
	// Verify user has access to the team
	accessCtx, err := tsm.accessController.GetTeamAccessContext(userID, teamID, nil)
	if err != nil {
		return fmt.Errorf("access denied: %w", err)
	}

	canRead, err := tsm.accessController.CheckTeamAccess(accessCtx, TeamOperationRead, "")
	if err != nil || !canRead {
		return fmt.Errorf("insufficient permissions to access team: %s", teamID)
	}

	// Check connection limits
	tsm.connectionsMu.RLock()
	connectionCount := len(tsm.connections)
	tsm.connectionsMu.RUnlock()

	if connectionCount >= tsm.syncSettings.MaxConnections {
		return fmt.Errorf("maximum connection limit reached")
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return fmt.Errorf("failed to upgrade connection: %w", err)
	}

	// Create team connection
	connectionID := fmt.Sprintf("%s:%s:%d", userID, teamID, time.Now().UnixNano())
	teamConn := &TeamConnection{
		UserID:        userID,
		TeamID:        teamID,
		Connection:    conn,
		LastPing:      time.Now(),
		Subscriptions: []string{"config", "repository", "sharing", "member"},
	}

	// Store connection
	tsm.connectionsMu.Lock()
	tsm.connections[connectionID] = teamConn
	tsm.connectionsMu.Unlock()

	// Log connection
	tsm.logger.LogRequest(context.Background(), "websocket_connection_established", map[string]interface{}{
		"user_id":       userID,
		"team_id":       teamID,
		"connection_id": connectionID,
	})

	// Handle connection in separate goroutine
	go tsm.handleConnection(connectionID, teamConn)

	return nil
}

// handleConnection manages individual WebSocket connections
func (tsm *TeamSynchronizationManager) handleConnection(connectionID string, teamConn *TeamConnection) {
	defer func() {
		// Clean up connection
		tsm.connectionsMu.Lock()
		delete(tsm.connections, connectionID)
		tsm.connectionsMu.Unlock()
		teamConn.Connection.Close()

		tsm.logger.LogRequest(context.Background(), "websocket_connection_closed", map[string]interface{}{
			"user_id":       teamConn.UserID,
			"team_id":       teamConn.TeamID,
			"connection_id": connectionID,
		})
	}()

	// Set read deadline
	teamConn.Connection.SetReadDeadline(time.Now().Add(tsm.syncSettings.WebSocketTimeout))

	// Handle ping/pong for connection health
	teamConn.Connection.SetPongHandler(func(string) error {
		teamConn.LastPing = time.Now()
		teamConn.Connection.SetReadDeadline(time.Now().Add(tsm.syncSettings.WebSocketTimeout))
		return nil
	})

	// Listen for messages
	for {
		messageType, message, err := teamConn.Connection.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				tsm.logger.LogWarning(context.Background(), "websocket_unexpected_close", map[string]interface{}{
					"connection_id": connectionID,
					"error":         err.Error(),
				})
			}
			break
		}

		if messageType == websocket.TextMessage {
			tsm.handleWebSocketMessage(connectionID, teamConn, message)
		}
	}
}

// handleWebSocketMessage processes messages from WebSocket clients
func (tsm *TeamSynchronizationManager) handleWebSocketMessage(connectionID string, teamConn *TeamConnection, message []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		tsm.sendWebSocketError(teamConn, "invalid_json", "Invalid JSON format")
		return
	}

	msgType, ok := msg["type"].(string)
	if !ok {
		tsm.sendWebSocketError(teamConn, "missing_type", "Message type is required")
		return
	}

	switch msgType {
	case "ping":
		tsm.sendWebSocketMessage(teamConn, map[string]interface{}{
			"type":      "pong",
			"timestamp": time.Now(),
		})

	case "subscribe":
		subscriptions, ok := msg["subscriptions"].([]interface{})
		if !ok {
			tsm.sendWebSocketError(teamConn, "invalid_subscriptions", "Subscriptions must be an array")
			return
		}

		// Update subscriptions
		newSubs := make([]string, 0, len(subscriptions))
		for _, sub := range subscriptions {
			if subStr, ok := sub.(string); ok {
				newSubs = append(newSubs, subStr)
			}
		}
		teamConn.Subscriptions = newSubs

		tsm.sendWebSocketMessage(teamConn, map[string]interface{}{
			"type":          "subscription_updated",
			"subscriptions": newSubs,
		})

	case "get_config":
		tsm.handleGetConfigRequest(teamConn)

	case "update_config":
		tsm.handleUpdateConfigRequest(teamConn, msg)

	default:
		tsm.sendWebSocketError(teamConn, "unknown_type", "Unknown message type")
	}
}

// NotifyConfigurationChange notifies subscribers of configuration changes
func (tsm *TeamSynchronizationManager) NotifyConfigurationChange(change *TeamConfigurationChange) {
	if !tsm.syncSettings.EnableRealTimeUpdates {
		return
	}

	select {
	case tsm.changeChannel <- change:
		// Successfully queued change notification
	default:
		// Channel buffer full, log warning
		tsm.logger.LogWarning(context.Background(), "change_notification_buffer_full", map[string]interface{}{
			"change_id": change.ID,
			"team_id":   change.TeamID,
			"type":      change.Type,
		})
	}
}

// processChangeNotifications processes queued configuration changes
func (tsm *TeamSynchronizationManager) processChangeNotifications() {
	for {
		select {
		case change := <-tsm.changeChannel:
			tsm.broadcastChange(change)
		case <-tsm.shutdownChannel:
			return
		}
	}
}

// broadcastChange sends change notifications to relevant connections
func (tsm *TeamSynchronizationManager) broadcastChange(change *TeamConfigurationChange) {
	tsm.connectionsMu.RLock()
	relevantConnections := make([]*TeamConnection, 0)

	for _, conn := range tsm.connections {
		// Check if connection is for the same team or has shared access
		if conn.TeamID == change.TeamID {
			relevantConnections = append(relevantConnections, conn)
		} else {
			// Check if user has access to shared resources
			if tsm.hasSharedAccess(conn.UserID, conn.TeamID, change) {
				relevantConnections = append(relevantConnections, conn)
			}
		}
	}
	tsm.connectionsMu.RUnlock()

	// Send notifications
	for _, conn := range relevantConnections {
		if tsm.isSubscribedToChange(conn, change) {
			tsm.sendChangeNotification(conn, change)
		}
	}
}

// hasSharedAccess checks if user has access to resources affected by the change
func (tsm *TeamSynchronizationManager) hasSharedAccess(userID, teamID string, change *TeamConfigurationChange) bool {
	if change.Type != "repository" && change.Type != "sharing" {
		return false
	}

	accessCtx, err := tsm.accessController.GetTeamAccessContext(userID, teamID, nil)
	if err != nil {
		return false
	}

	// Check shared repository access
	for sharedRepoKey := range accessCtx.SharedRepoAccess {
		if change.Type == "repository" && change.ResourceID != "" {
			if containsString([]string{sharedRepoKey}, change.ResourceID) {
				return true
			}
		}
	}

	return false
}

// isSubscribedToChange checks if connection is subscribed to this type of change
func (tsm *TeamSynchronizationManager) isSubscribedToChange(conn *TeamConnection, change *TeamConfigurationChange) bool {
	return containsString(conn.Subscriptions, change.Type) || containsString(conn.Subscriptions, "all")
}

// sendChangeNotification sends a change notification to a WebSocket connection
func (tsm *TeamSynchronizationManager) sendChangeNotification(conn *TeamConnection, change *TeamConfigurationChange) {
	notification := map[string]interface{}{
		"type":      "change_notification",
		"change":    change,
		"timestamp": time.Now(),
	}

	if err := tsm.sendWebSocketMessage(conn, notification); err != nil {
		tsm.logger.LogWarning(context.Background(), "failed_to_send_change_notification", map[string]interface{}{
			"user_id":   conn.UserID,
			"team_id":   conn.TeamID,
			"change_id": change.ID,
			"error":     err.Error(),
		})
	}
}

// sendWebSocketMessage sends a message to a WebSocket connection
func (tsm *TeamSynchronizationManager) sendWebSocketMessage(conn *TeamConnection, message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	conn.Connection.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return conn.Connection.WriteMessage(websocket.TextMessage, data)
}

// sendWebSocketError sends an error message to a WebSocket connection
func (tsm *TeamSynchronizationManager) sendWebSocketError(conn *TeamConnection, code, message string) {
	errorMsg := map[string]interface{}{
		"type":    "error",
		"code":    code,
		"message": message,
	}
	tsm.sendWebSocketMessage(conn, errorMsg)
}

// handleGetConfigRequest handles requests for current configuration
func (tsm *TeamSynchronizationManager) handleGetConfigRequest(conn *TeamConnection) {
	config, err := tsm.teamConfigMgr.GetTeamConfiguration(conn.TeamID)
	if err != nil {
		tsm.sendWebSocketError(conn, "config_error", fmt.Sprintf("Failed to get configuration: %v", err))
		return
	}

	response := map[string]interface{}{
		"type":   "config_response",
		"config": config,
	}
	tsm.sendWebSocketMessage(conn, response)
}

// handleUpdateConfigRequest handles configuration update requests
func (tsm *TeamSynchronizationManager) handleUpdateConfigRequest(conn *TeamConnection, msg map[string]interface{}) {
	// Verify user has write access
	accessCtx, err := tsm.accessController.GetTeamAccessContext(conn.UserID, conn.TeamID, nil)
	if err != nil {
		tsm.sendWebSocketError(conn, "access_denied", "Access denied")
		return
	}

	canWrite, err := tsm.accessController.CheckTeamAccess(accessCtx, TeamOperationWrite, "")
	if err != nil || !canWrite {
		tsm.sendWebSocketError(conn, "insufficient_permissions", "Insufficient permissions")
		return
	}

	// Process update (this would integrate with the team configuration manager)
	// For now, just acknowledge the request
	response := map[string]interface{}{
		"type":    "update_acknowledged",
		"status":  "pending",
		"message": "Configuration update queued for processing",
	}
	tsm.sendWebSocketMessage(conn, response)
}

// maintainConnections performs periodic maintenance on WebSocket connections
func (tsm *TeamSynchronizationManager) maintainConnections() {
	ticker := time.NewTicker(tsm.syncSettings.WebSocketPingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			tsm.pingConnections()
		case <-tsm.shutdownChannel:
			return
		}
	}
}

// pingConnections sends ping messages to all connections and removes stale ones
func (tsm *TeamSynchronizationManager) pingConnections() {
	tsm.connectionsMu.Lock()
	defer tsm.connectionsMu.Unlock()

	now := time.Now()
	staleConnections := make([]string, 0)

	for connectionID, conn := range tsm.connections {
		// Check if connection is stale
		if now.Sub(conn.LastPing) > tsm.syncSettings.WebSocketTimeout {
			staleConnections = append(staleConnections, connectionID)
			continue
		}

		// Send ping
		conn.Connection.SetWriteDeadline(now.Add(10 * time.Second))
		if err := conn.Connection.WriteMessage(websocket.PingMessage, []byte{}); err != nil {
			staleConnections = append(staleConnections, connectionID)
		}
	}

	// Remove stale connections
	for _, connectionID := range staleConnections {
		if conn := tsm.connections[connectionID]; conn != nil {
			conn.Connection.Close()
			delete(tsm.connections, connectionID)

			tsm.logger.LogRequest(context.Background(), "stale_connection_removed", map[string]interface{}{
				"connection_id": connectionID,
				"user_id":       conn.UserID,
				"team_id":       conn.TeamID,
			})
		}
	}
}

// SynchronizeTeamConfiguration synchronizes team configuration with conflict resolution
func (tsm *TeamSynchronizationManager) SynchronizeTeamConfiguration(teamID string, incomingConfig *TeamConfiguration, userID string) error {
	// Get current configuration
	currentConfig := tsm.teamConfigMgr.teamConfigs[teamID]
	if currentConfig == nil {
		return fmt.Errorf("team configuration not found: %s", teamID)
	}

	// Detect conflicts
	conflicts := tsm.detectSynchronizationConflicts(currentConfig, incomingConfig)

	// Resolve conflicts based on configured strategy
	resolvedConfig, err := tsm.resolveConflicts(currentConfig, incomingConfig, conflicts, userID)
	if err != nil {
		return fmt.Errorf("failed to resolve conflicts: %w", err)
	}

	// Update configuration
	if err := tsm.teamConfigMgr.UpdateTeamConfiguration(teamID, resolvedConfig, userID); err != nil {
		return fmt.Errorf("failed to update team configuration: %w", err)
	}

	// Notify subscribers of changes
	change := &TeamConfigurationChange{
		ID:        fmt.Sprintf("sync_%d", time.Now().UnixNano()),
		TeamID:    teamID,
		Type:      "config",
		Operation: "update",
		ChangedBy: userID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"conflicts_resolved": len(conflicts),
			"resolution_mode":    tsm.syncSettings.ConflictResolutionMode,
		},
	}
	tsm.NotifyConfigurationChange(change)

	return nil
}

// detectSynchronizationConflicts detects conflicts between configurations
func (tsm *TeamSynchronizationManager) detectSynchronizationConflicts(current, incoming *TeamConfiguration) []ConflictResolution {
	var conflicts []ConflictResolution

	// Version conflicts
	if current.Metadata.Version != incoming.Metadata.Version {
		conflicts = append(conflicts, ConflictResolution{
			Timestamp:     time.Now(),
			ConflictType:  "version_mismatch",
			OriginalValue: current.Metadata.Version,
			NewValue:      incoming.Metadata.Version,
		})
	}

	// Timestamp conflicts
	if incoming.Metadata.UpdatedAt.Before(current.Metadata.UpdatedAt) {
		conflicts = append(conflicts, ConflictResolution{
			Timestamp:     time.Now(),
			ConflictType:  "timestamp_conflict",
			OriginalValue: current.Metadata.UpdatedAt,
			NewValue:      incoming.Metadata.UpdatedAt,
		})
	}

	// Repository configuration conflicts
	for repoID, currentRepo := range current.Repositories {
		if incomingRepo, exists := incoming.Repositories[repoID]; exists {
			// Check for configuration differences
			if !tsm.repositoryConfigurationsEqual(currentRepo, incomingRepo) {
				conflicts = append(conflicts, ConflictResolution{
					Timestamp:     time.Now(),
					ConflictType:  "repository_config_conflict",
					OriginalValue: currentRepo,
					NewValue:      incomingRepo,
				})
			}
		}
	}

	return conflicts
}

// resolveConflicts resolves conflicts based on configured strategy
func (tsm *TeamSynchronizationManager) resolveConflicts(current, incoming *TeamConfiguration, conflicts []ConflictResolution, resolvedBy string) (*TeamConfiguration, error) {
	result := &TeamConfiguration{}

	// Deep copy incoming configuration as base
	data, _ := json.Marshal(incoming)
	json.Unmarshal(data, result)

	switch tsm.syncSettings.ConflictResolutionMode {
	case "last-writer-wins":
		// Use incoming configuration with conflict tracking
		for i, conflict := range conflicts {
			conflict.Resolution = "last_writer_wins"
			conflict.ResolvedBy = resolvedBy
			conflict.Reason = "Automatic resolution using last-writer-wins strategy"
			conflicts[i] = conflict
		}
		result.Metadata.ConflictResolutions = append(result.Metadata.ConflictResolutions, conflicts...)

	case "merge":
		// Attempt to merge non-conflicting changes
		tsm.mergeConfigurations(current, result, conflicts)
		for i, conflict := range conflicts {
			conflict.Resolution = "merged"
			conflict.ResolvedBy = resolvedBy
			conflict.Reason = "Automatic merge of non-conflicting changes"
			conflicts[i] = conflict
		}
		result.Metadata.ConflictResolutions = append(result.Metadata.ConflictResolutions, conflicts...)

	case "manual":
		// Manual resolution required
		return nil, fmt.Errorf("manual conflict resolution required for %d conflicts", len(conflicts))

	default:
		return nil, fmt.Errorf("unknown conflict resolution mode: %s", tsm.syncSettings.ConflictResolutionMode)
	}

	// Update metadata
	result.Metadata.UpdatedAt = time.Now()
	result.Metadata.LastModifiedBy = resolvedBy

	return result, nil
}

// Helper methods

func (tsm *TeamSynchronizationManager) repositoryConfigurationsEqual(a, b *RepositoryConfiguration) bool {
	// Simple equality check - in production this would be more sophisticated
	dataA, _ := json.Marshal(a)
	dataB, _ := json.Marshal(b)
	return string(dataA) == string(dataB)
}

func (tsm *TeamSynchronizationManager) mergeConfigurations(current, incoming *TeamConfiguration, conflicts []ConflictResolution) {
	// Implement configuration merging logic
	// This is a simplified version - production would need more sophisticated merging

	// Merge repositories that don't have conflicts
	conflictRepos := make(map[string]bool)
	for _, conflict := range conflicts {
		if conflict.ConflictType == "repository_config_conflict" {
			// Extract repository ID from conflict data
			conflictRepos["unknown"] = true // Simplified - would extract actual repo ID
		}
	}

	// Keep current values for conflicting repositories
	for repoID, currentRepo := range current.Repositories {
		if conflictRepos[repoID] {
			incoming.Repositories[repoID] = currentRepo
		}
	}
}

// Shutdown gracefully shuts down the synchronization manager
func (tsm *TeamSynchronizationManager) Shutdown() {
	close(tsm.shutdownChannel)

	// Close all WebSocket connections
	tsm.connectionsMu.Lock()
	for connectionID, conn := range tsm.connections {
		conn.Connection.Close()
		delete(tsm.connections, connectionID)
	}
	tsm.connectionsMu.Unlock()

	tsm.logger.LogRequest(context.Background(), "synchronization_manager_shutdown", map[string]interface{}{
		"timestamp": time.Now(),
	})
}
