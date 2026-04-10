# Module 2: Build Your First MCP Server — Go

> **Duration:** 90 minutes | **Type:** Hands-on Lab

## Learning Objectives

After completing this module, participants will be able to:

- Set up a Go MCP server project using the official `go-sdk`
- Implement Tools with struct-based I/O, Resources, and Prompts
- Configure VS Code to discover and connect to MCP servers
- Understand Go's unique advantages for MCP servers (binary size, startup, concurrency)

---

## 2.1 The Go MCP SDK

### The SDK at a Glance

The **Go MCP SDK** (`github.com/modelcontextprotocol/go-sdk`) is the official Go implementation for building MCP servers and clients. It is maintained in collaboration with Google and reflects Go's design philosophy — explicit, type-safe, and efficient.

Think of it this way:

| HTTP World | MCP World |
|---|---|
| net/http / Gin / Echo | **go-sdk (`mcp` package)** |
| Handler functions (`http.HandleFunc`) | Tool handlers (`mcp.AddTool`) |
| Request/Response model | JSON-RPC messages over stdio or HTTP |
| OpenAPI schema generation | **JSON Schema from struct tags at compile time** |

### Why the Go SDK?

Without the SDK, building an MCP server would mean manually parsing JSON-RPC messages, constructing JSON Schema for every parameter, managing the protocol lifecycle (initialize, ping, shutdown), and serializing responses. The SDK abstracts all of this:

```
Without the SDK:                        With the SDK:

┌──────────────────────────┐            ┌──────────────────────────┐
│  Parse JSON-RPC messages │            │  type Input struct {     │
│  Build JSON Schema       │            │      A int `json:"a"`    │
│  Handle lifecycle events │     →      │      B int `json:"b"`    │
│  Route to handlers       │            │  }                       │
│  Serialize responses     │            │  mcp.AddTool(server,     │
│  Error wrapping          │            │    toolDef, handler)     │
│  ...100s of lines...     │            │  server.Run(ctx,         │
└──────────────────────────┘            │    &mcp.StdioTransport{})│
                                        └──────────────────────────┘
```

### Key Features

- **Struct-based I/O** — Define input schemas using Go structs with `json` and `jsonschema` tags — the compiler catches type mismatches before you run
- **Automatic JSON Schema generation** — Struct tags are converted to JSON Schema at startup, no manual schema writing needed
- **Goroutine-based concurrency** — Natural parallel execution of multiple tool calls
- **Single static binary** — `go build` produces one executable with zero runtime dependencies
- **Tiny container images** — Deploy with `FROM scratch` for images as small as 10–20 MB
- **Fast startup** — Cold start under 100 ms, ideal for serverless and container environments
- **Cross-compilation** — Build for any OS/architecture from any machine (`GOOS=linux GOARCH=amd64`)

### Minimal Example

Here is a complete, working MCP server:

```go
package main

import (
    "context"
    "log"

    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type AddInput struct {
    A int `json:"a" jsonschema:"description=First number"`
    B int `json:"b" jsonschema:"description=Second number"`
}

func Add(_ context.Context, _ *mcp.CallToolRequest, input AddInput) (*mcp.CallToolResult, any, error) {
    sum := input.A + input.B
    return &mcp.CallToolResult{
        Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("%d", sum)}},
    }, nil, nil
}

func main() {
    server := mcp.NewServer(
        &mcp.Implementation{Name: "my-server", Version: "1.0.0"},
        nil,
    )

    mcp.AddTool(server, &mcp.Tool{
        Name:        "add",
        Description: "Add two numbers together",
    }, Add)

    if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
        log.Fatalf("Server error: %v", err)
    }
}
```

That's it. The SDK handles the JSON-RPC transport, schema generation from struct tags, error wrapping, and protocol negotiation — you just write Go functions.

---

## 2.2 Project Setup

### Creating a New Project

```bash
# Create a new project directory
mkdir my-mcp-server && cd my-mcp-server

# Initialize a Go module
go mod init github.com/yourname/my-mcp-server

# Add the MCP SDK dependency
go get github.com/modelcontextprotocol/go-sdk
```

### Understanding `go.mod`

The `go.mod` file is your project's dependency manifest. Here is what the workshop exercise uses:

```go
module github.com/yourname/github-issues-mcp

go 1.25.0

require github.com/modelcontextprotocol/go-sdk v1.4.1
```

Key dependencies:

| Package | Purpose |
|---|---|
| `github.com/modelcontextprotocol/go-sdk` | The official MCP SDK providing `mcp.NewServer`, transports, and protocol types |
| Standard library (`net/http`, `encoding/json`) | HTTP client for calling external APIs, JSON marshaling |
| `os` / `log` | Environment variables and logging |

