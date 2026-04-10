# Exercise 01: GitHub Issues MCP Server (C#)

Build an MCP server in C# that exposes GitHub Issues functionality as tools, allowing AI assistants to list, view, create, and search issues.

## Objectives

- Build an MCP server using the [ModelContextProtocol](https://www.nuget.org/packages/ModelContextProtocol) NuGet package
- Expose GitHub Issues operations as MCP tools
- Use dependency injection to provide a shared `GitHubClient`
- Test the server with VS Code or GitHub Copilot CLI

## Prerequisites

- [.NET 9 SDK](https://dotnet.microsoft.com/download/dotnet/9.0) or later
- A [GitHub Personal Access Token](https://github.com/settings/tokens) with `repo` scope
- VS Code with GitHub Copilot (for testing)

## Getting Started

```bash
cd exercises/01-github-issues-csharp/starter
dotnet restore
```

Set your GitHub token as an environment variable:

```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

## Project Structure

```
starter/
├── GitHubIssuesMcp.csproj   # Project file with MCP dependencies
├── Program.cs               # Entry point — configures DI and MCP server
├── GitHubClient.cs          # HTTP client for the GitHub API (provided)
├── Tools/
│   └── GitHubIssuesTools.cs # ⬅️ YOUR WORK GOES HERE
└── .vscode/
    └── mcp.json             # VS Code MCP server configuration
```

## Tasks

Open `Tools/GitHubIssuesTools.cs` and implement the four tools:

### 1. `list_issues`

List issues in a GitHub repository.

| Parameter | Type     | Default  | Description                      |
|-----------|----------|----------|----------------------------------|
| `owner`   | `string` | required | Repository owner                 |
| `repo`    | `string` | required | Repository name                  |
| `state`   | `string` | `"open"` | Filter: open, closed, or all     |
| `limit`   | `int`    | `10`     | Maximum number of issues to return|

### 2. `get_issue`

Get details of a single issue.

| Parameter     | Type     | Description          |
|---------------|----------|----------------------|
| `owner`       | `string` | Repository owner     |
| `repo`        | `string` | Repository name      |
| `issueNumber` | `int`    | Issue number         |

### 3. `create_issue`

Create a new issue.

| Parameter | Type       | Default  | Description                 |
|-----------|------------|----------|-----------------------------|
| `owner`   | `string`   | required | Repository owner            |
| `repo`    | `string`   | required | Repository name             |
| `title`   | `string`   | required | Issue title                 |
| `body`    | `string`   | `""`     | Issue body (Markdown)       |
| `labels`  | `string[]` | `null`   | Labels to apply             |

### 4. `search_issues`

Search issues and pull requests.

| Parameter | Type     | Description                          |
|-----------|----------|--------------------------------------|
| `query`   | `string` | Search query (GitHub search syntax)  |

## C# Tips

### Tool Declaration

Use `[McpServerTool]` and `[Description]` attributes:

```csharp
[McpServerTool(Name = "list_issues"), Description("List issues in a GitHub repository")]
public static async Task<string> ListIssues(
    GitHubClient github,
    [Description("Repository owner")] string owner,
    [Description("Repository name")] string repo,
    [Description("Filter: open, closed, or all")] string state = "open",
    [Description("Max issues to return")] int limit = 10)
{
    var issues = await github.ListIssuesAsync(owner, repo, state, limit);
    return JsonSerializer.Serialize(issues, new JsonSerializerOptions { WriteIndented = true });
}
```

### Key Patterns

- **DI injection**: `GitHubClient` is registered as a singleton in `Program.cs` — just add it as a method parameter and the MCP framework injects it automatically.
- **Return type**: Tools return `Task<string>` — serialize results with `JsonSerializer.Serialize()`.
- **Error handling**: Wrap each tool body in `try/catch` and return a JSON error object on failure.
- **`[McpServerToolType]`**: The class must have this attribute so the framework discovers it.

## Testing

### Build and verify

```bash
cd exercises/01-github-issues-csharp/starter
dotnet build
```

### Test with VS Code

1. Open the `starter/` folder in VS Code
2. The `.vscode/mcp.json` configures the server automatically
3. Open GitHub Copilot Chat and use the tools

### Test from the command line

```bash
export GITHUB_TOKEN="ghp_..."
dotnet run --project .
```

The server communicates over stdio using the MCP protocol.

## Solution

A complete working implementation is available in the [`solution/`](./solution/) directory.

```bash
cd exercises/01-github-issues-csharp/solution
dotnet build
```
