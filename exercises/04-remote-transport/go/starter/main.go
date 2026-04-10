// GitHub Issues MCP Server — Remote Transport (Streamable HTTP).
//
// This is the Module 2 solution refactored to use HTTP transport instead of
// stdio, making it accessible over the network. An authentication middleware
// validates Azure Entra ID JWT tokens on every request.
//
// Key change from Module 2:
//
//	mcp.StdioTransport{}  →  net/http server wrapping mcp.StreamableHTTPHandler
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---------------------------------------------------------------------------
// Tool Input Structs
// ---------------------------------------------------------------------------

type ListIssuesInput struct {
	Owner string `json:"owner" jsonschema:"description=Repository owner (username or org)"`
	Repo  string `json:"repo" jsonschema:"description=Repository name"`
	State string `json:"state" jsonschema:"description=Filter by state: open closed or all,default=open"`
	Limit int    `json:"limit" jsonschema:"description=Maximum number of issues to return,default=10"`
}

type GetIssueInput struct {
	Owner       string `json:"owner" jsonschema:"description=Repository owner"`
	Repo        string `json:"repo" jsonschema:"description=Repository name"`
	IssueNumber int    `json:"issue_number" jsonschema:"description=The issue number"`
}

type CreateIssueInput struct {
	Owner  string   `json:"owner" jsonschema:"description=Repository owner"`
	Repo   string   `json:"repo" jsonschema:"description=Repository name"`
	Title  string   `json:"title" jsonschema:"description=Issue title"`
	Body   string   `json:"body" jsonschema:"description=Issue body (Markdown supported)"`
	Labels []string `json:"labels" jsonschema:"description=Labels to apply"`
}

type SearchIssuesInput struct {
	Query string `json:"query" jsonschema:"description=Search query using GitHub search syntax"`
	Owner string `json:"owner" jsonschema:"description=Optional - scope to a specific owner"`
	Repo  string `json:"repo" jsonschema:"description=Optional - scope to a specific repository"`
}

var github *GitHubClient

func jsonText(v interface{}) (*mcp.CallToolResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
	}, nil
}

// ---------------------------------------------------------------------------
// Tool Handlers
// ---------------------------------------------------------------------------

func ListIssues(_ context.Context, _ *mcp.CallToolRequest, input ListIssuesInput) (*mcp.CallToolResult, any, error) {
	state := input.State
	if state == "" {
		state = "open"
	}
	limit := input.Limit
	if limit <= 0 {
		limit = 10
	}
	issues, err := github.ListIssues(input.Owner, input.Repo, state, limit)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list issues: %w", err)
	}
	result, err := jsonText(issues)
	return result, nil, err
}

func GetIssue(_ context.Context, _ *mcp.CallToolRequest, input GetIssueInput) (*mcp.CallToolResult, any, error) {
	issue, err := github.GetIssue(input.Owner, input.Repo, input.IssueNumber)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get issue #%d: %w", input.IssueNumber, err)
	}
	result, err := jsonText(issue)
	return result, nil, err
}

func CreateIssue(_ context.Context, _ *mcp.CallToolRequest, input CreateIssueInput) (*mcp.CallToolResult, any, error) {
	issue, err := github.CreateIssue(input.Owner, input.Repo, input.Title, input.Body, input.Labels)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create issue: %w", err)
	}
	result, err := jsonText(issue)
	return result, nil, err
}

func SearchIssues(_ context.Context, _ *mcp.CallToolRequest, input SearchIssuesInput) (*mcp.CallToolResult, any, error) {
	query := input.Query
	if input.Owner != "" && input.Repo != "" {
		query = fmt.Sprintf("repo:%s/%s %s", input.Owner, input.Repo, query)
	} else if input.Owner != "" {
		query = fmt.Sprintf("user:%s %s", input.Owner, query)
	}
	results, err := github.SearchIssues(query)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to search issues: %w", err)
	}
	result, err := jsonText(results)
	return result, nil, err
}

// ---------------------------------------------------------------------------
// Resource Helpers
// ---------------------------------------------------------------------------

func parseRepoURI(uri string) (owner, repo string) {
	trimmed := strings.TrimPrefix(uri, "repo://github/")
	parts := strings.SplitN(trimmed, "/", 3)
	if len(parts) >= 2 {
		owner = parts[0]
		repo = parts[1]
	}
	return
}

