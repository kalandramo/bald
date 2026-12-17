package cobramcp

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"

	baldlog "github.com/kalandramo/bald/log"
	mcptransport "github.com/kalandramo/bald/transport/mcp"
	"github.com/spf13/cobra"
)

// MCPOptions holds configuration for the MCP (Model Context Protocol) server.
// It is used with NewMCPServer to control how the server advertises itself and
// which network address it listens on.
type MCPOptions struct {
	// OutputLimitBytes caps captured stdout and stderr independently. Zero uses the 1 MiB default.
	OutputLimitBytes int64 `json:"outputLimitBytes,omitempty" mapstructure:"outputLimitBytes"`
	// Enabled controls whether the MCP server is started.
	// When false, Start returns immediately without binding any port.
	Enabled bool `json:"enabled" mapstructure:"enabled"`

	// Addr is the listen address for the MCP server (e.g. ":8090").
	// Required when Enabled is true.
	Addr string `json:"addr" mapstructure:"addr"`

	// Name is the MCP server name advertised to clients.
	Name string `json:"name" mapstructure:"name"`

	// Version is the MCP server version advertised to clients.
	Version string `json:"version" mapstructure:"version"`

	// AuthMiddleware 是 HTTP 认证中间件（作用于 Streamable HTTP 形态）。
	// 认证失败时应返回 401/403 并中断请求。nil 时不启用认证。
	// 函数类型无法序列化，故不参与配置绑定（json:"-"）。
	// 若同时配置 OAuthProtectedResource，中间件必须放行其 well-known 路径。
	AuthMiddleware func(http.Handler) http.Handler `json:"-" mapstructure:"-"`

	// AuthToken 是内置的静态 Bearer token 校验（常数时间比较）。
	// 非空时自动构造校验 Authorization: Bearer <token> 的中间件。
	AuthToken string `json:"authToken" mapstructure:"authToken"`

	// OAuthProtectedResource 配置 RFC 9728 OAuth 资源元数据端点（HTTP 形态）。
	// nil 时不暴露该端点；配置后其 well-known 路径始终免认证。
	OAuthProtectedResource *mcpserver.ProtectedResourceMetadataConfig `json:"oauthProtectedResource" mapstructure:"oauthProtectedResource"`
}

// MCPServer exposes a Cobra command tree as MCP tools.
//
// 协议实现、监听与生命周期都复用 bald/transport/mcp 的服务端（本结构只回答
// "工具从哪来"）；因此 MCPServer 同时满足 bald 的 transport.Server 契约
// （Start 阻塞至 ctx 取消、Stop 优雅停机、Endpoint 返回真实监听地址），
// 可直接交给 appkit 装配，无需自行处理进程信号。
//
// Each tool invocation calls cmdFactory to produce a fresh *cobra.Command tree,
// which means every call gets its own Options structs, flag values, ctx fields,
// and closure-captured variables. No shared mutable state exists between
// concurrent or sequential tool calls, so no mutex or reset logic is required.
//
// Example:
//
//	biz := newBotSreBiz(client, clientset, ...)
//
//	factory := func() *cobra.Command {
//	    root := &cobra.Command{Use: "myapp"}
//	    root.AddCommand(sre.NewOpenCmd(biz, ioStreams))
//	    return root
//	}
//
//	srv, err := cobramcp.NewMCPServer(cobramcp.MCPOptions{
//	    Enabled: true,
//	    Addr:    ":8090",
//	    Name:    "myapp",
//	    Version: "1.0.0",
//	}, factory)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	if err := srv.Start(ctx); err != nil {
//	    log.Fatal(err)
//	}
type MCPServer struct {
	opts MCPOptions

	// transport 是底层 bald/transport/mcp 服务端，承担协议与生命周期。
	transport *mcptransport.Server

	// cmdFactory is called once per tool invocation to produce a fresh
	// *cobra.Command tree. This eliminates all shared-state hazards:
	// each call gets new Options structs, flag values, ctx, RunE/Run
	// function pointers, and all other closure-captured variables.
	cmdFactory func() *cobra.Command
	tools      []*mcp.Tool
	// selectors holds the set of selector rules used during tool registration.
	// Defaults to a single catch-all Selector{} when none are configured.
	selectors []Selector
	// toolMetas maps tool name → per-tool metadata (flag names + arg specs)
	// computed at registration time. Used during in-process execution to split
	// the flat MCP input back into flags and positional arguments.
	toolMetas map[string]toolMeta
	// toolPaths maps tool name → the cobra sub-command path segments to pass
	// to the fresh root command produced by cmdFactory. Stored at registration
	// time so runInProcess never needs to reverse-engineer the path from the
	// tool name, which breaks when the root command name contains characters
	// that are illegal in MCP tool names (e.g. "/").
	toolPaths map[string][]string
}

