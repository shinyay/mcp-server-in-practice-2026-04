# Module 5: Go Remote — stdio → Streamable HTTP

> **Duration:** 75 minutes | **Type:** Hands-on Lab

## Learning Objectives

After completing this module, participants will be able to:

- Explain why remote MCP servers need HTTP transport
- Refactor a stdio MCP server to use Streamable HTTP
- Implement OAuth 2.1 authentication with Azure Entra ID
- Test remote connections from VS Code

---

## 5.1 Why Go Remote?

### The Limitations of stdio

In Modules 2–4, every MCP server ran locally via **stdio** — the host (VS Code) launched the server as a child process and piped JSON-RPC messages through stdin/stdout. This is ideal for single-developer workflows but breaks down in several real-world scenarios.

### Benefits of Remote MCP Servers

| Benefit | Description |
|---|---|
| **Team sharing** | One server serves multiple developers — no local setup required |
| **Data locality** | Server near the database/API reduces latency and data transfer |
| **Security** | Credentials stay server-side, never on developer machines |
| **Scalability** | Auto-scale the server independently of clients |
| **Centralized management** | Update once, everyone gets the latest version |
| **Auditability** | Centralized logging of every tool call and who made it |

### Local vs Remote Architecture

```
Local (stdio):                          Remote (Streamable HTTP):

┌─────────────┐                         ┌─────────────┐
│   VS Code   │                         │   VS Code   │
│  ┌────────┐ │                         │  ┌────────┐ │
│  │ Copilot│ │                         │  │ Copilot│ │
│  └───┬────┘ │                         │  └───┬────┘ │
│      │stdio │                         │      │HTTPS │
│  ┌───┴────┐ │                         └──────┼──────┘
│  │  MCP   │ │                                │ Network
│  │ Server │ │                         ┌──────┴──────┐
│  └───┬────┘ │                         │  MCP Server │
│      │      │                         │  (remote)   │
└──────┼──────┘                         └──────┬──────┘
       │                                       │
  ┌────┴────┐                             ┌────┴────┐
  │ GitHub  │                             │ GitHub  │
  │   API   │                             │   API   │
  └─────────┘                             └─────────┘

• Server runs as child process          • Server runs independently
• Credentials on dev machine            • Credentials server-side only
• One server per developer              • One server for the team
• Can't scale independently             • Scales like any microservice
```

> **💡 When to stay local:** If your MCP server only needs local files or user-specific config, stdio is simpler and has zero network overhead. Go remote when you need shared access, data locality, or centralized security.

---

## 5.2 Streamable HTTP Deep Dive

### How It Works

**Streamable HTTP** is the MCP specification's standard remote transport. It replaces the previous SSE (Server-Sent Events) transport with a simpler, more flexible approach.

The core idea: the client sends an HTTP POST request, and the server responds with either a single JSON-RPC response or a stream of events via SSE.

```
┌─────────┐                              ┌─────────────┐
│  Client  │ ── POST /mcp ──────────────→ │  MCP Server  │
│ (VS Code)│    Content-Type:             │              │
│          │    application/json          │              │
│          │    Body: JSON-RPC request    │              │
│          │                              │              │
│          │ ←── 200 OK ──────────────── │              │
│          │    Content-Type:             │              │
│          │    application/json          │              │
│          │    -OR-                      │              │
│          │    text/event-stream (SSE)   │              │
└─────────┘                              └─────────────┘
```

### Session Management

Sessions are tracked via the `Mcp-Session-Id` header:

1. **Client sends initialize request** → server generates a session ID
2. **Server responds** with `Mcp-Session-Id: <uuid>` header
3. **Client includes this header** on all subsequent requests
4. **Session ends** when the client sends `DELETE /mcp` or the session times out

### Stateless vs Stateful Modes

| Mode | Session State | Use Case |
|---|---|---|
| **Stateful** | Server tracks session context, open subscriptions | Interactive sessions, real-time notifications |
| **Stateless** | Each request is independent | Simple request/response, easy horizontal scaling |

