# Module 2: Build Your First MCP Server — TypeScript

> **Duration:** 90 minutes | **Type:** Hands-on Lab

## Learning Objectives

After completing this module, participants will be able to:

- Set up a TypeScript MCP server project using the official `@modelcontextprotocol/sdk`
- Implement Tools with Zod schema validation, Resources, and Prompts
- Configure VS Code to discover and connect to MCP servers
- Test and debug servers with GitHub Copilot Chat and MCP Inspector

---

## 2.1 The TypeScript MCP SDK

### The SDK at a Glance

The **TypeScript MCP SDK** (`@modelcontextprotocol/sdk`) is the official reference implementation maintained by Anthropic. It is the most mature SDK in the MCP ecosystem and serves as the basis from which the MCP specification itself was developed.

Think of it this way:

| HTTP World | MCP World |
|---|---|
| Express / Fastify | **@modelcontextprotocol/sdk** |
| Route handlers (`app.get(...)`) | Primitive registrations (`server.tool(...)`) |
| Request/Response model | JSON-RPC messages over stdio or HTTP |
| OpenAPI schema generation | **Zod schema → JSON Schema at runtime** |

### Why the TypeScript SDK?

Without the SDK, building an MCP server would mean manually parsing JSON-RPC messages, constructing JSON Schema for every parameter, managing the protocol lifecycle (initialize, ping, shutdown), and serializing responses. The SDK abstracts all of this:

```
Without the SDK:                        With the SDK:

┌──────────────────────────┐            ┌──────────────────────────┐
│  Parse JSON-RPC messages │            │  server.tool(            │
│  Build JSON Schema       │            │    "list-issues",        │
│  Handle lifecycle events │     →      │    "List GitHub issues", │
│  Route to handlers       │            │    { owner: z.string(),  │
│  Serialize responses     │            │      repo: z.string() }, │
│  Error wrapping          │            │    async ({ owner,       │
│  ...100s of lines...     │            │             repo }) => { │
└──────────────────────────┘            │      return { ... };     │
                                        │    }                     │
                                        │  );                      │
                                        └──────────────────────────┘
```

### Key Features

- **Zod-based schema validation** — Compile-time AND runtime type safety for tool inputs
- **Official reference implementation** — The spec itself is derived from this SDK
- **Async/await model** — All handlers are async functions returning Promises
- **Multiple runtimes** — Supports Node.js 22+, Bun, and Deno
- **Dual transport** — stdio for local servers, Streamable HTTP for remote deployment
- **Minimal boilerplate** — A working server in approximately 15 lines of code

### Minimal Example

Here is a complete, working MCP server:

```typescript
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StdioServerTransport } from "@modelcontextprotocol/sdk/server/stdio.js";
import { z } from "zod";

const server = new McpServer({
  name: "my-server",
  version: "1.0.0",
});

server.tool("add", "Add two numbers together", {
  a: z.number(),
  b: z.number(),
}, async ({ a, b }) => ({
  content: [{ type: "text", text: String(a + b) }],
}));

const transport = new StdioServerTransport();
await server.connect(transport);
```

That's it. The SDK handles the JSON-RPC transport, schema generation from Zod, error wrapping, and protocol negotiation — you just write TypeScript functions.

---

## 2.2 Project Setup

### Creating a New Project

```bash
# Create a new project directory
mkdir my-mcp-server && cd my-mcp-server

# Initialize a new Node.js project
npm init -y

# Install dependencies
npm install @modelcontextprotocol/sdk zod

# Install development dependencies
npm install -D typescript tsx @types/node
```

### Understanding `package.json`

The `package.json` file is your project's configuration. Here is what a typical workshop exercise uses:

```json
{
  "name": "github-issues-mcp",
  "version": "1.0.0",
  "description": "GitHub Issues MCP Server - Workshop Exercise",
  "type": "module",
  "main": "dist/server.js",
  "scripts": {
    "build": "tsc",
    "start": "node dist/server.js",
    "dev": "npx tsx src/server.ts"
  },
  "dependencies": {
    "@modelcontextprotocol/sdk": "^1.12.0",
    "zod": "^3.24.0"
  },
  "devDependencies": {
    "@types/node": "^22.0.0",
    "tsx": "^4.19.0",
    "typescript": "^5.7.0"
  }
}
```

Key dependencies:

- **`@modelcontextprotocol/sdk`** — The official MCP server SDK providing `McpServer`, transports, and protocol types
- **`zod`** — Schema validation library used to define and validate tool inputs
- **`tsx`** — TypeScript execution engine for development (no separate compile step)

> **Why `"type": "module"`?** The MCP SDK uses ES modules exclusively. Setting `"type": "module"` ensures Node.js treats `.js` files as ES modules, enabling `import`/`export` syntax. This is required — CommonJS `require()` will not work.

### Understanding `tsconfig.json`

Create a `tsconfig.json` with settings optimized for MCP server development:

```json
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "Node16",
    "moduleResolution": "Node16",
    "outDir": "./dist",
    "rootDir": "./src",
    "strict": true,
    "esModuleInterop": true,
    "skipLibCheck": true,
    "forceConsistentCasingInFileNames": true,
    "declaration": true,
    "declarationMap": true,
    "sourceMap": true
  },
  "include": ["src/**/*"],
  "exclude": ["node_modules", "dist"]
}
```

Key settings:

| Setting | Value | Why |
|---|---|---|
| `target` | `ES2022` | Supports top-level `await`, required by MCP SDK |
| `module` | `Node16` | Matches Node.js ES module resolution |
| `moduleResolution` | `Node16` | Resolves `.js` extensions in imports correctly |
| `strict` | `true` | Enables all strict type checking — catches bugs early |

### Project Structure

```
my-mcp-server/
├── src/
│   └── server.ts          # Main server file
├── dist/                   # Compiled output (generated by tsc)
├── package.json
├── tsconfig.json
└── .env                    # Environment variables (API keys, etc.)
```

### Running the Server

There are two ways to run a TypeScript MCP server:

```bash
# Development: Use tsx for direct TypeScript execution (no compile step)
npx tsx src/server.ts

# Production: Compile first, then run JavaScript
npx tsc
node dist/server.js
```

> **`tsx` vs `tsc + node`:** Use `tsx` during development for fast iteration — it compiles and runs in one step. Use `tsc + node` for production to catch type errors at build time and for better performance.

---

## 2.3 Implementing Tools

Tools are the most common MCP primitive. They allow the LLM to perform actions — calling APIs, querying databases, running calculations, or interacting with external systems.

### The `server.tool()` Pattern

```typescript
server.tool(
  name,          // string: unique identifier (kebab-case recommended)
  description,   // string: what the LLM reads to decide when to call this tool
  zodSchema,     // object: Zod schema defining input parameters
  handler        // async function: receives validated inputs, returns content
);
```

### Zod Schema for Input Validation

Zod provides both **compile-time type inference** and **runtime validation**. The SDK automatically converts Zod schemas to JSON Schema for the protocol, and validates incoming inputs before your handler runs.

Common Zod types for MCP tools:

```typescript
import { z } from "zod";

// Basic types
z.string()                           // Required string
z.number()                           // Required number
z.boolean()                          // Required boolean

// Optional and default values
z.string().optional()                // Optional string (may be undefined)
z.number().default(10)               // Number with default value
z.string().nullable()                // String or null

// Constrained types
z.string().min(1).max(100)           // String with length constraints
z.number().int().min(1).max(100)     // Integer in range
z.enum(["open", "closed", "all"])    // Enum values

// Complex types
z.array(z.string())                  // Array of strings
z.object({ key: z.string() })       // Nested object

// Descriptions (shown to the LLM!)
z.string().describe("GitHub repository owner, e.g. 'microsoft'")
z.number().describe("Maximum number of results to return")
```

> **💡 Tip:** Always add `.describe()` to your Zod fields. These descriptions are included in the JSON Schema sent to the LLM. Good descriptions help the LLM provide correct inputs without user intervention.

### Complete Tool Example

Here is a complete tool implementation that lists GitHub issues:

```typescript
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { z } from "zod";

const server = new McpServer({
  name: "github-issues",
  version: "1.0.0",
});

server.tool(
  "list-issues",
  "List issues from a GitHub repository",
  {
    owner: z.string().describe("Repository owner (e.g. 'microsoft')"),
    repo: z.string().describe("Repository name (e.g. 'vscode')"),
    state: z.enum(["open", "closed", "all"]).default("open")
      .describe("Filter by issue state"),
    limit: z.number().int().min(1).max(100).default(10)
      .describe("Maximum number of issues to return"),
  },
  async ({ owner, repo, state, limit }) => {
    const url = `https://api.github.com/repos/${owner}/${repo}/issues?state=${state}&per_page=${limit}`;

    const response = await fetch(url, {
      headers: {
        "Accept": "application/vnd.github.v3+json",
        "User-Agent": "mcp-server",
      },
    });

    if (!response.ok) {
      return {
        content: [{
          type: "text" as const,
          text: `Error: GitHub API returned ${response.status} ${response.statusText}`,
        }],
        isError: true,
      };
    }

    const issues = await response.json();

    const formatted = issues.map((issue: any) =>
      `#${issue.number} [${issue.state}] ${issue.title}`
    ).join("\n");

    return {
      content: [{
        type: "text" as const,
        text: `Found ${issues.length} issues in ${owner}/${repo}:\n\n${formatted}`,
      }],
    };
  }
);
```

### Handler Return Format

Tool handlers must return an object with a `content` array. Each content item has a `type` field:

```typescript
// Text content (most common)
return {
  content: [{ type: "text", text: "Result goes here" }],
};

// Multiple content items
return {
  content: [
    { type: "text", text: "Summary of results:" },
    { type: "text", text: JSON.stringify(data, null, 2) },
  ],
};

// Error response
return {
  content: [{ type: "text", text: `Error: ${error.message}` }],
  isError: true,
};
```

### Error Handling Best Practices

Always wrap your handler logic in try/catch. Return errors as text content with `isError: true` rather than throwing exceptions:

```typescript
server.tool(
  "get-issue",
  "Get a specific GitHub issue by number",
  {
    owner: z.string(),
    repo: z.string(),
    issue_number: z.number().int().min(1),
  },
  async ({ owner, repo, issue_number }) => {
    try {
      const response = await fetch(
        `https://api.github.com/repos/${owner}/${repo}/issues/${issue_number}`
      );

      if (!response.ok) {
        return {
          content: [{
            type: "text" as const,
            text: `GitHub API error: ${response.status} — ${response.statusText}`,
          }],
          isError: true,
        };
      }

      const issue = await response.json();
      return {
        content: [{
          type: "text" as const,
          text: `Issue #${issue.number}: ${issue.title}\n\nState: ${issue.state}\nAuthor: ${issue.user.login}\n\n${issue.body ?? "(no description)"}`,
        }],
      };
    } catch (error) {
      return {
        content: [{
          type: "text" as const,
          text: `Failed to fetch issue: ${error instanceof Error ? error.message : String(error)}`,
        }],
        isError: true,
      };
    }
  }
);
```

> **Why not throw?** If your handler throws an unhandled exception, the MCP SDK returns a protocol-level error that the LLM may not handle gracefully. By returning `isError: true` with a descriptive message, the LLM can understand what went wrong and potentially retry or adjust its approach.

---

## 2.4 Implementing Resources

Resources expose data that the LLM can read — files, database records, API responses, or any structured content. Unlike tools, resources are **read-only** and **non-destructive**.

### The `server.resource()` Pattern

```typescript
server.resource(
  name,          // string: unique identifier
  uriTemplate,   // string: URI pattern (e.g. "github://issues/{owner}/{repo}")
  handler        // async function: receives URI variables, returns contents
);
```

### Static Resource (Fixed URI)

A static resource has a fixed URI with no variables:

```typescript
server.resource(
  "server-info",
  "info://server",
  async (uri) => ({
    contents: [{
      uri: uri.href,
      text: JSON.stringify({
        name: "github-issues-mcp",
        version: "1.0.0",
        capabilities: ["list-issues", "get-issue", "create-issue"],
      }, null, 2),
    }],
  })
);
```

### Dynamic Resource (URI Template)

Dynamic resources use URI templates with variables. Import `ResourceTemplate` to define patterns:

```typescript
import { ResourceTemplate } from "@modelcontextprotocol/sdk/server/mcp.js";

