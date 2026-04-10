# Module 2: Build Your First MCP Server — C# / .NET

> **Duration:** 90 minutes | **Type:** Hands-on Lab

## Learning Objectives

After completing this module, participants will be able to:

- Set up a C# MCP server project using the ModelContextProtocol NuGet packages
- Implement Tools using `[McpServerTool]` attributes with dependency injection
- Configure VS Code to discover and connect to the server
- Test and debug servers with GitHub Copilot Chat and MCP Inspector

---

## 2.1 The C# MCP SDK

### Overview

The **ModelContextProtocol** SDK is the official C# / .NET library for building MCP servers (and clients). It is developed as an open-source project with collaboration from Microsoft, providing deep integration with the .NET hosting model, dependency injection, and ASP.NET Core.

Think of it this way:

| HTTP World | MCP World |
|---|---|
| ASP.NET Core Minimal APIs | **ModelContextProtocol SDK** |
| `[HttpGet]` / `app.MapGet()` | `[McpServerTool]` attribute |
| Request/Response model | JSON-RPC messages over stdio or HTTP |
| OpenAPI schema generation | **JSON Schema generation from C# types** |

### Why C# for MCP?

Without the SDK, building an MCP server would mean manually handling JSON-RPC messages, constructing JSON Schema for every tool parameter, managing protocol lifecycle events, and serializing responses. The ModelContextProtocol SDK abstracts all of this:

```
Without the SDK:                        With the SDK:

┌──────────────────────────┐            ┌────────────────────────────────────┐
│  Parse JSON-RPC messages │            │  [McpServerToolType]               │
│  Build JSON Schema       │            │  public static class MyTools       │
│  Handle lifecycle events │     →      │  {                                 │
│  Route to handlers       │            │    [McpServerTool]                 │
│  Serialize responses     │            │    public static string Greet(     │
│  Error wrapping          │            │        [Description("Name")]       │
│  ...100s of lines...     │            │        string name) => $"Hi {name}!";
└──────────────────────────┘            │  }                                 │
                                        └────────────────────────────────────┘
```

### Three NuGet Packages

The SDK is split into three packages to match your needs:

| Package | Purpose | When to Use |
|---|---|---|
| `ModelContextProtocol.Core` | Minimal core — types, interfaces, base abstractions | Building custom frameworks on top of MCP |
| `ModelContextProtocol` | Standard package — DI integration, auto-discovery, attribute-based registration | **Most projects (start here)** |
| `ModelContextProtocol.AspNetCore` | ASP.NET Core integration — HTTP/SSE transport | Production HTTP-based servers |

### Key Features

- **Attribute-based API** — Define tools with `[McpServerTool]` and group them with `[McpServerToolType]`
- **Automatic JSON Schema generation** — C# types and `[Description]` attributes are converted to JSON Schema
- **Deep DI integration** — Services registered in `IServiceCollection` are auto-injected as tool method parameters
- **Generic Host support** — Built on `Microsoft.Extensions.Hosting` for structured startup, logging, and configuration
- **Async-first** — Full `async/await` with `CancellationToken` support throughout

### Minimal Example

Here is a complete, working MCP server:

```csharp
using Microsoft.Extensions.Hosting;
using ModelContextProtocol.Server;
using System.ComponentModel;

var builder = Host.CreateApplicationBuilder(args);
builder.Services
    .AddMcpServer()
    .WithStdioServerTransport()
    .WithToolsFromAssembly();

await builder.Build().RunAsync();

[McpServerToolType]
public static class MathTools
{
    [McpServerTool, Description("Add two numbers together.")]
    public static int Add(int a, int b) => a + b;
}
```

That's it. The SDK handles JSON-RPC transport, schema generation, error wrapping, and protocol negotiation — you just write C# methods.

---

## 2.2 Project Setup

### Creating a New Project

```bash
# Create a new console application
dotnet new console -n github-issues-mcp
cd github-issues-mcp

# Add the MCP SDK package
dotnet add package ModelContextProtocol

# Optional: if you plan to use HTTP transport later
dotnet add package ModelContextProtocol.AspNetCore
```

### Understanding the `.csproj` File

The project file targets .NET 9.0 with nullable reference types enabled:

```xml
<Project Sdk="Microsoft.NET.Sdk">

  <PropertyGroup>
    <OutputType>Exe</OutputType>
    <TargetFramework>net9.0</TargetFramework>
    <Nullable>enable</Nullable>
    <ImplicitUsings>enable</ImplicitUsings>
  </PropertyGroup>

  <ItemGroup>
    <PackageReference Include="ModelContextProtocol" Version="0.1.0-preview.12" />
  </ItemGroup>

</Project>
```

