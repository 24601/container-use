package mcpserver

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func TestNewEnhancedMCPServer(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)

	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	if srv == nil {
		t.Fatal("Expected server to be created, got nil")
	}

	if srv.MCPServer == nil {
		t.Fatal("Expected base MCP server to be initialized")
	}

	if srv.negotiatedVersion != GetLatestSupportedVersion() {
		t.Errorf("Expected default negotiated version to be %s, got %s", GetLatestSupportedVersion(), srv.negotiatedVersion)
	}

	if len(srv.supportedVersions) != len(SupportedProtocolVersions) {
		t.Errorf("Expected %d supported versions, got %d", len(SupportedProtocolVersions), len(srv.supportedVersions))
	}
}

func TestNewEnhancedMCPServerWithOptions(t *testing.T) {
	instructions := "Test instructions"
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil, server.WithInstructions(instructions))

	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	if srv == nil {
		t.Fatal("Expected server to be created, got nil")
	}

	// The base server should be configured with the provided instructions
	if srv.MCPServer == nil {
		t.Fatal("Expected base MCP server to be initialized")
	}
}

func TestHandleInitializeWithVersionNegotiation(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	ctx := context.Background()

	tests := []struct {
		name            string
		clientVersion   string
		expectedVersion string
		expectError     bool
	}{
		{
			name:            "Client requests supported version",
			clientVersion:   "2024-11-05",
			expectedVersion: "2024-11-05",
			expectError:     false,
		},
		{
			name:            "Client requests latest version",
			clientVersion:   "2025-06-18",
			expectedVersion: "2025-06-18",
			expectError:     false,
		},
		{
			name:            "Client requests unknown version",
			clientVersion:   "2025-01-01",
			expectedVersion: "2024-11-05",
			expectError:     false,
		},
		{
			name:            "Client requests empty version",
			clientVersion:   "",
			expectedVersion: "2025-06-18",
			expectError:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := mcp.InitializeRequest{
				Params: struct {
					ProtocolVersion string                 `json:"protocolVersion"`
					Capabilities    mcp.ClientCapabilities `json:"capabilities"`
					ClientInfo      mcp.Implementation     `json:"clientInfo"`
				}{
					ProtocolVersion: tt.clientVersion,
					ClientInfo: mcp.Implementation{
						Name:    "test-client",
						Version: "1.0.0",
					},
				},
			}

			result, err := srv.HandleInitializeWithVersionNegotiation(ctx, "test-id", request)

			if tt.expectError && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.expectError {
				if result == nil {
					t.Fatal("Expected result but got nil")
				}

				if result.ProtocolVersion != tt.expectedVersion {
					t.Errorf("Expected protocol version %s, got %s", tt.expectedVersion, result.ProtocolVersion)
				}

				if srv.GetNegotiatedVersion() != tt.expectedVersion {
					t.Errorf("Expected negotiated version %s, got %s", tt.expectedVersion, srv.GetNegotiatedVersion())
				}

				// Verify server info
				if result.ServerInfo.Name != "Container Use Enhanced MCP Server" {
					t.Errorf("Unexpected server name: %s", result.ServerInfo.Name)
				}

				// Verify capabilities are set
				if result.Capabilities.Tools == nil {
					t.Error("Expected tools capability to be set")
				}
			}
		})
	}
}