func orDefault(val interface{}, def string) interface{} {
	if val == nil {
		return def
	}
	return val
}

func toFloat(v interface{}) float64 {
	if f, ok := v.(float64); ok {
		return f
	}
	return 0
}

// ---------------------------------------------------------------------------
// Health Check
// ---------------------------------------------------------------------------

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, `{"status":"healthy","version":"1.0.0"}`)
}

// ---------------------------------------------------------------------------
// Main — Streamable HTTP Transport
// ---------------------------------------------------------------------------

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

	// --- Tools ---
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_issues",
		Description: "List issues in a GitHub repository",
	}, ListIssues)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_issue",
		Description: "Get details of a single GitHub issue",
	}, GetIssue)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_issue",
		Description: "Create a new issue in a GitHub repository",
	}, CreateIssue)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_issues",
		Description: "Search GitHub issues and pull requests",
	}, SearchIssues)

	// --- Resources ---
	server.AddResourceTemplate(
		&mcp.ResourceTemplate{
			URITemplate: "repo://github/{owner}/{repo}/info",
			Name:        "repo-info",
			Description: "Repository metadata and statistics",
		},
		func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			owner, repo := parseRepoURI(req.Params.URI)
			if owner == "" || repo == "" {
				return nil, fmt.Errorf("invalid URI: %s", req.Params.URI)
			}
			data, err := github.GetRepo(owner, repo)
			if err != nil {
				return nil, fmt.Errorf("failed to get repo info: %w", err)
			}
			text := fmt.Sprintf(
				"# %s\n\n**Description:** %v\n\n**Language:** %v\n\n"+
					"**Stars:** %.0f | **Forks:** %.0f | **Open Issues:** %.0f\n\n"+
					"**Default Branch:** %v\n\n**URL:** %v\n",
				data["full_name"],
				orDefault(data["description"], "No description"),
				orDefault(data["language"], "Not specified"),
				toFloat(data["stargazers_count"]),
				toFloat(data["forks_count"]),
				toFloat(data["open_issues_count"]),
				orDefault(data["default_branch"], "main"),
				orDefault(data["html_url"], ""),
			)
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: text}},
			}, nil
		},
	)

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
			if len(labels) == 0 {
				return &mcp.ReadResourceResult{
					Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: "No labels found."}},
				}, nil
			}
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("# Labels for %s/%s\n\n", owner, repo))
			for _, label := range labels {
				name := fmt.Sprintf("%v", label["name"])
				color := fmt.Sprintf("%v", orDefault(label["color"], ""))
				desc := fmt.Sprintf("%v", orDefault(label["description"], "No description"))
				sb.WriteString(fmt.Sprintf("- **%s** (`#%s`) — %s\n", name, color, desc))
			}
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: sb.String()}},
			}, nil
		},
	)

	// --- Prompts ---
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
					"(`repo://github/%s/%s/info`) and `get_labels` resource "+
					"(`repo://github/%s/%s/labels`).\n\n"+
					"2. **Fetch open issues** — Call `list_issues` with "+
					"`owner=\"%s\"`, `repo=\"%s\"`, `state=\"open\"`.\n\n"+
					"3. **Analyze each issue** — Determine Priority, Category, "+
					"Suggested labels, Assignee, and Summary.\n\n"+
					"4. **Produce a triage report** in Markdown table format.\n",
				owner, repo, owner, repo, owner, repo, owner, repo,
			)
			return &mcp.GetPromptResult{
				Description: fmt.Sprintf("Issue triage for %s/%s", owner, repo),
				Messages: []*mcp.PromptMessage{
					{Role: "user", Content: &mcp.TextContent{Text: text}},
				},
			}, nil
		},
	)

	// --- HTTP Server with Auth Middleware ---
	mcpHandler := mcp.NewStreamableHTTPHandler(server, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.Handle("/mcp", authMiddleware(mcpHandler))
	mux.Handle("/mcp/", authMiddleware(mcpHandler))

	addr := ":8000"
	log.Printf("Starting GitHub Issues MCP server on %s (Streamable HTTP)", addr)
	log.Printf("  MCP endpoint : http://localhost%s/mcp", addr)
	log.Printf("  Health check : http://localhost%s/health", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