> **📝 Note:** The SDK is in preview. Version numbers will change. Always check [NuGet](https://www.nuget.org/packages/ModelContextProtocol) for the latest version.

### `Program.cs` — The Entry Point

The entry point uses the .NET Generic Host pattern — the same pattern used by ASP.NET Core, Worker Services, and other modern .NET applications:

```csharp
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Hosting;
using ModelContextProtocol.Server;

var builder = Host.CreateApplicationBuilder(args);

builder.Services
    .AddMcpServer(options =>
    {
        options.ServerInfo = new()
        {
            Name = "github-issues-csharp",
            Version = "1.0.0"
        };
    })
    .WithStdioServerTransport()
    .WithToolsFromAssembly();

await builder.Build().RunAsync();
```

### How the Host Pattern Works

```
┌─────────────────────────────────────────────────────┐
│            Host.CreateApplicationBuilder             │
│                                                     │
│  ┌───────────────────────────────────────────────┐  │
│  │  IServiceCollection (Dependency Injection)    │  │
│  │                                               │  │
│  │  ┌─────────────────────────────────────────┐  │  │
│  │  │  .AddMcpServer(options => { ... })      │  │  │
│  │  │    → Registers MCP server services      │  │  │
│  │  │                                         │  │  │
│  │  │  .WithStdioServerTransport()            │  │  │
│  │  │    → Configures stdin/stdout transport  │  │  │
│  │  │                                         │  │  │
│  │  │  .WithToolsFromAssembly()               │  │  │
│  │  │    → Scans for [McpServerTool] methods  │  │  │
│  │  └─────────────────────────────────────────┘  │  │
│  │                                               │  │
│  │  Additional services (HttpClient, etc.)       │  │
│  └───────────────────────────────────────────────┘  │
│                                                     │
│  builder.Build().RunAsync()                         │
│    → Starts the host, begins listening on stdio     │
└─────────────────────────────────────────────────────┘
```

### Registering Additional Services

You can register any service in the DI container and it will be automatically available to your tool methods:

```csharp
var builder = Host.CreateApplicationBuilder(args);

// Register your own services
builder.Services.AddHttpClient<GitHubClient>(client =>
{
    client.BaseAddress = new Uri("https://api.github.com");
    client.DefaultRequestHeaders.Add("User-Agent", "MCP-Server");
    client.DefaultRequestHeaders.Add("Authorization",
        $"Bearer {Environment.GetEnvironmentVariable("GITHUB_TOKEN")}");
});

// Register the MCP server
builder.Services
    .AddMcpServer(options =>
    {
        options.ServerInfo = new()
        {
            Name = "github-issues-csharp",
            Version = "1.0.0"
        };
    })
    .WithStdioServerTransport()
    .WithToolsFromAssembly();

await builder.Build().RunAsync();
```

### Environment Variables

Sensitive values like API tokens should **never** be hardcoded. Use environment variables:

```bash
# Set your GitHub token
export GITHUB_TOKEN=ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

Access them in your code:

```csharp
var token = Environment.GetEnvironmentVariable("GITHUB_TOKEN")
    ?? throw new InvalidOperationException("GITHUB_TOKEN not set");
```

### Running the Server

```bash
# Run with dotnet CLI
dotnet run --project .
```

When you run the server, it starts listening on **stdio** by default — it reads JSON-RPC messages from stdin and writes responses to stdout. You won't see any visible output; the server is waiting for an MCP client (like VS Code) to connect.

---

## 2.3 Implementing Tools

Tools are the most important MCP primitive. They are **actions** that the LLM can invoke — functions that do something and return a result.

### The `[McpServerToolType]` and `[McpServerTool]` Attributes

To expose C# methods as MCP tools, you use two attributes:

- **`[McpServerToolType]`** — Applied to a class to mark it as containing tool methods
- **`[McpServerTool]`** — Applied to individual methods to expose them as MCP tools

```csharp
using ModelContextProtocol.Server;
using System.ComponentModel;

[McpServerToolType]
public static class GitHubIssueTools
{
    [McpServerTool, Description("List issues in a GitHub repository.")]
    public static async Task<string> ListIssues(
        GitHubClient gitHubClient,
        [Description("Repository owner (e.g. \"octocat\")")] string owner,
        [Description("Repository name (e.g. \"Hello-World\")")] string repo,
        [Description("Filter by state: open, closed, or all")] string state = "open",
        [Description("Maximum number of issues to return")] int limit = 10,
        CancellationToken cancellationToken = default)
    {
        var issues = await gitHubClient.ListIssuesAsync(
            owner, repo, state, limit, cancellationToken);

        return System.Text.Json.JsonSerializer.Serialize(issues);
    }
}
```

### How Tool Discovery Works

1. **Assembly scanning** — `.WithToolsFromAssembly()` scans for classes marked with `[McpServerToolType]`
2. **Method discovery** — Within those classes, methods marked with `[McpServerTool]` are collected
3. **Schema generation** — C# parameter types and `[Description]` attributes are converted to JSON Schema
4. **DI injection** — Parameters whose types are registered in DI (like `GitHubClient`) are injected automatically; remaining parameters become the tool's input schema
5. **Registration** — Tools are registered with the MCP server and exposed via `tools/list`

### The `[Description]` Attribute

`[Description]` from `System.ComponentModel` provides metadata for both the tool itself and each parameter — this is what the LLM reads to understand your tool:

```csharp
[McpServerTool, Description("Get detailed information about a specific issue.")]
public static async Task<string> GetIssue(
    GitHubClient gitHubClient,
    [Description("Repository owner")] string owner,
    [Description("Repository name")] string repo,
    [Description("The issue number to retrieve")] int issueNumber,
    CancellationToken cancellationToken = default)
{
    var issue = await gitHubClient.GetIssueAsync(
        owner, repo, issueNumber, cancellationToken);

    return System.Text.Json.JsonSerializer.Serialize(issue);
}
```

The generated JSON Schema for this tool looks like:

```json
{
  "name": "GetIssue",
  "description": "Get detailed information about a specific issue.",
  "inputSchema": {
    "type": "object",
    "properties": {
      "owner": {
        "type": "string",
        "description": "Repository owner"
      },
      "repo": {
        "type": "string",
        "description": "Repository name"
      },
      "issueNumber": {
        "type": "integer",
        "description": "The issue number to retrieve"
      }
    },
    "required": ["owner", "repo", "issueNumber"]
  }
}
```

Notice: `GitHubClient` and `CancellationToken` do **not** appear in the schema — the SDK recognizes DI services and cancellation tokens and excludes them automatically.

### Dependency Injection in Tool Methods

This is one of the most powerful features of the C# SDK. Any service registered in the DI container can be added as a parameter to your tool method, and the SDK injects it automatically:

```csharp
// In Program.cs — register services
builder.Services.AddHttpClient<GitHubClient>();
builder.Services.AddSingleton<IssueFormatter>();

// In your tool — DI services are injected, not part of the schema
[McpServerTool, Description("List issues in a GitHub repository.")]
public static async Task<string> ListIssues(
    GitHubClient gitHubClient,          // ← Injected from DI
    IssueFormatter formatter,            // ← Injected from DI
    [Description("Owner")] string owner, // ← Part of tool input schema
    [Description("Repo")] string repo,   // ← Part of tool input schema
    CancellationToken cancellationToken = default)  // ← Auto-handled
{
    var issues = await gitHubClient.ListIssuesAsync(owner, repo, cancellationToken);
    return formatter.Format(issues);
}
```

The SDK distinguishes between:

| Parameter Type | Behavior |
|---|---|
| Registered DI service (`GitHubClient`) | Injected from `IServiceProvider` — not in schema |
| `CancellationToken` | Provided by the host — not in schema |
| `ILogger<T>` | Injected from logging infrastructure — not in schema |
| Everything else (`string`, `int`, etc.) | Included in tool input schema |

### Return Types

Tool methods can return several types:

```csharp
// Return string — auto-wrapped as text content
[McpServerTool, Description("Greet someone.")]
public static string Greet([Description("Name")] string name)
    => $"Hello, {name}!";

// Return Task<string> — async version, same wrapping
[McpServerTool, Description("List issues.")]
public static async Task<string> ListIssues(
    GitHubClient client,
    [Description("Owner")] string owner,
    [Description("Repo")] string repo,
    CancellationToken ct = default)
{
    var issues = await client.ListIssuesAsync(owner, repo, ct);
    return JsonSerializer.Serialize(issues);
}

// Return McpToolResult — full control over content type and metadata
[McpServerTool, Description("Get raw issue data.")]
public static async Task<McpToolResult> GetIssueRaw(
    GitHubClient client,
    [Description("Owner")] string owner,
    [Description("Repo")] string repo,
    [Description("Issue number")] int issueNumber,
    CancellationToken ct = default)
{
    var issue = await client.GetIssueAsync(owner, repo, issueNumber, ct);
    return McpToolResult.Text(JsonSerializer.Serialize(issue));
}
```

| Return Type | Behavior |
|---|---|
| `string` | Auto-wrapped as text content |
| `Task<string>` | Awaited, then wrapped as text content |
| `McpToolResult` | Used directly — full control over content |
| `Task<McpToolResult>` | Awaited, then used directly |

### Error Handling

**Do not let tools crash.** An unhandled exception disrupts the JSON-RPC connection. Catch exceptions and return error information:

```csharp
[McpServerTool, Description("Get details of a single GitHub issue.")]
public static async Task<string> GetIssue(
    GitHubClient client,
    [Description("Repository owner")] string owner,
    [Description("Repository name")] string repo,
    [Description("Issue number")] int issueNumber,
    CancellationToken ct = default)
{
    try
    {
        var issue = await client.GetIssueAsync(owner, repo, issueNumber, ct);
        return JsonSerializer.Serialize(issue);
    }
    catch (HttpRequestException ex)
    {
        return $"Error: Failed to get issue #{issueNumber} — {ex.Message}";
    }
}
```

### Complete Tool Class

Here is the full `GitHubIssueTools` class with all four tools:

```csharp
using ModelContextProtocol.Server;
using System.ComponentModel;
using System.Text.Json;

[McpServerToolType]
public static class GitHubIssueTools
{
    [McpServerTool, Description("List issues in a GitHub repository.")]
    public static async Task<string> ListIssues(
        GitHubClient gitHubClient,
        [Description("Repository owner (username or org)")] string owner,
        [Description("Repository name")] string repo,
        [Description("Filter by state: open, closed, or all")] string state = "open",
        [Description("Maximum number of issues to return")] int limit = 10,
        CancellationToken ct = default)
    {
        var issues = await gitHubClient.ListIssuesAsync(owner, repo, state, limit, ct);
        return JsonSerializer.Serialize(issues);
    }

    [McpServerTool, Description("Get detailed information about a specific issue.")]
    public static async Task<string> GetIssue(
        GitHubClient gitHubClient,
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo,
        [Description("Issue number")] int issueNumber,
        CancellationToken ct = default)
    {
        var issue = await gitHubClient.GetIssueAsync(owner, repo, issueNumber, ct);
        return JsonSerializer.Serialize(issue);
    }

    [McpServerTool, Description("Create a new issue in a GitHub repository.")]
    public static async Task<string> CreateIssue(
        GitHubClient gitHubClient,
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo,
        [Description("Issue title")] string title,
        [Description("Issue body in Markdown")] string body = "",
        [Description("Comma-separated label names")] string? labels = null,
        CancellationToken ct = default)
    {
        var labelList = labels?.Split(',', StringSplitOptions.TrimEntries).ToList()
            ?? new List<string>();
        var issue = await gitHubClient.CreateIssueAsync(
            owner, repo, title, body, labelList, ct);
        return JsonSerializer.Serialize(issue);
    }

    [McpServerTool, Description("Search for issues using GitHub search syntax.")]
    public static async Task<string> SearchIssues(
        GitHubClient gitHubClient,
        [Description("Search query (e.g. 'memory leak repo:owner/repo')")] string query,
        CancellationToken ct = default)
    {
        var results = await gitHubClient.SearchIssuesAsync(query, ct);
        return JsonSerializer.Serialize(results);
    }
}
```

---

## 2.4 Implementing Resources

Resources provide **read-only context** that the LLM can access. While tools perform actions, resources supply information — project metadata, configuration, documentation, or any reference data the LLM might need.

### Resource Registration Pattern

In the C# SDK, resources are registered via the MCP server builder using delegates or by implementing resource handlers:

```csharp
builder.Services
    .AddMcpServer(options =>
    {
        options.ServerInfo = new() { Name = "github-issues-csharp", Version = "1.0.0" };
    })
    .WithStdioServerTransport()
    .WithToolsFromAssembly()
    .WithResources();  // Enable resource support
```

### Defining Resources with Handlers

Resources return formatted data that provides context to the LLM:

```csharp
using ModelContextProtocol.Server;
using System.ComponentModel;

[McpServerToolType]
public static class GitHubResources
{
    [McpServerTool, Description(
        "Get repository metadata including name, description, "
        + "language, stars, forks, and open issues count.")]
    public static async Task<string> GetRepoInfo(
        GitHubClient gitHubClient,
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo,
        CancellationToken ct = default)
    {
        var data = await gitHubClient.GetRepoAsync(owner, repo, ct);

        return $"""
            # {data.FullName}

            **Description:** {data.Description ?? "No description"}
            **Language:** {data.Language ?? "Not specified"}
            **Stars:** {data.Stars} | **Forks:** {data.Forks} | **Open Issues:** {data.OpenIssues}
            **Default Branch:** {data.DefaultBranch}
            **URL:** {data.HtmlUrl}
            """;
    }

    [McpServerTool, Description(
        "Get available labels for a GitHub repository "
        + "with their names, colors, and descriptions.")]
    public static async Task<string> GetLabels(
        GitHubClient gitHubClient,
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo,
        CancellationToken ct = default)
    {
        var labels = await gitHubClient.ListLabelsAsync(owner, repo, ct);

        if (labels.Count == 0)
            return $"No labels found for {owner}/{repo}";

        var lines = labels.Select(l =>
            $"- **{l.Name}** (#{l.Color}){(l.Description is not null ? $" — {l.Description}" : "")}");

        return $"Labels for {owner}/{repo}:\n{string.Join("\n", lines)}";
    }
}
```

### Why Return Formatted Strings?

- **LLMs consume text** — A human-readable, structured text format is often more useful than raw JSON
- **Control over formatting** — You decide exactly what the LLM sees
- **Reduced token usage** — Curated text is typically more concise than full API responses
- **Markdown works well** — LLMs understand Markdown and it produces readable results

### Resource-like vs Action-like Methods

Even though both use `[McpServerTool]`, they differ in **design intent**:

| Aspect | Resource-like Methods | Action-like Methods |
|---|---|---|
| **Purpose** | Provide context / read-only data | Perform operations with side effects |
| **Side effects** | None | Creates, updates, or deletes data |
| **Return format** | Formatted `string` for LLM consumption | Structured JSON for processing |
| **Naming** | `GetRepoInfo`, `GetLabels` | `CreateIssue`, `SearchIssues` |

> **💡 Tip:** Use "Get" / "List" prefixes for resource-like methods and action verbs for tool methods. This helps both the LLM and human developers understand the intent.

---

## 2.5 Implementing Prompts

Prompts are **reusable instruction templates** that encode domain expertise. They guide the LLM through multi-step workflows, ensuring consistent, high-quality results.

### Prompt Template Pattern

In the C# SDK, prompts can be implemented as tool methods that return structured instruction text:

```csharp
[McpServerToolType]
public static class IssueTriagePrompts
{
    [McpServerTool, Description(
        "Generate a prompt that guides systematic triage "
        + "of GitHub issues for a repository.")]
    public static string TriageIssues(
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo)
    {
        return $"""
            You are an experienced GitHub issue triage assistant. Your task is to
            analyze and triage open issues in the repository {owner}/{repo}.

            Follow this systematic process:

            1. **Gather Context**
               - Use the GetRepoInfo tool to understand the repository.
               - Use the GetLabels tool to see what labels are available.
               - Use the ListIssues tool to fetch open issues.

            2. **For Each Issue, Determine:**
               a) **Priority Level** — one of:
                  - 🔴 Critical: Security, data loss, complete breakage
                  - 🟠 High: Major bugs, important features
                  - 🟡 Medium: Minor bugs, moderate improvements
                  - 🟢 Low: Cosmetic, nice-to-have

               b) **Issue Type** — classify as:
                  - 🐛 Bug Report
                  - ✨ Feature Request
                  - ❓ Question / Support
                  - 📝 Documentation
                  - 🔧 Maintenance / Chore

               c) **Suggested Labels** from available labels
               d) **Summary** — one-line summary

            3. **Produce a Triage Report** as a Markdown table.
            """;
    }
}
```

### Why Prompt Templates Matter

Prompt templates encapsulate domain expertise:

1. **Consistency** — every triage follows the same process
2. **Reusability** — any user can invoke the prompt without knowing the workflow
3. **Composability** — the prompt references other tools (`GetRepoInfo`, `GetLabels`, `ListIssues`), creating a multi-step workflow
4. **Maintainability** — update the triage process in one place

### Designing Effective Prompts

Good MCP prompts share these characteristics:

| Principle | Description |
|---|---|
| **Role assignment** | Tell the LLM who it should act as |
| **Clear instructions** | Numbered steps the LLM should follow |
| **Tool references** | Explicitly mention which tools to use and how |
| **Output format** | Specify the expected output structure (table, list, report) |
| **Domain knowledge** | Encode expertise the LLM might not have (priority definitions, triage criteria) |

---

## 2.6 Transport Configuration

### Stdio Transport (Local Development)

The default and simplest transport — the server communicates via standard input/output. MCP clients launch the process and pipe JSON-RPC messages through stdin/stdout:

```csharp
builder.Services
    .AddMcpServer()
    .WithStdioServerTransport()    // ← stdin/stdout
    .WithToolsFromAssembly();
```

This is the recommended transport for:
- Local development and testing
- VS Code / GitHub Copilot integration
- Single-user scenarios

### HTTP Transport (Remote / Production)

For remote or multi-client scenarios, use HTTP transport via the `ModelContextProtocol.AspNetCore` package:

```csharp
// Requires: dotnet add package ModelContextProtocol.AspNetCore

using ModelContextProtocol.AspNetCore;

var builder = WebApplication.CreateBuilder(args);

builder.Services
    .AddMcpServer(options =>
    {
        options.ServerInfo = new()
        {
            Name = "github-issues-csharp",
            Version = "1.0.0"
        };
    })
    .WithToolsFromAssembly();

var app = builder.Build();

app.MapMcp();   // ← Maps the MCP endpoint (default: /mcp)

app.Run();
```

> **📝 Note:** When using HTTP transport, the project SDK changes from `Microsoft.NET.Sdk` to `Microsoft.NET.Sdk.Web`, and the output type changes from a console app to a web app.

### Transport Comparison

| Aspect | Stdio | HTTP |
|---|---|---|
| **Package** | `ModelContextProtocol` | `ModelContextProtocol.AspNetCore` |
| **Builder** | `Host.CreateApplicationBuilder` | `WebApplication.CreateBuilder` |
| **Registration** | `.WithStdioServerTransport()` | `app.MapMcp()` |
| **Use case** | Local / single client | Remote / multi-client / production |
| **Client config** | `"type": "stdio"` | `"type": "http"` |
| **Authentication** | Process-level | ASP.NET Core middleware (JWT, API keys, etc.) |
| **Scaling** | Single process | Standard web scaling patterns |

### ASP.NET Core Integration

The HTTP transport leverages the full ASP.NET Core pipeline, so you can add authentication, CORS, logging middleware, and health checks:

```csharp
var builder = WebApplication.CreateBuilder(args);

builder.Services.AddAuthentication().AddJwtBearer();
builder.Services.AddAuthorization();

builder.Services
    .AddMcpServer()
    .WithToolsFromAssembly();

var app = builder.Build();

app.UseAuthentication();
app.UseAuthorization();
app.MapMcp().RequireAuthorization();  // ← Protected MCP endpoint

app.Run();
```

---

## 2.7 VS Code Configuration

### The `.vscode/mcp.json` File

VS Code discovers MCP servers through a configuration file at `.vscode/mcp.json` in your workspace:

```json
{
  "servers": {
    "github-issues-csharp": {
      "type": "stdio",
      "command": "dotnet",
      "args": ["run", "--project", "exercises/02-github-issues-csharp/starter"],
      "env": {
        "GITHUB_TOKEN": "${env:GITHUB_TOKEN}"
      }
    }
  }
}
```

### Configuration Breakdown

| Field | Description | Example |
|---|---|---|
| `type` | Transport protocol | `"stdio"` or `"http"` |
| `command` | Executable to run | `"dotnet"` |
| `args` | Command-line arguments | `["run", "--project", "."]` |
| `env` | Environment variables | `{"GITHUB_TOKEN": "..."}` |

### HTTP Transport Configuration

For servers using HTTP transport:

```json
{
  "servers": {
    "github-issues-csharp-remote": {
      "type": "http",
      "url": "http://localhost:5000/mcp"
    }
  }
}
```

### Verifying the Connection

After configuring `.vscode/mcp.json`:

1. **Open Copilot Chat** — Press `Ctrl+Shift+I` (or `Cmd+Shift+I` on macOS)
2. **Check for the MCP tools indicator** — Look for the 🔧 icon in the chat input. Click it to see discovered tools
3. **Test a tool call** — Ask Copilot: *"List the open issues in octocat/Hello-World"*

### Debugging Connection Issues

If your tools don't appear:

| Symptom | Likely Cause | Fix |
|---|---|---|
| No tools appear | Server not starting | Run `dotnet run --project .` manually to check for errors |
| Tools appear but fail | Missing env vars | Verify `GITHUB_TOKEN` is set |
| "Connection refused" | Wrong port or URL | Check the server is running and the URL matches |
| Startup is slow | .NET build on first run | Pre-build with `dotnet build`, then use `dotnet run --no-build` |
| Build output in stdio | Console logging to stdout | Ensure logging goes to stderr (see Best Practices) |

### Testing with MCP Inspector

The MCP Inspector provides an interactive UI to test your server:

```bash
npx @modelcontextprotocol/inspector dotnet run --project .
```

In the Inspector:

1. **Tools tab** — See all registered tools with their JSON schemas
2. **Call a tool** — Fill in parameters and execute
3. **Messages tab** — Inspect the raw JSON-RPC request/response pairs
4. Verify each tool works correctly before connecting from VS Code

> **💡 Tip:** Keep the Inspector open alongside VS Code during development. Test your changes in the Inspector first (fast feedback), then verify with Copilot Chat (end-to-end).

---

## 2.8 Comparison: C# vs Java Spring AI

### Detailed Comparison Table

| Aspect | C# / .NET | Java / Spring AI MCP |
|---|---|---|
| **Tool registration** | `[McpServerTool]` attribute | `@Tool` annotation on Spring bean methods |
| **Tool grouping** | `[McpServerToolType]` on static class | `@Service` / `@Component` on class |
| **Parameter docs** | `[Description("...")]` attribute | `@ToolParam(description = "...")` |
| **Resource registration** | `[McpServerTool]` (resource-like methods) | `@Tool` (resource-like methods) |
| **Prompt registration** | `[McpServerTool]` returning prompt text | `@Tool` returning prompt text |
| **Dependency injection** | `IServiceCollection` / Generic Host | Spring IoC container (`@Service`, `@Autowired`) |
| **DI in tools** | Auto-injected as method parameters | Constructor injection on bean |
| **Async model** | `async/await` + `CancellationToken` | Blocking (standard) or Reactive (WebFlux) |
| **Configuration** | `appsettings.json` / code-based | `application.yml` + `@Configuration` beans |
| **Build tool** | `dotnet` CLI / MSBuild | Maven / Gradle |
| **Startup time** | ~1–2 seconds | ~3–5 seconds (JVM cold start) |
| **Type safety** | Compile-time (strong typing + nullable) | Compile-time (compiler catches type errors) |
| **Transport** | stdio + ASP.NET Core HTTP | stdio + Spring Web HTTP |
| **Testing** | xUnit / NUnit + `Microsoft.Extensions.Hosting.Testing` | JUnit 5 + Spring Boot Test |
| **Deployment** | Self-contained exe / container / native AOT | JAR / container / native image (GraalVM) |

### Side-by-Side: Tool Definition

**C# (.NET):**

```csharp
[McpServerTool, Description("List issues in a GitHub repository.")]
public static async Task<string> ListIssues(
    GitHubClient client,
    [Description("Repository owner")] string owner,
    [Description("Repository name")] string repo,
    [Description("Filter by state")] string state = "open",
    CancellationToken ct = default)
{
    var issues = await client.ListIssuesAsync(owner, repo, state, ct);
    return JsonSerializer.Serialize(issues);
}
```

**Java (Spring AI MCP):**

```java
@Tool(description = "List issues in a GitHub repository")
public List<Map<String, Object>> listIssues(
        @ToolParam(description = "Repository owner") String owner,
        @ToolParam(description = "Repository name") String repo,
        @ToolParam(description = "Filter by state") String state,
        @ToolParam(description = "Max issues to return") int limit) {
    return gitHubClient.listIssues(owner, repo, state, limit);
}
```

> **🔍 Key differences:**
> - C# uses `[Description]` from `System.ComponentModel`; Java uses `@ToolParam`
> - C# injects DI services as method parameters (static methods); Java uses constructor injection (instance methods on beans)
> - C# has built-in `CancellationToken` support; Java uses thread interruption or reactive patterns
> - C# tools are typically `static` methods; Java tools are instance methods on Spring-managed beans

### Side-by-Side: Server Bootstrap

**C# (.NET):**

```csharp
var builder = Host.CreateApplicationBuilder(args);
builder.Services
    .AddMcpServer(options => {
        options.ServerInfo = new() { Name = "my-server", Version = "1.0.0" };
    })
    .WithStdioServerTransport()
    .WithToolsFromAssembly();
await builder.Build().RunAsync();
```

**Java (Spring AI MCP):**

```java
@SpringBootApplication
public class McpServerApplication {
    public static void main(String[] args) {
        SpringApplication.run(McpServerApplication.class, args);
    }
}
// + application.yml with spring.ai.mcp.server.name / version
// + McpServerConfig with ToolCallbackProvider bean
```

> **🔍 Key difference:** C# configures everything in code with a fluent builder API. Java relies on auto-configuration with `application.yml` properties and explicit `@Configuration` classes to register tool beans.

### When to Choose Which?

| Choose C# / .NET When... | Choose Java / Spring AI When... |
|---|---|
| Your team already uses .NET / ASP.NET Core | Your team is in a Java / Spring Boot shop |
| You want auto-DI in static tool methods | You prefer constructor-based DI on beans |
| You need native AOT compilation | You want the broader Spring AI ecosystem (models, vectors) |
| ASP.NET Core HTTP pipeline for production | Spring Boot actuator + monitoring |
| You want `async/await` + `CancellationToken` | You need reactive streams (WebFlux) |
| Existing Azure / .NET deployment infrastructure | Existing Java-based microservices |

> **💡 Bottom line:** The MCP protocol doesn't care what language your server is written in. A C# MCP server and a Java MCP server expose the same JSON-RPC interface — clients can't tell the difference. Choose the language that fits your team and infrastructure.

---

## 2.9 Best Practices

### Keep Tool Methods Static

The SDK is designed for static methods grouped in static classes. This simplifies the programming model — you don't need to manage instances:

```csharp
// ✅ Recommended — static class with static methods
[McpServerToolType]
public static class MyTools
{
    [McpServerTool, Description("Do something.")]
    public static string DoSomething([Description("Input")] string input)
        => $"Done: {input}";
}
```

### Use DI for Service Dependencies

Don't create services inside tool methods. Register them in DI and let the SDK inject them:

```csharp
// ❌ Bad — creating HttpClient inside the tool
[McpServerTool]
public static async Task<string> FetchData([Description("URL")] string url)
{
    using var client = new HttpClient();  // Don't do this
    return await client.GetStringAsync(url);
}

// ✅ Good — DI-injected service
[McpServerTool]
public static async Task<string> FetchData(
    HttpClient client,                        // Injected from DI
    [Description("URL")] string url,
    CancellationToken ct = default)
{
    return await client.GetStringAsync(url, ct);
}
```

### `[Description]` Attributes Are Crucial

The `[Description]` attributes are the **LLM's documentation**. They directly affect how well the LLM understands and uses your tools:

```csharp
// ❌ Bad — vague, no context for the LLM
[McpServerTool]
public static string GI(string o, string r, int n) => "...";

// ✅ Good — clear name, descriptive attributes, typed parameters
[McpServerTool, Description("Get details of a single GitHub issue.")]
public static async Task<string> GetIssue(
    GitHubClient client,
    [Description("Repository owner (username or organization)")] string owner,
    [Description("Repository name")] string repo,
    [Description("The issue number to retrieve")] int issueNumber,
    CancellationToken ct = default)
{
    // ...
}
```

### Use Async/Await with CancellationToken

Always use `async/await` for I/O operations and accept `CancellationToken` to support graceful cancellation:

```csharp
// ❌ Bad — blocking call, no cancellation support
[McpServerTool]
public static string ListIssues(GitHubClient client, string owner, string repo)
{
    var result = client.ListIssuesAsync(owner, repo).Result;  // Blocking!
    return JsonSerializer.Serialize(result);
}

// ✅ Good — async with CancellationToken
[McpServerTool, Description("List issues.")]
public static async Task<string> ListIssues(
    GitHubClient client,
    [Description("Owner")] string owner,
    [Description("Repo")] string repo,
    CancellationToken ct = default)
{
    var result = await client.ListIssuesAsync(owner, repo, ct);
    return JsonSerializer.Serialize(result);
}
```

### Logging to Stderr

When using stdio transport, **stdout is reserved for JSON-RPC messages**. All logging must go to stderr. The .NET Generic Host configures `ILogger` to write to stderr by default, but be careful with `Console.WriteLine`:

```csharp
// ❌ Bad — writes to stdout, corrupts JSON-RPC stream
Console.WriteLine("Processing request...");

// ✅ Good — uses ILogger (writes to stderr via Host)
[McpServerTool, Description("Process data.")]
public static string ProcessData(
    ILogger<object> logger,   // Injected from DI
    [Description("Data")] string data)
{
    logger.LogInformation("Processing: {Data}", data);
    return $"Processed: {data}";
}
```

### Keep Tools Focused

Each tool should do **one thing well**:

```csharp
// ❌ Bad — one tool trying to do everything
[McpServerTool]
public static string ManageIssues(string action, string owner, string repo, ...) { ... }

// ✅ Good — separate, focused tools
[McpServerTool, Description("List issues.")]
public static Task<string> ListIssues(...) { ... }

[McpServerTool, Description("Get issue details.")]
public static Task<string> GetIssue(...) { ... }

[McpServerTool, Description("Create a new issue.")]
public static Task<string> CreateIssue(...) { ... }
```

### Complete Project Structure

Here is the recommended structure for a C# MCP server project:

```
github-issues-mcp/
├── Program.cs                 # Host setup, DI registration, MCP configuration
├── GitHubIssueTools.cs        # [McpServerToolType] with tool methods
├── GitHubResources.cs         # Resource-like tool methods
├── IssueTriagePrompts.cs      # Prompt template methods
├── GitHubClient.cs            # HTTP client for GitHub API
├── github-issues-mcp.csproj   # Project file with NuGet references
└── .vscode/
    └── mcp.json               # VS Code MCP server configuration
```

---

## Key Takeaways

| Concept | Summary |
|---|---|
| **ModelContextProtocol SDK** | Official C# library for building MCP servers with .NET hosting integration |
| **`[McpServerTool]`** | Attribute that exposes a method as an MCP tool |
| **`[McpServerToolType]`** | Attribute that marks a class as containing MCP tools |
| **`[Description]`** | Provides descriptions for JSON Schema — the LLM's documentation |
| **DI injection** | Registered services are auto-injected into tool method parameters |
| **`WithToolsFromAssembly()`** | Scans the assembly for tool classes and registers all discovered tools |
| **Stdio vs HTTP** | Stdio for local dev; ASP.NET Core HTTP for production |
| **Same protocol, different language** | C#, Java, and Python MCP servers expose identical JSON-RPC interfaces |

### Remember These Key Points

1. **`[McpServerTool]` + `[Description]` is all you need** — The SDK handles JSON Schema generation and MCP registration
2. **DI services are auto-injected** — Register services in `IServiceCollection` and add them as tool method parameters
3. **Static methods simplify the model** — No instance management; DI handles service lifetimes
4. **`CancellationToken` is first-class** — Always accept it for async tools
5. **Logging goes to stderr** — Use `ILogger`, never `Console.WriteLine` with stdio transport
6. **The MCP protocol is language-agnostic** — Clients can't tell if your server is C#, Python, or Java

---

## Exercise

**→ [Exercise: GitHub Issues MCP Server — C#](../../exercises/02-github-issues-csharp/README.md)**

Complete the hands-on exercise to implement a GitHub Issues MCP server using C# and the ModelContextProtocol SDK. You'll implement tools, resources, and a prompt template, then test everything with the MCP Inspector and VS Code.

---

## Next Module

**→ [Module 3: Build the Same Server — Java + Spring AI MCP](./module3-java-spring-ai-mcp.md)**

In the next module, you'll build the same GitHub Issues server in Java using Spring Boot and the Spring AI MCP framework. This demonstrates one of MCP's key advantages: the protocol is language-agnostic, so clients work with any server regardless of implementation language.