### HTTP Endpoint Structure

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/mcp` | Send JSON-RPC messages (requests, responses, notifications) |
| `GET` | `/mcp` | Open an SSE stream for server-initiated notifications (optional) |
| `DELETE` | `/mcp` | Terminate the session |

### Content Types

- **Request:** `Content-Type: application/json` — standard JSON-RPC request
- **Response (single):** `Content-Type: application/json` — direct JSON-RPC response
- **Response (streaming):** `Content-Type: text/event-stream` — SSE stream with one or more JSON-RPC messages

### Example HTTP Request/Response

**Request:**

```http
POST /mcp HTTP/1.1
Host: localhost:8000
Content-Type: application/json
Mcp-Session-Id: 550e8400-e29b-41d4-a716-446655440000

{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/list"
}
```

**Response:**

```http
HTTP/1.1 200 OK
Content-Type: application/json
Mcp-Session-Id: 550e8400-e29b-41d4-a716-446655440000

{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "tools": [
      {
        "name": "list_issues",
        "description": "List issues in a GitHub repository.",
        "inputSchema": { ... }
      }
    ]
  }
}
```

### Compared to stdio: What Changes, What Stays the Same

| Aspect | stdio | Streamable HTTP |
|---|---|---|
| **Transport layer** | stdin/stdout pipes | HTTP POST + optional SSE |
| **Server lifecycle** | Host spawns/kills process | Server runs independently |
| **Authentication** | Not needed (same machine) | Required (OAuth, API keys) |
| **Network** | No network involved | HTTP over TCP/TLS |
| **Protocol** | JSON-RPC 2.0 ✅ | JSON-RPC 2.0 ✅ (same!) |
| **Message format** | Identical ✅ | Identical ✅ |
| **Tools/Resources/Prompts** | Identical ✅ | Identical ✅ |
| **Client code** | No change needed ✅ | No change needed ✅ |

> **🔑 Key insight:** The transport is just a pipe. Your tools, resources, and prompts are completely transport-agnostic. The same `@mcp.tool()` function works identically over stdio and HTTP.

---

## 5.3 Refactoring: stdio → Streamable HTTP

### Python Track: FastMCP Makes It Trivial

With FastMCP, switching from stdio to Streamable HTTP is literally a one-line change.

**Before (stdio) — Module 2:**

```python
if __name__ == "__main__":
    mcp.run()
```

**After (Streamable HTTP) — Module 5:**

```python
if __name__ == "__main__":
    mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
```

That's it. The entire rest of the server — tools, resources, prompts — is unchanged.

**What's happening under the hood:**

```
mcp.run()                                mcp.run(transport="streamable-http", ...)
    │                                        │
    ▼                                        ▼
Read stdin ──→ Parse JSON-RPC           Start uvicorn (ASGI server)
             ──→ Route to handler            │
             ──→ Write to stdout             ▼
                                        Listen on 0.0.0.0:8000
                                             │
                                             ▼
                                        POST /mcp ──→ Parse JSON-RPC
                                                   ──→ Route to handler
                                                   ──→ Return HTTP response
```

FastMCP uses [uvicorn](https://www.uvicorn.org/) as the ASGI server, which supports both standard HTTP responses and SSE streaming.

**Full diff of `server.py`:**

```diff
  # Entry point
  if __name__ == "__main__":
-     mcp.run()
+     mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
```

### Java Track: Spring AI MCP Configuration Change

For Spring AI MCP, the change is in `application.yml` — no Java code changes needed.

**Before (stdio) — Module 3:**

```yaml
spring:
  ai:
    mcp:
      server:
        name: github-issues-java
        version: 1.0.0

github:
  token: ${GITHUB_TOKEN}
  api-url: https://api.github.com
```

**After (Streamable HTTP) — Module 5:**

```yaml
spring:
  ai:
    mcp:
      server:
        name: github-issues-java-remote
        version: 1.0.0
        transport: http

