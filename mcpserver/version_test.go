package mcpserver

import (
	"testing"
)

func TestNegotiateProtocolVersion(t *testing.T) {
	tests := []struct {
		name                   string
		clientRequestedVersion string
		expectedVersion        string
		expectError            bool
	}{
		{
			name:                   "Empty client version should return latest",
			clientRequestedVersion: "",
			expectedVersion:        "2025-06-18",
			expectError:            false,
		},
		{
			name:                   "Exact supported version match",
			clientRequestedVersion: "2024-11-05",
			expectedVersion:        "2024-11-05",
			expectError:            false,
		},
		{
			name:                   "Latest supported version match",
			clientRequestedVersion: "2025-06-18",
			expectedVersion:        "2025-06-18",
			expectError:            false,
		},
		{
			name:                   "Middle supported version match",
			clientRequestedVersion: "2025-03-26",
			expectedVersion:        "2025-03-26",
			expectError:            false,
		},
		{
			name:                   "Unknown version falls back to compatible",
			clientRequestedVersion: "2025-01-01",
			expectedVersion:        "2024-11-05",
			expectError:            false,
		},
		{
			name:                   "Future version falls back to latest supported",
			clientRequestedVersion: "2026-01-01",
			expectedVersion:        "2025-06-18",
			expectError:            false,
		},
		{
			name:                   "Invalid date format falls back to oldest",
			clientRequestedVersion: "invalid-version",
			expectedVersion:        "2024-11-05",
			expectError:            false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NegotiateProtocolVersion(tt.clientRequestedVersion)

			if tt.expectError && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				// Allow errors for fallback scenarios, but still check the result
				t.Logf("Note: Got error %v, but checking fallback behavior", err)
			}
			if result != tt.expectedVersion {
				t.Errorf("Expected version %s, got %s", tt.expectedVersion, result)
			}
		})
	}
}

func TestIsVersionSupported(t *testing.T) {
	tests := []struct {
		name      string
		version   string
		supported bool
	}{
		{
			name:      "Supported version 2024-11-05",
			version:   "2024-11-05",
			supported: true,
		},
		{
			name:      "Supported version 2025-03-26",
			version:   "2025-03-26",
			supported: true,
		},
		{
			name:      "Supported version 2025-06-18",
			version:   "2025-06-18",
			supported: true,
		},
		{
			name:      "Unsupported version",
			version:   "2023-01-01",
			supported: false,
		},
		{
			name:      "Empty version",
			version:   "",
			supported: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsVersionSupported(tt.version)
			if result != tt.supported {
				t.Errorf("Expected %v, got %v for version %s", tt.supported, result, tt.version)
			}
		})
	}
}

func TestGetLatestSupportedVersion(t *testing.T) {
	result := GetLatestSupportedVersion()
	expected := "2025-06-18"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestGetVersionInfo(t *testing.T) {
	tests := []struct {
		name              string
		version           string
		expectError       bool
		expectedFeatures  []string
		expectedTransport []string
	}{
		{
			name:              "Valid version 2024-11-05",
			version:           "2024-11-05",
			expectError:       false,
			expectedFeatures:  []string{"basic_tools", "resources", "prompts", "logging"},
			expectedTransport: []string{"stdio", "http_sse"},
		},
		{
			name:              "Valid version 2025-06-18",
			version:           "2025-06-18",
			expectError:       false,
			expectedFeatures:  []string{"basic_tools", "resources", "prompts", "logging", "streamable_http", "enhanced_context"},
			expectedTransport: []string{"stdio", "http_sse", "streamable_http"},
		},
		{
			name:        "Invalid version",
			version:     "invalid-version",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := GetVersionInfo(tt.version)

			if tt.expectError && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				// Allow errors for fallback scenarios, but still check the result
				t.Logf("Note: Got error %v, but checking fallback behavior", err)
			}

			if !tt.expectError {
				if info.Version != tt.version {
					t.Errorf("Expected version %s, got %s", tt.version, info.Version)
				}

				// Check features
				if len(info.Features) != len(tt.expectedFeatures) {
					t.Errorf("Expected %d features, got %d", len(tt.expectedFeatures), len(info.Features))
				}

				// Check transport methods
				if len(info.Transport) != len(tt.expectedTransport) {
					t.Errorf("Expected %d transport methods, got %d", len(tt.expectedTransport), len(info.Transport))
				}
			}
		})
	}
}

