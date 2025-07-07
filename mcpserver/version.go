package mcpserver

import (
	"fmt"
	"sort"
	"time"
)

// SupportedProtocolVersions defines all MCP protocol versions supported by this server
// Listed in chronological order (oldest to newest)
var SupportedProtocolVersions = []string{
	"2024-11-05", // Legacy protocol version (supported by mcp-go v0.29.0)
	"2025-03-26", // Modern streamable HTTP protocol
	"2025-06-18", // Current latest protocol version
}

// ProtocolVersionInfo contains metadata about a protocol version
type ProtocolVersionInfo struct {
	Version     string
	ReleaseDate time.Time
	Features    []string
	Transport   []string // Supported transport methods
	Deprecated  bool
}

// protocolVersionRegistry maps protocol versions to their metadata
var protocolVersionRegistry = map[string]ProtocolVersionInfo{
	"2024-11-05": {
		Version:     "2024-11-05",
		ReleaseDate: time.Date(2024, 11, 5, 0, 0, 0, 0, time.UTC),
		Features:    []string{"basic_tools", "resources", "prompts", "logging"},
		Transport:   []string{"stdio", "http_sse"},
		Deprecated:  false,
	},
	"2025-03-26": {
		Version:     "2025-03-26",
		ReleaseDate: time.Date(2025, 3, 26, 0, 0, 0, 0, time.UTC),
		Features:    []string{"basic_tools", "resources", "prompts", "logging", "streamable_http"},
		Transport:   []string{"stdio", "http_sse", "streamable_http"},
		Deprecated:  false,
	},
	"2025-06-18": {
		Version:     "2025-06-18",
		ReleaseDate: time.Date(2025, 6, 18, 0, 0, 0, 0, time.UTC),
		Features:    []string{"basic_tools", "resources", "prompts", "logging", "streamable_http", "enhanced_context"},
		Transport:   []string{"stdio", "http_sse", "streamable_http"},
		Deprecated:  false,
	},
}

// NegotiateProtocolVersion selects the highest compatible protocol version
// between what the client requests and what the server supports
func NegotiateProtocolVersion(clientRequestedVersion string) (string, error) {
	// If client doesn't specify a specific version, use the latest supported
	if clientRequestedVersion == "" {
		return GetLatestSupportedVersion(), nil
	}

	// Check if the requested version is supported
	if IsVersionSupported(clientRequestedVersion) {
		return clientRequestedVersion, nil
	}

	// Find the highest version that is compatible
	// For now, we'll select the latest version that's not newer than the client's request
	// This is a simple compatibility strategy
	clientInfo, exists := protocolVersionRegistry[clientRequestedVersion]
	if !exists {
		// If we don't know about the client version, try to find the closest compatible version
		return findBestCompatibleVersion(clientRequestedVersion)
	}

	// Find the highest version we support that's not newer than the client's version
	for i := len(SupportedProtocolVersions) - 1; i >= 0; i-- {
		version := SupportedProtocolVersions[i]
		serverInfo := protocolVersionRegistry[version]

		if serverInfo.ReleaseDate.Before(clientInfo.ReleaseDate) || serverInfo.ReleaseDate.Equal(clientInfo.ReleaseDate) {
			return version, nil
		}
	}

	// Fallback to the oldest supported version if no compatible version found
	return SupportedProtocolVersions[0], nil
}

// IsVersionSupported checks if a given protocol version is supported by the server
func IsVersionSupported(version string) bool {
	for _, supportedVersion := range SupportedProtocolVersions {
		if supportedVersion == version {
			return true
		}
	}
	return false
}

// GetLatestSupportedVersion returns the newest protocol version supported by the server
func GetLatestSupportedVersion() string {
	if len(SupportedProtocolVersions) == 0 {
		return "2024-11-05" // fallback to the version supported by mcp-go
	}
	return SupportedProtocolVersions[len(SupportedProtocolVersions)-1]
}

// GetVersionInfo returns metadata for a given protocol version
func GetVersionInfo(version string) (ProtocolVersionInfo, error) {
	info, exists := protocolVersionRegistry[version]
	if !exists {
		return ProtocolVersionInfo{}, fmt.Errorf("unknown protocol version: %s", version)
	}
	return info, nil
}

// ValidateVersionForTransport checks if a protocol version supports a given transport method
func ValidateVersionForTransport(version, transport string) error {
	info, err := GetVersionInfo(version)
	if err != nil {
		return err
	}

	for _, supportedTransport := range info.Transport {
		if supportedTransport == transport {
			return nil
		}
	}

	return fmt.Errorf("protocol version %s does not support transport %s", version, transport)
}

// findBestCompatibleVersion attempts to find a compatible version when the client version is unknown
func findBestCompatibleVersion(clientVersion string) (string, error) {
	// Parse the client version as a date string to compare
	clientTime, err := time.Parse("2006-01-02", clientVersion)
	if err != nil {
		// If we can't parse the version, fall back to the oldest supported version
		return SupportedProtocolVersions[0], fmt.Errorf("client version %s is not recognized, falling back to %s", clientVersion, SupportedProtocolVersions[0])
	}

	// Find the highest version that's not newer than the client version
	var bestVersion string
	var bestTime time.Time

	for _, version := range SupportedProtocolVersions {
		if info, exists := protocolVersionRegistry[version]; exists {
			if info.ReleaseDate.Before(clientTime) || info.ReleaseDate.Equal(clientTime) {
				if bestVersion == "" || info.ReleaseDate.After(bestTime) {
					bestVersion = version
					bestTime = info.ReleaseDate
				}
			}
		}
	}

	if bestVersion == "" {
		return SupportedProtocolVersions[0], fmt.Errorf("no compatible version found for client version %s, falling back to %s", clientVersion, SupportedProtocolVersions[0])
	}

	return bestVersion, nil
}

// GetAllSupportedVersions returns all supported protocol versions sorted by release date
func GetAllSupportedVersions() []ProtocolVersionInfo {
	var versions []ProtocolVersionInfo
	for _, version := range SupportedProtocolVersions {
		if info, exists := protocolVersionRegistry[version]; exists {
			versions = append(versions, info)
		}
	}

	// Sort by release date
	sort.Slice(versions, func(i, j int) bool {
		return versions[i].ReleaseDate.Before(versions[j].ReleaseDate)
	})

	return versions
}

// IsVersionDeprecated checks if a protocol version is marked as deprecated
func IsVersionDeprecated(version string) bool {
	if info, exists := protocolVersionRegistry[version]; exists {
		return info.Deprecated
	}
	return false
}