server:
  port: 8080

github:
  token: ${GITHUB_TOKEN}
  api-url: https://api.github.com
```

**What changed:**

```diff
  spring:
    ai:
      mcp:
        server:
-         name: github-issues-java
+         name: github-issues-java-remote
          version: 1.0.0
+         transport: http
+
+ server:
+   port: 8080

  github:
    token: ${GITHUB_TOKEN}
    api-url: https://api.github.com
```

**What's happening under the hood:** Setting `transport: http` switches from Spring AI's stdio transport (which reads/writes via `System.in`/`System.out`) to the HTTP transport, which serves MCP over Spring Boot's embedded Tomcat on the configured port.

> **💡 Notice the pattern:** Both FastMCP and Spring AI MCP abstract the transport layer. Your business logic (tools, resources, prompts) stays the same — you only change how the framework listens for connections.

---

## 5.4 Testing Your Remote Server

### Step 1: Start the Server

**Python:**

```bash
cd exercises/04-remote-transport/python/starter
uv run server.py
# Server running at http://0.0.0.0:8000/mcp
```

**Java:**

```bash
cd exercises/04-remote-transport/java/starter
mvn spring-boot:run
# Server running at http://localhost:8080/mcp
```

### Step 2: Test with curl

Use `curl` to verify the server responds to JSON-RPC messages:

```bash
# Initialize the session
curl -s -X POST http://localhost:8000/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {
      "protocolVersion": "2025-03-26",
      "capabilities": {},
      "clientInfo": { "name": "curl-test", "version": "1.0" }
    }
  }'
```

**Expected response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "protocolVersion": "2025-03-26",
    "capabilities": { "tools": {}, "resources": {}, "prompts": {} },
    "serverInfo": { "name": "github-issues", "version": "..." }
  }
}
```

```bash
# List available tools
curl -s -X POST http://localhost:8000/mcp \
  -H "Content-Type: application/json" \
  -H "Accept: application/json, text/event-stream" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "tools/list"
  }'
```

### Step 3: Test with MCP Inspector

The MCP Inspector can connect to remote servers directly:

```bash
npx @modelcontextprotocol/inspector
```

In the Inspector UI:
1. Select **Streamable HTTP** as the transport type
2. Enter the URL: `http://localhost:8000/mcp`
3. Click **Connect**
4. Use the **Tools** tab to test each tool interactively

### Step 4: Configure VS Code

Update your `.vscode/mcp.json` to use HTTP transport instead of stdio:

**Before (stdio):**

```json
{
  "servers": {
    "github-issues": {
      "type": "stdio",
      "command": "uv",
      "args": ["run", "server.py"]
    }
  }
}
```

**After (Streamable HTTP):**

```json
{
  "servers": {
    "github-issues-remote": {
      "type": "http",
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

> **💡 Notice how much simpler the HTTP config is!** No `command`, `args`, or `env` — just a URL. The server is already running; VS Code just connects to it.

---

## 5.5 OAuth 2.1 Authentication

### Why Authentication Is Required

When an MCP server runs remotely, it's accessible over the network — anyone who knows the URL can call your tools. Without authentication, a remote MCP server is an open API that can:

- Read private repository data
- Create/modify issues on your behalf
- Access any credentials stored server-side

**The MCP specification mandates OAuth 2.1** as the standard authentication mechanism for remote servers.

### OAuth 2.1 Overview (Practical)

OAuth 2.1 is a streamlined version of OAuth 2.0 that enforces modern security best practices:

| Feature | What It Means |
|---|---|
| **PKCE required** | Proof Key for Code Exchange prevents authorization code interception |
| **No implicit grant** | Tokens are never exposed in URLs or browser history |
| **Refresh token rotation** | Each refresh gives a new token, limiting exposure window |
| **Bearer tokens via header** | Tokens sent in `Authorization: Bearer <token>` header |

### Azure Entra ID as the Identity Provider

For this workshop, we use **Azure Entra ID** (formerly Azure Active Directory) as the OAuth identity provider. It handles user authentication, issues JWT tokens, and manages signing keys.

### Key Concepts

| Concept | What It Is | Example |
|---|---|---|
| **Tenant ID** | Your Azure AD directory | `a1b2c3d4-e5f6-...` |
| **Client ID** | Your app registration's unique ID | `f6e5d4c3-b2a1-...` |
| **Audience** | Who the token is intended for | `api://f6e5d4c3-b2a1-...` |
| **Issuer** | Who issued the token | `https://login.microsoftonline.com/{tenant}/v2.0` |
| **JWKS URI** | Where to get the public signing keys | `https://login.microsoftonline.com/{tenant}/discovery/v2.0/keys` |

