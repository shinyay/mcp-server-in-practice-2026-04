# Module 1: MCP Protocol Fundamentals

> **Duration:** 60 minutes | **Type:** Lecture + Interactive Demo

## Learning Objectives

After completing this module, participants will be able to:

- Explain what MCP is and why it exists
- Describe the client-server architecture and its three layers
- Identify the three primitives (Tools, Resources, Prompts) and Sampling
- Compare stdio vs Streamable HTTP transports and choose the right one
- Understand the connection lifecycle and capability negotiation process

---

## 1.1 The Problem MCP Solves

### The Integration Fragmentation Problem

Before MCP, every AI model needed custom integrations for every external tool or data source it wanted to use. Each integration was hand-built, tightly coupled, and non-reusable.

Consider a world with **N** AI models and **M** tools:

- Without a standard protocol, you need **N × M** custom integrations
- Each integration has its own authentication, data format, and error handling
- Adding one new model means building M new integrations
- Adding one new tool means building N new integrations

This is the same problem the tech industry has solved before — USB standardized peripheral connections, HTTP standardized web communication, and LSP (Language Server Protocol) standardized editor-language interactions.

### The N×M Problem vs MCP's Hub-and-Spoke Model

```
Without MCP (N×M integrations):       With MCP (N+M integrations):

  Claude ──── GitHub API                 Claude ─────┐
  Claude ──── Slack API                  GPT ────────┤
  Claude ──── Database                   Gemini ─────┤── MCP Protocol
  GPT ─────── GitHub API                 Copilot ────┘       │
  GPT ─────── Slack API                                      │
  GPT ─────── Database                             ┌─────────┼─────────┐
  Gemini ──── GitHub API                           │         │         │
  Gemini ──── Slack API                        GitHub     Slack    Database
  Gemini ──── Database                         Server    Server    Server

  9 integrations needed                  4 + 3 = 7 connections
  (3 models × 3 tools)                  Each side implements MCP once
```

### The "USB-C for AI" Analogy

MCP is often described as **"USB-C for AI"** — a single, universal protocol that allows any AI model to connect to any tool or data source. Just as USB-C lets any device connect to any peripheral without custom cables, MCP lets any AI application connect to any external capability without custom integration code.

### Origin and Governance

- **Created by Anthropic** in November 2024 as an open-source protocol
- **Now governed by the Linux Foundation** under the **Agentic AI Foundation**
- **Supported by major industry players:**
  - Anthropic (creator)
  - OpenAI (adopted for ChatGPT and Agents SDK)
  - Google (DeepMind integration)
  - Microsoft (GitHub Copilot, VS Code)
  - AWS, Meta, and many more
- **Open specification** — anyone can implement MCP servers and clients
- Rapidly growing ecosystem with thousands of community-built servers

---

## 1.2 Architecture Overview

### The Three-Layer Architecture

MCP defines a clear separation of concerns across three layers:

```
┌─────────────────────────────────────────────┐
│                   Host                       │
│  (e.g., VS Code, Claude Desktop, IDE)       │
│                                              │
│  ┌─────────────────────────────────────┐    │
│  │              Client                  │    │
│  │  (e.g., GitHub Copilot extension,   │    │
│  │   Claude client, AI agent)          │    │
│  │                                      │    │
│  │    Manages MCP connections &         │    │
│  │    routes tool calls from the LLM    │    │
│  └──────────────┬──────────────────────┘    │
│                  │                            │
└──────────────────┼────────────────────────────┘
                   │  MCP Protocol
                   │  (JSON-RPC 2.0)
                   │
┌──────────────────┴────────────────────────────┐
│                 Server                         │
│  (Your MCP server — what you'll build today!) │
│                                                │
│  Exposes: Tools, Resources, Prompts            │
│  Connects to: APIs, databases, file systems    │
└────────────────────────────────────────────────┘
```

| Layer    | Role                                              | Examples                                    |
|----------|---------------------------------------------------|---------------------------------------------|
| **Host** | The application the user interacts with            | VS Code, Claude Desktop, custom AI app      |
| **Client** | Maintains 1:1 connection with an MCP server     | Copilot extension, Claude client SDK         |
| **Server** | Exposes capabilities (tools, resources, prompts) | GitHub MCP server, filesystem server, custom |

**Key design principle:** A single host can run multiple clients, and each client connects to exactly one server. This enables composability — your IDE can simultaneously connect to a GitHub server, a database server, and a documentation server.

### JSON-RPC 2.0 Message Format