func TestBuildCapabilitiesForVersion(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	tests := []struct {
		name            string
		version         string
		expectResources bool
		expectPrompts   bool
		expectLogging   bool
	}{
		{
			name:            "Version 2024-11-05",
			version:         "2024-11-05",
			expectResources: true,
			expectPrompts:   true,
			expectLogging:   true,
		},
		{
			name:            "Version 2025-06-18",
			version:         "2025-06-18",
			expectResources: true,
			expectPrompts:   true,
			expectLogging:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			versionInfo, err := GetVersionInfo(tt.version)
			if err != nil {
				t.Fatalf("Failed to get version info: %v", err)
			}

			capabilities := srv.buildCapabilitiesForVersion(versionInfo)

			// Tools should always be present
			if capabilities.Tools == nil {
				t.Error("Expected tools capability to be set")
			}

			if tt.expectResources && capabilities.Resources == nil {
				t.Error("Expected resources capability to be set")
			}
			if !tt.expectResources && capabilities.Resources != nil {
				t.Error("Expected resources capability to be nil")
			}

			if tt.expectPrompts && capabilities.Prompts == nil {
				t.Error("Expected prompts capability to be set")
			}
			if !tt.expectPrompts && capabilities.Prompts != nil {
				t.Error("Expected prompts capability to be nil")
			}

			if tt.expectLogging && capabilities.Logging == nil {
				t.Error("Expected logging capability to be set")
			}
			if !tt.expectLogging && capabilities.Logging != nil {
				t.Error("Expected logging capability to be nil")
			}
		})
	}
}

func TestGetInstructionsForVersion(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	versionInfo, err := GetVersionInfo("2024-11-05")
	if err != nil {
		t.Fatalf("Failed to get version info: %v", err)
	}

	instructions := srv.getInstructionsForVersion(versionInfo)

	if instructions == "" {
		t.Error("Expected non-empty instructions")
	}

	// Check that version-specific information is included
	if !contains(instructions, "2024-11-05") {
		t.Error("Expected instructions to contain version information")
	}

	if !contains(instructions, "Container Use MCP server") {
		t.Error("Expected instructions to contain server description")
	}
}

func TestIsFeatureSupported(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}
	srv.negotiatedVersion = "2024-11-05"

	tests := []struct {
		name      string
		feature   string
		supported bool
	}{
		{
			name:      "Basic tools feature",
			feature:   "basic_tools",
			supported: true,
		},
		{
			name:      "Resources feature",
			feature:   "resources",
			supported: true,
		},
		{
			name:      "Streamable HTTP not supported in old version",
			feature:   "streamable_http",
			supported: false,
		},
		{
			name:      "Unknown feature",
			feature:   "unknown_feature",
			supported: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := srv.IsFeatureSupported(tt.feature)
			if result != tt.supported {
				t.Errorf("Expected feature %s support to be %v, got %v", tt.feature, tt.supported, result)
			}
		})
	}
}

func TestGetNegotiatedVersion(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// Should start with latest supported version
	version := srv.GetNegotiatedVersion()
	if version != GetLatestSupportedVersion() {
		t.Errorf("Expected %s, got %s", GetLatestSupportedVersion(), version)
	}

	// Should update after version negotiation
	srv.negotiatedVersion = "2024-11-05"
	version = srv.GetNegotiatedVersion()
	if version != "2024-11-05" {
		t.Errorf("Expected 2024-11-05, got %s", version)
	}
}

func TestGetSupportedVersions(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	versions := srv.GetSupportedVersions()
	if len(versions) != len(SupportedProtocolVersions) {
		t.Errorf("Expected %d versions, got %d", len(SupportedProtocolVersions), len(versions))
	}

	for i, version := range versions {
		if version != SupportedProtocolVersions[i] {
			t.Errorf("Expected version %s at index %d, got %s", SupportedProtocolVersions[i], i, version)
		}
	}
}

func TestLogVersionInfo(t *testing.T) {
	srv, err := NewEnhancedMCPServer("test-server", "1.0.0", nil)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	// This test mainly ensures the function doesn't panic
	// Actual log output would need integration testing
	srv.LogVersionInfo()

	// Test with invalid version
	srv.negotiatedVersion = "invalid-version"
	srv.LogVersionInfo() // Should log an error but not panic
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(substr) <= len(s) && containsAt(s, substr, 0)))
}

func containsAt(s, substr string, offset int) bool {
	if offset > len(s)-len(substr) {
		return false
	}
	for i := 0; i < len(substr); i++ {
		if s[offset+i] != substr[i] {
			if offset+1 <= len(s)-len(substr) {
				return containsAt(s, substr, offset+1)
			}
			return false
		}
	}
	return true
}
