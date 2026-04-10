# Module 3: Cross-Language Patterns & Comparison

> **Duration:** 60 minutes | **Type:** Discussion + Live Demo

## Learning Objectives

After completing this module, participants will be able to:

- Compare MCP server implementation patterns across 5 languages
- Understand when to choose each language for MCP development
- See the same server built 5 different ways
- Make informed language choices for their own MCP projects

---

## 3.1 The Same Server, Five Ways

All 5 Module 2 exercises build the **same** GitHub Issues MCP server — identical functionality, same three tools (`list_issues`, `get_issue`, `create_issue`), same resources, same prompts. The only difference is the language and SDK used.

This module compares those implementations head-to-head so you can see how each language's idioms shape the developer experience.

> **Prerequisite:** You should have completed at least one Module 2 exercise (Python, Java, TypeScript, Go, or C#) before this session. Ideally, browse the code for a second language as well.

---

## 3.2 Tool Registration Patterns

How do you declare "this function is an MCP tool" in each language?

### Python (FastMCP)

```python
@mcp.tool()
async def list_issues(
    owner: str,
    repo: str,
    state: str = "open"
) -> list[dict]:
    """List issues in a GitHub repository."""
    async with httpx.AsyncClient() as client:
        response = await client.get(
            f"https://api.github.com/repos/{owner}/{repo}/issues",
            params={"state": state},
            headers={"Authorization": f"token {GITHUB_TOKEN}"},
        )
        return response.json()
```

**Pattern:** Decorator + type hints + docstring. Zero boilerplate — the function *is* the tool.

### Java (Spring AI MCP)

```java
@Tool(description = "List issues in a GitHub repository")
public List<Map<String, Object>> listIssues(
    @ToolParam(description = "Repository owner") String owner,
    @ToolParam(description = "Repository name") String repo,
    @ToolParam(description = "Issue state: open, closed, or all") String state
) {
    String url = String.format(
        "https://api.github.com/repos/%s/%s/issues?state=%s",
        owner, repo, state
    );
    return restClient.get().uri(url)
        .retrieve()
        .body(new ParameterizedTypeReference<>() {});
}
```

**Pattern:** Annotation-based with Spring DI. Compile-time type safety; descriptions live in annotations.

### TypeScript (MCP SDK)

```typescript
server.tool(
  "list_issues",
  "List issues in a GitHub repository",
  {
    owner: z.string().describe("Repository owner"),
    repo: z.string().describe("Repository name"),
    state: z.enum(["open", "closed", "all"]).default("open"),
  },
  async ({ owner, repo, state }) => {
    const response = await fetch(
      `https://api.github.com/repos/${owner}/${repo}/issues?state=${state}`,
      { headers: { Authorization: `token ${GITHUB_TOKEN}` } }
    );
    const issues = await response.json();
    return { content: [{ type: "text", text: JSON.stringify(issues, null, 2) }] };
  }
);
```

**Pattern:** Fluent API with Zod schemas. Schema and handler registered in one call; Zod provides compile-time *and* runtime validation.

### Go (mcp-go)

```go
type ListIssuesInput struct {
    Owner string `json:"owner" jsonschema:"required,description=Repository owner"`
    Repo  string `json:"repo"  jsonschema:"required,description=Repository name"`
    State string `json:"state" jsonschema:"enum=open|closed|all,description=Issue state"`
}

func ListIssues(ctx context.Context, req *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, error) {
    url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues?state=%s",
        input.Owner, input.Repo, input.State)
    // ... HTTP call, marshal to JSON ...
    return &mcp.CallToolResult{
        Content: []mcp.Content{{Type: "text", Text: string(body)}},
    }, nil
}