> **Why no external HTTP library?** Go's standard library `net/http` is production-grade. Unlike Python or Node.js, you rarely need a third-party HTTP client for simple API calls. This keeps dependencies minimal and binary size small.

### Environment Variables

Sensitive values like API tokens should **never** be hardcoded. Read them from environment variables:

```go
import "os"

token := os.Getenv("GITHUB_TOKEN")
if token == "" {
    log.Fatal("GITHUB_TOKEN environment variable is required")
}
```

> **Important:** There is no `.env` auto-loading in Go's standard library. If you want `.env` file support, use a package like `github.com/joho/godotenv`. However, for MCP servers, environment variables are typically passed through the VS Code `mcp.json` configuration or the shell environment.

### Project Structure

For a small MCP server, a single-package layout works well:

```
my-mcp-server/
├── main.go               # Server setup, tool/resource/prompt registration
├── github_client.go       # External API client (separation of concerns)
├── go.mod                 # Module definition and dependencies
├── go.sum                 # Dependency checksums (auto-generated)
├── .env                   # Environment variables (not committed)
└── .vscode/
    └── mcp.json           # VS Code MCP server configuration
```

For larger servers, you can split tools into separate files:

```
my-mcp-server/
├── main.go                # Server setup and entry point
├── tools_issues.go        # Issue-related tool handlers
├── tools_search.go        # Search-related tool handlers
├── resources.go           # Resource handlers
├── prompts.go             # Prompt handlers
├── github_client.go       # API client
├── go.mod
├── go.sum
└── .vscode/
    └── mcp.json
```

All files in the same directory share the `package main` declaration, so they can reference each other without imports.

### Running the Server

There are two ways to run a Go MCP server:

```bash
# Development: Compile and run in one step (no binary left behind)
go run .

# Production: Compile to a binary, then execute it
go build -o github-issues-mcp .
./github-issues-mcp
```

> **`go run .` vs `go build`:** Use `go run .` during development for fast iteration — it compiles and runs in one step. Use `go build` for production to produce a static binary that can be deployed anywhere without the Go toolchain.

When you run the server, it starts listening on **stdio** by default — it reads JSON-RPC messages from stdin and writes responses to stdout. You won't see any visible output; the server is waiting for an MCP client (like VS Code) to connect.

---

## 2.3 Implementing Tools

Tools are the most important MCP primitive. They are **actions** that the LLM can invoke — functions that do something and return a result. Think of them as API endpoints that the LLM can call.

### The Three-Part Pattern

Implementing a Go tool involves three parts:

1. **Input struct** — defines the parameters with `json` and `jsonschema` tags
2. **Handler function** — receives context, request, and typed input; returns a result
3. **Registration** — connects the tool definition to its handler via `mcp.AddTool`

```go
// 1. Input struct
type ListIssuesInput struct { ... }

// 2. Handler function
func ListIssues(ctx context.Context, req *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, any, error) { ... }

// 3. Registration
mcp.AddTool(server, &mcp.Tool{Name: "list_issues", Description: "..."}, ListIssues)
```

### Input Structs with Struct Tags

The Go SDK uses struct tags to generate JSON Schema. Two tag families are used:

- **`json`** — controls the JSON field name and marshaling behavior
- **`jsonschema`** — adds schema metadata (description, default, enum, etc.)

```go
type ListIssuesInput struct {
    Owner string `json:"owner" jsonschema:"description=Repository owner (username or org)"`
    Repo  string `json:"repo"  jsonschema:"description=Repository name"`
    State string `json:"state" jsonschema:"description=Filter by state: open closed or all,default=open"`
    Limit int    `json:"limit" jsonschema:"description=Maximum number of issues to return,default=10"`
}
```

### How JSON Schema Generation Works

The SDK inspects your struct's tags and automatically generates the JSON Schema that tells the LLM what parameters the tool accepts. The mapping is:

| Go Type | JSON Schema Type | Example |
|---|---|---|
| `string` | `string` | `Owner string` |
| `int` | `integer` | `Limit int` |
| `float64` | `number` | `Temperature float64` |
| `bool` | `boolean` | `Verbose bool` |
| `[]string` | `array` of `string` | `Labels []string` |
| `*string` | `string` (optional) | `Body *string` |
| `map[string]interface{}` | `object` | `Metadata map[string]interface{}` |

For the `ListIssuesInput` struct above, the SDK generates this JSON Schema:

```json
{
  "type": "object",
  "properties": {
    "owner": {
      "type": "string",
      "description": "Repository owner (username or org)"
    },
    "repo": {
      "type": "string",
      "description": "Repository name"
    },
    "state": {
      "type": "string",
      "description": "Filter by state: open closed or all",
      "default": "open"
    },
    "limit": {
      "type": "integer",
      "description": "Maximum number of issues to return",
      "default": 10
    }
  },
  "required": ["owner", "repo", "state", "limit"]
}
```

