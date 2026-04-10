import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StdioServerTransport } from "@modelcontextprotocol/sdk/server/stdio.js";
import { z } from "zod";
import { GitHubClient } from "./github-client.js";

const githubToken = process.env.GITHUB_TOKEN;
if (!githubToken) {
  console.error("GITHUB_TOKEN environment variable is required");
  process.exit(1);
}

const github = new GitHubClient(githubToken);
const server = new McpServer({
  name: "github-issues",
  version: "1.0.0",
});

// ---------------------------------------------------------------------------
// Tools — These are actions that the LLM can invoke
// ---------------------------------------------------------------------------

// TODO: Implement list_issues tool
// Register with: server.tool("list_issues", "List issues in a GitHub repository", { schema }, handler)
// Schema: owner (string), repo (string), state (string, default "open"), limit (number, default 10)
// Handler: call github.listIssues(), return { content: [{ type: "text", text: JSON.stringify(issues, null, 2) }] }

// TODO: Implement get_issue tool
// Schema: owner (string), repo (string), issue_number (number)
// Handler: call github.getIssue(), return formatted result

// TODO: Implement create_issue tool
// Schema: owner (string), repo (string), title (string), body (string, optional), labels (array of strings, optional)
// Handler: call github.createIssue(), return created issue

// TODO: Implement search_issues tool
// Schema: query (string), owner (string, optional), repo (string, optional)
// Handler: build search query, call github.searchIssues(), return results

// ---------------------------------------------------------------------------
// Resources — These provide context that the LLM can read
// ---------------------------------------------------------------------------

// TODO: Implement repo info resource
// Register with: server.resource("repo-info", new ResourceTemplate("repo://github/{owner}/{repo}/info", { list: undefined }), handler)
// Handler: call github.getRepo(), return formatted Markdown

// TODO: Implement labels resource
// Register with: server.resource("repo-labels", new ResourceTemplate("repo://github/{owner}/{repo}/labels", { list: undefined }), handler)
// Handler: call github.listLabels(), return formatted list

// ---------------------------------------------------------------------------
// Prompts — These are reusable prompt templates
// ---------------------------------------------------------------------------

// TODO: Implement issue triage prompt
// Register with: server.prompt("issue_triage", { schema }, handler)
// Handler: return { messages: [{ role: "user", content: { type: "text", text: "..." } }] }

// ---------------------------------------------------------------------------
// Start Server
// ---------------------------------------------------------------------------

async function main() {
  const transport = new StdioServerTransport();
  await server.connect(transport);
  console.error("GitHub Issues MCP server running on stdio");
}

main().catch(console.error);