All MCP communication uses **JSON-RPC 2.0**, a lightweight remote procedure call protocol. There are three message types:

#### 1. Request (client → server or server → client)

A request expects a response. It always includes an `id` field.

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "list_issues",
    "arguments": {
      "repo": "owner/repo",
      "state": "open"
    }
  }
}
```

#### 2. Response (reply to a request)

A response matches the request's `id` and contains either a `result` or an `error`.

**Success response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Found 3 open issues:\n1. #42 - Fix login bug\n2. #43 - Add dark mode\n3. #44 - Update docs"
      }
    ]
  }
}
```

**Error response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "error": {
    "code": -32602,
    "message": "Invalid params: 'repo' is required"
  }
}
```

#### 3. Notification (fire-and-forget)

A notification has **no `id` field** and expects **no response**. Used for one-way signals.

```json
{
  "jsonrpc": "2.0",
  "method": "notifications/initialized"
}
```

> **💡 Quick check:** How do you tell the difference between a request and a notification? *Answer: Requests have an `id` field; notifications don't.*

---

## 1.3 The Three Primitives

MCP defines three core primitives that servers can expose. Think of these as the vocabulary of capabilities that an MCP server speaks.

### Tools — Actions the AI Can Perform

**Analogy:** Tools are like REST API POST/PUT/DELETE endpoints that the AI can call. They *do* things.

Tools are functions that the LLM can invoke to perform actions. They can have **side effects** — creating issues, sending messages, writing files, querying databases.

**Key characteristics:**
- **Model-controlled:** The LLM decides when and how to call tools based on the user's request
- **Side effects:** Tools can modify external state (create, update, delete)
- **Typed inputs:** Parameters are defined with JSON Schema for validation
- **Structured output:** Results are returned as content blocks (text, images, etc.)

**Complete tool definition example:**

```json
{
  "name": "create_issue",
  "description": "Create a new issue in a GitHub repository. Use this when the user wants to file a bug report, feature request, or task.",
  "inputSchema": {
    "type": "object",
    "properties": {
      "owner": {
        "type": "string",
        "description": "Repository owner (username or organization)"
      },
      "repo": {
        "type": "string",
        "description": "Repository name"
      },
      "title": {
        "type": "string",
        "description": "Issue title"
      },
      "body": {
        "type": "string",
        "description": "Issue body in Markdown format"
      },
      "labels": {
        "type": "array",
        "items": { "type": "string" },
        "description": "Labels to apply to the issue"
      }
    },
    "required": ["owner", "repo", "title"]
  }
}
```

**How the LLM uses a tool:**

1. The LLM receives the tool definitions during capability negotiation
2. When the user says "Create an issue for the login bug", the LLM constructs a `tools/call` request
3. The MCP server executes the action and returns the result
4. The LLM incorporates the result into its response to the user

### Resources — Data the AI Can Read

**Analogy:** Resources are like GET endpoints or file system paths — read-only data that the AI can access.

Resources represent data that the LLM can read to gain context. They are **read-only** and have no side effects.

**Key characteristics:**
- **Application-controlled:** The host application decides which resources to expose to the LLM
- **Read-only:** Resources never modify state
- **URI-based:** Each resource has a unique URI for addressing
- **MIME-typed:** Content type is specified (text/plain, application/json, etc.)

**Static resource example:**

```json
{
  "uri": "repo://github/anthropics/mcp/readme",
  "name": "Repository README",
  "description": "The README.md file for the MCP repository",
  "mimeType": "text/markdown"
}
```

**Dynamic resource template example:**

Resource templates use URI templates (RFC 6570) to allow parameterized access:

```json
{
  "uriTemplate": "repo://github/{owner}/{repo}/issues/{issue_number}",
  "name": "GitHub Issue",
  "description": "Details of a specific GitHub issue",
  "mimeType": "application/json"
}
```

When the LLM needs information about issue #42 in `anthropics/mcp`, it resolves the template to `repo://github/anthropics/mcp/issues/42`.

### Prompts — Reusable Templates

**Analogy:** Prompts are like stored procedures or template functions — predefined workflows that combine instructions with dynamic data.

Prompts are reusable prompt templates that can accept arguments. They allow servers to define structured workflows that the LLM can follow.

**Key characteristics:**
- **User-controlled:** Typically exposed as slash commands or menu options
- **Parameterized:** Accept arguments to customize the prompt
- **Multi-step:** Can include multiple messages (system, user, assistant)
- **Composable:** Can reference resources and suggest tool usage

**Complete prompt example:**

