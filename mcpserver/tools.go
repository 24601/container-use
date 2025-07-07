package mcpserver

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"time"

	"dagger.io/dagger"
	"github.com/dagger/container-use/environment"
	"github.com/dagger/container-use/repository"
	"github.com/dagger/container-use/rules"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type daggerClientKey struct{}

// EdgeCaseConfig holds configuration for handling edge cases in tool invocation
type EdgeCaseConfig struct {
	// Default timeout for tool execution (30 seconds)
	DefaultTimeout time.Duration
	// Maximum memory usage per tool execution (100MB)
	MaxMemoryMB int64
	// Maximum input size (1MB)
	MaxInputSizeBytes int64
	// Enable panic recovery
	EnablePanicRecovery bool
	// Enable resource monitoring
	EnableResourceMonitoring bool
	// Enable input validation
	EnableInputValidation bool
}

// DefaultEdgeCaseConfig returns the default configuration for edge case handling
func DefaultEdgeCaseConfig() *EdgeCaseConfig {
	return &EdgeCaseConfig{
		DefaultTimeout:           30 * time.Second,
		MaxMemoryMB:              100,
		MaxInputSizeBytes:        1024 * 1024, // 1MB
		EnablePanicRecovery:      true,
		EnableResourceMonitoring: true,
		EnableInputValidation:    true,
	}
}

// Global edge case configuration
var edgeCaseConfig = DefaultEdgeCaseConfig()

// SetEdgeCaseConfig allows customization of edge case handling configuration
func SetEdgeCaseConfig(config *EdgeCaseConfig) {
	if config != nil {
		edgeCaseConfig = config
	}
}

// GetEdgeCaseConfig returns the current edge case configuration
func GetEdgeCaseConfig() *EdgeCaseConfig {
	return edgeCaseConfig
}

// validateToolRequest performs comprehensive input validation on tool requests
func validateToolRequest(request mcp.CallToolRequest) error {
	if !edgeCaseConfig.EnableInputValidation {
		return nil
	}

	// Calculate total input size
	totalSize := int64(0)
	args := request.GetArguments()

	for key, value := range args {
		// Calculate key size
		totalSize += int64(len(key))

		// Calculate value size based on type
		switch v := value.(type) {
		case string:
			totalSize += int64(len(v))
		case []interface{}:
			for _, item := range v {
				if str, ok := item.(string); ok {
					totalSize += int64(len(str))
				}
			}
		case map[string]interface{}:
			jsonBytes, _ := json.Marshal(v)
			totalSize += int64(len(jsonBytes))
		default:
			jsonBytes, _ := json.Marshal(v)
			totalSize += int64(len(jsonBytes))
		}
	}

	if totalSize > edgeCaseConfig.MaxInputSizeBytes {
		return fmt.Errorf("input size (%d bytes) exceeds maximum allowed size (%d bytes)",
			totalSize, edgeCaseConfig.MaxInputSizeBytes)
	}

	// Validate for potentially malicious content
	for key, value := range args {
		if err := validateArgumentSafety(key, value); err != nil {
			return fmt.Errorf("unsafe argument %s: %w", key, err)
		}
	}

	return nil
}

// validateArgumentSafety checks for potentially dangerous content in arguments
func validateArgumentSafety(key string, value interface{}) error {
	strValue := fmt.Sprintf("%v", value)

	// Check for common injection patterns
	dangerousPatterns := []string{
		"../",          // Path traversal
		"rm -rf",       // Dangerous commands
		"sudo",         // Privilege escalation
		"curl", "wget", // Network access
		"eval", "exec", // Code execution
		"$(", // Command substitution
		"`",  // Command substitution
		";",  // Command chaining (in commands only)
		"&&", // Command chaining
		"||", // Command chaining
		"|",  // Piping (context dependent)
	}

	lowerValue := strings.ToLower(strValue)
	for _, pattern := range dangerousPatterns {
		if strings.Contains(lowerValue, pattern) {
			// Allow some patterns in specific contexts
			if key == "command" && (pattern == ";" || pattern == "&&" || pattern == "||" || pattern == "|") {
				continue // These are legitimate in commands
			}
			return fmt.Errorf("potentially unsafe content detected: %s", pattern)
		}
	}

	return nil
}