Notice:
- All fields in the struct are included in the schema
- The `jsonschema:"default=..."` tag provides default values for documentation
- **Go does not have optional struct fields by default** — use pointer types (`*string`) for truly optional fields

### Struct Tag Reference

The `jsonschema` tag supports several directives:

| Directive | Purpose | Example |
|---|---|---|
| `description=...` | Field description for the LLM | `jsonschema:"description=Repository owner"` |
| `default=...` | Default value hint | `jsonschema:"default=open"` |
| `enum=a;b;c` | Restrict to specific values | `jsonschema:"enum=open;closed;all"` |
| `required` | Mark as required | `jsonschema:"required"` |
| `min=N` | Minimum numeric value | `jsonschema:"min=1"` |
| `max=N` | Maximum numeric value | `jsonschema:"max=100"` |

Multiple directives are comma-separated:

```go
State string `json:"state" jsonschema:"description=Filter by state,default=open,enum=open;closed;all"`
```

### Handler Function Signature

Every tool handler follows the same signature:

```go
func HandlerName(
    ctx context.Context,
    req *mcp.CallToolRequest,
    input InputStructType,
) (*mcp.CallToolResult, any, error)
```

| Parameter | Purpose |
|---|---|
| `ctx context.Context` | Cancellation and deadline propagation |
| `req *mcp.CallToolRequest` | Raw MCP request (rarely needed, but available) |
| `input InputStructType` | **Your input struct, fully deserialized and typed** |
| Returns `*mcp.CallToolResult` | The result content to send back to the LLM |
| Returns `any` | Structured content (optional, typically `nil`) |
| Returns `error` | Go-style error (returned as protocol error to client) |

### Complete Tool Example

Here is a complete tool implementation that lists GitHub issues:

```go
package main

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Input struct — defines the parameters the LLM can provide
type ListIssuesInput struct {
    Owner string `json:"owner" jsonschema:"description=Repository owner (username or org)"`
    Repo  string `json:"repo"  jsonschema:"description=Repository name"`
    State string `json:"state" jsonschema:"description=Filter by state: open closed or all,default=open"`
    Limit int    `json:"limit" jsonschema:"description=Maximum number of issues to return,default=10"`
}

// Handler — receives typed input, returns structured result
func ListIssues(_ context.Context, _ *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, any, error) {
    // Apply defaults (the SDK fills tag defaults in documentation, but the
    // handler still receives the zero value if the LLM omits a field)
    state := input.State
    if state == "" {
        state = "open"
    }
    limit := input.Limit
    if limit <= 0 {
        limit = 10
    }

    // Call external API
    issues, err := github.ListIssues(input.Owner, input.Repo, state, limit)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to list issues: %w", err)
    }

    // Marshal result to JSON text
    data, err := json.MarshalIndent(issues, "", "  ")
    if err != nil {
        return nil, nil, fmt.Errorf("failed to marshal response: %w", err)
    }

    return &mcp.CallToolResult{
        Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
    }, nil, nil
}
```

### Tool Registration

Connect the tool definition to its handler with `mcp.AddTool`:

```go
mcp.AddTool(server, &mcp.Tool{
    Name:        "list_issues",
    Description: "List issues in a GitHub repository",
}, ListIssues)
```

The SDK automatically:
1. Reflects on `ListIssuesInput` to generate the JSON Schema
2. Deserializes incoming JSON-RPC params into a `ListIssuesInput` value
3. Calls your handler with the typed input
4. Wraps the `CallToolResult` into a JSON-RPC response

### Return Format

Tool handlers return a `*mcp.CallToolResult` with a `Content` slice:

```go
// Text content (most common)
return &mcp.CallToolResult{
    Content: []mcp.Content{&mcp.TextContent{Text: "Result goes here"}},
}, nil, nil

// Multiple content items
return &mcp.CallToolResult{
    Content: []mcp.Content{
        &mcp.TextContent{Text: "Summary of results:"},
        &mcp.TextContent{Text: string(jsonData)},
    },
}, nil, nil
```

### Error Handling

Go uses explicit error returns — no exceptions, no panics. There are two strategies:

**Strategy 1: Return an error (protocol-level error)**

The error is sent as a JSON-RPC error to the client. The LLM sees a generic failure:

```go
func GetIssue(_ context.Context, _ *mcp.CallToolRequest, input GetIssueInput) (*mcp.CallToolResult, any, error) {
    issue, err := github.GetIssue(input.Owner, input.Repo, input.IssueNumber)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to get issue #%d: %w", input.IssueNumber, err)
    }
    result, err := jsonText(issue)
    return result, nil, err
}
```

