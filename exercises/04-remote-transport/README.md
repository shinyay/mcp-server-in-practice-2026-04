# Exercise 04: Remote Transport — From stdio to Streamable HTTP

## Overview

In Modules 2–3 you built MCP servers that communicate over **stdio** — the host launches the server as a child process and pipes JSON-RPC messages through stdin/stdout. This works perfectly for single-user, local development but has limitations when you need to:

- **Share a server across a team** — every developer would need the source code, runtime, and credentials installed locally.
- **Keep data close to the source** — if the server queries an internal database, running it on your laptop means data crosses the network twice.
- **Enforce security controls** — a centrally hosted server can validate OAuth tokens, apply rate limits, and audit every request.
- **Scale independently** — a remote server can be containerized, load-balanced, and monitored like any other microservice.

The MCP specification defines **Streamable HTTP** as the standard remote transport. In this exercise you will:

1. Convert your GitHub Issues MCP server from stdio to Streamable HTTP.
2. Test the remote server locally.
3. Implement OAuth 2.1 token validation using Azure Entra ID.
4. Connect VS Code to the remote server.

## Language Tracks

| Track | Directory |
|-------|-----------|
| 🐍 Python (FastMCP) | `python/starter/` and `python/solution/` |
| ☕ Java (Spring AI) | `java/starter/` and `java/solution/` |

Choose your track and follow the steps below. The concepts are identical; only the framework details differ.

---

## Prerequisites

- Completed Module 2 (GitHub Issues MCP server)
- GitHub Personal Access Token
- VS Code with GitHub Copilot
- *Optional for Step 3:* An Azure Entra ID tenant with an app registration

---

## Step 1: Change Transport from stdio to Streamable HTTP

The single most important change is **one line** in your entry point.

### Python

Open `server.py` and look at the `if __name__ == "__main__":` block.

**Before (stdio — Module 2):**

```python
if __name__ == "__main__":
    mcp.run()
```

**After (Streamable HTTP — this module):**

```python
if __name__ == "__main__":
    mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
```

That's it. FastMCP handles the HTTP server (via Uvicorn), the `/mcp` endpoint, SSE streaming, and session management for you.

### Java

In Spring AI MCP, add the `spring-ai-starter-mcp-server-webflux` dependency instead of the stdio starter, and set the port in `application.properties`:

```properties
spring.main.web-application-type=reactive
server.port=8000
```

### What Changed Under the Hood

| Aspect | stdio | Streamable HTTP |
|--------|-------|-----------------|
| Transport | stdin / stdout pipes | HTTP POST + Server-Sent Events |
| Lifecycle | Host launches & kills process | Server runs independently |
| Endpoint | N/A | `http://host:port/mcp` |
| Concurrency | Single client | Multiple concurrent clients |
| Auth | Implicit (process isolation) | Explicit (OAuth / API keys) |

---

## Step 2: Test Locally

### Start the Server

```bash
# Python
cd exercises/04-remote-transport/python/starter
cp .env.example .env        # Fill in your GITHUB_TOKEN
uv pip install -e .         # or: pip install -e .
python server.py
# → Uvicorn running on http://0.0.0.0:8000
```

### Verify with curl

```bash
# The MCP endpoint is /mcp — send an initialize request
curl -X POST http://localhost:8000/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {
      "protocolVersion": "2025-03-26",
      "capabilities": {},
      "clientInfo": { "name": "curl-test", "version": "1.0.0" }
    }
  }'
```

You should receive a JSON response with the server's capabilities and available tools.

### Test with MCP Inspector

```bash
npx @modelcontextprotocol/inspector
# Open the Inspector UI, choose "Streamable HTTP", enter http://localhost:8000/mcp
```

---

## Step 3: Implement OAuth 2.1 Token Validation

A remote MCP server is an HTTP endpoint — anyone who can reach it can call your tools. The MCP specification recommends **OAuth 2.1** for authentication.

In this exercise we use **Azure Entra ID** (formerly Azure AD) as the identity provider. The server validates JWT access tokens on every request.

### How It Works

```
┌────────┐     1. Get token      ┌──────────────┐
│ Client │ ───────────────────▶  │ Azure Entra  │
│(VS Code│                       │     ID       │
│Copilot)│ ◀─────────────────── │              │
└────┬───┘     2. JWT token      └──────────────┘
     │                                  │
     │  3. Call MCP server              │
     │     Authorization: Bearer <JWT>  │
     ▼                                  │
┌─────────┐   4. Validate JWT    ┌──────┴───────┐
│   MCP   │ ────────────────────▶│  JWKS keys   │
│ Server  │   (check sig, aud,   │  (cached)    │
│         │    iss, exp)         └──────────────┘
└─────────┘
```

### Your Task (Python)

Open `auth.py` in the starter directory. Implement the two TODO functions:

1. **`get_signing_keys()`** — Fetch the JWKS from Azure Entra ID using `httpx.get()`.
2. **`validate_token(token)`** — Decode and verify the JWT using `PyJWT`:
   - Get the unverified header to extract the `kid` (key ID).
   - Find the matching public key in the JWKS.
   - Call `jwt.decode()` with `algorithms=["RS256"]`, `audience=CLIENT_ID`, and `issuer=ISSUER`.

Check the solution in `python/solution/auth.py` if you get stuck.

### Environment Variables

```bash
# Add to your .env file
AZURE_TENANT_ID=your-tenant-id
AZURE_CLIENT_ID=your-client-id
```

---

## Step 4: Configure VS Code for Remote Connection

Once your server is running, tell VS Code to connect to it as a remote MCP server.

### `.vscode/mcp.json`

```json
{
  "servers": {
    "github-issues-remote": {
      "type": "http",
      "url": "http://localhost:8000/mcp",
      "headers": {
        "Authorization": "Bearer ${input:mcpToken}"
      }
    }
  },
  "inputs": [
    {
      "id": "mcpToken",
      "type": "promptString",
      "description": "Enter your OAuth access token for the MCP server",
      "password": true
    }
  ]
}
```

> **Without auth** (for local testing): remove the `headers` and `inputs` sections.
>
> ```json
> {
>   "servers": {
>     "github-issues-remote": {
>       "type": "http",
>       "url": "http://localhost:8000/mcp"
>     }
>   }
> }
> ```

### Test It

1. Start your remote MCP server (`python server.py`).
2. In VS Code, reload the window or restart the MCP extension.
3. Open Copilot Chat — you should see the 🔧 icon with your tools.
4. Try: *"List the open issues in octocat/Hello-World"*

---

## File Structure

```
exercises/04-remote-transport/
├── README.md                     ← You are here
├── python/
│   ├── starter/
│   │   ├── pyproject.toml        ← Dependencies (adds uvicorn, PyJWT, cryptography)
│   │   ├── server.py             ← Transport changed to streamable-http
│   │   ├── github_client.py      ← Same as Module 2 (no changes)
│   │   ├── auth.py               ← TODO: Implement OAuth token validation
│   │   └── .env.example
│   └── solution/
│       ├── pyproject.toml
│       ├── server.py
│       ├── github_client.py
│       ├── auth.py               ← Complete OAuth implementation
│       └── .env.example
└── java/
    ├── starter/
    └── solution/
```

## Key Takeaways

- Switching from stdio to Streamable HTTP is a **one-line change** in FastMCP.
- A remote MCP server is just an HTTP endpoint — use standard HTTP tooling to test, deploy, and monitor it.
- OAuth 2.1 with JWT validation secures the server — the MCP spec recommends this for production.
- VS Code connects to remote MCP servers via `type: "http"` in `mcp.json`.