// monitorResourceUsage tracks memory and CPU usage during tool execution
func monitorResourceUsage(ctx context.Context, toolName string) (func(), error) {
	if !edgeCaseConfig.EnableResourceMonitoring {
		return func() {}, nil
	}

	// Get initial memory stats
	var initialMemStats runtime.MemStats
	runtime.GC() // Force garbage collection for accurate measurement
	runtime.ReadMemStats(&initialMemStats)

	startTime := time.Now()
	done := make(chan struct{})

	// Start monitoring in background
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-ticker.C:
				var memStats runtime.MemStats
				runtime.ReadMemStats(&memStats)

				// Check memory usage
				currentMemMB := int64(memStats.Alloc) / (1024 * 1024)
				if currentMemMB > edgeCaseConfig.MaxMemoryMB {
					// Log warning but don't kill the process immediately
					logger := GetStructuredLogger()
					logger.LogError(ctx, "resource_exhaustion",
						fmt.Errorf("memory usage (%d MB) exceeds limit (%d MB)",
							currentMemMB, edgeCaseConfig.MaxMemoryMB),
						map[string]interface{}{
							"tool_name":    toolName,
							"memory_mb":    currentMemMB,
							"memory_limit": edgeCaseConfig.MaxMemoryMB,
							"duration":     time.Since(startTime),
						})
				}
			}
		}
	}()

	// Return cleanup function
	return func() {
		close(done)
	}, nil
}

func openRepository(ctx context.Context, request mcp.CallToolRequest) (*repository.Repository, error) {
	source, err := request.RequireString("environment_source")
	if err != nil {
		return nil, err
	}
	repo, err := repository.Open(ctx, source)
	if err != nil {
		return nil, err
	}
	return repo, nil
}

func openEnvironment(ctx context.Context, request mcp.CallToolRequest) (*repository.Repository, *environment.Environment, error) {
	repo, err := openRepository(ctx, request)
	if err != nil {
		return nil, nil, err
	}
	envID, err := request.RequireString("environment_id")
	if err != nil {
		return nil, nil, err
	}
	dag, ok := ctx.Value(daggerClientKey{}).(*dagger.Client)
	if !ok {
		return nil, nil, fmt.Errorf("dagger client not found in context")
	}
	env, err := repo.Get(ctx, dag, envID)
	if err != nil {
		return nil, nil, err
	}
	return repo, env, nil
}

type Tool struct {
	Definition mcp.Tool
	Handler    server.ToolHandlerFunc
}

func RunStdioServer(ctx context.Context, dag *dagger.Client) error {
	// Initialize structured logging
	InitializeStructuredLogging("Container Use MCP Server", "1.0.0")
	logger := GetStructuredLogger()

	// Initialize audit logging for enterprise compliance
	InitializeAuditLogging("Container Use MCP Server", "1.0.0", "production")

	// Initialize secure audit storage for encrypted log storage
	if err := IntegrateSecureAuditStorage(); err != nil {
		logger.LogError(ctx, "secure_audit_storage_init", err, map[string]interface{}{
			"component": "secure_audit_storage",
		})
		return fmt.Errorf("failed to initialize secure audit storage: %w", err)
	}

	// Create request context
	ctx = CreateRequestContext(ctx)

	s := server.NewMCPServer(
		"Dagger",
		"1.0.0",
		server.WithInstructions(rules.AgentRules),
	)

	for _, t := range tools {
		s.AddTool(t.Definition, wrapToolWithClient(t, dag).Handler)
	}

	// Log server startup
	logger.LogSystemEvent(ctx, "server_startup", map[string]interface{}{
		"server_name":    "Container Use MCP Server",
		"server_version": "1.0.0",
		"tool_count":     len(tools),
		"transport":      "stdio",
	})

	stdioSrv := server.NewStdioServer(s)
	stdioSrv.SetErrorLogger(log.Default()) // this should re-use our `slog` handler

	return stdioSrv.Listen(ctx, os.Stdin, os.Stdout)
}

var tools = []*Tool{}

func registerTool(tool ...*Tool) {
	for _, t := range tool {
		tools = append(tools, wrapTool(t))
	}
}