**Strategy 2: Return error as content (application-level error)**

The error is sent as normal tool output. The LLM can read and react to the message:

```go
func GetIssue(_ context.Context, _ *mcp.CallToolRequest, input GetIssueInput) (*mcp.CallToolResult, any, error) {
    issue, err := github.GetIssue(input.Owner, input.Repo, input.IssueNumber)
    if err != nil {
        return &mcp.CallToolResult{
            Content: []mcp.Content{
                &mcp.TextContent{Text: fmt.Sprintf("Error: failed to get issue #%d: %v", input.IssueNumber, err)},
            },
            IsError: true,
        }, nil, nil
    }
    result, err := jsonText(issue)
    return result, nil, err
}
```

> **Which strategy to use?** For recoverable errors where the LLM might retry or adjust (e.g., "issue not found"), return error as content with `IsError: true`. For unexpected failures (e.g., invalid JSON), return a Go error.

### Helper: JSON Text Result

A common pattern is to marshal data to JSON and wrap it in a `CallToolResult`:

```go
func jsonText(v interface{}) (*mcp.CallToolResult, error) {
    data, err := json.MarshalIndent(v, "", "  ")
    if err != nil {
        return nil, fmt.Errorf("failed to marshal JSON: %w", err)
    }
    return &mcp.CallToolResult{
        Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
    }, nil
}
```

This keeps your handlers clean:

```go
func ListIssues(_ context.Context, _ *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, any, error) {
    issues, err := github.ListIssues(input.Owner, input.Repo, "open", 10)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to list issues: %w", err)
    }
    result, err := jsonText(issues)
    return result, nil, err
}
```

---

## 2.4 Implementing Resources

Resources provide **read-only context** that the LLM can access. While tools perform actions, resources supply information — project metadata, configuration, documentation, or any reference data the LLM might need.

### The `AddResourceTemplate` Pattern

Resources are registered with `server.AddResourceTemplate`. You define a URI template and a handler function:

```go
server.AddResourceTemplate(
    &mcp.ResourceTemplate{
        URITemplate: "repo://github/{owner}/{repo}/info",
        Name:        "repo-info",
        Description: "Repository metadata and statistics",
    },
    func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
        // Parse variables from the URI
        owner, repo := parseRepoURI(req.Params.URI)

        // Fetch data
        data, err := github.GetRepo(owner, repo)
        if err != nil {
            return nil, fmt.Errorf("failed to get repo info: %w", err)
        }

        // Format as readable text
        text := fmt.Sprintf(
            "# %s\n\n**Description:** %v\n\n**Language:** %v\n\n"+
                "**Stars:** %.0f | **Forks:** %.0f | **Open Issues:** %.0f\n",
            data["full_name"],
            data["description"],
            data["language"],
            data["stargazers_count"],
            data["forks_count"],
            data["open_issues_count"],
        )

        return &mcp.ReadResourceResult{
            Contents: []*mcp.ResourceContents{
                {URI: req.Params.URI, Text: text},
            },
        }, nil
    },
)
```

### URI Template Variables

Resource URIs use curly-brace `{variable}` placeholders. The SDK matches incoming requests to templates and passes the full URI to your handler:

```
repo://github/{owner}/{repo}/info      → handler receives URI, parses owner/repo
repo://github/{owner}/{repo}/labels    → handler receives URI, parses owner/repo
config://settings/{section}            → handler receives URI, parses section
```

A common helper to parse URI variables:

```go
func parseRepoURI(uri string) (owner, repo string) {
    trimmed := strings.TrimPrefix(uri, "repo://github/")
    parts := strings.SplitN(trimmed, "/", 3)
    if len(parts) >= 2 {
        owner = parts[0]
        repo = parts[1]
    }
    return
}
```

### Handler Return Format

Resource handlers return a `*mcp.ReadResourceResult` with a `Contents` slice:

```go
return &mcp.ReadResourceResult{
    Contents: []*mcp.ResourceContents{
        {
            URI:  req.Params.URI,  // The resolved URI
            Text: "...",           // Text content
        },
    },
}, nil
```

### Complete Resource Example

Here is a resource that returns repository labels:

```go
server.AddResourceTemplate(
    &mcp.ResourceTemplate{
        URITemplate: "repo://github/{owner}/{repo}/labels",
        Name:        "repo-labels",
        Description: "Available labels for a repository",
    },
    func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
        owner, repo := parseRepoURI(req.Params.URI)
        if owner == "" || repo == "" {
            return nil, fmt.Errorf("invalid URI: %s", req.Params.URI)
        }

        labels, err := github.ListLabels(owner, repo)
        if err != nil {
            return nil, fmt.Errorf("failed to list labels: %w", err)
        }

        var sb strings.Builder
        sb.WriteString(fmt.Sprintf("# Labels for %s/%s\n\n", owner, repo))
        for _, label := range labels {
            name := fmt.Sprintf("%v", label["name"])
            desc := fmt.Sprintf("%v", label["description"])
            sb.WriteString(fmt.Sprintf("- **%s** — %s\n", name, desc))
        }

        return &mcp.ReadResourceResult{
            Contents: []*mcp.ResourceContents{
                {URI: req.Params.URI, Text: sb.String()},
            },
        }, nil
    },
)
```

### Tools vs Resources: When to Use Which

| Aspect | Tools | Resources |
|---|---|---|
| **Purpose** | Perform actions | Provide context |
| **Invocation** | LLM decides when to call | LLM or user reads on demand |
| **Side effects** | May have (create, update, delete) | None (read-only) |
| **Analogy** | POST/PUT/DELETE endpoints | GET endpoints |
| **Examples** | Create issue, search, comment | Repo info, labels, docs |

---

## 2.5 Implementing Prompts

Prompts are **reusable prompt templates** that encode domain expertise. They guide the LLM through multi-step workflows, ensuring consistent, high-quality results.

### The `AddPrompt` Pattern

```go
server.AddPrompt(
    &mcp.Prompt{
        Name:        "prompt-name",
        Description: "What this prompt does",
        Arguments: []*mcp.PromptArgument{
            {Name: "arg1", Description: "Argument description", Required: true},
            {Name: "arg2", Description: "Optional argument", Required: false},
        },
    },
    func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
        // Access arguments from the request
        arg1 := req.Params.Arguments["arg1"]

        // Build and return the prompt
        return &mcp.GetPromptResult{
            Description: "Generated prompt description",
            Messages: []*mcp.PromptMessage{
                {
                    Role:    "user",
                    Content: &mcp.TextContent{Text: "Your prompt text here..."},
                },
            },
        }, nil
    },
)
```

### Complete Prompt Example

Here is a prompt that guides issue triage:

```go
server.AddPrompt(
    &mcp.Prompt{
        Name:        "issue_triage",
        Description: "Generate a prompt that guides systematic issue triage",
        Arguments: []*mcp.PromptArgument{
            {Name: "owner", Description: "Repository owner", Required: true},
            {Name: "repo", Description: "Repository name", Required: true},
        },
    },
    func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
        owner := req.Params.Arguments["owner"]
        repo := req.Params.Arguments["repo"]

        text := fmt.Sprintf(
            "You are an expert open-source maintainer. Your task is to triage "+
                "the open issues in the **%s/%s** repository.\n\n"+
                "## Instructions\n\n"+
                "1. **Gather context** — Use the `get_repo_info` resource "+
                "(`repo://github/%s/%s/info`) to understand the project.\n\n"+
                "2. **Fetch open issues** — Call the `list_issues` tool with "+
                "`owner=\"%s\"`, `repo=\"%s\"`, `state=\"open\"`.\n\n"+
                "3. **Analyze each issue** — For every issue, determine:\n"+
                "   - **Priority:** Critical, High, Medium, or Low\n"+
                "   - **Category:** Bug, Feature Request, Documentation, or Question\n"+
                "   - **Suggested labels:** Choose from available labels\n\n"+
                "4. **Produce a triage report** — Format as a Markdown table.\n",
            owner, repo, owner, repo, owner, repo,
        )

        return &mcp.GetPromptResult{
            Description: fmt.Sprintf("Issue triage for %s/%s", owner, repo),
            Messages: []*mcp.PromptMessage{
                {
                    Role:    "user",
                    Content: &mcp.TextContent{Text: text},
                },
            },
        }, nil
    },
)
```

### Designing Effective Prompts

Good MCP prompts share these characteristics:

1. **Role assignment** — Tell the LLM who it should act as ("You are an expert maintainer")
2. **Clear instructions** — Numbered steps the LLM should follow
3. **Tool references** — Explicitly mention which tools/resources to use and how
4. **Output format** — Specify the expected output structure (table, list, report)
5. **Domain knowledge** — Encode expertise the LLM might not have (priority definitions, triage criteria)

---

## 2.6 Transport Configuration

The transport layer determines how the MCP server communicates with clients. The SDK supports two transport types.

### stdio Transport (Local Development)

stdio is the default transport for local MCP servers. The client launches the server as a child process and communicates via stdin/stdout:

```go
import (
    "context"
    "log"

    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
    server := mcp.NewServer(
        &mcp.Implementation{Name: "my-server", Version: "1.0.0"},
        nil,
    )

    // Register tools, resources, prompts here...

    log.Println("Starting MCP server on stdio...")
    if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
        log.Fatalf("Server error: %v", err)
    }
}
```

> **⚠️ Critical:** When using stdio transport, **never use `fmt.Println()` or `fmt.Printf()`** for debugging output. These write to stdout, which is the transport channel. Use `log.Println()` or write directly to `os.Stderr` instead — `log` writes to stderr by default.

```go
// ✅ Correct: log writes to stderr by default
log.Printf("Processing request for: %s/%s", owner, repo)