```json
{
  "name": "code_review",
  "description": "Perform a thorough code review of the specified pull request",
  "arguments": [
    {
      "name": "pr_number",
      "description": "Pull request number to review",
      "required": true
    },
    {
      "name": "focus_areas",
      "description": "Specific areas to focus on (e.g., security, performance)",
      "required": false
    }
  ]
}
```

**When resolved (prompts/get), the server returns messages:**

```json
{
  "messages": [
    {
      "role": "system",
      "content": {
        "type": "text",
        "text": "You are a senior code reviewer. Review the following pull request changes carefully."
      }
    },
    {
      "role": "user",
      "content": {
        "type": "text",
        "text": "Please review PR #42. Focus on: security, performance.\n\nDiff:\n```diff\n+ async function authenticate(token) {\n+   return await verifyJWT(token);\n+ }\n```"
      }
    }
  ]
}
```

### Primitives at a Glance

| Primitive    | Controlled By | Direction    | Side Effects | Use Case                  |
|-------------|---------------|-------------|-------------|---------------------------|
| **Tools**    | LLM (model)   | Model → Server | Yes         | Create issues, send messages |
| **Resources**| Application   | Server → Client | No          | Read files, fetch data     |
| **Prompts**  | User          | Server → Client | No          | Slash commands, workflows  |

### Sampling — Server-Initiated LLM Calls (Advanced)

Sampling is an advanced capability that inverts the typical flow: instead of the client calling the server, the **server asks the client's LLM** to reason about something.

**How it works:**

1. The server sends a `sampling/createMessage` request to the client
2. The client forwards the request to the LLM (with user approval)
3. The LLM generates a response
4. The client sends the response back to the server

**Why it matters:**

- Enables **agentic patterns** where the server can leverage LLM reasoning
- Supports recursive problem decomposition
- The server can ask the LLM to analyze data, make decisions, or generate content as part of a larger workflow

**Example use case:** A code analysis server detects a potential bug and asks the LLM "Is this variable potentially null at line 42? Explain your reasoning."

> **📝 Note:** Sampling is powerful but adds complexity. We won't build sampling-enabled servers in this workshop, but it's important to know the capability exists.

---

## 1.4 Transport Options

MCP supports two transport mechanisms for communication between clients and servers. The choice of transport determines where and how your server can run.

### stdio (Standard I/O)

The simplest transport. Communication happens through **stdin** (input) and **stdout** (output) pipes of a subprocess.

```
┌──────────┐  stdin (JSON-RPC)   ┌──────────┐
│          │ ──────────────────→ │          │
│  Client  │                     │  Server  │
│          │ ←────────────────── │ (child   │
│          │  stdout (JSON-RPC)  │ process) │
└──────────┘                     └──────────┘
```

**How it works:**
1. The client spawns the server as a child process
2. The client writes JSON-RPC messages to the server's stdin
3. The server writes JSON-RPC responses to stdout
4. stderr is available for logging (not protocol messages)

**Characteristics:**
- ✅ **Zero configuration** — no ports, no URLs, no auth
- ✅ **Secure by default** — no network exposure
- ✅ **Simple to debug** — pipe messages are easy to inspect
- ❌ **Local only** — client and server must be on the same machine
- ❌ **Single user** — one client process per server process

**Best for:** Desktop applications, IDE integrations, personal developer tools, local development.

**Configuration example (VS Code / Copilot CLI):**

```json
{
  "mcpServers": {
    "my-server": {
      "command": "python",
      "args": ["server.py"],
      "env": {
        "API_KEY": "..."
      }
    }
  }
}
```

### Streamable HTTP

The modern remote transport. Uses standard HTTP with **Server-Sent Events (SSE)** for server-to-client streaming.

```
┌──────────┐  HTTP POST (JSON-RPC)       ┌──────────┐
│          │ ──────────────────────────→ │          │
│  Client  │                             │  Server  │
│          │ ←────────────────────────── │ (remote) │
│          │  SSE stream (JSON-RPC)      │          │
└──────────┘                             └──────────┘
```

**How it works:**
1. The server exposes a single HTTP endpoint (e.g., `/mcp`)
2. Clients send JSON-RPC messages as HTTP POST requests
3. The server responds with JSON-RPC results, optionally via SSE for streaming
4. Sessions are tracked via the `Mcp-Session-Id` header
5. Authentication uses **OAuth 2.1** (Authorization Code + PKCE)

