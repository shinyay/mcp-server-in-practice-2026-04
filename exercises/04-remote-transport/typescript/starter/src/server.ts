/**
 * GitHub Issues MCP Server — Remote Transport (Streamable HTTP).
 *
 * This server is identical to the Module 2 solution but configured to use
 * StreamableHTTPServerTransport instead of stdio, making it accessible over
 * the network. This is the first step toward a production-ready remote MCP
 * server.
 *
 * Key change from Module 2:
 *   StdioServerTransport → StreamableHTTPServerTransport on port 3000
 *
 * Endpoint: http://localhost:3000/mcp
 */

import express from "express";
import { randomUUID } from "node:crypto";
import { McpServer, ResourceTemplate } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import { z } from "zod";

// ---------------------------------------------------------------------------
// GitHub API helpers (inline for simplicity — same as Module 2)
// ---------------------------------------------------------------------------

const GITHUB_TOKEN = process.env.GITHUB_TOKEN ?? "";
const GITHUB_API = "https://api.github.com";

async function githubFetch(path: string, options: RequestInit = {}): Promise<any> {
  const res = await fetch(`${GITHUB_API}${path}`, {
    ...options,
    headers: {
      Accept: "application/vnd.github+json",
      Authorization: `Bearer ${GITHUB_TOKEN}`,
      ...options.headers,
    },
  });
  if (!res.ok) {
    throw new Error(`GitHub API error: ${res.status} ${res.statusText}`);
  }
  return res.json();
}

// ---------------------------------------------------------------------------
// MCP Server factory — creates a configured server instance per session
// ---------------------------------------------------------------------------

