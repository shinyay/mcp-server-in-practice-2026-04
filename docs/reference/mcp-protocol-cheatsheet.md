# MCP Protocol Cheatsheet

> Quick-reference card for the Model Context Protocol (MCP). Keep this open while coding.

---

## Message Format (JSON-RPC 2.0)

All MCP messages use JSON-RPC 2.0 over the configured transport.

**Request** — client → server (expects a response)

```json
{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "get_weather", "arguments": {"city": "Tokyo"}}}
```

**Response** — server → client (success)

```json
{"jsonrpc": "2.0", "id": 1, "result": {"content": [{"type": "text", "text": "Sunny, 25°C"}]}}
```

**Error** — server → client (failure)

```json
{"jsonrpc": "2.0", "id": 1, "error": {"code": -32601, "message": "Method not found"}}
```

**Notification** — either direction (no `id`, no response expected)

```json
{"jsonrpc": "2.0", "method": "notifications/initialized"}
```

---

## Primitives Quick Reference

| Primitive | Purpose | Direction | Registration | URI Pattern | Example |
|-----------|---------|-----------|--------------|-------------|---------|
| **Tools** | Actions with side effects | Client → Server | `tools/list` → `tools/call` | N/A | Run a query, send email |
| **Resources** | Read-only data exposure | Client → Server | `resources/list` → `resources/read` | `file:///path`, `db://table` | File contents, DB rows |
| **Prompts** | Reusable LLM templates | Client → Server | `prompts/list` → `prompts/get` | N/A | Code review template |
| **Sampling** | Server requests LLM completion | Server → Client | `sampling/createMessage` | N/A | Server asks LLM to summarize |

---

## Core Methods

| Method | Direction | Purpose |
|--------|-----------|---------|
| `initialize` | Client → Server | Negotiate capabilities and protocol version |
| `notifications/initialized` | Client → Server | Signal that client is ready |
| `tools/list` | Client → Server | Discover available tools |
| `tools/call` | Client → Server | Execute a tool |
| `resources/list` | Client → Server | Discover available resources |
| `resources/read` | Client → Server | Read a resource by URI |
| `resources/templates/list` | Client → Server | List URI templates for dynamic resources |
| `prompts/list` | Client → Server | Discover available prompts |
| `prompts/get` | Client → Server | Retrieve a prompt with arguments |
| `sampling/createMessage` | Server → Client | Request LLM completion from client |
| `notifications/tools/list_changed` | Server → Client | Tools have been added/removed |
| `notifications/resources/list_changed` | Server → Client | Resources have been added/removed |

---

## Transport Comparison

| | **stdio** | **Streamable HTTP** |
|---|---|---|
| **Network** | Local only (subprocess) | Local or remote |
| **Auth** | Inherited from process | OAuth 2.1 / API keys |
| **Config** | Command + args | URL endpoint |
| **Concurrency** | Single client | Multiple clients |
| **Use case** | IDE extensions, CLI tools | Shared services, cloud deploy |

---

## Lifecycle

```
Client                          Server
  │                               │
  │──── initialize ──────────────►│   Capabilities & version exchange
  │◄─── result ──────────────────│
  │──── notifications/initialized►│   Client ready signal
  │                               │
  │──── tools/list ──────────────►│ ┐
  │◄─── result ──────────────────│ │ Normal operations
  │──── tools/call ──────────────►│ │ (tools, resources, prompts)
  │◄─── result ──────────────────│ ┘
  │                               │
  │──── shutdown ────────────────►│   Graceful termination
  │                               │
```

---

## Tool Schema Template

Minimal tool definition returned by `tools/list`:

```json
{
  "name": "get_weather",
  "description": "Get current weather for a city",
  "inputSchema": {
    "type": "object",
    "properties": {
      "city": {
        "type": "string",
        "description": "City name"
      },
      "units": {
        "type": "string",
        "enum": ["celsius", "fahrenheit"],
        "description": "Temperature units"
      }
    },
    "required": ["city"]
  }
}
```

Tool call result format:

```json
{
  "content": [
    {"type": "text", "text": "Tokyo: Sunny, 25°C"}
  ]
}
```

---

## Python FastMCP Quick Reference

```python
from fastmcp import FastMCP

mcp = FastMCP("my-server")

@mcp.tool()
async def get_weather(city: str, units: str = "celsius") -> str:
    """Get current weather for a city."""
    return f"{city}: Sunny, 25°{units[0].upper()}"

@mcp.resource("config://app/{key}")
async def get_config(key: str) -> str:
    """Read application configuration."""
    return settings[key]

@mcp.prompt()
def review_prompt(code: str) -> str:
    """Generate a code review prompt."""
    return f"Review this code:\n\n{code}"

# Transport options
mcp.run()                                          # stdio (default)
mcp.run(transport="streamable-http", port=8000)     # HTTP
```