// ServerOption is a functional option for configuring the MCPServer.
type ServerOption func(*MCPServer)

// WithSelectors sets the selector rules used during tool registration.
// If provided, it overrides the default catch-all Selector{}.
func WithSelectors(selectors ...Selector) ServerOption {
	return func(s *MCPServer) {
		if len(selectors) > 0 {
			s.selectors = selectors
		}
	}
}

// NewMCPServer constructs an MCPServer that exposes Cobra commands as MCP tools.
//
// cmdFactory is called once immediately to obtain a reference command tree for
// tool schema registration (a read-only traversal). It is then called once per
// tool invocation at runtime to produce a fresh *cobra.Command tree, ensuring
// that every call gets its own Options structs, flag values, ctx fields, and
// closure-captured variables with no shared mutable state between calls.
//
// cmdFactory must not be nil and must return a non-nil *cobra.Command each time
// it is called; NewMCPServer returns an error if either condition is violated.
//
// opts.Enabled must be true for Start to actually bind a port; if false, Start
// is a no-op, which lets callers gate the MCP server behind a feature flag.
func NewMCPServer(opts MCPOptions, cmdFactory func() *cobra.Command, serverOpts ...ServerOption) (*MCPServer, error) {
	if cmdFactory == nil {
		return nil, fmt.Errorf("cobramcp.NewMCPServer: cmdFactory must not be nil")
	}

	// Call the factory once to obtain a reference tree for schema registration.
	// This is a read-only traversal; the resulting tree is never executed.
	schemaCmd := cmdFactory()
	if schemaCmd == nil {
		return nil, fmt.Errorf("cobramcp.NewMCPServer: cmdFactory returned nil")
	}

	// Resolve server name: prefer opts.Name, fall back to root command name.
	name := opts.Name
	if name == "" {
		name = schemaCmd.Name()
	}

	transportOpts := []mcptransport.ServerOption{
		mcptransport.WithServerName(name),
		mcptransport.WithServerVersion(opts.Version),
		// MCP 最新标准传输：Streamable HTTP（HTTP+SSE 自 2025-06-18 规范起已移除）。
		mcptransport.WithMCPServeType(mcptransport.ServerTypeHTTP),
		mcptransport.WithMCPServeAddress(opts.Addr),
	}

	// 认证：与 Config 路径一致（AuthMiddleware 外层 + AuthToken 内层），
	// well-known 元数据路径免认证。
	publicPaths := []string(nil)
	if opts.OAuthProtectedResource != nil {
		publicPaths = append(publicPaths,
			mcpserver.ProtectedResourceMetadataPath(opts.OAuthProtectedResource.Resource))
	}
	if mw := buildAuthMiddleware(opts.AuthMiddleware, opts.AuthToken, publicPaths...); mw != nil {
		transportOpts = append(transportOpts, mcptransport.WithMiddleware(mw))
	}
	if opts.OAuthProtectedResource != nil {
		transportOpts = append(transportOpts,
			mcptransport.WithProtectedResourceMetadata(*opts.OAuthProtectedResource))
	}

	srv := &MCPServer{
		opts:       opts,
		transport:  mcptransport.NewServer(transportOpts...),
		cmdFactory: cmdFactory,
		selectors:  []Selector{{}}, // default catch-all selector
		toolMetas:  make(map[string]toolMeta),
		toolPaths:  make(map[string][]string),
	}

	for _, opt := range serverOpts {
		opt(srv)
	}

	// Register all commands from the reference tree as MCP tools.
	// Only schema metadata (tool names, descriptions, flag specs) is read here;
	// the reference tree is never executed.
	if err := srv.registerToolsRecursive(schemaCmd); err != nil {
		return nil, err
	}

	// 自描述载体：把刚注册的工具元数据以单个 Resource 暴露，
	// 支持 Resources 的客户端一次拉全，不必逐轮 tools/list。清单从 s.tools
	// （即上面注册用的同一份切片）派生，不二次构造。
	if err := registerManifestResource(srv.transport.RegisterResource, srv.tools); err != nil {
		return nil, err //cov:excl toolManifest 编码恒成功（manifest.go:59 同判），RegisterResource 仅 mcpServer 为 nil 报错而构造期恒非 nil
	}
	if err := registerManifestSearchTemplate(srv.transport.RegisterResourceTemplate, srv.tools, srv.toolMetas); err != nil {
		return nil, err
	}

	return srv, nil
}