### JWT Token Structure

A JWT (JSON Web Token) has three parts separated by dots:

```
eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCIsImtpZCI6Ijk4...  (Header)
.
eyJhdWQiOiJhcGk6Ly9mNmU1ZDRjMy1iMmExLTQzMjEtOWE4...  (Payload)
.
SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c...        (Signature)
```

**Header** — Algorithm and key ID:
```json
{
  "alg": "RS256",
  "typ": "JWT",
  "kid": "9GmnyFPkhc3hOuR22mvSvgnLo7Y"
}
```

**Payload** — Claims (who, what, when):
```json
{
  "aud": "api://f6e5d4c3-b2a1-...",
  "iss": "https://login.microsoftonline.com/{tenant}/v2.0",
  "sub": "user-unique-id",
  "exp": 1719849600,
  "iat": 1719846000
}
```

**Signature** — Cryptographic proof that the token is authentic.

### The MCP Spec's OAuth Flow

The MCP specification defines a discovery-based OAuth flow:

```
┌──────────┐                        ┌──────────────┐        ┌──────────────┐
│  MCP     │                        │  MCP Server  │        │ Azure Entra  │
│  Client  │                        │              │        │    ID        │
└────┬─────┘                        └──────┬───────┘        └──────┬───────┘
     │                                     │                       │
     │  1. GET /.well-known/               │                       │
     │     oauth-protected-resource        │                       │
     │ ──────────────────────────────────→ │                       │
     │                                     │                       │
     │  2. Returns authorization_server    │                       │
     │     URL and resource metadata       │                       │
     │ ←────────────────────────────────── │                       │
     │                                     │                       │
     │  3. GET /.well-known/               │                       │
     │     openid-configuration            │                       │
     │ ────────────────────────────────────────────────────────→  │
     │                                     │                       │
     │  4. Returns authorization &         │                       │
     │     token endpoints                 │                       │
     │ ←──────────────────────────────────────────────────────── │
     │                                     │                       │
     │  5. Authorization request           │                       │
     │     (user login + consent)          │                       │
     │ ────────────────────────────────────────────────────────→  │
     │                                     │                       │
     │  6. Authorization code              │                       │
     │ ←──────────────────────────────────────────────────────── │
     │                                     │                       │
     │  7. Exchange code for token         │                       │
     │ ────────────────────────────────────────────────────────→  │
     │                                     │                       │
     │  8. Access token (JWT)              │                       │
     │ ←──────────────────────────────────────────────────────── │
     │                                     │                       │
     │  9. POST /mcp                       │                       │
     │     Authorization: Bearer <token>   │                       │
     │ ──────────────────────────────────→ │                       │
     │                                     │  10. Validate JWT     │
     │                                     │      (signature,      │
     │                                     │       audience,       │
     │                                     │       issuer, exp)    │
     │  11. JSON-RPC response              │                       │
     │ ←────────────────────────────────── │                       │
```

### Python: Implementing OAuth Middleware

The Python implementation uses **PyJWT** for token validation. Here's a walkthrough of the `auth.py` module:

**Step 1: Configure Azure Entra ID constants**

