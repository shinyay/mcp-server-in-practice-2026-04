# Module 3: GitHub Issues MCP Server — Java / Spring AI

Build the same GitHub Issues MCP server from Module 2, but using **Java 21** and **Spring AI MCP**.

## Objectives

- Implement MCP **Tools** with `@Tool` / `@ToolParam` annotations
- Implement MCP **Resources** to expose repository metadata
- Implement MCP **Prompts** for issue triage workflows
- Understand the mapping between Python FastMCP decorators and Spring AI annotations

## Prerequisites

| Requirement | Version |
|---|---|
| Java | 21+ |
| Maven | 3.9+ |
| GitHub PAT | `repo` scope |

Export your token before running:

```bash
export GITHUB_TOKEN=ghp_your_token_here
```

## Getting Started

```bash
cd exercises/02-github-issues-java/starter
mvn spring-boot:run
```

The MCP server communicates over **stdio** by default (configured via `spring-ai-starter-mcp-server`).

## Project Structure

```
starter/
├── pom.xml
├── .vscode/mcp.json                          # VS Code MCP client config
└── src/main/
    ├── resources/application.yml              # Server & GitHub config
    └── java/com/example/mcpworkshop/
        ├── McpServerApplication.java          # Entry point
        ├── tools/
        │   ├── GitHubClient.java              # ✅ Provided — GitHub REST API client
        │   └── GitHubIssuesTool.java          # 📝 TODO — Implement MCP tools
        ├── resources/
        │   └── GitHubResourceProvider.java    # 📝 TODO — Implement MCP resources
        └── prompts/
            └── IssueTriagePromptProvider.java # 📝 TODO — Implement MCP prompt
```

## Tasks

### Task 1 — Implement Tools (`GitHubIssuesTool.java`)

Complete the four `@Tool` methods by delegating to the provided `GitHubClient`:

| Method | What to do |
|---|---|
| `listIssues` | Call `gitHubClient.listIssues(owner, repo, state, limit)` and return the result |
| `getIssue` | Call `gitHubClient.getIssue(owner, repo, issueNumber)` and return the result |
| `createIssue` | Call `gitHubClient.createIssue(owner, repo, title, body, labels)` and return the result |
| `searchIssues` | Call `gitHubClient.searchIssues(query)` and return the result |

Each method is a one-liner — just wire up the client call.

### Task 2 — Implement Resources (`GitHubResourceProvider.java`)

Expose read-only repository data as MCP resources:

- `getRepoInfo(owner, repo)` → returns repo metadata from `gitHubClient.getRepo()`
- `getLabels(owner, repo)` → returns labels from `gitHubClient.listLabels()`

### Task 3 — Implement Prompt (`IssueTriagePromptProvider.java`)

Create a reusable prompt template for issue triage that instructs the LLM to:

- Assess priority (critical / high / medium / low)
- Suggest labels
- Recommend an assignee or team
- Summarise the issue

## Pattern Comparison: Python vs Java

| Concept | Python (FastMCP) | Java (Spring AI) |
|---|---|---|
| Define a tool | `@mcp.tool()` | `@Tool(description = "…")` |
| Tool parameter docs | Docstring / type hints | `@ToolParam(description = "…")` |
| Define a resource | `@mcp.resource("uri")` | Resource provider bean |
| Define a prompt | `@mcp.prompt()` | Prompt provider bean |
| Server config | `FastMCP("name")` | `application.yml` → `spring.ai.mcp.server.*` |
| Transport | stdio / SSE | stdio (starter default) / SSE |

## Testing with VS Code

1. Open **VS Code** at the repository root
2. The `.vscode/mcp.json` is pre-configured — start the server from the MCP panel
3. In Copilot Chat (Agent mode), try:
   - *"List open issues in microsoft/vscode"*
   - *"Get details for issue #1 in my-org/my-repo"*
   - *"Search for issues about memory leaks"*

## Testing with the MCP Inspector

```bash
npx @modelcontextprotocol/inspector mvn -f exercises/02-github-issues-java/starter/pom.xml spring-boot:run -q
```

## Solution

See the completed implementation in the [`solution/`](solution/) directory.