// Tools returns the list of MCP tools registered on this server.
// The slice is ordered leaf-first (depth-first traversal order).
// It can be used for introspection, testing, or generating tool manifests.
func (s *MCPServer) Tools() []*mcp.Tool {
	return s.tools
}

// Transport returns the underlying bald/transport/mcp server, which can be used
// to register tools that do not come from a Cobra command tree or to inspect
// runtime state.
func (s *MCPServer) Transport() *mcptransport.Server {
	return s.transport
}

// Start begins serving the MCP server over Streamable HTTP on opts.Addr and
// blocks until the context is cancelled, matching the bald transport.Server
// contract.
//
// 进程信号（SIGINT/SIGTERM）与优雅停机由宿主负责（appkit 会在 ctx 取消后调用
// Stop），本包不再自行捕获信号。
//
// If opts.Enabled is false, Start returns nil immediately.
func (s *MCPServer) Start(ctx context.Context) error {
	if !s.opts.Enabled {
		baldlog.Info(ctx, "MCP server is disabled, skipping start")
		return nil
	}

	if s.opts.Addr == "" {
		return fmt.Errorf("MCPOptions.Addr must not be empty when Enabled is true")
	}

	if err := s.transport.Start(ctx); err != nil {
		return err
	}

	baldlog.Info(ctx, "MCP server started", "name", s.opts.Name, "endpoint", s.transport.Endpoint())

	<-ctx.Done()

	return nil
}

// Stop gracefully shuts the MCP server down. The ctx carries the shutdown
// deadline, consistent with the bald transport.Server contract.
func (s *MCPServer) Stop(ctx context.Context) error {
	return s.transport.Stop(ctx)
}

// Endpoint returns the address the MCP server actually listens on. It is
// resolved after Start (a ":0" port becomes the port assigned by the OS), and
// is empty before Start.
func (s *MCPServer) Endpoint() string {
	return s.transport.Endpoint()
}