func wrapTool(tool *Tool) *Tool {
	return &Tool{
		Definition: tool.Definition,
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Create request context with ID
			ctx = CreateRequestContext(ctx)

			// Get structured logger
			logger := GetStructuredLogger()

			// Log tool invocation start
			startTime := time.Now()
			logger.LogToolInvocation(ctx, tool.Definition.Name, request, startTime)

			// EDGE CASE HANDLING START

			// 1. Input validation
			if err := validateToolRequest(request); err != nil {
				logger.LogError(ctx, "input_validation", err, map[string]interface{}{
					"tool_name": tool.Definition.Name,
				})
				return mcp.NewToolResultErrorFromErr("input validation failed", err), nil
			}

			// 2. Setup timeout context
			timeoutCtx, cancel := context.WithTimeout(ctx, edgeCaseConfig.DefaultTimeout)
			defer cancel()

			// 3. Setup resource monitoring
			stopMonitoring, err := monitorResourceUsage(timeoutCtx, tool.Definition.Name)
			if err != nil {
				logger.LogError(ctx, "resource_monitoring_setup", err, map[string]interface{}{
					"tool_name": tool.Definition.Name,
				})
			} else {
				defer stopMonitoring()
			}

			// 4. Setup panic recovery
			var result *mcp.CallToolResult
			var execErr error
			var panicErr error

			func() {
				if edgeCaseConfig.EnablePanicRecovery {
					defer func() {
						if r := recover(); r != nil {
							panicErr = fmt.Errorf("tool execution panicked: %v", r)

							// Log panic with stack trace
							stackBuf := make([]byte, 4096)
							stackLen := runtime.Stack(stackBuf, false)
							stackTrace := string(stackBuf[:stackLen])

							logger.LogError(timeoutCtx, "tool_panic", panicErr, map[string]interface{}{
								"tool_name":   tool.Definition.Name,
								"stack_trace": stackTrace,
								"panic_value": r,
							})
						}
					}()
				}

				// Execute the tool with timeout context
				result, execErr = tool.Handler(timeoutCtx, request)
			}()

			// 5. Handle results and errors
			var finalErr error
			var finalResult *mcp.CallToolResult

			if panicErr != nil {
				finalErr = nil // Don't return panic as error, return as tool result
				finalResult = mcp.NewToolResultErrorFromErr("tool execution failed due to internal error", panicErr)
			} else if execErr != nil {
				finalErr = execErr
				finalResult = result
			} else if timeoutCtx.Err() == context.DeadlineExceeded {
				timeoutErr := fmt.Errorf("tool execution timed out after %v", edgeCaseConfig.DefaultTimeout)
				logger.LogError(ctx, "tool_timeout", timeoutErr, map[string]interface{}{
					"tool_name": tool.Definition.Name,
					"timeout":   edgeCaseConfig.DefaultTimeout,
				})
				finalErr = nil // Don't return timeout as error, return as tool result
				finalResult = mcp.NewToolResultErrorFromErr("tool execution timed out", timeoutErr)
			} else {
				finalErr = execErr
				finalResult = result
			}

			// EDGE CASE HANDLING END

			// Calculate duration
			duration := time.Since(startTime)

			// Log tool completion
			success := finalErr == nil && (finalResult == nil || !finalResult.IsError)
			logger.LogToolCompletion(ctx, tool.Definition.Name, success, duration, finalResult, finalErr)

			// Log edge case metrics
			if panicErr != nil || timeoutCtx.Err() == context.DeadlineExceeded {
				logger.LogSystemEvent(ctx, "edge_case_handled", map[string]interface{}{
					"tool_name":      tool.Definition.Name,
					"had_panic":      panicErr != nil,
					"had_timeout":    timeoutCtx.Err() == context.DeadlineExceeded,
					"execution_time": duration,
				})
			}

			return finalResult, finalErr
		},
	}
}

// keeping this modular for now. we could move tool registration to RunStdioServer and collapse the 2 wrapTool functions.
func wrapToolWithClient(tool *Tool, dag *dagger.Client) *Tool {
	return &Tool{
		Definition: tool.Definition,
		Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			ctx = context.WithValue(ctx, daggerClientKey{}, dag)
			return tool.Handler(ctx, request)
		},
	}
}

func init() {
	registerTool(
		EnvironmentOpenTool,
		EnvironmentCreateTool,
		EnvironmentUpdateTool,

		EnvironmentRunCmdTool,

		EnvironmentFileReadTool,
		EnvironmentFileListTool,
		EnvironmentFileWriteTool,
		EnvironmentFileDeleteTool,

		EnvironmentAddServiceTool,

		EnvironmentCheckpointTool,
	)
}