function createMcpServer(): McpServer {
  const mcpServer = new McpServer({
    name: "github-issues",
    version: "1.0.0",
  });

  // ── Tools ──────────────────────────────────────────────────────────────

  mcpServer.tool(
    "list_issues",
    "List issues in a GitHub repository",
    {
      owner: z.string().describe("Repository owner (e.g. 'octocat')"),
      repo: z.string().describe("Repository name (e.g. 'Hello-World')"),
      state: z
        .string()
        .default("open")
        .describe('Filter by state — "open", "closed", or "all"'),
      limit: z
        .number()
        .default(10)
        .describe("Maximum number of issues to return"),
    },
    async ({ owner, repo, state, limit }) => {
      try {
        const issues = await githubFetch(
          `/repos/${owner}/${repo}/issues?state=${state}&per_page=${limit}`,
        );
        return {
          content: [{ type: "text", text: JSON.stringify(issues, null, 2) }],
        };
      } catch (error) {
        return {
          content: [{ type: "text", text: `Error listing issues: ${error}` }],
          isError: true,
        };
      }
    },
  );

  mcpServer.tool(
    "get_issue",
    "Get details of a single GitHub issue",
    {
      owner: z.string().describe("Repository owner"),
      repo: z.string().describe("Repository name"),
      issue_number: z.number().describe("The issue number to retrieve"),
    },
    async ({ owner, repo, issue_number }) => {
      try {
        const issue = await githubFetch(
          `/repos/${owner}/${repo}/issues/${issue_number}`,
        );
        const result = {
          number: issue.number,
          title: issue.title,
          state: issue.state,
          body: issue.body ?? "",
          comments: issue.comments ?? 0,
          labels: (issue.labels ?? []).map((l: any) => l.name),
          assignees: (issue.assignees ?? []).map((u: any) => u.login),
          created_at: issue.created_at,
          updated_at: issue.updated_at,
          user: issue.user?.login ?? "",
          html_url: issue.html_url ?? "",
        };
        return {
          content: [{ type: "text", text: JSON.stringify(result, null, 2) }],
        };
      } catch (error) {
        return {
          content: [
            { type: "text", text: `Error getting issue #${issue_number}: ${error}` },
          ],
          isError: true,
        };
      }
    },
  );

  mcpServer.tool(
    "create_issue",
    "Create a new issue in a GitHub repository",
    {
      owner: z.string().describe("Repository owner"),
      repo: z.string().describe("Repository name"),
      title: z.string().describe("Issue title"),
      body: z.string().default("").describe("Issue body in Markdown format"),
      labels: z
        .array(z.string())
        .default([])
        .describe("List of label names to apply"),
    },
    async ({ owner, repo, title, body, labels }) => {
      try {
        const issue = await githubFetch(`/repos/${owner}/${repo}/issues`, {
          method: "POST",
          body: JSON.stringify({ title, body, labels }),
        });
        const result = {
          number: issue.number,
          title: issue.title,
          state: issue.state,
          html_url: issue.html_url,
          created_at: issue.created_at,
        };
        return {
          content: [{ type: "text", text: JSON.stringify(result, null, 2) }],
        };
      } catch (error) {
        return {
          content: [{ type: "text", text: `Error creating issue: ${error}` }],
          isError: true,
        };
      }
    },
  );

  mcpServer.tool(
    "search_issues",
    "Search GitHub issues and pull requests",
    {
      query: z.string().describe("Search query (uses GitHub search syntax)"),
      owner: z.string().optional().describe("Optional — limit search to this owner"),
      repo: z.string().optional().describe("Optional — limit search to this repo"),
    },
    async ({ query, owner, repo }) => {
      try {
        let fullQuery = query;
        if (owner && repo) {
          fullQuery += ` repo:${owner}/${repo}`;
        }
        const results = await githubFetch(
          `/search/issues?q=${encodeURIComponent(fullQuery)}`,
        );
        const formatted = {
          total_count: results.total_count ?? 0,
          items: (results.items ?? []).map((item: any) => ({
            number: item.number,
            title: item.title,
            state: item.state,
            repository: (item.repository_url ?? "").split("/").pop(),
            user: item.user?.login ?? "",
            html_url: item.html_url ?? "",
          })),
        };
        return {
          content: [{ type: "text", text: JSON.stringify(formatted, null, 2) }],
        };
      } catch (error) {
        return {
          content: [{ type: "text", text: `Error searching issues: ${error}` }],
          isError: true,
        };
      }
    },
  );

  // ── Resources ──────────────────────────────────────────────────────────

  mcpServer.resource(
    "repo-info",
    new ResourceTemplate("repo://github/{owner}/{repo}/info", { list: undefined }),
    async (uri, params) => {
      const owner = String(params.owner);
      const repo = String(params.repo);
      try {
        const data = await githubFetch(`/repos/${owner}/${repo}`);
        const text =
          `# ${data.full_name}\n\n` +
          `**Description:** ${data.description ?? "No description"}\n\n` +
          `**Language:** ${data.language ?? "Not specified"}\n\n` +
          `**Stars:** ${data.stargazers_count ?? 0} | ` +
          `**Forks:** ${data.forks_count ?? 0} | ` +
          `**Open Issues:** ${data.open_issues_count ?? 0}\n\n` +
          `**Default Branch:** ${data.default_branch ?? "main"}\n\n` +
          `**URL:** ${data.html_url ?? ""}\n`;
        return { contents: [{ uri: uri.href, text }] };
      } catch (error) {
        return {
          contents: [{ uri: uri.href, text: `Error fetching repository info: ${error}` }],
        };
      }
    },
  );

  mcpServer.resource(
    "repo-labels",
    new ResourceTemplate("repo://github/{owner}/{repo}/labels", { list: undefined }),
    async (uri, params) => {
      const owner = String(params.owner);
      const repo = String(params.repo);
      try {
        const labels = await githubFetch(`/repos/${owner}/${repo}/labels`);
        if (labels.length === 0) {
          return {
            contents: [{ uri: uri.href, text: "No labels found for this repository." }],
          };
        }
        const lines = [`# Labels for ${owner}/${repo}\n`];
        for (const label of labels) {
          const description = label.description ?? "No description";
          lines.push(`- **${label.name}** (\`#${label.color}\`) — ${description}`);
        }
        return { contents: [{ uri: uri.href, text: lines.join("\n") + "\n" }] };
      } catch (error) {
        return {
          contents: [{ uri: uri.href, text: `Error fetching labels: ${error}` }],
        };
      }
    },
  );

  // ── Prompts ────────────────────────────────────────────────────────────

  mcpServer.prompt(
    "issue_triage",
    "Generate a prompt that guides systematic issue triage",
    {
      owner: z.string().describe("Repository owner"),
      repo: z.string().describe("Repository name"),
    },
    async ({ owner, repo }) => {
      const text =
        `You are an expert open-source maintainer. Your task is to triage ` +
        `the open issues in the **${owner}/${repo}** repository.\n\n` +
        `## Instructions\n\n` +
        `1. **Gather context** — Use the \`get_repo_info\` resource ` +
        `(\`repo://github/${owner}/${repo}/info\`) to understand the project, ` +
        `and the \`get_labels\` resource (\`repo://github/${owner}/${repo}/labels\`) ` +
        `to see the available labels.\n\n` +
        `2. **Fetch open issues** — Call the \`list_issues\` tool with ` +
        `\`owner="${owner}"\`, \`repo="${repo}"\`, \`state="open"\` to retrieve ` +
        `the current open issues.\n\n` +
        `3. **Analyze each issue** — For every issue, determine:\n` +
        `   - **Priority:** Critical, High, Medium, or Low\n` +
        `   - **Category:** Bug, Feature Request, Documentation, or Question\n` +
        `   - **Suggested labels:** Choose from the repository's available labels\n` +
        `   - **Suggested assignee:** Recommend based on the code area affected\n` +
        `   - **Summary:** One-sentence description of the issue\n\n` +
        `4. **Produce a triage report** — Format your findings as a Markdown ` +
        `table with columns: Issue #, Title, Priority, Category, Labels, ` +
        `Assignee, Summary.\n\n` +
        `## Priority Guidelines\n\n` +
        `- **Critical:** Security vulnerabilities, data loss, complete breakage\n` +
        `- **High:** Major functionality broken, blocking many users\n` +
        `- **Medium:** Non-critical bugs, important feature requests\n` +
        `- **Low:** Minor improvements, cosmetic issues, nice-to-haves\n`;
      return {
        messages: [{ role: "user" as const, content: { type: "text" as const, text } }],
      };
    },
  );

  return mcpServer;
}