// registerToolsRecursive walks the command tree rooted at cmd and registers
// every eligible command as an MCP tool on the underlying transport server.
// It returns an error if any command cannot be represented as an MCP tool.
func (s *MCPServer) registerToolsRecursive(cmd *cobra.Command) error {
	// Traversal shape (leaf-first recursion, filters, selector order) is shared
	// with the Config engine via walkToolCmds (see toolwalk.go).
	return walkToolCmds(cmd, s.cmdFilter, s.selectors, func(cmd *cobra.Command, sel Selector, i int) (bool, error) {
		// Build the cobra sub-command path for this command: the full CommandPath()
		// minus the root command name. Stored in toolPaths so that runInProcess can
		// pass the exact segments to the fresh root command without having to
		// reverse-engineer them from the tool name (which would break when the root
		// command name contains characters illegal in MCP tool names, e.g. "/").
		cmdPath := cmdSubPath(cmd)

		// Use an empty tool name prefix so the tool name is derived purely from the
		// sub-command path. The root command name is intentionally excluded because
		// it may contain characters that are illegal in MCP tool names (e.g. "/").
		toolNamePrefix := ""

		// Create the MCP tool definition (flat schema, name, description) and
		// the per-tool metadata (flag names + arg specs).
		tool, meta, err := sel.createToolFromCmd(cmd, toolNamePrefix)
		if err != nil {
			return false, err
		}
		meta.outputLimitBytes = s.opts.OutputLimitBytes

		// Store the metadata keyed by tool name for use at call time.
		s.toolMetas[tool.Name] = meta

		// Store the cobra command path segments for this tool.
		s.toolPaths[tool.Name] = cmdPath

		// Capture meta in a closure for the tool handler.
		handler := s.makeInProcessHandler(sel, cmd)
		toolMeta := meta
		if err := s.transport.RegisterHandler(*tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			input := decodeToolInput(req, toolMeta)
			result, output, err := handler(ctx, req, input)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			if result != nil {
				return result, nil
			}
			return toolOutputToResult(output, toolMeta), nil
		}); err != nil {
			baldlog.Error(nil, "register in-process tool failed", "tool", tool.Name, "error", err) //cov:excl RegisterHandler 仅 mcpServer 为 nil 报错，构造期恒非 nil（config.go:223 同判）
			// Original semantics preserved: a failed handler registration lets a
			// later selector still claim this command.
			return false, nil
		}

		baldlog.Debug(nil, "registered in-process tool", "tool_name", tool.Name, "selector_index", i)

		s.tools = append(s.tools, tool)

		// Only the first matching selector is used.
		return true, nil
	})
}

// cmdFilter returns true when cmd should be excluded from tool registration.
//
// Commands are excluded when they are hidden, deprecated, lack a runnable
// function, or belong to the built-in help/completion groups.
func (s *MCPServer) cmdFilter(cmd *cobra.Command) bool {
	if cmdFilterBase(cmd) {
		return true
	}

	// Exclude built-in utility commands by exact path segment (not substring)
	// so that legitimate commands such as "helper" are not dropped.
	return hasPathSegment(cmd, "help", "completion")
}

// makeInProcessHandler returns a tool handler function that executes a freshly
// created command tree in-process rather than as a subprocess.
//
// The handler calls s.cmdFactory() on every invocation to obtain a new
// *cobra.Command tree. This guarantees that:
//   - All Options structs are freshly allocated (no flag bleed between calls).
//   - The cobra ctx field starts as nil so ExecuteContext propagates correctly.
//   - PersistentPreRunE mutations (e.g. --mock=success overwriting RunE/Run)
//     are confined to the single invocation's tree and never affect other calls.
//   - warningHandler and other closure-captured variables are brand new each time.
//
// Because no shared mutable state exists, no mutex and no reset logic is needed.
func (s *MCPServer) makeInProcessHandler(sel Selector, _ *cobra.Command) func(context.Context, mcp.CallToolRequest, ToolInput) (*mcp.CallToolResult, ToolOutput, error) {
	return func(ctx context.Context, req mcp.CallToolRequest, input ToolInput) (result *mcp.CallToolResult, output ToolOutput, err error) {
		// Recover from any panic inside the command.
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic during tool execution: %v", r)
			}
		}()

		// Apply optional middleware.
		if sel.Middleware != nil {
			executeFunc := func(ctx context.Context, req mcp.CallToolRequest, input ToolInput) (*mcp.CallToolResult, ToolOutput, error) {
				return s.runInProcess(ctx, req, input)
			}
			return sel.Middleware(ctx, req, input, executeFunc)
		}

		return s.runInProcess(ctx, req, input)
	}
}