// Registration
mcp.AddTool(server, mcp.NewTool("list_issues",
    mcp.WithDescription("List issues in a GitHub repository"),
), ListIssues)
```

**Pattern:** Struct tags + explicit registration. Input validated via struct deserialization; schema generated from `jsonschema` tags.

### C# (.NET MCP SDK)

```csharp
[McpServerTool, Description("List issues in a GitHub repository")]
public static async Task<string> ListIssues(
    [Description("Repository owner")] string owner,
    [Description("Repository name")] string repo,
    [Description("Issue state: open, closed, or all")] string state = "open"
)
{
    var url = $"https://api.github.com/repos/{owner}/{repo}/issues?state={state}";
    var response = await httpClient.GetStringAsync(url);
    return response;
}
```

**Pattern:** Attribute-based with `[McpServerTool]`. Similar to Java annotations but with C# conventions; `[Description]` attributes drive schema generation.

### 🗣️ Discussion Questions

1. Which registration pattern feels most natural to your team?
2. Where does the tool description live — decorator, annotation, Zod, struct tag, or attribute? Which is easiest to maintain?
3. How does each approach handle default values and optional parameters?

---

## 3.3 Schema Generation

Each language must produce **JSON Schema** for tool inputs so that LLMs know what arguments to pass. The mechanism differs significantly:

| Aspect | Python | Java | TypeScript | Go | C# |
|---|---|---|---|---|---|
| **Source of truth** | Type hints (`str`, `int`, `list[dict]`) | `@ToolParam` annotations | Zod schemas (`z.string()`) | Struct tags (`jsonschema:"..."`) | `[Description]` attributes |
| **When generated** | Runtime (on first call) | Compile-time (annotation processor) | Compile-time + runtime | Compile-time (reflection) | Compile-time (reflection) |
| **Runtime validation** | ✅ Pydantic (if used) | ❌ Manual or Bean Validation | ✅ Zod `.parse()` | ❌ Struct unmarshalling only | ❌ Manual or DataAnnotations |
| **Enum support** | `Literal["open", "closed"]` | `@ToolParam` + enum type | `z.enum(["open", "closed"])` | `jsonschema:"enum=open\|closed"` | Enum type or manual |
| **Nested objects** | Nested dataclass / TypedDict | Nested POJO | Nested `z.object()` | Nested struct | Nested class / record |
| **Custom descriptions** | Docstring or `Field(description=...)` | `@ToolParam(description=...)` | `.describe("...")` | `jsonschema:"description=..."` | `[Description("...")]` |

### Key Insight

TypeScript (Zod) is unique in providing **both** compile-time type inference and runtime validation from a single schema definition. Python achieves similar dual validation when paired with Pydantic. Java, Go, and C# rely on compile-time checks and must add separate validation libraries for runtime safety.

---

## 3.4 Transport Configuration

All MCP servers must choose a transport: **stdio** (for local tools) or **HTTP** (for remote/shared servers).

### stdio (Default for Local Development)

| Language | Configuration |
|---|---|
| **Python** | `mcp.run(transport="stdio")` — default, zero config |
| **Java** | `spring.ai.mcp.server.transport=STDIO` in `application.properties` |
| **TypeScript** | `new StdioServerTransport()` passed to `server.connect()` |
| **Go** | `server.ServeStdio()` — one-liner |
| **C#** | `.WithStdioServerTransport()` in builder chain |

### HTTP (SSE / Streamable HTTP)

| Language | Configuration |
|---|---|
| **Python** | `mcp.run(transport="sse")` or `mcp.run(transport="streamable-http")` |
| **Java** | `spring.ai.mcp.server.transport=SSE` + `spring.ai.mcp.server.sse-message-endpoint=/mcp/messages` |
| **TypeScript** | `new SSEServerTransport("/messages")` with Express/Hono server |
| **Go** | `server.ServeSSE(":8080")` or custom HTTP handler |
| **C# ** | `.WithHttpTransport()` in builder chain + ASP.NET Core pipeline |

### 🗣️ Discussion

- stdio is simpler but limits you to one client at a time
- HTTP enables shared/remote servers but adds authentication concerns
- Which transport will you use in production?

---

## 3.5 Comprehensive Comparison Matrix

| Aspect | Python (FastMCP) | Java (Spring AI) | TypeScript (SDK) | Go (mcp-go) | C# (.NET SDK) |
|---|---|---|---|---|---|
| **Tool registration** | `@mcp.tool()` decorator | `@Tool` annotation | `server.tool()` fluent API | `mcp.AddTool()` + struct | `[McpServerTool]` attribute |
| **Schema source** | Type hints | Annotations | Zod schemas | Struct tags | Attributes |
| **Resource registration** | `@mcp.resource()` | `@Tool` on resource method | `server.resource()` | `mcp.AddResource()` | `[McpServerResource]` |
| **Prompt registration** | `@mcp.prompt()` | Spring bean method | `server.prompt()` | `mcp.AddPrompt()` | `[McpServerPrompt]` |
| **Dependency injection** | Manual / FastAPI-style | Spring IoC (built-in) | Manual / constructor | Manual / interfaces | ASP.NET Core DI (built-in) |
| **Async model** | `async`/`await` (asyncio) | Virtual threads / `CompletableFuture` | `async`/`await` (event loop) | Goroutines | `async`/`await` (Task) |
| **Config format** | Environment vars / `.env` | `application.properties` / YAML | Environment vars / config file | Environment vars / flags | `appsettings.json` / env vars |
| **Build tool** | `pip` / `uv` | Maven / Gradle | `npm` / `pnpm` | `go build` | `dotnet build` |
| **Startup time** | ~200ms | ~2–4s (JVM warmup) | ~300ms | ~50ms | ~500ms |
| **Container image** | ~150 MB (slim) | ~300 MB (JRE) | ~200 MB (node:slim) | ~15 MB (scratch) | ~200 MB (runtime) |
| **Type safety** | Runtime (gradual) | Compile-time (strong) | Compile-time (strong) | Compile-time (strong) | Compile-time (strong) |
| **Ecosystem maturity** | ⭐⭐⭐⭐⭐ Most examples | ⭐⭐⭐⭐ Enterprise ready | ⭐⭐⭐⭐⭐ Reference impl | ⭐⭐⭐ Growing fast | ⭐⭐⭐ Growing fast |
| **Learning curve** | Low | Medium–High | Low–Medium | Medium | Medium |
| **Best for** | Prototyping, ML/AI, scripts | Enterprise, Spring shops | Full-stack JS teams | Infra, CLI, performance | .NET shops, Azure |
| **Lines of code** ¹ | ~80 | ~150 | ~100 | ~130 | ~110 |

¹ *Approximate lines for a complete GitHub Issues MCP server with 3 tools, 1 resource, and 1 prompt.*

---

## 3.6 Performance & Deployment Characteristics

| Metric | Python | Java | TypeScript | Go | C# |
|---|---|---|---|---|---|
| **Startup time** | ~200 ms | ~2–4 s | ~300 ms | **~50 ms** | ~500 ms |
| **Memory at idle** | ~30 MB | ~150 MB | ~50 MB | **~10 MB** | ~60 MB |
| **Container image** | ~150 MB | ~300 MB | ~200 MB | **~15 MB** | ~200 MB |
| **Cold start (serverless)** | Moderate | Slow (without GraalVM) | Moderate | **Fast** | Moderate |
| **Binary distribution** | Requires runtime | Requires JRE | Requires Node.js | **Single binary** | Requires .NET runtime |
| **Cross-compilation** | N/A (interpreted) | JVM portable | N/A (interpreted) | **`GOOS`/`GOARCH`** | `dotnet publish -r` RIDs |

### Key Observations

- **Go** dominates deployment metrics — smallest images, fastest startup, single binary
- **Java** has the highest overhead but offers GraalVM native-image as an escape hatch
- **Python** and **TypeScript** are middle-ground: easy to develop, moderate deployment cost
- **C#** with ahead-of-time (AOT) compilation can approach Go-like startup times
- For **stdio-based local tools**, startup time matters most (invoked per-session)
- For **HTTP-based shared servers**, memory and throughput matter more

---

## 3.7 When to Choose Each Language

### 🐍 Choose Python when:

- **Rapid prototyping** — fewest lines of code, fastest time-to-working-server
- **Data science / ML integration** — need pandas, numpy, scikit-learn, or LLM libraries
- **Team already uses Python** — minimize context switching
- **Internal tools** — where deployment complexity is acceptable
- **Learning MCP** — lowest barrier to entry

### ☕ Choose Java when:

- **Enterprise environment** — existing Spring Boot microservices
- **Strong compile-time safety** — annotation-driven, caught-at-build errors
- **Rich DI ecosystem** — Spring IoC, AOP, security, actuator
- **Team already uses Java/Spring** — leverage existing expertise
- **Compliance requirements** — mature logging, auditing, observability frameworks

### 📘 Choose TypeScript when:

- **Full-stack JS/TS teams** — one language across frontend and backend
- **Zod validation** — compile-time types + runtime validation from single source
- **Web-first culture** — familiar Express/Hono/Fastify patterns
- **Reference implementations** — TypeScript SDK is the closest to the MCP spec
- **Bun/Deno interest** — exploring alternative runtimes

### 🐹 Choose Go when:

- **Performance-critical** — lowest latency, smallest memory footprint
- **Minimal container footprint** — 15 MB scratch images
- **Infrastructure / DevOps tooling** — natural fit alongside kubectl, terraform
- **Single-binary distribution** — no runtime dependencies
- **Cross-platform CLI tools** — compile for any OS/arch with `GOOS`/`GOARCH`

### 💜 Choose C# when:

- **Microsoft / .NET ecosystem** — existing ASP.NET Core services
- **Enterprise Windows environments** — Active Directory, IIS, Windows Services
- **Azure-first deployment** — tight integration with Azure SDKs
- **Visual Studio workflow** — rich IDE tooling and debugging
- **AOT compilation** — when you need Go-like performance from .NET

---

## 3.8 Multi-Language Architecture Patterns

Real-world MCP deployments often use **multiple languages** together.

### Pattern 1: Polyglot MCP Fleet

```
┌─────────────────────────────────────────────┐
│              GitHub Copilot                  │
│         (or other MCP Client)               │
├──────┬──────┬──────┬──────┬─────────────────┤
│      │      │      │      │                 │
▼      ▼      ▼      ▼      ▼                 │
Python  Go    Java   C#    TypeScript          │
MCP     MCP   MCP    MCP   MCP                │
Server  Server Server Server Server           │
(ML)   (Infra) (Biz) (Azure)(Frontend)        │
└──────┴──────┴──────┴──────┴─────────────────┘
```

Each server is built in the language best suited for its domain:
- **Python** for ML model serving and data pipelines
- **Go** for infrastructure tooling (Kubernetes, cloud APIs)
- **Java** for business logic with Spring ecosystem
- **C#** for Azure services and .NET integrations
- **TypeScript** for frontend tooling and web APIs

### Pattern 2: Gateway + Backends

```
┌──────────────┐
│  MCP Client  │
└──────┬───────┘
       │
       ▼