// ---------------------------------------------------------------------------
// Express app — Streamable HTTP transport on port 3000
// ---------------------------------------------------------------------------

const app = express();
app.use(express.json());

const transports = new Map<string, StreamableHTTPServerTransport>();

app.post("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;

  if (sessionId && transports.has(sessionId)) {
    const transport = transports.get(sessionId)!;
    await transport.handleRequest(req, res);
    return;
  }

  const transport = new StreamableHTTPServerTransport({
    sessionIdGenerator: () => randomUUID(),
  });

  transport.onclose = () => {
    const sid = transport.sessionId;
    if (sid) transports.delete(sid);
  };

  const sessionServer = createMcpServer();
  await sessionServer.connect(transport);

  if (transport.sessionId) {
    transports.set(transport.sessionId, transport);
  }

  await transport.handleRequest(req, res);
});

app.get("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;
  if (!sessionId || !transports.has(sessionId)) {
    res.status(400).json({ error: "Invalid or missing session ID" });
    return;
  }
  const transport = transports.get(sessionId)!;
  await transport.handleRequest(req, res);
});

app.delete("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;
  if (sessionId && transports.has(sessionId)) {
    const transport = transports.get(sessionId)!;
    await transport.handleRequest(req, res);
    transports.delete(sessionId);
  } else {
    res.status(400).json({ error: "Invalid or missing session ID" });
  }
});

const PORT = parseInt(process.env.PORT ?? "3000", 10);
app.listen(PORT, "0.0.0.0", () => {
  console.error(`GitHub Issues MCP server (Streamable HTTP) listening on port ${PORT}`);
  console.error(`Endpoint: http://localhost:${PORT}/mcp`);
});