// runInProcess executes a freshly created cobra command tree in-process.
//
// A new *cobra.Command tree is produced by calling s.cmdFactory() on every
// invocation. Because the tree is brand new, there is no shared mutable state
// to reset, no mutex to acquire, and no risk of flag values, ctx fields, RunE
// pointers, or Options struct fields leaking between concurrent or sequential
// tool calls. Concurrent calls are fully independent and execute in parallel.
func (s *MCPServer) runInProcess(ctx context.Context, req mcp.CallToolRequest, input ToolInput) (*mcp.CallToolResult, ToolOutput, error) {
	name := req.Params.Name
	baldlog.Info(ctx, "in-process MCP tool request", "tool", name)

	// Retrieve the pre-computed cobra sub-command path for this tool.
	// Fail closed on an unknown tool name: a missing path would otherwise
	// produce an empty arg list and silently execute the root command instead
	// of the requested sub-command.
	cmdPath, ok := s.toolPaths[name]
	if !ok {
		return nil, ToolOutput{}, fmt.Errorf("unknown tool %q: no registered command path", name)
	}
	meta := s.toolMetas[name]

	// Build CLI args from the stored command path and the flat tool input.
	args := buildInProcessArgsFromPath(cmdPath, input)
	baldlog.Debug(ctx, "in-process command args", "tool", name, "args", args)

	// Produce a fresh command tree for this invocation.
	// Every call to cmdFactory allocates new Options structs and closures,
	// eliminating all shared-state hazards.
	root := s.cmdFactory()

	stdout := &limitedBuffer{limit: outputLimitFor(meta)}
	stderr := &limitedBuffer{limit: outputLimitFor(meta)}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)

	// Detach the tool's execution context from the caller's cancellation
	// signal. The caller (e.g. an AI runner streaming loop) may cancel its
	// context as soon as it receives the tool result, which would abort any
	// in-flight I/O inside the command (e.g. a Lark API call) even though
	// the work itself has already succeeded. context.WithoutCancel preserves
	// all values (trace IDs, DynamicRuntime, span context, etc.) while
	// preventing the cancellation from propagating into the command's execution.
	execErr := root.ExecuteContext(context.WithoutCancel(ctx))

	exitCode := 0
	if execErr != nil {
		// cobra surfaces RunE errors here; treat them as exit code 1.
		baldlog.Warn(ctx, "in-process command returned error", "tool", name, "error", execErr)
		exitCode = 1
		// Write the error message to stderr so the MCP client can see it.
		if stderr.Len() == 0 {
			if _, writeErr := stderr.WriteString(execErr.Error()); writeErr != nil {
				baldlog.Warn(ctx, "failed to capture in-process command error", "tool", name, "error", writeErr)
			}
		}
	}

	return nil, ToolOutput{
		StdOut: stdout.String(), StdErr: stderr.String(), ExitCode: exitCode,
		StdOutTruncated: stdout.truncated, StdErrTruncated: stderr.truncated,
	}, nil
}

// cmdSubPath returns the cobra sub-command path segments for cmd, i.e. the
// full CommandPath() with the root command name stripped. For example, if the
// full path is "myapp sre open", the result is ["sre", "open"]. If cmd is the
// root command itself, the result is nil.
//
// The segments are computed at tool-registration time and stored in
// MCPServer.toolPaths so that runInProcess never needs to reverse-engineer
// the path from the tool name.
func cmdSubPath(cmd *cobra.Command) []string {
	path := cmd.CommandPath() // e.g. "myapp sre open"
	spaceIdx := strings.IndexByte(path, ' ')
	if spaceIdx == -1 {
		// Root command itself — no sub-path.
		return nil
	}
	rest := path[spaceIdx+1:] // "sre open"
	return strings.Split(rest, " ")
}

// buildInProcessArgsFromPath constructs the cobra argument slice from the
// pre-computed command sub-path and the flat tool input.
//
// cmdPath contains the cobra sub-command segments (root already stripped), e.g.
// ["sre", "open"]. Flags and positional arguments are appended after them by
// splitting the flat ToolInput using the FlagNames and ArgNames metadata.
func buildInProcessArgsFromPath(cmdPath []string, input ToolInput) []string {
	// Start with a copy of the command path segments.
	parts := make([]string, len(cmdPath))
	copy(parts, cmdPath)

	// Split the flat input into flag args and positional args, then append.
	flagMap, posArgs := splitFlatInput(input)
	parts = append(parts, buildFlagArgs(flagMap, input.JSONFlagNames)...)
	parts = append(parts, posArgs...)

	return parts
}