// ✅ Correct: explicit stderr
fmt.Fprintln(os.Stderr, "Debug: processing request")

// ❌ Wrong: this corrupts the stdio transport!
fmt.Println("Processing request for:", owner, repo)
```

### HTTP Transport (Remote Deployment)

For remote or shared servers, the SDK provides HTTP transport options. Consult the SDK documentation for the latest HTTP transport patterns, as this area is evolving.

### VS Code Configuration

VS Code discovers MCP servers through `.vscode/mcp.json`:

```json
{
  "servers": {
    "github-issues-go": {
      "type": "stdio",
      "command": "go",
      "args": ["run", "."],
      "env": {
        "GITHUB_TOKEN": "${input:githubToken}"
      }
    }
  },
  "inputs": [
    {
      "id": "githubToken",
      "type": "promptString",
      "description": "GitHub Personal Access Token",
      "password": true
    }
  ]
}
```

For a pre-built binary:

```json
{
  "servers": {
    "github-issues-go": {
      "type": "stdio",
      "command": "${workspaceFolder}/github-issues-mcp",
      "env": {
        "GITHUB_TOKEN": "${input:githubToken}"
      }
    }
  }
}
```

### Verifying the Connection

After configuring `.vscode/mcp.json`:

1. **Open Copilot Chat** — Press `Ctrl+Shift+I` (or `Cmd+Shift+I` on macOS)
2. **Check for the MCP tools indicator** — Look for the 🔧 (wrench) icon in the chat input. Click it to see discovered tools
3. **Test a tool call** — Ask Copilot something that should trigger your tool: *"List the open issues in octocat/Hello-World"*

---

## 2.7 Go-Specific Advantages for MCP Servers

Go offers several characteristics that make it particularly well-suited for building MCP servers.

### Goroutines: Natural Concurrency

Go's goroutines provide lightweight concurrency. When an MCP client sends multiple tool calls in parallel, Go handles them naturally — each request runs in its own goroutine without blocking others:

```go
// The SDK handles this automatically — each incoming tool call
// runs in a separate goroutine. No special configuration needed.
//
// In Python, you'd need asyncio; in Node.js, the event loop.
// In Go, goroutines "just work" for concurrent I/O.
```

This is especially valuable when the LLM invokes multiple tools simultaneously (e.g., fetching repo info and labels at the same time).

### Fast Startup

Go binaries start in under 100 ms — there's no JVM warmup, no Node.js module loading, no Python interpreter startup:

```
Language     | Typical Cold Start
-------------|------------------
Go           | 10–50 ms
Node.js      | 100–300 ms
Python       | 200–500 ms
Java (JVM)   | 1–5 seconds
```

Fast startup matters for MCP servers because VS Code launches them as child processes. Users expect tools to be available immediately after opening a project.

### Tiny Container Images

Go compiles to a single static binary with no runtime dependencies. This enables extremely small container images:

```dockerfile
# Build stage
FROM golang:1.25 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server .

# Runtime stage — scratch means "empty image"
FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/server /server
ENTRYPOINT ["/server"]
```

| Base Image | Typical MCP Server Size |
|---|---|
| `scratch` (Go) | 10–20 MB |
| `alpine` (Go) | 15–25 MB |
| `node:22-slim` (Node.js) | 200+ MB |
| `python:3.12-slim` (Python) | 150+ MB |
| `eclipse-temurin:21` (Java) | 300+ MB |

### Single Binary Deployment

No need to install a runtime, manage `node_modules`, create virtual environments, or download JARs. Copy the binary and run it:

```bash
# Build for Linux (even from macOS or Windows)
GOOS=linux GOARCH=amd64 go build -o server .

# Deploy — just copy and run
scp server user@host:/opt/mcp/
ssh user@host '/opt/mcp/server'
```

### Cross-Compilation

Build for any OS and architecture from any machine:

```bash
# Linux AMD64 (most servers and containers)
GOOS=linux GOARCH=amd64 go build -o server-linux-amd64 .

# Linux ARM64 (AWS Graviton, Apple Silicon VMs)
GOOS=linux GOARCH=arm64 go build -o server-linux-arm64 .

