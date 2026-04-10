# Exercise 01: GitHub Issues MCP Server (Python)

## Overview
Build a GitHub Issues MCP server using Python and FastMCP.

## Objectives
- Implement 4 MCP tools for GitHub Issues management
- Create 2 MCP resources for repository context
- Design 1 MCP prompt for issue triage
- Test with GitHub Copilot in VS Code

## Prerequisites
- Python 3.12+
- GitHub Personal Access Token
- VS Code with GitHub Copilot

## Getting Started
1. Navigate to the starter directory: `cd exercises/01-github-issues-python/starter`
2. Install dependencies: `uv pip install -e .` (or `pip install -e .`)
3. Copy `.env.example` to `.env` and set your GitHub token
4. Open `.vscode/mcp.json` — this configures VS Code to use your server

## Tasks
### Task 1: Implement `list_issues` tool
Open `server.py` and find the `list_issues` function. Use the `github_client` to fetch issues.

### Task 2: Implement `get_issue` tool
Implement the `get_issue` function to fetch a single issue by number.

### Task 3: Implement `create_issue` tool
Implement the `create_issue` function. Be careful with optional parameters.

### Task 4: Implement `search_issues` tool
Implement search using GitHub's search API.

### Task 5: Implement `get_repo_info` resource
Return formatted repository metadata.

### Task 6: Implement `get_labels` resource
Return available labels as formatted text.

### Task 7: Design `issue_triage` prompt
Create a prompt template that guides Copilot through systematic issue triage.

## Testing
1. Open VS Code with this folder as workspace
2. Open Copilot Chat (Ctrl+Shift+I)
3. Look for the 🔧 icon — your MCP tools should appear
4. Try: "List the open issues in shinyay/mcp-server-in-practice"
5. Try: "Triage the top 5 issues in {your-repo}"
6. Alternatively, use MCP Inspector: `npx @modelcontextprotocol/inspector`

## Solution
See the `solution/` directory for complete implementation.