**Characteristics:**
- ✅ **Remote-capable** — works across networks and the internet
- ✅ **Multi-user** — multiple clients can connect simultaneously
- ✅ **Production-ready** — standard HTTP infrastructure (load balancers, firewalls)
- ✅ **Authenticated** — OAuth 2.1 provides enterprise-grade security
- ❌ **More complex setup** — requires HTTP server, auth configuration
- ❌ **Network dependency** — requires reliable connectivity

**Best for:** Team tools, cloud deployments, production services, multi-user environments.

**Configuration example:**

```json
{
  "mcpServers": {
    "remote-server": {
      "url": "https://mcp.example.com/mcp",
      "headers": {
        "Authorization": "Bearer <token>"
      }
    }
  }
}
```

### Transport Comparison

| Feature             | stdio                        | Streamable HTTP               |
|---------------------|------------------------------|-------------------------------|
| **Network**         | Local only                   | Any (local, LAN, internet)    |
| **Authentication**  | None (OS-level process isolation) | OAuth 2.1                 |
| **Setup complexity**| Minimal (just a command)     | Moderate (HTTP server + auth) |
| **Multi-user**      | No (1 client per process)    | Yes (concurrent sessions)     |
| **Streaming**       | Native (stdout is a stream)  | SSE (Server-Sent Events)      |
| **Session mgmt**    | Implicit (process lifetime)  | Explicit (Mcp-Session-Id)     |
| **Deployment**      | Local machine                | Anywhere (cloud, containers)  |
| **Best for**        | Personal dev tools, IDEs     | Enterprise, team tools        |

### SSE Transport (Legacy)

> ⚠️ **Deprecated:** The original SSE-only transport (separate SSE endpoint for server→client, POST for client→server) is being phased out in favor of Streamable HTTP. If you encounter documentation referencing a separate `/sse` endpoint, that's the legacy transport. **Use Streamable HTTP for all new projects.**

---

## 1.5 Lifecycle & Capability Negotiation

Every MCP connection follows a defined lifecycle. Understanding this lifecycle is essential for building robust servers.

### Connection Lifecycle

```
Client                                         Server
  │                                               │
  │  ┌─────────────── Initialization ───────────┐ │
  │  │                                           │ │
  │──┤── initialize ────────────────────────────→│─│
  │  │   {                                       │ │
  │  │     "protocolVersion": "2025-06-18",      │ │
  │  │     "capabilities": {                     │ │
  │  │       "sampling": {}                      │ │
  │  │     },                                    │ │
  │  │     "clientInfo": {                       │ │
  │  │       "name": "copilot-cli",              │ │
  │  │       "version": "1.0.0"                  │ │
  │  │     }                                     │ │
  │  │   }                                       │ │
  │  │                                           │ │
  │──┤←─ initialize response ───────────────────│─│
  │  │   {                                       │ │
  │  │     "protocolVersion": "2025-06-18",      │ │
  │  │     "capabilities": {                     │ │
  │  │       "tools": { "listChanged": true },   │ │
  │  │       "resources": {},                    │ │
  │  │       "prompts": {}                       │ │
  │  │     },                                    │ │
  │  │     "serverInfo": {                       │ │
  │  │       "name": "github-server",            │ │
  │  │       "version": "0.5.0"                  │ │
  │  │     }                                     │ │
  │  │   }                                       │ │
  │  │                                           │ │
  │──┤── notifications/initialized ─────────────→│─│
  │  │                                           │ │
  │  └───────────────────────────────────────────┘ │
  │                                               │
  │  ┌─────────── Normal Operation ─────────────┐ │
  │  │                                           │ │
  │──┤── tools/list ────────────────────────────→│─│
  │──┤←─ tools list response ───────────────────│─│
  │  │                                           │ │
  │──┤── tools/call ────────────────────────────→│─│
  │──┤←─ tool result ───────────────────────────│─│
  │  │                                           │ │
  │──┤── resources/read ────────────────────────→│─│
  │──┤←─ resource content ──────────────────────│─│
  │  │                                           │ │
  │  └───────────────────────────────────────────┘ │
  │                                               │
  │  ┌──────────── Shutdown ────────────────────┐ │
  │  │                                           │ │
  │──┤── close connection / signal ─────────────→│─│
  │  │                                           │ │
  │  └───────────────────────────────────────────┘ │
  │                                               │
```

### Phase 1: Initialization

The initialization handshake establishes the protocol version and exchanges capabilities.

1. **Client sends `initialize` request** with:
   - `protocolVersion` — the protocol version the client supports
   - `capabilities` — what the client can do (e.g., sampling support)
   - `clientInfo` — name and version of the client