server.resource(
  "issue-detail",
  new ResourceTemplate("github://issues/{owner}/{repo}/{number}", {
    list: async () => ({
      resources: [
        {
          uri: "github://issues/microsoft/vscode/1",
          name: "VS Code Issue #1",
        },
      ],
    }),
  }),
  async (uri, variables) => {
    const { owner, repo, number } = variables;

    const response = await fetch(
      `https://api.github.com/repos/${owner}/${repo}/issues/${number}`
    );
    const issue = await response.json();

    return {
      contents: [{
        uri: uri.href,
        text: JSON.stringify(issue, null, 2),
      }],
    };
  }
);
```

### Handler Return Format

Resource handlers return an object with a `contents` array:

```typescript
return {
  contents: [{
    uri: uri.href,      // The resolved URI
    text: "...",         // Text content (for text resources)
    // OR
    blob: "base64...",   // Binary content (for images, files, etc.)
    mimeType: "...",     // Optional MIME type hint
  }],
};
```

### When to Use Resources vs Tools

| Use Resources When... | Use Tools When... |
|---|---|
| Exposing read-only data | Performing actions with side effects |
| Content is addressable by URI | Operation requires input parameters |
| LLM needs context/background info | LLM needs to trigger something |
| Data can be cached | Results vary per invocation |

---

## 2.5 Implementing Prompts

Prompts are reusable prompt templates that the LLM or user can invoke. They define structured messages with optional arguments, providing consistent starting points for common tasks.

### The `server.prompt()` Pattern

```typescript
server.prompt(
  name,          // string: unique identifier
  description,   // string: what this prompt template does
  argsSchema,    // object: Zod schema for prompt arguments (optional)
  handler        // async function: receives arguments, returns messages
);
```

### Complete Prompt Example

```typescript
server.prompt(
  "analyze-issue",
  "Generate an analysis prompt for a GitHub issue",
  {
    owner: z.string().describe("Repository owner"),
    repo: z.string().describe("Repository name"),
    issue_number: z.number().int().describe("Issue number to analyze"),
  },
  async ({ owner, repo, issue_number }) => {
    const response = await fetch(
      `https://api.github.com/repos/${owner}/${repo}/issues/${issue_number}`
    );
    const issue = await response.json();

    return {
      messages: [
        {
          role: "user" as const,
          content: {
            type: "text" as const,
            text: [
              `Please analyze the following GitHub issue and provide:`,
              `1. A summary of the problem`,
              `2. Potential root causes`,
              `3. Suggested solutions with effort estimates`,
              `4. Related areas of the codebase that may be affected`,
              ``,
              `## Issue #${issue.number}: ${issue.title}`,
              `**State:** ${issue.state}`,
              `**Author:** ${issue.user.login}`,
              `**Labels:** ${issue.labels.map((l: any) => l.name).join(", ") || "none"}`,
              ``,
              `### Description`,
              issue.body ?? "(no description provided)",
            ].join("\n"),
          },
        },
      ],
    };
  }
);
```

### Prompt Without Arguments

Prompts can also have no arguments — useful for standard templates:

```typescript
server.prompt(
  "code-review",
  "Standard code review prompt template",
  async () => ({
    messages: [
      {
        role: "user" as const,
        content: {
          type: "text" as const,
          text: [
            "Please review the provided code for:",
            "- Correctness and potential bugs",
            "- Security vulnerabilities",
            "- Performance issues",
            "- Code style and readability",
            "- Missing error handling",
            "",
            "Format your response with severity levels: 🔴 Critical, 🟡 Warning, 🟢 Suggestion",
          ].join("\n"),
        },
      },
    ],
  })
);
```

---

## 2.6 Transport Configuration

The transport layer determines how the MCP server communicates with clients. The SDK supports two transport types.

### stdio Transport (Local Development)

stdio is the default transport for local MCP servers. The client launches the server as a child process and communicates via stdin/stdout.

```typescript
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StdioServerTransport } from "@modelcontextprotocol/sdk/server/stdio.js";

const server = new McpServer({
  name: "my-server",
  version: "1.0.0",
});

// Register tools, resources, prompts here...

const transport = new StdioServerTransport();
await server.connect(transport);
```

> **⚠️ Critical:** When using stdio transport, **never use `console.log()`** for debugging output. `console.log()` writes to stdout, which is the transport channel. Use `console.error()` instead — it writes to stderr, which is separate from the transport.

```typescript
// ✅ Correct: debug output to stderr
console.error("Processing request for:", owner, repo);

// ❌ Wrong: this corrupts the stdio transport!
console.log("Processing request for:", owner, repo);
```

### Streamable HTTP Transport (Remote Deployment)

For remote or shared servers, use the Streamable HTTP transport:

```typescript
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import express from "express";

const app = express();
app.use(express.json());

const server = new McpServer({
  name: "my-server",
  version: "1.0.0",
});

// Register tools, resources, prompts here...