type EnvironmentResponse struct {
	ID              string                 `json:"id"`
	Title           string                 `json:"title"`
	BaseImage       string                 `json:"base_image"`
	SetupCommands   []string               `json:"setup_commands"`
	Instructions    string                 `json:"instructions"`
	Workdir         string                 `json:"workdir"`
	RemoteRef       string                 `json:"remote_ref"`
	CheckoutCommand string                 `json:"checkout_command_to_share_with_user"`
	LogCommand      string                 `json:"log_command_to_share_with_user"`
	DiffCommand     string                 `json:"diff_command_to_share_with_user"`
	Services        []*environment.Service `json:"services,omitempty"`
}

func environmentResponseFromEnvInfo(envInfo *environment.EnvironmentInfo) *EnvironmentResponse {
	return &EnvironmentResponse{
		ID:              envInfo.ID,
		Title:           envInfo.State.Title,
		Instructions:    envInfo.Config.Instructions,
		BaseImage:       envInfo.Config.BaseImage,
		SetupCommands:   envInfo.Config.SetupCommands,
		Workdir:         envInfo.Config.Workdir,
		RemoteRef:       fmt.Sprintf("container-use/%s", envInfo.ID),
		CheckoutCommand: fmt.Sprintf("cu checkout %s", envInfo.ID),
		LogCommand:      fmt.Sprintf("cu log %s", envInfo.ID),
		DiffCommand:     fmt.Sprintf("cu diff %s", envInfo.ID),
		Services:        nil, // EnvironmentInfo doesn't have "active" services, specifically useful for EndpointMappings
	}
}

func environmentResponseFromEnv(env *environment.Environment) *EnvironmentResponse {
	resp := environmentResponseFromEnvInfo(env.EnvironmentInfo)
	resp.Services = env.Services
	return resp
}

func marshalEnvironment(env *environment.Environment) (string, error) {
	out, err := json.Marshal(environmentResponseFromEnv(env))
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}
	return string(out), nil
}

func marshalEnvironmentInfo(envInfo *environment.EnvironmentInfo) (string, error) {
	out, err := json.Marshal(environmentResponseFromEnvInfo(envInfo))
	if err != nil {
		return "", fmt.Errorf("failed to marshal response: %w", err)
	}
	return string(out), nil
}

func EnvironmentToCallResult(env *environment.Environment) (*mcp.CallToolResult, error) {
	out, err := marshalEnvironment(env)
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(out), nil
}

func EnvironmentInfoToCallResult(envInfo *environment.EnvironmentInfo) (*mcp.CallToolResult, error) {
	out, err := marshalEnvironmentInfo(envInfo)
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(out), nil
}

var EnvironmentOpenTool = &Tool{
	Definition: mcp.NewTool("environment_open",
		mcp.WithDescription("Opens an existing environment. Return format is same as environment_create."),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this environment is being opened."),
		),
		mcp.WithString("environment_source",
			mcp.Description("Path to the source git repository for the environment. Prefer absolute paths from available context, but if you don't have one, you can try '.'"),
			mcp.Required(),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment to open."),
			mcp.Required(),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		_, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}
		return EnvironmentToCallResult(env)
	},
}

var EnvironmentCreateTool = &Tool{
	Definition: mcp.NewTool("environment_create",
		mcp.WithDescription(`Creates a new development environment.
The environment is the result of a the setups commands on top of the base image.
Read carefully the instructions to understand the environment.
DO NOT manually install toolchains inside the environment, instead explicitly call environment_update`,
		),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this environment is being created."),
		),
		mcp.WithString("title",
			mcp.Description("Short description of the work that is happening in this environment. Keep this title updated using `environment_update`."),
			mcp.Required(),
		),
		mcp.WithString("environment_source",
			mcp.Description("Absolute path to the source git repository for the environment."),
			mcp.Required(),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repo, err := openRepository(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the repository", err), nil
		}
		title, err := request.RequireString("title")
		if err != nil {
			return nil, err
		}

		dag, ok := ctx.Value(daggerClientKey{}).(*dagger.Client)
		if !ok {
			return mcp.NewToolResultErrorFromErr("dagger client not found in context", nil), nil
		}

		env, err := repo.Create(ctx, dag, title, request.GetString("explanation", ""))
		if err != nil {
			return mcp.NewToolResultErrorFromErr("failed to create environment", err), nil
		}

		out, err := marshalEnvironment(env)
		if err != nil {
			return nil, err
		}

		dirty, status, err := repo.IsDirty(ctx)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to check if environment is dirty", err), nil
		}

		if !dirty {
			return mcp.NewToolResultText(out), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf(`%s

CRITICAL: You MUST inform the user that the repository %s has uncommitted changes that are NOT included in this environment. The environment was created from the last committed state only.

Uncommitted changes detected:
%s

You MUST tell the user: To include these changes in the environment, they need to commit them first using git commands outside the environment.`, out, request.GetString("environment_source", ""), status)), nil
	},
}