---

## Java Spring AI MCP Quick Reference

**Tool definition:**

```java
@Service
public class WeatherService {

    @Tool(description = "Get current weather for a city")
    public String getWeather(
            @ToolParam(description = "City name") String city) {
        return city + ": Sunny, 25°C";
    }
}
```

**application.yml — stdio mode (client):**

```yaml
spring:
  ai:
    mcp:
      client:
        stdio:
          servers-configuration: classpath:mcp-servers.json
```

**mcp-servers.json:**

```json
{
  "mcpServers": {
    "weather": {
      "command": "python",
      "args": ["weather_server.py"]
    }
  }
}
```

**application.yml — HTTP mode (server):**

```yaml
spring:
  ai:
    mcp:
      server:
        name: my-mcp-server
        version: 1.0.0
        type: ASYNC
        transport: STREAMABLE_HTTP
```

---

## TypeScript SDK Quick Reference

```typescript
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StdioServerTransport } from "@modelcontextprotocol/sdk/server/stdio.js";
import { z } from "zod";

const server = new McpServer({ name: "my-server", version: "1.0.0" });

// Tool
server.tool("my_tool", "Description", { param: z.string() },
  async ({ param }) => ({ content: [{ type: "text", text: result }] })
);

// Resource  
server.resource("my://resource", async (uri) => ({
  contents: [{ uri: uri.href, text: "data" }]
}));

// Prompt
server.prompt("my_prompt", { arg: z.string() },
  ({ arg }) => ({ messages: [{ role: "user", content: { type: "text", text: `...${arg}` } }] })
);

// stdio
await server.connect(new StdioServerTransport());
// HTTP
await server.connect(new StreamableHttpServerTransport({ port: 3000 }));
```

VS Code config:
```json
{ "type": "stdio", "command": "npx", "args": ["tsx", "src/server.ts"] }
```

---

## Go SDK Quick Reference

```go
server := mcp.NewServer(&mcp.Implementation{Name: "my-server", Version: "1.0.0"}, nil)

type Input struct {
    Param string `json:"param" jsonschema:"description=Parameter description"`
}

func MyTool(ctx context.Context, req *mcp.CallToolRequest, input Input) (*mcp.CallToolResult, error) {
    return &mcp.CallToolResult{Content: []mcp.Content{{Type: "text", Text: "result"}}}, nil
}

mcp.AddTool(server, &mcp.Tool{Name: "my_tool", Description: "Description"}, MyTool)
server.Run(context.Background(), &mcp.StdioTransport{})
```

VS Code config:
```json
{ "type": "stdio", "command": "go", "args": ["run", "."] }
```

---

## C# / .NET SDK Quick Reference

```csharp
var builder = Host.CreateApplicationBuilder(args);
builder.Services.AddMcpServer()
    .WithStdioServerTransport()   // or .WithHttpServerTransport()
    .WithToolsFromAssembly();
await builder.Build().RunAsync();

[McpServerToolType]
public static class MyTools {
    [McpServerTool, Description("Description")]
    public static string MyTool([Description("Param")] string param) => "result";
}
```

VS Code config:
```json
{ "type": "stdio", "command": "dotnet", "args": ["run", "--project", "."] }
```

---

## VS Code MCP Configuration

`.vscode/mcp.json`:

```json
{
  "servers": {
    "my-stdio-server": {
      "type": "stdio",
      "command": "python",
      "args": ["server.py"],
      "env": {
        "API_KEY": "${input:apiKey}"
      }
    },
    "my-http-server": {
      "type": "http",
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

---

## Error Codes

| Code | Name | Description |
|------|------|-------------|
| `-32700` | Parse error | Invalid JSON received |
| `-32600` | Invalid request | JSON is not a valid request object |
| `-32601` | Method not found | Method does not exist |
| `-32602` | Invalid params | Invalid method parameters |
| `-32603` | Internal error | Internal JSON-RPC error |

---

## Useful Links

| Resource | URL |
|----------|-----|
| MCP Specification | <https://modelcontextprotocol.io/specification> |
| SDKs | <https://modelcontextprotocol.io/docs/sdk> |
| Inspector (debug tool) | `npx @modelcontextprotocol/inspector` |
| Python SDK (FastMCP) | <https://github.com/jlowin/fastmcp> |
| Spring AI MCP | <https://docs.spring.io/spring-ai/reference/api/mcp.html> |