# macOS ARM64 (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o server-darwin-arm64 .

# Windows
GOOS=windows GOARCH=amd64 go build -o server.exe .
```

### Memory Efficiency

Go's runtime is lightweight. A typical MCP server idles at 5–15 MB of RSS memory, compared to 50–100 MB for Node.js or Python. This matters when running multiple MCP servers simultaneously.

---

## 2.8 Comparison: Go vs Python FastMCP

| Aspect | Go SDK | Python FastMCP |
|---|---|---|
| **Schema definition** | Struct tags (`jsonschema:"..."`) | Type hints + docstrings |
| **Type safety** | Compile-time (caught before running) | Runtime (caught during execution) |
| **Input validation** | Automatic deserialization to typed struct | Automatic via type hints |
| **Error handling** | Explicit `error` return values | try/except or exceptions |
| **Concurrency** | Goroutines (built-in, lightweight) | asyncio (`async/await`) |
| **Tool registration** | `mcp.AddTool(server, def, handler)` | `@mcp.tool()` decorator |
| **Boilerplate** | More (structs, explicit returns) | Less (decorators, return inference) |
| **Container image** | 10–20 MB (`FROM scratch`) | 150+ MB (`python:3.12-slim`) |
| **Cold start** | < 50 ms | 200–500 ms |
| **Binary output** | Single static binary | Requires Python runtime |
| **Learning curve** | Steeper (Go syntax, struct tags) | Gentler (Pythonic, decorator magic) |
| **Ecosystem** | Strong standard library | Rich third-party ecosystem (pip) |
| **Best for** | Production, containers, microservices | Prototyping, data-heavy workloads |

### Side-by-Side: The Same Tool in Go and Python

**Go:**

```go
type ListIssuesInput struct {
    Owner string `json:"owner" jsonschema:"description=Repository owner"`
    Repo  string `json:"repo"  jsonschema:"description=Repository name"`
    State string `json:"state" jsonschema:"description=Filter by state,default=open"`
}

func ListIssues(_ context.Context, _ *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, any, error) {
    issues, err := github.ListIssues(input.Owner, input.Repo, input.State)
    if err != nil {
        return nil, nil, fmt.Errorf("failed: %w", err)
    }
    data, _ := json.MarshalIndent(issues, "", "  ")
    return &mcp.CallToolResult{
        Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
    }, nil, nil
}

mcp.AddTool(server, &mcp.Tool{
    Name: "list_issues", Description: "List issues in a GitHub repository",
}, ListIssues)
```

**Python:**

```python
@mcp.tool()
async def list_issues(
    owner: str,
    repo: str,
    state: str = "open",
) -> list[dict]:
    """List issues in a GitHub repository.

    Args:
        owner: Repository owner.
        repo: Repository name.
        state: Filter by state — "open", "closed", or "all".
    """
    return await github_client.list_issues(owner, repo, state)
```

Go is more verbose but provides compile-time guarantees. Python is more concise but relies on runtime type checking. Both produce the same JSON Schema and protocol messages.

---

## 2.9 Best Practices

### Use Struct Tags for Schema Documentation

Your struct tags are the **primary way the LLM understands what your tool accepts**. Write descriptions for the LLM, not just for human developers:

```go
// ❌ Bad — no descriptions, cryptic field names
type Input struct {
    O string `json:"o"`
    R string `json:"r"`
    N int    `json:"n"`
}

// ✅ Good — clear names, descriptive jsonschema tags
type GetIssueInput struct {
    Owner       string `json:"owner"        jsonschema:"description=Repository owner (e.g. microsoft)"`
    Repo        string `json:"repo"         jsonschema:"description=Repository name (e.g. vscode)"`
    IssueNumber int    `json:"issue_number" jsonschema:"description=The issue number to retrieve"`
}
```

### Handle Errors Explicitly

Never `panic` in a tool handler. Use Go's error return pattern:

```go
// ❌ Bad — panic crashes the server
func GetIssue(_ context.Context, _ *mcp.CallToolRequest, input GetIssueInput) (*mcp.CallToolResult, any, error) {
    issue, err := github.GetIssue(input.Owner, input.Repo, input.IssueNumber)
    if err != nil {
        panic(err)  // NEVER DO THIS
    }
    ...
}