var EnvironmentUpdateTool = &Tool{
	Definition: mcp.NewTool("environment_update",
		mcp.WithDescription("Updates an environment with new instructions and toolchains."+
			"If the environment is missing any tools or instructions, you MUST call this function to update the environment."+
			"You MUST update the environment with any useful information or tools. You will be resumed with no other context than the information provided here"),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this environment is being updated."),
		),
		mcp.WithString("environment_source",
			mcp.Description("Absolute path to the source git repository for the environment."),
			mcp.Required(),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment to update."),
			mcp.Required(),
		),
		mcp.WithString("instructions",
			mcp.Description("The instructions for the environment. This should contain any information that might be useful to operate in the environment, such as what tools are available, what commands to use to build/test/etc"),
			mcp.Required(),
		),
		mcp.WithString("title",
			mcp.Description("Short description of the work that is happening in this environment."),
			mcp.Required(),
		),
		mcp.WithString("base_image",
			mcp.Description("Change the base image for the environment."),
			mcp.Required(),
		),
		mcp.WithArray("setup_commands",
			mcp.Description("Commands that will be executed on top of the base image to set up the environment. Similar to `RUN` instructions in Dockerfiles."),
			mcp.Required(),
			mcp.Items(map[string]any{"type": "string"}),
		),
		mcp.WithArray("envs",
			mcp.Description("The environment variables to set (e.g. `[\"FOO=bar\", \"BAZ=qux\"]`)."),
			mcp.Required(),
			mcp.Items(map[string]any{"type": "string"}),
		),
		mcp.WithArray("secrets",
			mcp.Description(`Secret references in the format of "SECRET_NAME=schema://value

Secrets will be available in the environment as environment variables ($SECRET_NAME).

Supported schemas are:
- file://PATH: local file path
- env://NAME: environment variable
- op://<vault-name>/<item-name>/[section-name/]<field-name>: 1Password secret
`),
			mcp.Required(),
			mcp.Items(map[string]any{"type": "string"}),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repo, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}

		config := env.Config.Copy()

		instructions, err := request.RequireString("instructions")
		if err != nil {
			return nil, err
		}
		config.Instructions = instructions

		baseImage, err := request.RequireString("base_image")
		if err != nil {
			return nil, err
		}
		config.BaseImage = baseImage

		setupCommands, err := request.RequireStringSlice("setup_commands")
		if err != nil {
			return nil, err
		}
		config.SetupCommands = setupCommands

		envs, err := request.RequireStringSlice("envs")
		if err != nil {
			return nil, err
		}
		config.Env = envs

		secrets, err := request.RequireStringSlice("secrets")
		if err != nil {
			return nil, err
		}
		config.Secrets = secrets

		if title := request.GetString("title", ""); title != "" {
			env.State.Title = title
		}

		if err := env.UpdateConfig(ctx, request.GetString("explanation", ""), config); err != nil {
			return mcp.NewToolResultErrorFromErr("unable to update the environment", err), nil
		}

		if err := repo.Update(ctx, env, request.GetString("explanation", "")); err != nil {
			return mcp.NewToolResultErrorFromErr("unable to update the environment", err), nil
		}

		out, err := marshalEnvironment(env)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("failed to marshal environment", err), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Environment %s updated successfully. Environment has been restarted, all previous commands have been lost.\n%s", env.ID, out)), nil
	},
}

