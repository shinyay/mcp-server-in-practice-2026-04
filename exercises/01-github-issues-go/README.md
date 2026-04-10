# Exercise 01 — GitHub Issues MCP Server (Go)

Build an MCP server in **Go** that exposes GitHub Issues functionality through **tools**, **resources**, and **prompts** using the official [Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk).

## Objectives

| # | Task | MCP Concept |
|---|------|-------------|
| 1 | List, get, create, and search issues | **Tools** |
| 2 | Expose repository info and labels | **Resources** |
| 3 | Create an issue-triage prompt template | **Prompts** |

## Prerequisites

- **Go 1.22+** (`go version`)
- A **GitHub Personal Access Token** with `repo` scope
- **VS Code** with the GitHub Copilot extension (for testing via MCP panel)

## Getting Started

```bash
cd exercises/01-github-issues-go/starter
go mod tidy
```

Set your GitHub token:

```bash
export GITHUB_TOKEN="ghp_your_token_here"
```

Open the `starter/` folder in VS Code — the `.vscode/mcp.json` file configures the MCP server automatically.

## Tasks

### Task 1 — Implement Tool Handlers

Open `main.go` and implement the four tool handler functions:

1. **`ListIssues`** — Call `github.ListIssues()`, marshal result to JSON, return as `CallToolResult` with `TextContent`.
2. **`GetIssue`** — Call `github.GetIssue()`, return formatted JSON.
3. **`CreateIssue`** — Call `github.CreateIssue()`, return created issue.
4. **`SearchIssues`** — Build the query string (prepend `repo:owner/repo` if scoped), call `github.SearchIssues()`.

Then register all four tools in `main()` using:

```go
mcp.AddTool(server, &mcp.Tool{
    Name:        "list_issues",
    Description: "List issues in a GitHub repository",
}, ListIssues)
```

### Task 2 — Register Resources

Add resource templates so the LLM can read repository context:

```go
server.AddResourceTemplate(
    &mcp.ResourceTemplate{
        URITemplate: "repo://github/{owner}/{repo}/info",
        Name:        "repo-info",
        Description: "Repository metadata and statistics",
    },
    handler,
)
```

Implement two resources:
- **`repo://github/{owner}/{repo}/info`** — Returns formatted repo metadata
- **`repo://github/{owner}/{repo}/labels`** — Returns available labels

Parse `owner` and `repo` from `req.Params.URI`.

### Task 3 — Register a Prompt

Add an `issue_triage` prompt that guides the LLM through a systematic triage workflow:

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
    handler,
)
```

The prompt should instruct the LLM to gather context, fetch issues, analyze priorities, and produce a Markdown triage table.

## Go-Specific Tips

### Tool Handler Signature

```go
func MyTool(ctx context.Context, req *mcp.CallToolRequest, input MyInput) (*mcp.CallToolResult, any, error) {
    // Return (*mcp.CallToolResult, nil, nil) for explicit content
    // Return (nil, myStruct, nil) for auto-serialized output
}
```

### Struct-Based Input Schemas

The SDK auto-generates JSON schemas from struct tags:

```go
type MyInput struct {
    Name  string `json:"name" jsonschema:"description=The name,required"`
    Count int    `json:"count" jsonschema:"description=How many,default=5"`
}
```

### Error Handling

Return errors as the third value — the SDK wraps them properly:

```go
if err != nil {
    return nil, nil, fmt.Errorf("failed to list issues: %w", err)
}
```

### Content Types

```go
// Text content
&mcp.TextContent{Text: "hello"}

// Tool result with content
&mcp.CallToolResult{
    Content: []mcp.Content{&mcp.TextContent{Text: jsonString}},
}

// Resource result
&mcp.ReadResourceResult{
    Contents: []*mcp.ResourceContents{{URI: uri, Text: markdown}},
}
```

## Testing

1. Open `starter/` in VS Code
2. Open the MCP panel (Copilot → MCP Servers)
3. Start the `github-issues-go` server
4. In Copilot Chat, try:
   - *"List the open issues in octocat/Hello-World"*
   - *"Get the details of issue #1 in octocat/Hello-World"*
   - *"Search for issues about authentication in my org"*

## Solution

See `../solution/` for the complete working implementation.

```bash
cd ../solution
go mod tidy
go build .
```
