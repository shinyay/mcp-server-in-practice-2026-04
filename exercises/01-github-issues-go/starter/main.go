package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// --- Tool Input Structs ---

type ListIssuesInput struct {
	Owner string `json:"owner" jsonschema:"Repository owner (username or org)"`
	Repo  string `json:"repo" jsonschema:"Repository name"`
	State string `json:"state" jsonschema:"Filter by state: open closed or all,default=open"`
	Limit int    `json:"limit" jsonschema:"Maximum number of issues to return,default=10"`
}

type GetIssueInput struct {
	Owner       string `json:"owner" jsonschema:"Repository owner"`
	Repo        string `json:"repo" jsonschema:"Repository name"`
	IssueNumber int    `json:"issue_number" jsonschema:"The issue number"`
}

type CreateIssueInput struct {
	Owner  string   `json:"owner" jsonschema:"Repository owner"`
	Repo   string   `json:"repo" jsonschema:"Repository name"`
	Title  string   `json:"title" jsonschema:"Issue title"`
	Body   string   `json:"body" jsonschema:"Issue body (Markdown supported)"`
	Labels []string `json:"labels" jsonschema:"Labels to apply"`
}

type SearchIssuesInput struct {
	Query string `json:"query" jsonschema:"Search query using GitHub search syntax"`
	Owner string `json:"owner" jsonschema:"Optional - scope to a specific owner"`
	Repo  string `json:"repo" jsonschema:"Optional - scope to a specific repository"`
}

var github *GitHubClient

// Suppress unused import warnings — remove these lines once you use the packages.
var _ = json.Marshal
var _ = fmt.Sprintf
var _ = context.Background

// TODO: Implement ListIssues tool handler
// func ListIssues(ctx context.Context, req *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, any, error) {
//     // 1. Default state to "open" if empty
//     // 2. Default limit to 10 if zero
//     // 3. Call github.ListIssues(input.Owner, input.Repo, state, limit)
//     // 4. Marshal the result to JSON
//     // 5. Return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: jsonString}}}, nil, nil
// }

// TODO: Implement GetIssue tool handler
// func GetIssue(ctx context.Context, req *mcp.CallToolRequest, input GetIssueInput) (*mcp.CallToolResult, any, error) {
//     // 1. Call github.GetIssue(input.Owner, input.Repo, input.IssueNumber)
//     // 2. Format result as JSON
//     // 3. Return as CallToolResult with TextContent
// }

// TODO: Implement CreateIssue tool handler
// func CreateIssue(ctx context.Context, req *mcp.CallToolRequest, input CreateIssueInput) (*mcp.CallToolResult, any, error) {
//     // 1. Call github.CreateIssue(input.Owner, input.Repo, input.Title, input.Body, input.Labels)
//     // 2. Format result as JSON
//     // 3. Return as CallToolResult with TextContent
// }

// TODO: Implement SearchIssues tool handler
// func SearchIssues(ctx context.Context, req *mcp.CallToolRequest, input SearchIssuesInput) (*mcp.CallToolResult, any, error) {
//     // 1. Build query string — prepend "repo:owner/repo" if Owner and Repo are set
//     // 2. Call github.SearchIssues(query)
//     // 3. Format result as JSON
//     // 4. Return as CallToolResult with TextContent
// }

func main() {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		log.Fatal("GITHUB_TOKEN environment variable is required")
	}
	github = NewGitHubClient(token)

	server := mcp.NewServer(
		&mcp.Implementation{Name: "github-issues", Version: "1.0.0"},
		nil,
	)

	// TODO: Register tools with mcp.AddTool(server, toolDef, handler)
	// Example:
	// mcp.AddTool(server, &mcp.Tool{
	//     Name:        "list_issues",
	//     Description: "List issues in a GitHub repository",
	// }, ListIssues)

	// TODO: Register resource templates with server.AddResourceTemplate()
	// Example:
	// server.AddResourceTemplate(
	//     &mcp.ResourceTemplate{
	//         URITemplate: "repo://github/{owner}/{repo}/info",
	//         Name:        "repo-info",
	//         Description: "Repository metadata and statistics",
	//     },
	//     func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	//         // Parse owner/repo from req.Params.URI
	//         // Call github.GetRepo(owner, repo)
	//         // Return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, Text: text}}}
	//     },
	// )

	// TODO: Register prompts with server.AddPrompt()
	// Example:
	// server.AddPrompt(
	//     &mcp.Prompt{
	//         Name:        "issue_triage",
	//         Description: "Generate an issue triage report",
	//         Arguments: []*mcp.PromptArgument{
	//             {Name: "owner", Description: "Repository owner", Required: true},
	//             {Name: "repo", Description: "Repository name", Required: true},
	//         },
	//     },
	//     func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	//         // Build triage prompt text using req.Params.Arguments["owner"] and ["repo"]
	//         // Return &mcp.GetPromptResult{Messages: []*mcp.PromptMessage{...}}
	//     },
	// )

	log.Println("Starting GitHub Issues MCP server on stdio...")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