var EnvironmentListTool = &Tool{
	Definition: mcp.NewTool("environment_list",
		mcp.WithDescription("List available environments"),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this environment is being listed."),
		),
		mcp.WithString("environment_source",
			mcp.Description("The source directory of the environment."), //  This can be a local folder (e.g. file://) or a URL to a git repository (e.g. https://github.com/user/repo.git, git@github.com:user/repo.git)"),
			mcp.Required(),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repo, err := openRepository(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the repository", err), nil
		}
		envInfos, err := repo.List(ctx)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("invalid source", err), nil
		}

		// Convert EnvironmentInfo slice to EnvironmentResponse slice
		responses := make([]EnvironmentResponse, len(envInfos))
		for i, envInfo := range envInfos {
			responses[i] = *environmentResponseFromEnvInfo(envInfo)
		}

		out, err := json.Marshal(responses)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(string(out)), nil
	},
}

var EnvironmentRunCmdTool = &Tool{
	Definition: mcp.NewTool("environment_run_cmd",
		mcp.WithDescription("Run a terminal command inside a NEW container within the environment."),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this command is being run."),
		),
		mcp.WithString("environment_source",
			mcp.Description("Absolute path to the source git repository for the environment."),
			mcp.Required(),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment for this command. Must call `environment_create` first."),
			mcp.Required(),
		),
		mcp.WithString("command",
			mcp.Description("The terminal command to execute. If empty, the environment's default command is used."),
		),
		mcp.WithString("shell",
			mcp.Description("The shell that will be interpreting this command (default: sh)"),
		),
		mcp.WithBoolean("background",
			mcp.Description(`Run the command in the background
Must ALWAYS be set for long running command (e.g. http server).
Failure to do so will result in the tool being stuck, awaiting for the command to finish.`,
			),
		),
		mcp.WithBoolean("use_entrypoint",
			mcp.Description("Use the image entrypoint, if present, by prepending it to the args."),
		),
		mcp.WithArray("ports",
			mcp.Description("Ports to expose. Only works with background environments. For each port, returns the environment_internal (for use inside environments) and host_external (for use by the user) addresses."),
			mcp.Items(map[string]any{"type": "number"}),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repo, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}

		command := request.GetString("command", "")
		shell := request.GetString("shell", "sh")

		updateRepo := func() (*mcp.CallToolResult, error) {
			if err := repo.Update(ctx, env, request.GetString("explanation", "")); err != nil {
				return mcp.NewToolResultErrorFromErr("failed to update repository", err), err
			}
			return nil, nil
		}

		background := request.GetBool("background", false)
		if background {
			ports := []int{}
			if portList, ok := request.GetArguments()["ports"].([]any); ok {
				for _, port := range portList {
					ports = append(ports, int(port.(float64)))
				}
			}
			endpoints, runErr := env.RunBackground(ctx, command, shell, ports, request.GetBool("use_entrypoint", false))
			// We want to update the repository even if the command failed.
			if resp, err := updateRepo(); err != nil {
				return resp, nil
			}
			if runErr != nil {
				return mcp.NewToolResultErrorFromErr("failed to run command", runErr), nil
			}

			out, err := json.Marshal(endpoints)
			if err != nil {
				return nil, err
			}

			return mcp.NewToolResultText(fmt.Sprintf(`Command started in the background in NEW container. Endpoints are %s

To access from the user's machine: use host_external. To access from other commands in this environment: use environment_internal.

Any changes to the container workdir (%s) WILL NOT be committed to container-use/%s

Background commands are unaffected by filesystem and any other kind of changes. You need to start a new command for changes to take effect.`,
				string(out), env.Config.Workdir, env.ID)), nil
		}

		stdout, runErr := env.Run(ctx, command, shell, request.GetBool("use_entrypoint", false))
		// We want to update the repository even if the command failed.
		if resp, err := updateRepo(); err != nil {
			return resp, nil
		}
		if runErr != nil {
			return mcp.NewToolResultErrorFromErr("failed to run command", runErr), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("%s\n\nAny changes to the container workdir (%s) have been committed and pushed to container-use/ remote", stdout, env.Config.Workdir)), nil
	},
}

