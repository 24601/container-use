# Enhanced MCP Server with Protocol Version Negotiation

This package extends the Container Use MCP server with enhanced protocol version negotiation capabilities, ensuring backward compatibility and graceful fallback for different MCP client versions.

## Features

- **Protocol Version Negotiation**: Automatically selects the highest compatible protocol version between client and server
- **Backward Compatibility**: Supports multiple MCP protocol versions simultaneously
- **Transport Validation**: Ensures protocol versions are compatible with selected transport methods
- **Enhanced Error Handling**: Graceful fallback with detailed logging for version negotiation issues
- **Comprehensive Testing**: Full test coverage for all version negotiation scenarios
- **Security Allowlisting**: Fine-grained access control for Container Use tools with wildcard pattern support
- **Amp Integration**: Seamless integration with Amp's agent environment and configuration management

## Supported Protocol Versions

The enhanced server supports the following MCP protocol versions:

| Version | Release Date | Features | Transport Methods | Status |
|---------|--------------|----------|------------------|---------|
| 2024-11-05 | 2024-11-05 | basic_tools, resources, prompts, logging | stdio, http_sse | Supported |
| 2025-03-26 | 2025-03-26 | + streamable_http | stdio, http_sse, streamable_http | Supported |
| 2025-06-18 | 2025-06-18 | + enhanced_context | stdio, http_sse, streamable_http | Latest |

## Usage

### Basic Server Creation

```go
import "github.com/dagger/container-use/mcpserver"

// Create an enhanced MCP server with version negotiation
server := mcpserver.NewEnhancedMCPServer(
    "Container Use Server",
    "1.0.0",
    server.WithInstructions("Custom instructions..."),
)

// Log supported versions
server.LogVersionInfo()
```

### Version Negotiation

The server automatically handles protocol version negotiation during the initialization phase:

```go
// This method demonstrates the version negotiation logic
result, err := server.HandleInitializeWithVersionNegotiation(ctx, id, initRequest)
if err != nil {
    log.Fatalf("Initialization failed: %v", err)
}

fmt.Printf("Negotiated protocol version: %s\n", result.ProtocolVersion)
```

### Checking Feature Support

```go
// Check if a specific feature is supported by the negotiated version
if server.IsFeatureSupported("streamable_http") {
    // Use streamable HTTP features
}

// Get the currently negotiated version
version := server.GetNegotiatedVersion()
fmt.Printf("Current version: %s\n", version)
```

## Version Negotiation Logic

The server uses the following strategy for version negotiation:

1. **Exact Match**: If the client requests a supported version, use it directly
2. **Compatible Fallback**: If the client requests an unknown version, find the highest compatible version based on release dates
3. **Latest Default**: If no client version is specified, use the latest supported version
4. **Graceful Degradation**: Always provide a fallback version, even for invalid requests

### Examples

| Client Request | Server Response | Reason |
|----------------|-----------------|--------|
| `"2024-11-05"` | `"2024-11-05"` | Exact match |
| `"2025-06-18"` | `"2025-06-18"` | Latest supported |
| `"2025-01-01"` | `"2024-11-05"` | Compatible fallback |
| `""` (empty) | `"2025-06-18"` | Latest default |
| `"invalid"` | `"2024-11-05"` | Error fallback |

## Transport Validation

The server validates that the negotiated protocol version supports the chosen transport method:

```go
// Validate protocol version against transport
err := mcpserver.ValidateVersionForTransport("2025-03-26", "streamable_http")
if err != nil {
    // Handle transport incompatibility
}
```

## API Reference

### Core Functions

- `NegotiateProtocolVersion(clientVersion string) (string, error)`: Negotiates protocol version
- `IsVersionSupported(version string) bool`: Checks if version is supported
- `GetLatestSupportedVersion() string`: Returns latest supported version
- `GetVersionInfo(version string) (ProtocolVersionInfo, error)`: Gets version metadata
- `ValidateVersionForTransport(version, transport string) error`: Validates version-transport compatibility

### Enhanced Server Methods

- `NewEnhancedMCPServer(name, version string, opts ...ServerOption) *EnhancedMCPServer`: Creates enhanced server
- `HandleInitializeWithVersionNegotiation(ctx, id, request)`: Handles initialization with negotiation
- `GetNegotiatedVersion() string`: Returns current negotiated version
- `IsFeatureSupported(feature string) bool`: Checks feature support
- `LogVersionInfo()`: Logs detailed version information

## Testing

Run the comprehensive test suite:

```bash
go test ./mcpserver -v
```

The test suite covers:
- Version negotiation scenarios
- Transport validation
- Feature detection
- Error handling
- Registry consistency
- Enhanced server functionality

## Integration with Existing Code

The enhanced server is designed to be a drop-in replacement for the standard MCP server:

```go
// Before
server := server.NewMCPServer("name", "version", opts...)

// After  
server := mcpserver.NewEnhancedMCPServer("name", "version", opts...)
```

The enhanced server wraps the standard MCP server and adds version negotiation capabilities while maintaining full compatibility with existing tools and handlers.

## Logging

The server provides detailed structured logging for version negotiation:

```
INFO Enhanced MCP server initialized with version negotiation support
INFO Client initialization request received client_version=2024-11-05
INFO Protocol version negotiated client_requested=2024-11-05 server_selected=2024-11-05
INFO Initialization completed successfully negotiated_version=2024-11-05
```

## Error Handling

The server gracefully handles various error conditions:

- **Unsupported Versions**: Falls back to compatible version with warning
- **Invalid Version Formats**: Falls back to oldest supported version
- **Transport Incompatibility**: Returns clear error with supported alternatives
- **Missing Version Info**: Provides default capabilities with error logging

## Security Allowlisting

The MCP server includes a comprehensive allowlisting system for secure tool access control:

### Quick Start

```yaml
# Basic allowlist configuration
allowlist:
  - "environment_*"           # All environment tools
  - "cu_*"                   # All CLI commands
  - "mcp__container-use__*"  # MCP-prefixed tools
```

### Supported Patterns

- **Exact Match**: `"environment_create"` - Allows specific tool only
- **Prefix Wildcard**: `"environment_*"` - Allows all tools starting with "environment_"
- **MCP Namespace**: `"mcp__container-use__environment_*"` - MCP-prefixed tools

### Security Features

- ✅ Input validation and injection prevention
- ✅ Wildcard pattern validation
- ✅ Schema-based configuration validation
- ✅ Comprehensive audit logging
- ✅ Integration with authentication systems

For detailed configuration and usage, see the [Allowlisting Guide](./ALLOWLIST_GUIDE.md).

## Future Enhancements

The version negotiation system is designed to be easily extensible:

1. **New Protocol Versions**: Simply add to `SupportedProtocolVersions` and `protocolVersionRegistry`
2. **Custom Features**: Extend `ProtocolVersionInfo.Features` for version-specific capabilities
3. **Transport Methods**: Add new transport types to version registry
4. **Deprecation Support**: Mark versions as deprecated for migration warnings