app.post("/mcp", async (req, res) => {
  const transport = new StreamableHTTPServerTransport({
    sessionIdGenerator: () => crypto.randomUUID(),
  });
  await server.connect(transport);
  await transport.handleRequest(req, res);
});

app.get("/mcp", async (req, res) => {
  // SSE endpoint for server-to-client notifications
  const transport = new StreamableHTTPServerTransport({
    sessionIdGenerator: () => crypto.randomUUID(),
  });
  await server.connect(transport);
  await transport.handleRequest(req, res);
});

app.delete("/mcp", async (req, res) => {
  // Session termination
  res.status(200).end();
});

app.listen(3000, () => {
  console.error("MCP server listening on http://localhost:3000/mcp");
});
```

### Choosing a Transport

| Aspect | stdio | Streamable HTTP |
|---|---|---|
| **Deployment** | Local, single user | Remote, multi-user |
| **Client launches server?** | Yes | No (server runs independently) |
| **Network required?** | No | Yes |
| **Authentication** | Inherited from OS | Must implement (headers, tokens) |
| **Use when** | VS Code, local dev | Shared team servers, cloud deployment |

---

## 2.7 VS Code Configuration

### Configuring an MCP Server with stdio

Create a `.vscode/mcp.json` file in your workspace:

```json
{
  "servers": {
    "github-issues": {
      "type": "stdio",
      "command": "npx",
      "args": ["tsx", "src/server.ts"],
      "env": {
        "GITHUB_TOKEN": "${input:githubToken}"
      }
    }
  },
  "inputs": [
    {
      "id": "githubToken",
      "type": "promptString",
      "description": "GitHub Personal Access Token",
      "password": true
    }
  ]
}
```

### Configuring an MCP Server with HTTP

For remote HTTP servers:

```json
{
  "servers": {
    "github-issues-remote": {
      "type": "http",
      "url": "http://localhost:3000/mcp"
    }
  }
}
```

### Alternative: Using Compiled JavaScript

For production or when you want to avoid the `tsx` dependency:

```json
{
  "servers": {
    "github-issues": {
      "type": "stdio",
      "command": "node",
      "args": ["dist/server.js"],
      "env": {
        "GITHUB_TOKEN": "${input:githubToken}"
      }
    }
  }
}
```

> **💡 Tip:** After creating or modifying `mcp.json`, open the Command Palette (`Ctrl+Shift+P` / `Cmd+Shift+P`) and run **"MCP: List Servers"** to verify VS Code discovered your server. You can start, stop, and restart servers from there.

### Testing with GitHub Copilot Chat

Once configured, your MCP tools appear in GitHub Copilot Chat:

1. Open Copilot Chat (`Ctrl+Shift+I` / `Cmd+Shift+I`)
2. Switch to **Agent mode** (select from the mode dropdown)
3. Ask a question that would trigger your tool:
   ```
   List the open issues in microsoft/vscode
   ```
4. Copilot identifies the `list-issues` tool, shows you the parameters, and asks for confirmation
5. After approval, the tool executes and Copilot incorporates the results

### Testing with MCP Inspector

The [MCP Inspector](https://github.com/modelcontextprotocol/inspector) is a dedicated debugging tool:

```bash
# Run the inspector against your server
npx @modelcontextprotocol/inspector npx tsx src/server.ts
```

The inspector opens a web UI where you can:

- View all registered tools, resources, and prompts
- Call tools with custom inputs and see raw responses
- Inspect the JSON-RPC messages exchanged
- Verify JSON Schema generated from your Zod schemas

---

## 2.8 Comparison: TypeScript vs Python

If you have completed the Python FastMCP module, here is how the two approaches compare:

| Aspect | TypeScript SDK | Python FastMCP |
|---|---|---|
| **Package** | `@modelcontextprotocol/sdk` | `fastmcp` |
| **Schema validation** | Zod (explicit schemas) | Type hints (automatic inference) |
| **Tool definition** | `server.tool(name, desc, schema, handler)` | `@mcp.tool()` decorator |
| **Resource definition** | `server.resource(name, uri, handler)` | `@mcp.resource("uri://...")` decorator |
| **Prompt definition** | `server.prompt(name, desc, schema, handler)` | `@mcp.prompt()` decorator |
| **Async model** | `async/await` (Promises) | `async/await` (asyncio) |
| **Type safety** | Compile-time (tsc) + Runtime (Zod) | Runtime (type hints + Pydantic) |
| **Package manager** | npm / pnpm | uv / pip |
| **Dev execution** | `npx tsx src/server.ts` | `uv run python server.py` |
| **Runtime** | Node.js 22+, Bun, Deno | Python 3.12+ |
| **Ecosystem** | npm packages | PyPI packages |
| **Boilerplate** | Slightly more (explicit schemas) | Less (decorators + docstrings) |
| **Schema docs** | `.describe()` on Zod fields | Docstrings and type annotations |

### Style Comparison

**TypeScript:**

```typescript
server.tool(
  "add",
  "Add two numbers",
  { a: z.number(), b: z.number() },
  async ({ a, b }) => ({
    content: [{ type: "text", text: String(a + b) }],
  })
);
```

**Python:**

```python
@mcp.tool()
def add(a: int, b: int) -> int:
    """Add two numbers."""
    return a + b