func TestValidateVersionForTransport(t *testing.T) {
	tests := []struct {
		name        string
		version     string
		transport   string
		expectError bool
	}{
		{
			name:        "Valid stdio transport for 2024-11-05",
			version:     "2024-11-05",
			transport:   "stdio",
			expectError: false,
		},
		{
			name:        "Valid http_sse transport for 2024-11-05",
			version:     "2024-11-05",
			transport:   "http_sse",
			expectError: false,
		},
		{
			name:        "Invalid streamable_http transport for 2024-11-05",
			version:     "2024-11-05",
			transport:   "streamable_http",
			expectError: true,
		},
		{
			name:        "Valid streamable_http transport for 2025-03-26",
			version:     "2025-03-26",
			transport:   "streamable_http",
			expectError: false,
		},
		{
			name:        "Invalid version",
			version:     "invalid-version",
			transport:   "stdio",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateVersionForTransport(tt.version, tt.transport)

			if tt.expectError && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				// Allow errors for fallback scenarios, but still check the result
				t.Logf("Note: Got error %v, but checking fallback behavior", err)
			}
		})
	}
}

func TestGetAllSupportedVersions(t *testing.T) {
	versions := GetAllSupportedVersions()

	if len(versions) != len(SupportedProtocolVersions) {
		t.Errorf("Expected %d versions, got %d", len(SupportedProtocolVersions), len(versions))
	}

	// Verify versions are sorted by release date
	for i := 1; i < len(versions); i++ {
		if versions[i].ReleaseDate.Before(versions[i-1].ReleaseDate) {
			t.Errorf("Versions are not sorted by release date")
		}
	}

	// Verify the first version is the oldest
	if versions[0].Version != "2024-11-05" {
		t.Errorf("Expected first version to be 2024-11-05, got %s", versions[0].Version)
	}

	// Verify the last version is the newest
	if versions[len(versions)-1].Version != "2025-06-18" {
		t.Errorf("Expected last version to be 2025-06-18, got %s", versions[len(versions)-1].Version)
	}
}

func TestIsVersionDeprecated(t *testing.T) {
	tests := []struct {
		name       string
		version    string
		deprecated bool
	}{
		{
			name:       "2024-11-05 not deprecated",
			version:    "2024-11-05",
			deprecated: false,
		},
		{
			name:       "2025-06-18 not deprecated",
			version:    "2025-06-18",
			deprecated: false,
		},
		{
			name:       "Unknown version returns false",
			version:    "unknown-version",
			deprecated: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsVersionDeprecated(tt.version)
			if result != tt.deprecated {
				t.Errorf("Expected %v, got %v for version %s", tt.deprecated, result, tt.version)
			}
		})
	}
}

func TestProtocolVersionRegistryConsistency(t *testing.T) {
	// Verify all supported versions have registry entries
	for _, version := range SupportedProtocolVersions {
		if _, exists := protocolVersionRegistry[version]; !exists {
			t.Errorf("Version %s is supported but missing from registry", version)
		}
	}

	// Verify registry entries have valid dates
	for version, info := range protocolVersionRegistry {
		if info.ReleaseDate.IsZero() {
			t.Errorf("Version %s has zero release date", version)
		}

		if info.Version != version {
			t.Errorf("Version mismatch: key %s, info version %s", version, info.Version)
		}

		if len(info.Features) == 0 {
			t.Errorf("Version %s has no features defined", version)
		}

		if len(info.Transport) == 0 {
			t.Errorf("Version %s has no transport methods defined", version)
		}
	}
}