```python
import os
import httpx
import jwt
from functools import lru_cache

TENANT_ID = os.environ.get("AZURE_TENANT_ID", "")
CLIENT_ID = os.environ.get("AZURE_CLIENT_ID", "")
ISSUER = f"https://login.microsoftonline.com/{TENANT_ID}/v2.0"
JWKS_URI = f"https://login.microsoftonline.com/{TENANT_ID}/discovery/v2.0/keys"
```

**Step 2: Fetch the signing keys**

Azure Entra ID publishes its public signing keys at the JWKS URI. These keys are used to verify JWT signatures.

```python
@lru_cache(maxsize=1)
def get_signing_keys() -> dict:
    """Fetch the JSON Web Key Set (JWKS) from Azure Entra ID."""
    response = httpx.get(JWKS_URI)
    response.raise_for_status()
    return response.json()
```

> **💡 Why `@lru_cache`?** Signing keys rotate infrequently (typically every few weeks). Caching avoids an HTTP call on every request. In production, you'd add a TTL-based cache that refreshes periodically.

**Step 3: Validate the token**

```python
def validate_token(token: str) -> dict:
    """Validate a JWT access token from Azure Entra ID."""
    # 1. Decode the JWT header (unverified) to get the key ID
    unverified_header = jwt.get_unverified_header(token)
    kid = unverified_header.get("kid")
    if not kid:
        raise jwt.InvalidTokenError("Token header missing 'kid'")

    # 2. Find the matching public key from JWKS
    jwks = get_signing_keys()
    signing_key = None
    for key in jwks.get("keys", []):
        if key.get("kid") == kid:
            signing_key = key
            break

    if signing_key is None:
        raise ValueError(f"No matching signing key for kid: {kid}")

    # 3. Construct the public key and verify the token
    from jwt import algorithms
    public_key = algorithms.RSAAlgorithm.from_jwk(signing_key)

    # 4. Decode and verify — checks signature, exp, aud, iss
    decoded = jwt.decode(
        token,
        public_key,
        algorithms=["RS256"],
        audience=CLIENT_ID,
        issuer=ISSUER,
    )
    return decoded
```

**Step 4: Extract the Bearer token**

```python
def get_token_from_header(authorization: str) -> str:
    """Extract the Bearer token from an Authorization header."""
    if not authorization or not authorization.startswith("Bearer "):
        raise ValueError("Missing or invalid Authorization header")
    return authorization[7:]  # Strip "Bearer " prefix
```

### Java: Spring Security OAuth2 Resource Server

Spring Boot provides a **turnkey solution** for OAuth2 JWT validation. Most of the work is done by `spring-boot-starter-oauth2-resource-server`.

**Step 1: Add the dependency**

```xml
<dependency>
    <groupId>org.springframework.boot</groupId>
    <artifactId>spring-boot-starter-oauth2-resource-server</artifactId>
</dependency>
```

**Step 2: Configure `application.yml`**

```yaml
spring:
  security:
    oauth2:
      resourceserver:
        jwt:
          issuer-uri: https://login.microsoftonline.com/${AZURE_TENANT_ID}/v2.0
          audiences: api://${AZURE_CLIENT_ID}
```

This single configuration block tells Spring Security to:
- Discover the JWKS endpoint from the issuer's `.well-known/openid-configuration`
- Automatically fetch and cache signing keys
- Validate every incoming JWT's signature, issuer, audience, and expiry
- Handle key rotation automatically

**Step 3: Create `SecurityConfig.java`**

```java
@Configuration
@EnableWebSecurity
public class SecurityConfig {

    @Bean
    public SecurityFilterChain filterChain(HttpSecurity http) throws Exception {
        http
            .csrf(csrf -> csrf.disable())
            .oauth2ResourceServer(oauth2 -> oauth2
                .jwt(Customizer.withDefaults())
            )
            .authorizeHttpRequests(auth -> auth
                .requestMatchers("/.well-known/**").permitAll()
                .requestMatchers("/mcp/**").authenticated()
                .anyRequest().authenticated()
            );
        return http.build();
    }
}
```