```

> **Key Insight:** Python FastMCP is more concise thanks to decorators and automatic schema inference from type hints. TypeScript requires explicit Zod schemas, but this gives you more control and richer validation (ranges, patterns, enums). Both approaches are equally powerful — choose based on your team's stack.

---

## 2.9 Best Practices

### 1. Zod Schemas Are Documentation for the LLM

The LLM reads your Zod schema descriptions to understand what each parameter means. Write them like you're writing documentation for a junior developer:

```typescript
// ❌ Minimal — LLM has to guess
{
  owner: z.string(),
  state: z.string(),
}

// ✅ Descriptive — LLM knows exactly what to provide
{
  owner: z.string()
    .describe("GitHub repository owner or organization, e.g. 'microsoft'"),
  state: z.enum(["open", "closed", "all"])
    .default("open")
    .describe("Filter issues by state. Defaults to 'open'"),
}
```

### 2. Use Proper TypeScript Types

Leverage TypeScript's type system for internal code. Even though Zod validates inputs, typed interfaces make your code more maintainable:

```typescript
interface GitHubIssue {
  number: number;
  title: string;
  state: "open" | "closed";
  body: string | null;
  user: { login: string };
  labels: Array<{ name: string }>;
}

// Use in handler
const issues: GitHubIssue[] = await response.json();
```

### 3. Console.error for Logging

This cannot be stressed enough: **use `console.error()` for all logging** when using stdio transport.

```typescript
// ✅ Safe logging — goes to stderr
console.error("[INFO] Server starting...");
console.error("[DEBUG] Fetching issues for:", owner, repo);
console.error("[ERROR] API request failed:", error.message);

// ❌ Breaks stdio transport — goes to stdout
console.log("Server starting...");
```

> **Why?** When using stdio transport, stdout IS the transport channel. Any non-JSON-RPC output on stdout corrupts the message stream and crashes the connection. stderr is safe because it is a separate file descriptor that the MCP client ignores.

### 4. Error Boundaries in Tool Handlers

Every tool handler should have a top-level try/catch. An unhandled exception crashes the server or returns an unhelpful protocol error:

```typescript
server.tool("my-tool", "Does something", { input: z.string() },
  async ({ input }) => {
    try {
      // Your logic here
      const result = await doSomething(input);
      return {
        content: [{ type: "text", text: result }],
      };
    } catch (error) {
      console.error("[ERROR] my-tool failed:", error);
      return {
        content: [{
          type: "text",
          text: `Error: ${error instanceof Error ? error.message : "Unknown error"}`,
        }],
        isError: true,
      };
    }
  }
);
```

### 5. Environment Variables for Secrets

Never hardcode API keys or tokens. Use environment variables:

```typescript
const GITHUB_TOKEN = process.env.GITHUB_TOKEN;

if (!GITHUB_TOKEN) {
  console.error("Error: GITHUB_TOKEN environment variable is required");
  process.exit(1);
}

// Use in fetch headers
const headers = {
  "Authorization": `Bearer ${GITHUB_TOKEN}`,
  "Accept": "application/vnd.github.v3+json",
};
```

### 6. Tool Naming Conventions

- Use **kebab-case** for tool names: `list-issues`, `get-pull-request`
- Be specific: `list-github-issues` is better than `list` when your server has multiple domains
- Keep names short but descriptive — the LLM reads them

### 7. Return Structured Data as Formatted Text

The LLM processes text better than raw JSON. Format your results:

```typescript
// ❌ Raw JSON dump — harder for LLM to summarize
return {
  content: [{ type: "text", text: JSON.stringify(issues) }],
};