2. **Server responds** with:
   - `protocolVersion` — agreed protocol version
   - `capabilities` — what the server offers (tools, resources, prompts)
   - `serverInfo` — name and version of the server

3. **Client sends `notifications/initialized`** — a notification (no response expected) confirming the client is ready

> **💡 Why capability negotiation?** Not every server supports every feature. A simple file server might only expose resources. A GitHub server might expose tools and resources but no prompts. Capability negotiation lets both sides understand what's available before any calls are made.

### Phase 2: Normal Operation

After initialization, the client and server exchange messages freely:

- **`tools/list`** — Discover available tools
- **`tools/call`** — Invoke a tool with arguments
- **`resources/list`** — Discover available resources
- **`resources/read`** — Read a resource by URI
- **`prompts/list`** — Discover available prompts
- **`prompts/get`** — Resolve a prompt with arguments
- **`notifications/tools/list_changed`** — Server notifies that tools have changed

### Phase 3: Shutdown

Clean disconnection. The client closes the connection or the server process exits.

### Server Capabilities Reference

| Capability     | Description                                   |
|---------------|-----------------------------------------------|
| `tools`       | Server provides callable tools                 |
| `resources`   | Server provides readable resources             |
| `prompts`     | Server provides prompt templates               |
| `logging`     | Server supports log message notifications      |
| `listChanged` | Server will notify when tool/resource lists change |

---

## 1.6 Interactive Demo: MCP Inspector

The **MCP Inspector** is an official developer tool for testing and debugging MCP servers. Let's explore it hands-on.

### Option A: Web-Based Inspector

1. **Open the Inspector:**

   Visit [https://inspector.tools.modelcontextprotocol.io](https://inspector.tools.modelcontextprotocol.io)

### Option B: Local Inspector via npx

1. **Launch the Inspector locally:**

   ```bash
   npx @modelcontextprotocol/inspector
   ```

   This starts a local web UI (typically at `http://localhost:6274`).

### Walkthrough Steps

2. **Connect to a sample MCP server:**

   Configure a server using either transport:
   - **stdio:** Enter the command to run your server (e.g., `python server.py`)
   - **Streamable HTTP:** Enter the server URL

3. **Browse available tools:**
   - Click the **Tools** tab
   - Observe each tool's name, description, and input schema
   - Note how the JSON Schema defines the expected parameters

4. **Execute a tool call:**
   - Select a tool from the list
   - Fill in the required parameters
   - Click **Run**
   - Observe the JSON-RPC request sent and the response received

5. **Examine the message flow:**
   - Switch to the **Messages** or **History** tab
   - See the raw JSON-RPC messages exchanged
   - Identify the `id`, `method`, `params`, and `result` fields
   - Notice how requests and responses are correlated by `id`

6. **Explore Resources and Prompts:**
   - Browse the **Resources** tab to see available data sources
   - Browse the **Prompts** tab to see available templates
   - Resolve a prompt with arguments and examine the returned messages

> **🎯 Exercise:** While exploring, try to identify the three phases of the lifecycle (initialization, operation, shutdown) in the message history.

---

## Key Takeaways

| Concept                    | Summary                                                         |
|----------------------------|-----------------------------------------------------------------|
| **What is MCP?**           | Universal protocol for AI-tool integration ("USB-C for AI")     |
| **Architecture**           | Three layers — Host → Client → Server                          |
| **Message format**         | JSON-RPC 2.0 (requests, responses, notifications)               |
| **Three primitives**       | Tools (actions), Resources (data), Prompts (templates)          |
| **Two transports**         | stdio (local, simple) and Streamable HTTP (remote, production)  |
| **Lifecycle**              | Initialize → Negotiate capabilities → Operate → Shutdown       |
| **Governance**             | Open source, Linux Foundation, broad industry support           |

### Remember These Key Points

1. **MCP standardizes AI-tool communication** — build your integration once, use it everywhere
2. **Tools have side effects, Resources don't** — this distinction matters for safety and trust
3. **Capability negotiation happens first** — clients and servers agree on what's available before doing work
4. **Choose your transport based on deployment** — stdio for local, Streamable HTTP for production
5. **Today you'll build MCP servers** using both transports and all three primitives

---

## Next Module

**→ [Module 2: Building Your First MCP Server](./module2-first-server.md)**

In the next module, you'll build a working MCP server using Python and FastMCP. You'll define tools, resources, and prompts — and test them with the MCP Inspector.