**What this does:**
- **CSRF disabled** — API servers don't need CSRF protection (tokens replace cookies)
- **OAuth2 Resource Server with JWT** — enables JWT validation on all protected routes
- **`/.well-known/**` is public** — allows OAuth discovery without a token
- **`/mcp/**` requires authentication** — all MCP endpoints need a valid JWT

### Python vs Java: Authentication Comparison

| Aspect | Python (PyJWT) | Java (Spring Security) |
|---|---|---|
| **Setup effort** | Manual: fetch JWKS, match keys, decode | Automatic: one dependency + config |
| **Key rotation** | Manual: clear `lru_cache` | Automatic: Spring handles it |
| **Token validation** | Explicit: `jwt.decode(...)` | Implicit: Spring filter chain |
| **Customization** | Full control over every step | Override via `SecurityFilterChain` |
| **Lines of code** | ~40 lines of auth code | ~15 lines of config + Java |

---

## 5.6 Azure Entra ID Setup

### Step-by-Step: Create an App Registration

Follow these steps to set up Azure Entra ID as the identity provider for your MCP server:

#### Step 1: Go to the Azure Portal

Navigate to [portal.azure.com](https://portal.azure.com) → **Microsoft Entra ID** → **App registrations** → **New registration**

#### Step 2: Register a New Application

| Field | Value |
|---|---|
| **Name** | `MCP Workshop Server` |
| **Supported account types** | Accounts in this organizational directory only (Single tenant) |
| **Redirect URI** | Leave blank for now |

Click **Register**.

#### Step 3: Note the Key Identifiers

After registration, you'll see the **Overview** page. Copy these values — you'll need them:

```
Application (client) ID:   f6e5d4c3-b2a1-4321-9a87-654321fedcba
Directory (tenant) ID:     a1b2c3d4-e5f6-7890-abcd-1234567890ab
```

#### Step 4: Configure API Permissions

1. Go to **API permissions** → **Add a permission**
2. Select **Microsoft Graph** → **Delegated permissions**
3. Add `User.Read` (usually already present)
4. Click **Grant admin consent** if required

#### Step 5: Set the Application ID URI

1. Go to **Expose an API** → **Set** (next to Application ID URI)
2. Accept the default: `api://f6e5d4c3-b2a1-4321-9a87-654321fedcba`
3. Click **Save**

This URI becomes the `audience` claim in JWT tokens.

#### Step 6: Create a Client Secret (for testing)

1. Go to **Certificates & secrets** → **New client secret**
2. Description: `Workshop test`
3. Expires: `6 months`
4. Copy the **Value** immediately (it won't be shown again)

> **⚠️ Important:** Client secrets are for development/testing only. In production, use managed identities or certificate-based credentials.

#### Step 7: Add Redirect URIs

1. Go to **Authentication** → **Add a platform** → **Web**
2. Add redirect URI: `http://localhost:8000/oauth/callback`
3. Check **Access tokens** and **ID tokens** under Implicit grant
4. Click **Configure**

### Environment Variables

Set these variables in your `.env` file or terminal:

```bash
export AZURE_TENANT_ID="a1b2c3d4-e5f6-7890-abcd-1234567890ab"
export AZURE_CLIENT_ID="f6e5d4c3-b2a1-4321-9a87-654321fedcba"
export AZURE_CLIENT_SECRET="your-client-secret-value"
export GITHUB_TOKEN="ghp_your_github_token"
```

---

## 5.7 VS Code Configuration for Remote MCP

### HTTP Transport Configuration

To connect VS Code to a remote MCP server, update `.vscode/mcp.json`:

```json
{
  "servers": {
    "github-issues-remote": {
      "type": "http",
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

That's the minimal configuration. No `command`, `args`, or `env` needed — the server is already running independently.

### How VS Code Handles OAuth for Remote MCP Servers

When you connect to an OAuth-protected remote MCP server, VS Code follows this flow:

1. **VS Code sends a request** to the MCP endpoint
2. **Server returns `401 Unauthorized`** with a `WWW-Authenticate` header pointing to the OAuth discovery endpoint
3. **VS Code discovers the authorization server** via `/.well-known/oauth-protected-resource`
4. **A browser window opens** for the user to sign in with their Azure Entra ID credentials
5. **After sign-in**, the authorization code is exchanged for an access token
6. **VS Code caches the token** and includes it in all subsequent requests
7. **When the token expires**, VS Code uses the refresh token to get a new one automatically

> **💡 The developer experience is seamless:** You configure the URL, and VS Code handles the entire OAuth dance. After the first sign-in, everything works transparently.

### Testing the OAuth Flow

Once configured:

1. **Restart the MCP server list** in VS Code (click the refresh icon in Copilot Chat)
2. **A sign-in prompt should appear** — authenticate with your Azure Entra ID credentials
3. **After authentication**, the server tools should appear in Copilot Chat
4. **Test a tool** — ask Copilot to "List open issues in microsoft/vscode"

### Troubleshooting Remote Connections

| Issue | Solution |
|---|---|
| Connection refused | Verify the server is running and the port matches |
| 401 Unauthorized | Check `AZURE_TENANT_ID` and `AZURE_CLIENT_ID` are set correctly |
| Token validation fails | Ensure the audience in the token matches `AZURE_CLIENT_ID` |
| CORS errors | Add CORS headers if client and server are on different origins |
| SSL certificate errors | Use `http://` for local testing; `https://` for production |
| Tools not appearing | Check VS Code Output panel → "MCP" for connection logs |

---

## Key Takeaways

| Concept | Summary |
|---|---|
| **Why go remote** | Team sharing, data locality, security, scalability, centralized management |
| **Streamable HTTP** | MCP's standard remote transport — HTTP POST with JSON-RPC or SSE streaming |
| **Transport is just a pipe** | Your tools, resources, and prompts don't change — only the transport layer |
| **Python refactor** | One line: `mcp.run()` → `mcp.run(transport="streamable-http", ...)` |
| **Java refactor** | Config only: add `transport: http` and `server.port` to `application.yml` |
| **OAuth 2.1** | Required for remote servers — validates identity via JWT tokens |
| **Azure Entra ID** | Identity provider that issues and signs JWT tokens |
| **PyJWT (Python)** | Manual JWKS fetch, key matching, and token decode |
| **Spring Security (Java)** | Automatic JWT validation with one dependency + YAML config |
| **VS Code integration** | Change `type: "stdio"` to `type: "http"` with a URL — VS Code handles OAuth |

### Remember These Key Points

1. **Same protocol, different pipe** — stdio and HTTP both carry identical JSON-RPC messages
2. **Start simple, go remote when needed** — stdio is fine for personal tools; HTTP unlocks team/production use cases
3. **OAuth is not optional for remote servers** — anyone on the network could call your tools without it
4. **Test incrementally** — curl first, then MCP Inspector, then VS Code
5. **Azure Entra ID handles the hard parts** — key management, token issuance, and user authentication

---

## Exercise

Now put this into practice! Complete the hands-on exercise:

👉 **[Exercise 04: Remote Transport — stdio to Streamable HTTP](../../exercises/04-remote-transport/README.md)**

You will:
1. Convert your GitHub Issues MCP server from stdio to Streamable HTTP
2. Test the remote server with curl and MCP Inspector
3. Implement OAuth 2.1 token validation using Azure Entra ID
4. Connect VS Code to the remote server

---

## Next Module

**→ [Module 6: Deploy to Azure](./module6-azure-deployment.md)**

In the next module, you'll take your remote MCP server from localhost to the cloud — deploying it to Azure Container Apps with managed identity, custom domains, and production-grade monitoring.