// ✅ Formatted text — LLM can easily read and summarize
const formatted = issues.map(issue =>
  `- #${issue.number} [${issue.state}] ${issue.title} (by @${issue.user.login})`
).join("\n");

return {
  content: [{
    type: "text",
    text: `Found ${issues.length} issues:\n\n${formatted}`,
  }],
};
```

---

## 2.10 Putting It All Together

Here is a complete server that implements tools, resources, and prompts:

```typescript
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StdioServerTransport } from "@modelcontextprotocol/sdk/server/stdio.js";
import { ResourceTemplate } from "@modelcontextprotocol/sdk/server/mcp.js";
import { z } from "zod";

const GITHUB_TOKEN = process.env.GITHUB_TOKEN ?? "";

const server = new McpServer({
  name: "github-issues-mcp",
  version: "1.0.0",
});

// --- Tool: List Issues ---
server.tool(
  "list-issues",
  "List issues from a GitHub repository",
  {
    owner: z.string().describe("Repository owner (e.g. 'microsoft')"),
    repo: z.string().describe("Repository name (e.g. 'vscode')"),
    state: z.enum(["open", "closed", "all"]).default("open"),
  },
  async ({ owner, repo, state }) => {
    try {
      const res = await fetch(
        `https://api.github.com/repos/${owner}/${repo}/issues?state=${state}`,
        { headers: { Authorization: `Bearer ${GITHUB_TOKEN}` } }
      );
      const issues = await res.json();
      const text = issues
        .map((i: any) => `#${i.number} [${i.state}] ${i.title}`)
        .join("\n");
      return { content: [{ type: "text", text }] };
    } catch (error) {
      return {
        content: [{
          type: "text",
          text: `Error: ${error instanceof Error ? error.message : String(error)}`,
        }],
        isError: true,
      };
    }
  }
);

// --- Resource: Repository Info ---
server.resource(
  "repo-info",
  new ResourceTemplate("github://repos/{owner}/{repo}", {
    list: undefined,
  }),
  async (uri, { owner, repo }) => {
    const res = await fetch(
      `https://api.github.com/repos/${owner}/${repo}`,
      { headers: { Authorization: `Bearer ${GITHUB_TOKEN}` } }
    );
    const data = await res.json();
    return {
      contents: [{
        uri: uri.href,
        text: JSON.stringify(data, null, 2),
      }],
    };
  }
);

// --- Prompt: Triage Issue ---
server.prompt(
  "triage-issue",
  "Generate a prompt to triage a GitHub issue",
  { title: z.string(), body: z.string() },
  async ({ title, body }) => ({
    messages: [{
      role: "user",
      content: {
        type: "text",
        text: `Triage this issue:\n\nTitle: ${title}\n\n${body}\n\nProvide: priority (P0-P3), category, and suggested assignee team.`,
      },
    }],
  })
);

// --- Start Server ---
const transport = new StdioServerTransport();
await server.connect(transport);
console.error("GitHub Issues MCP server running on stdio");
```

---

## Key Takeaways

1. **The TypeScript MCP SDK is the official reference implementation** — it is the most mature and feature-complete SDK in the ecosystem.

2. **Zod provides dual safety** — compile-time type inference through TypeScript AND runtime validation. Your schemas double as documentation for the LLM.

3. **Three primitives** — Tools (actions), Resources (data), and Prompts (templates) cover all MCP server use cases.

4. **Transport choice matters** — Use stdio for local development with VS Code; use Streamable HTTP for remote or shared deployments.

5. **`console.error()`, not `console.log()`** — This is the #1 debugging pitfall with stdio transport. All logging must go to stderr.

6. **Error boundaries are essential** — Always wrap tool handlers in try/catch and return errors as `isError: true` content.

---

## 🏋️ Exercise

Ready to practice? Head to the hands-on exercise:

👉 **[Exercise: Build a GitHub Issues MCP Server (TypeScript)](../../exercises/typescript/)**

In the exercise you will:

- Set up a TypeScript MCP project from scratch
- Implement `list-issues`, `get-issue`, and `create-issue` tools with full Zod validation
- Add a `repo-info` resource and an `analyze-issue` prompt
- Configure VS Code and test with GitHub Copilot Chat
- Debug with MCP Inspector

---

## Next Module

➡️ **[Module 3: MCP with Java & Spring AI](module3-java-spring-ai-mcp.md)** — Build MCP servers and clients using Java with the Spring AI MCP framework.