// ✅ Good — return error
func GetIssue(_ context.Context, _ *mcp.CallToolRequest, input GetIssueInput) (*mcp.CallToolResult, any, error) {
    issue, err := github.GetIssue(input.Owner, input.Repo, input.IssueNumber)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to get issue #%d: %w", input.IssueNumber, err)
    }
    ...
}
```

### Use `context.Context` for Cancellation

The `ctx` parameter carries cancellation signals. Pass it through to long-running operations:

```go
func ListIssues(ctx context.Context, _ *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, any, error) {
    // Create an HTTP request with context — if the MCP client disconnects,
    // the HTTP request is automatically cancelled
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, nil, err
    }
    resp, err := http.DefaultClient.Do(req)
    ...
}
```

### Log to stderr

When using stdio transport, `log.Println()` writes to stderr by default — this is correct. Never use `fmt.Println()` or `os.Stdout`:

```go
// ✅ Safe — log uses stderr
log.Printf("Fetching issues for %s/%s", owner, repo)

// ✅ Safe — explicit stderr
fmt.Fprintln(os.Stderr, "Starting server...")

// ❌ Dangerous — corrupts stdio transport
fmt.Println("Starting server...")
os.Stdout.WriteString("debug info")
```

### Keep `main.go` Focused

For small servers, everything in one file is fine. As your server grows, split into files:

```
main.go            → Server setup, registration, Run()
tools_issues.go    → Issue-related input structs and handlers
tools_search.go    → Search input struct and handler
resources.go       → Resource handlers
prompts.go         → Prompt handlers
github_client.go   → External API client
helpers.go         → Shared utilities (jsonText, parseRepoURI, etc.)
```

All files share `package main`, so they see each other's types and functions.

### Apply Defaults in Handlers

The `jsonschema:"default=..."` tag only documents the default for the LLM — it does **not** automatically set the value in your struct. Always check and apply defaults in your handler:

```go
func ListIssues(_ context.Context, _ *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, any, error) {
    // Apply defaults — the struct field will be "" or 0 if the LLM omits it
    state := input.State
    if state == "" {
        state = "open"
    }
    limit := input.Limit
    if limit <= 0 {
        limit = 10
    }
    ...
}
```

### Keep Tools Focused

Each tool should do **one thing well**:

```go
// ❌ Bad — one tool trying to do everything
mcp.AddTool(server, &mcp.Tool{
    Name: "manage_issues", Description: "Manage GitHub issues",
}, ManageIssues)

// ✅ Good — separate, focused tools
mcp.AddTool(server, &mcp.Tool{
    Name: "list_issues", Description: "List issues in a GitHub repository",
}, ListIssues)

mcp.AddTool(server, &mcp.Tool{
    Name: "get_issue", Description: "Get details of a single GitHub issue",
}, GetIssue)

mcp.AddTool(server, &mcp.Tool{
    Name: "create_issue", Description: "Create a new issue in a GitHub repository",
}, CreateIssue)

mcp.AddTool(server, &mcp.Tool{
    Name: "search_issues", Description: "Search GitHub issues and pull requests",
}, SearchIssues)
```

### Complete Server Structure

Here is the recommended layout for a Go MCP server project:

```
my-mcp-server/
├── main.go                # Server setup: NewServer, AddTool, AddResource, Run
├── github_client.go       # External API client (separation of concerns)
├── go.mod                 # Module and dependency definitions
├── go.sum                 # Dependency checksums (committed to VCS)
├── Dockerfile             # Multi-stage build for tiny container image
├── .env                   # Environment variables (not committed)
├── .env.example           # Template for required environment variables
├── .gitignore             # Includes .env and binary output
└── .vscode/
    └── mcp.json           # VS Code MCP server configuration
```

---

## Key Takeaways

1. **Struct tags drive the schema** — Your Go struct definitions with `json` and `jsonschema` tags are automatically converted to the JSON Schema that LLMs use to understand your tools
2. **Three-part pattern** — Every tool has an input struct, a handler function, and a registration call via `mcp.AddTool`
3. **Explicit error handling** — Go's `error` return pattern prevents crashes; never `panic` in handlers
4. **Three primitives, three purposes** — Tools perform actions, Resources provide context, Prompts encode workflows
5. **Log to stderr** — Use `log.Println()` to avoid corrupting the stdio transport
6. **Go excels at production deployment** — Single binary, tiny containers, fast startup, built-in concurrency
7. **Apply defaults manually** — The `jsonschema:"default=..."` tag is documentation only; check zero values in your handler

---

## Exercise

Now put this into practice! Complete the hands-on exercise:

👉 **[Exercise 01: GitHub Issues MCP Server (Go)](../../exercises/01-github-issues-go/README.md)**

You will implement a complete MCP server with:
- 4 tools: `list_issues`, `get_issue`, `create_issue`, `search_issues`
- 2 resources: repository info and labels
- 1 prompt: issue triage workflow

---

## Next Module

Continue to **[Module 3: Enterprise MCP with Java + Spring AI](module3-java-spring-ai-mcp.md)** to see how MCP integrates with the Java ecosystem and Spring Boot's dependency injection.