var EnvironmentFileReadTool = &Tool{
	Definition: mcp.NewTool("environment_file_read",
		mcp.WithDescription("Read the contents of a file, specifying a line range or the entire file."),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this file is being read."),
		),
		mcp.WithString("environment_source",
			mcp.Description("Absolute path to the source git repository for the environment."),
			mcp.Required(),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment for this command. Must call `environment_create` first."),
			mcp.Required(),
		),
		mcp.WithString("target_file",
			mcp.Description("Path of the file to read, absolute or relative to the workdir"),
			mcp.Required(),
		),
		mcp.WithBoolean("should_read_entire_file",
			mcp.Description("Whether to read the entire file. Defaults to false."),
		),
		mcp.WithNumber("start_line_one_indexed",
			mcp.Description("The one-indexed line number to start reading from (inclusive)."),
		),
		mcp.WithNumber("end_line_one_indexed_inclusive",
			mcp.Description("The one-indexed line number to end reading at (inclusive)."),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		_, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}

		targetFile, err := request.RequireString("target_file")
		if err != nil {
			return nil, err
		}
		shouldReadEntireFile := request.GetBool("should_read_entire_file", false)
		startLineOneIndexed := request.GetInt("start_line_one_indexed", 0)
		endLineOneIndexedInclusive := request.GetInt("end_line_one_indexed_inclusive", 0)

		fileContents, err := env.FileRead(ctx, targetFile, shouldReadEntireFile, startLineOneIndexed, endLineOneIndexedInclusive)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("failed to read file", err), nil
		}

		return mcp.NewToolResultText(fileContents), nil
	},
}

var EnvironmentFileListTool = &Tool{
	Definition: mcp.NewTool("environment_file_list",
		mcp.WithDescription("List the contents of a directory"),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this directory is being listed."),
		),
		mcp.WithString("environment_source",
			mcp.Description("Absolute path to the source git repository for the environment."),
			mcp.Required(),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment for this command. Must call `environment_create` first."),
			mcp.Required(),
		),
		mcp.WithString("path",
			mcp.Description("Path of the directory to list contents of, absolute or relative to the workdir"),
			mcp.Required(),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		_, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}

		path, err := request.RequireString("path")
		if err != nil {
			return nil, err
		}

		out, err := env.FileList(ctx, path)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("failed to list directory", err), nil
		}

		return mcp.NewToolResultText(out), nil
	},
}

var EnvironmentFileWriteTool = &Tool{
	Definition: mcp.NewTool("environment_file_write",
		mcp.WithDescription("Write the contents of a file."),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this file is being written."),
		),
		mcp.WithString("environment_source",
			mcp.Description("Absolute path to the source git repository for the environment."),
			mcp.Required(),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment for this command. Must call `environment_create` first."),
			mcp.Required(),
		),
		mcp.WithString("target_file",
			mcp.Description("Path of the file to write, absolute or relative to the workdir."),
			mcp.Required(),
		),
		mcp.WithString("contents",
			mcp.Description("Full text content of the file you want to write."),
			mcp.Required(),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repo, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}

		targetFile, err := request.RequireString("target_file")
		if err != nil {
			return nil, err
		}
		contents, err := request.RequireString("contents")
		if err != nil {
			return nil, err
		}

		if err := env.FileWrite(ctx, request.GetString("explanation", ""), targetFile, contents); err != nil {
			return mcp.NewToolResultErrorFromErr("failed to write file", err), nil
		}

		if err := repo.Update(ctx, env, request.GetString("explanation", "")); err != nil {
			return mcp.NewToolResultErrorFromErr("unable to update the environment", err), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("file %s written successfully and committed to container-use/ remote", targetFile)), nil
	},
}

var EnvironmentFileDeleteTool = &Tool{
	Definition: mcp.NewTool("environment_file_delete",
		mcp.WithDescription("Deletes a file at the specified path."),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this file is being deleted."),
		),
		mcp.WithString("environment_source",
			mcp.Description("Absolute path to the source git repository for the environment."),
			mcp.Required(),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment for this command. Must call `environment_create` first."),
			mcp.Required(),
		),
		mcp.WithString("target_file",
			mcp.Description("Path of the file to delete, absolute or relative to the workdir."),
			mcp.Required(),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repo, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}

		targetFile, err := request.RequireString("target_file")
		if err != nil {
			return nil, err
		}

		if err := env.FileDelete(ctx, request.GetString("explanation", ""), targetFile); err != nil {
			return mcp.NewToolResultErrorFromErr("failed to delete file", err), nil
		}

		if err := repo.Update(ctx, env, request.GetString("explanation", "")); err != nil {
			return mcp.NewToolResultErrorFromErr("failed to update env", err), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("file %s deleted successfully and committed to container-use/ remote", targetFile)), nil
	},
}