┌──────────────┐
│  Go Gateway  │  ← Fast routing, auth, rate limiting
│  MCP Server  │
└──┬───┬───┬───┘
   │   │   │
   ▼   ▼   ▼
  Python Java C#    ← Domain-specific backends
  APIs   APIs APIs
```

A lightweight Go MCP server acts as a gateway, routing tool calls to domain-specific backends in other languages.

### Pattern 3: Prototype → Production Migration

```
Phase 1: Prototype (Python)
  └─ Validate idea with FastMCP in ~80 lines

Phase 2: Harden (TypeScript or Java)
  └─ Add type safety, validation, error handling

Phase 3: Optimize (Go or C#)
  └─ Minimize resource usage for production deployment
```

Start with the fastest-to-develop language, then migrate to the best-fit production language once requirements are clear.

---

## 3.9 Key Takeaways

| If you need... | Choose |
|---|---|
| Fastest prototype | 🐍 Python |
| Smallest deployment | 🐹 Go |
| Strongest type safety + runtime validation | 📘 TypeScript (Zod) |
| Enterprise Spring ecosystem | ☕ Java |
| .NET / Azure integration | 💜 C# |
| Best performance (latency + memory) | 🐹 Go |
| ML / data science integration | 🐍 Python |
| Reference MCP implementation | 📘 TypeScript |
| Single-binary distribution | 🐹 Go |
| Lowest learning curve | 🐍 Python |

> **Bottom line:** There is no single "best" language for MCP servers. Choose based on your team's expertise, deployment requirements, and the domain your server operates in. The MCP protocol is language-agnostic by design — that's the whole point.

---

## Exercise: Compare Notes

You've already completed Module 2 in your chosen language. Now:

1. **Pair up** with someone who used a different language
2. **Walk through** your implementations side by side
3. **Identify** three differences that surprised you
4. **Discuss** which language you'd choose for your next MCP project and why

### Comparison Worksheet

For each of these, compare your implementation with your partner's:

| Question | Your Language | Partner's Language |
|---|---|---|
| How many lines of code total? | | |
| How are tool descriptions defined? | | |
| How is the GitHub token configured? | | |
| How does error handling work? | | |
| What does the container setup look like? | | |
| What was the hardest part? | | |

---

## Next Steps

| Direction | Module |
|---|---|
| **Enhance Copilot behavior** | → [Module 4: GitHub Copilot Enhancements](module4-ghcp-enhancements.md) |
| **Review a specific language** | → Return to any [Module 2](module2-python-fastmcp.md) variant |
| **Hands-on with Java** | → [Module 3: Java + Spring AI MCP](module3-java-spring-ai-mcp.md) (deep dive) |
