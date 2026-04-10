# Exercise 01: GitHub Issues MCP Server (TypeScript)

## Overview

Build a GitHub Issues MCP server using TypeScript and the official `@modelcontextprotocol/sdk`.

## Objectives

- Implement 4 MCP tools for GitHub Issues management
- Create 2 MCP resources for repository context
- Design 1 MCP prompt for issue triage
- Test with GitHub Copilot in VS Code

## Prerequisites

- Node.js 22+
- GitHub Personal Access Token (with `repo` scope)
- VS Code with GitHub Copilot

## Getting Started

1. Navigate to the starter directory:
   ```bash
   cd exercises/01-github-issues-typescript/starter
   ```
2. Install dependencies:
   ```bash
   npm install
   ```
3. Set the `GITHUB_TOKEN` environment variable:
   ```bash
   export GITHUB_TOKEN="ghp_your_token_here"
   ```
4. Open `.vscode/mcp.json` — this configures VS Code to use your server

## Tasks

### Task 1: Implement `list_issues` tool

Open `src/server.ts` and register a `list_issues` tool using `server.tool()`.
Define a Zod schema with `owner`, `repo`, `state` (default `"open"`), and `limit` (default `10`).
Call `github.listIssues()` and return the result as JSON text.

### Task 2: Implement `get_issue` tool

Register a `get_issue` tool. Schema: `owner`, `repo`, `issue_number` (number).
Call `github.getIssue()` and return formatted issue details.

### Task 3: Implement `create_issue` tool

Register a `create_issue` tool. Schema: `owner`, `repo`, `title`, `body` (optional), `labels` (optional array).
Call `github.createIssue()` and return the created issue.

### Task 4: Implement `search_issues` tool

Register a `search_issues` tool. Schema: `query`, `owner` (optional), `repo` (optional).
If owner and repo are provided, append `repo:owner/repo` to the query.
Call `github.searchIssues()` and return the results.

### Task 5: Implement repo info resource

Register a resource with URI template `repo://github/{owner}/{repo}/info`.
Call `github.getRepo()` and return formatted Markdown with repo metadata.

### Task 6: Implement labels resource

Register a resource with URI template `repo://github/{owner}/{repo}/labels`.
Call `github.listLabels()` and return a formatted list of labels.

### Task 7: Design `issue_triage` prompt

Register a prompt with `owner` and `repo` parameters.
Return a comprehensive triage instruction template that guides the LLM to:
1. Gather repository context via resources
2. Fetch open issues via the `list_issues` tool
3. Analyze each issue (priority, category, labels, assignee)
4. Produce a formatted triage report

## Testing

1. **VS Code** — Open this folder as workspace, open Copilot Chat (`Ctrl+Shift+I`), and look for the 🔧 icon showing your MCP tools
2. Try: *"List the open issues in shinyay/mcp-server-in-practice"*
3. Try: *"Triage the top 5 issues in {your-repo}"*
4. **MCP Inspector** — Run from the starter directory:
   ```bash
   npx @modelcontextprotocol/inspector npx tsx src/server.ts
   ```

## TypeScript Tips

- **Zod schemas** define tool parameters: `z.string()`, `z.number()`, `z.array(z.string())`, `.default()`, `.optional()`
- **Tool handlers** return `{ content: [{ type: "text", text: "..." }] }`
- **Resource handlers** return `{ contents: [{ uri: string, text: "..." }] }`
- **Prompt handlers** return `{ messages: [{ role: "user", content: { type: "text", text: "..." } }] }`
- Use `ResourceTemplate` from the SDK for URI template resources
- Wrap handlers in `try/catch` and return `isError: true` on failure

## Solution

See the `solution/` directory for the complete implementation.