var EnvironmentCheckpointTool = &Tool{
	Definition: mcp.NewTool("environment_checkpoint",
		mcp.WithDescription("Checkpoints an environment in its current state as a container."),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this checkpoint is being created."),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment for this command. Must call `environment_create` first."),
			mcp.Required(),
		),
		mcp.WithString("destination",
			mcp.Description("Container image destination to checkpoint to (e.g. registry.com/user/image:tag"),
			mcp.Required(),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		_, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}
		destination, err := request.RequireString("destination")
		if err != nil {
			return nil, err
		}

		endpoint, err := env.Checkpoint(ctx, destination)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("failed to checkpoint", err), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Checkpoint pushed to %q. You MUST use the full content addressed (@sha256:...) reference in `docker` commands. The entrypoint is set to `sh`, keep that in mind when giving commands to the container.", endpoint)), nil
	},
}

var EnvironmentAddServiceTool = &Tool{
	Definition: mcp.NewTool("environment_add_service",
		mcp.WithDescription("Add a service to the environment (e.g. database, cache, etc.)"),
		mcp.WithString("explanation",
			mcp.Description("One sentence explanation for why this service is being added."),
		),
		mcp.WithString("environment_source",
			mcp.Description("Absolute path to the source git repository for the environment."),
			mcp.Required(),
		),
		mcp.WithString("environment_id",
			mcp.Description("The ID of the environment for this command. Must call `environment_create` first."),
			mcp.Required(),
		),
		mcp.WithString("name",
			mcp.Description("The name of the service to start."),
			mcp.Required(),
		),
		mcp.WithString("image",
			mcp.Description("The image of the service to start."),
			mcp.Required(),
		),
		mcp.WithString("command",
			mcp.Description("The command to start the service. If not provided the image default command will be used."),
		),
		mcp.WithArray("ports",
			mcp.Description("Ports to expose. For each port, returns the container_internal (for use by environments) and host_external (for use by the user) address."),
			mcp.Items(map[string]any{"type": "number"}),
		),
		mcp.WithArray("envs",
			mcp.Description("The environment variables to set (e.g. `[\"FOO=bar\", \"BAZ=qux\"]`)."),
			mcp.Items(map[string]any{"type": "string"}),
		),
		mcp.WithArray("secrets",
			mcp.Description(`Secret references in the format of "SECRET_NAME=schema://value

Secrets will be available in the environment as environment variables ($SECRET_NAME).

Supported schemas are:
- file://PATH: local file path
- env://NAME: environment variable
- op://<vault-name>/<item-name>/[section-name/]<field-name>: 1Password secret
`),
			mcp.Items(map[string]any{"type": "string"}),
		),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repo, env, err := openEnvironment(ctx, request)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("unable to open the environment", err), nil
		}
		serviceName, err := request.RequireString("name")
		if err != nil {
			return nil, err
		}
		image, err := request.RequireString("image")
		if err != nil {
			return nil, err
		}
		command := request.GetString("command", "")
		ports := []int{}
		if portList, ok := request.GetArguments()["ports"].([]any); ok {
			for _, port := range portList {
				ports = append(ports, int(port.(float64)))
			}
		}

		envs := request.GetStringSlice("envs", []string{})
		secrets := request.GetStringSlice("secrets", []string{})

		service, err := env.AddService(ctx, request.GetString("explanation", ""), &environment.ServiceConfig{
			Name:         serviceName,
			Image:        image,
			Command:      command,
			ExposedPorts: ports,
			Env:          envs,
			Secrets:      secrets,
		})
		if err != nil {
			return mcp.NewToolResultErrorFromErr("failed to add service", err), nil
		}

		if err := repo.Update(ctx, env, request.GetString("explanation", "")); err != nil {
			return mcp.NewToolResultErrorFromErr("failed to update env", err), nil
		}

		output, err := json.Marshal(service)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("failed to marshal service", err), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("Service added and started successfully: %s", string(output))), nil
	},
}
