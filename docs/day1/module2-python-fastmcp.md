# Module 2: Build Your First MCP Server — Python + FastMCP

> **Duration:** 90 minutes | **Type:** Hands-on Lab

## Learning Objectives

After completing this module, participants will be able to:

- Set up a Python MCP server project using FastMCP and `uv`
- Implement Tools, Resources, and Prompts with decorator-based APIs
- Configure VS Code to discover and connect to MCP servers
- Test and debug servers with GitHub Copilot Chat and MCP Inspector

---

## 2.1 What is FastMCP?

### The Framework at a Glance

**FastMCP** is the official high-level Python framework for building MCP servers. It is maintained as part of the MCP project and provides a Pythonic, decorator-driven API that handles all the protocol plumbing for you.

Think of it this way:

| HTTP World | MCP World |
|---|---|
| Flask / FastAPI | **FastMCP** |
| Route decorators (`@app.get`) | Primitive decorators (`@mcp.tool`) |
| Request/Response model | JSON-RPC messages over stdio or HTTP |
| OpenAPI schema generation | **JSON Schema generation from type hints** |

### Why FastMCP?

Without FastMCP, building an MCP server would mean manually handling JSON-RPC messages, constructing JSON Schema for every tool parameter, managing protocol lifecycle events (initialize, ping, shutdown), and serializing responses. FastMCP abstracts all of this:

```
Without FastMCP:                        With FastMCP:

┌──────────────────────────┐            ┌──────────────────────────┐
│  Parse JSON-RPC messages │            │  @mcp.tool()             │
│  Build JSON Schema       │            │  async def list_issues(  │
│  Handle lifecycle events │     →      │      owner: str,         │
│  Route to handlers       │            │      repo: str           │
│  Serialize responses     │            │  ) -> list[dict]:        │
│  Error wrapping          │            │      """List issues."""   │
│  ...100s of lines...     │            │      return issues       │
└──────────────────────────┘            └──────────────────────────┘
```

### Key Features

- **Decorator-based API** — Define tools, resources, and prompts with simple decorators
- **Automatic JSON Schema generation** — Python type hints are converted to JSON Schema automatically
- **Docstring-driven descriptions** — Your docstrings become the descriptions the LLM reads
- **Type-safe** — Full type checking with `mypy` and `pyright`
- **Async-first** — Built on `asyncio` with full `async/await` support
- **Minimal boilerplate** — A working server in approximately 10 lines of code

### Minimal Example

Here is a complete, working MCP server:

```python
from fastmcp import FastMCP

mcp = FastMCP("my-server")

@mcp.tool()
def add(a: int, b: int) -> int:
    """Add two numbers together."""
    return a + b

if __name__ == "__main__":
    mcp.run()
```

That's it. FastMCP handles the JSON-RPC transport, schema generation, error wrapping, and protocol negotiation — you just write Python functions.

---

## 2.2 Project Setup

### Creating a New Project with `uv`

[`uv`](https://docs.astral.sh/uv/) is the recommended Python package manager for MCP projects. It is extremely fast, handles virtual environments automatically, and supports `pyproject.toml` natively.

```bash
# Create a new project directory
mkdir my-mcp-server && cd my-mcp-server

# Initialize a new Python project
uv init

# Add dependencies
uv add fastmcp httpx python-dotenv
```

> **Why `uv` over `pip`?** `uv` automatically creates and manages virtual environments, resolves dependencies faster, and supports `uv run` to execute scripts without manually activating environments. You can still use `pip` and `venv` if you prefer.

### Understanding `pyproject.toml`

The `pyproject.toml` file is your project's configuration. Here is what the workshop exercise uses:

```toml
[project]
name = "github-issues-mcp"
version = "0.1.0"
description = "GitHub Issues MCP Server - Workshop Exercise"
requires-python = ">=3.12"
dependencies = [
    "fastmcp>=2.0.0",
    "httpx>=0.27.0",
    "python-dotenv>=1.0.0",
]

[project.scripts]
github-issues-mcp = "server:main"
```

Key dependencies:

| Package | Purpose |
|---|---|
| `fastmcp` | The MCP server framework (v2.0+) |
| `httpx` | Async HTTP client for calling external APIs (like GitHub) |
| `python-dotenv` | Load environment variables from a `.env` file |

### Environment Variables

Sensitive values like API tokens should **never** be hardcoded. Use a `.env` file:

```bash
# .env
GITHUB_TOKEN=ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

Load them in your server:

```python
from dotenv import load_dotenv
import os

load_dotenv()

token = os.environ.get("GITHUB_TOKEN", "")
```

> **Important:** Always add `.env` to your `.gitignore` to prevent accidentally committing secrets.

### Running the Server

There are two ways to run your server:

```bash
# Option 1: Using uv (recommended — handles virtual environments automatically)
uv run server.py

# Option 2: Using python directly (requires virtual environment to be active)
python server.py
```

When you run the server, it starts listening on **stdio** by default — it reads JSON-RPC messages from stdin and writes responses to stdout. You won't see any visible output; the server is waiting for an MCP client (like VS Code) to connect.

---

## 2.3 Implementing Tools

Tools are the most important MCP primitive. They are **actions** that the LLM can invoke — functions that do something and return a result. Think of them as API endpoints that the LLM can call.

### The `@mcp.tool()` Decorator

To expose a Python function as an MCP tool, simply add the `@mcp.tool()` decorator:

```python
@mcp.tool()
async def list_issues(
    owner: str,
    repo: str,
    state: str = "open",
    labels: str | None = None,
    limit: int = 10,
) -> list[dict]:
    """List issues in a GitHub repository.

    Args:
        owner: Repository owner (e.g. "octocat").
        repo: Repository name (e.g. "Hello-World").
        state: Filter by state — "open", "closed", or "all".
        labels: Comma-separated label names to filter by.
        limit: Maximum number of issues to return.

    Returns:
        A list of GitHub issue objects.
    """
    issues = await github_client.list_issues(
        owner=owner, repo=repo, state=state,
        labels=labels, per_page=limit,
    )
    return issues
```

### How JSON Schema Generation Works

FastMCP inspects your function's **type hints** and automatically generates the JSON Schema that tells the LLM what parameters the tool accepts. The mapping is:

| Python Type | JSON Schema Type | Example |
|---|---|---|
| `str` | `string` | `owner: str` |
| `int` | `integer` | `limit: int = 10` |
| `float` | `number` | `temperature: float` |
| `bool` | `boolean` | `verbose: bool = False` |
| `list[str]` | `array` of `string` | `labels: list[str]` |
| `str \| None` | `string` (optional) | `body: str \| None = None` |
| `dict` | `object` | `metadata: dict` |

For the `list_issues` tool above, FastMCP generates this JSON Schema:

```json
{
  "name": "list_issues",
  "description": "List issues in a GitHub repository.",
  "inputSchema": {
    "type": "object",
    "properties": {
      "owner": { "type": "string", "description": "Repository owner (e.g. \"octocat\")." },
      "repo": { "type": "string", "description": "Repository name (e.g. \"Hello-World\")." },
      "state": { "type": "string", "default": "open", "description": "Filter by state — \"open\", \"closed\", or \"all\"." },
      "labels": { "type": "string", "description": "Comma-separated label names to filter by." },
      "limit": { "type": "integer", "default": 10, "description": "Maximum number of issues to return." }
    },
    "required": ["owner", "repo"]
  }
}
```

Notice:
- Parameters with **default values** are optional in the schema
- Parameters typed as `X | None` with default `None` are also optional
- The `Args:` section in your docstring becomes the `description` for each parameter

### Docstrings Are Critical

Your docstring is the **primary way the LLM understands what your tool does**. Write it for the LLM, not just for human developers:

```python
# ❌ Bad — vague, no context for the LLM
@mcp.tool()
async def gi(o: str, r: str, n: int) -> dict:
    """Get issue."""
    ...

# ✅ Good — clear name, descriptive docstring, typed parameters
@mcp.tool()
async def get_issue(owner: str, repo: str, issue_number: int) -> dict:
    """Get details of a single GitHub issue.

    Args:
        owner: Repository owner.
        repo: Repository name.
        issue_number: The issue number to retrieve.

    Returns:
        The GitHub issue object with full details including comments count,
        labels, assignees, and body.
    """
    ...
```

The LLM uses the tool name, description, and parameter descriptions to decide **when** to call the tool and **how** to fill in the arguments. Vague descriptions lead to incorrect tool usage.

### Return Types

Tools can return several types, and FastMCP handles serialization:

```python
# Return a string — sent as text content
@mcp.tool()
def greet(name: str) -> str:
    return f"Hello, {name}!"

# Return a dict — serialized to JSON
@mcp.tool()
async def get_issue(owner: str, repo: str, issue_number: int) -> dict:
    return {"number": 42, "title": "Bug report", "state": "open"}

# Return a list — serialized to JSON array
@mcp.tool()
async def list_issues(owner: str, repo: str) -> list[dict]:
    return [{"number": 1, "title": "First"}, {"number": 2, "title": "Second"}]
```

### Error Handling

**Do not let tools crash.** An unhandled exception kills the JSON-RPC connection. Instead, catch exceptions and return error information as part of the tool result:

```python
@mcp.tool()
async def get_issue(owner: str, repo: str, issue_number: int) -> dict:
    """Get details of a single GitHub issue."""
    try:
        issue = await github_client.get_issue(
            owner=owner, repo=repo, issue_number=issue_number,
        )
        return {
            "number": issue["number"],
            "title": issue["title"],
            "state": issue["state"],
            "body": issue.get("body", ""),
            "labels": [label["name"] for label in issue.get("labels", [])],
            "assignees": [user["login"] for user in issue.get("assignees", [])],
        }
    except Exception as e:
        return {"error": f"Failed to get issue #{issue_number}: {e}"}
```

This way the LLM receives the error message as data and can respond appropriately (e.g., "I couldn't find that issue — are you sure the number is correct?").

### Sync vs Async Tools

FastMCP supports both synchronous and asynchronous tools:

```python
# Sync — fine for simple operations
@mcp.tool()
def add(a: int, b: int) -> int:
    """Add two numbers."""
    return a + b

# Async — preferred for I/O operations (API calls, file reads, etc.)
@mcp.tool()
async def list_issues(owner: str, repo: str) -> list[dict]:
    """List issues from GitHub API."""
    return await github_client.list_issues(owner, repo)
```

Use `async` whenever your tool performs I/O (HTTP requests, database queries, file operations). This prevents blocking the server while waiting for responses.

---

## 2.4 Implementing Resources

Resources provide **read-only context** that the LLM can access. While tools perform actions, resources supply information — project metadata, configuration, documentation, or any reference data the LLM might need.

### The `@mcp.resource()` Decorator

Resources are identified by URIs. You define a URI template, and FastMCP routes requests to your function:

```python
@mcp.resource("repo://github/{owner}/{repo}/info")
async def get_repo_info(owner: str, repo: str) -> str:
    """Provide repository metadata as context.

    This resource gives the LLM background information about a repository
    so it can make better decisions when working with issues.
    """
    data = await github_client.get_repo(owner=owner, repo=repo)

    return (
        f"# {data['full_name']}\n\n"
        f"**Description:** {data.get('description') or 'No description'}\n\n"
        f"**Language:** {data.get('language') or 'Not specified'}\n\n"
        f"**Stars:** {data.get('stargazers_count', 0)} | "
        f"**Forks:** {data.get('forks_count', 0)} | "
        f"**Open Issues:** {data.get('open_issues_count', 0)}\n\n"
        f"**Default Branch:** {data.get('default_branch', 'main')}\n\n"
        f"**URL:** {data.get('html_url', '')}\n"
    )
```

### URI Template Syntax

Resource URIs use curly-brace `{variable}` placeholders that map to function parameters:

```
repo://github/{owner}/{repo}/info      → get_repo_info(owner, repo)
repo://github/{owner}/{repo}/labels    → get_labels(owner, repo)
config://settings/{section}            → get_config(section)
docs://api/{version}/reference         → get_api_docs(version)
```

You can design any URI scheme that makes sense for your domain. The scheme (`repo://`, `config://`, `docs://`) is a convention — pick something descriptive.

### Static vs Dynamic Resources

**Dynamic resources** use URI templates with variables (as shown above). The LLM fills in the variables when requesting the resource.

**Static resources** have a fixed URI with no variables — they always return the same content:

```python
@mcp.resource("docs://project/contributing-guide")
def get_contributing_guide() -> str:
    """Return the project's contributing guidelines."""
    return open("CONTRIBUTING.md").read()
```

### Return Types

Resources typically return strings (text content):

```python
# Text content — returned as-is
@mcp.resource("repo://github/{owner}/{repo}/labels")
async def get_labels(owner: str, repo: str) -> str:
    labels = await github_client.list_labels(owner=owner, repo=repo)
    lines = [f"# Labels for {owner}/{repo}\n"]
    for label in labels:
        name = label["name"]
        description = label.get("description") or "No description"
        lines.append(f"- **{name}** — {description}")
    return "\n".join(lines) + "\n"
```

Format your output as Markdown when possible — LLMs understand Markdown well and it produces readable results.

### Tools vs Resources: When to Use Which

| Aspect | Tools | Resources |
|---|---|---|
| **Purpose** | Perform actions | Provide context |
| **Invocation** | LLM decides when to call | LLM or user reads on demand |
| **Side effects** | May have (create, update, delete) | None (read-only) |
| **Analogy** | POST/PUT/DELETE endpoints | GET endpoints |
| **Examples** | Create issue, search, comment | Repo info, labels, docs |

---

## 2.5 Implementing Prompts

Prompts are **reusable prompt templates** that encode domain expertise. They guide the LLM through multi-step workflows, ensuring consistent, high-quality results.

### The `@mcp.prompt()` Decorator

```python
@mcp.prompt()
def issue_triage(owner: str, repo: str) -> str:
    """Generate a prompt that guides systematic issue triage.

    The prompt instructs the LLM to fetch open issues, analyze each one,
    and produce a structured triage report with priority, category, labels,
    and assignee suggestions.
    """
    return (
        f"You are an expert open-source maintainer. Your task is to triage "
        f"the open issues in the **{owner}/{repo}** repository.\n\n"
        f"## Instructions\n\n"
        f"1. **Gather context** — Use the `get_repo_info` resource "
        f"(`repo://github/{owner}/{repo}/info`) to understand the project, "
        f"and the `get_labels` resource (`repo://github/{owner}/{repo}/labels`) "
        f"to see the available labels.\n\n"
        f"2. **Fetch open issues** — Call the `list_issues` tool with "
        f"`owner=\"{owner}\"`, `repo=\"{repo}\"`, `state=\"open\"`.\n\n"
        f"3. **Analyze each issue** — For every issue, determine:\n"
        f"   - **Priority:** Critical, High, Medium, or Low\n"
        f"   - **Category:** Bug, Feature Request, Documentation, or Question\n"
        f"   - **Suggested labels:** Choose from available labels\n"
        f"   - **Suggested assignee:** Based on code area affected\n"
        f"   - **Summary:** One-sentence description\n\n"
        f"4. **Produce a triage report** — Format as a Markdown table.\n\n"
        f"## Priority Guidelines\n\n"
        f"- **Critical:** Security vulnerabilities, data loss, complete breakage\n"
        f"- **High:** Major functionality broken, blocking many users\n"
        f"- **Medium:** Non-critical bugs, important feature requests\n"
        f"- **Low:** Minor improvements, cosmetic issues, nice-to-haves\n"
    )
```

### Prompt Arguments

Prompt functions accept arguments that customize the generated prompt. These become parameters the user or LLM fills in when selecting the prompt:

```python
@mcp.prompt()
def bug_report_template(
    owner: str,
    repo: str,
    area: str = "general",
) -> str:
    """Generate a structured bug report prompt."""
    return (
        f"Help me create a detailed bug report for {owner}/{repo} "
        f"in the {area} area. Ask me about:\n"
        f"1. Steps to reproduce\n"
        f"2. Expected vs actual behavior\n"
        f"3. Environment details\n"
        f"4. Screenshots or logs\n"
    )
```

### Designing Effective Prompts

Good MCP prompts share these characteristics:

1. **Role assignment** — Tell the LLM who it should act as ("You are an expert maintainer")
2. **Clear instructions** — Numbered steps the LLM should follow
3. **Tool references** — Explicitly mention which tools/resources to use and how
4. **Output format** — Specify the expected output structure (table, list, report)
5. **Domain knowledge** — Encode expertise the LLM might not have (priority definitions, triage criteria)

### Prompts vs Direct Instructions

| Use Prompts When... | Use Direct Instructions When... |
|---|---|
| Workflow is multi-step and repeatable | Task is simple and one-off |
| Domain expertise needs to be encoded | The LLM already has sufficient knowledge |
| Consistency across uses matters | Flexibility is more important |
| Multiple tools need orchestration | Only one tool is involved |

---

## 2.6 Configuring VS Code

### The `.vscode/mcp.json` File

VS Code discovers MCP servers through a configuration file at `.vscode/mcp.json` in your workspace. This file tells VS Code how to start and communicate with each server:

```json
{
  "servers": {
    "github-issues": {
      "type": "stdio",
      "command": "uv",
      "args": ["run", "server.py"],
      "env": {
        "GITHUB_TOKEN": "${input:githubToken}"
      }
    }
  },
  "inputs": [
    {
      "id": "githubToken",
      "type": "promptString",
      "description": "GitHub Personal Access Token (with repo scope)",
      "password": true
    }
  ]
}
```

### Configuration Breakdown

**`servers`** — An object where each key is a server name and the value defines how to run it:

| Field | Description | Example |
|---|---|---|
| `type` | Transport protocol | `"stdio"` or `"http"` |
| `command` | Executable to run | `"uv"`, `"python"`, `"node"` |
| `args` | Command-line arguments | `["run", "server.py"]` |
| `env` | Environment variables | `{"GITHUB_TOKEN": "..."}` |

**`inputs`** — Prompts VS Code shows to collect values at connection time. Use `${input:id}` in `env` or `args` to reference them:

| Field | Description |
|---|---|
| `id` | Unique identifier referenced via `${input:id}` |
| `type` | `"promptString"` for text, `"pickString"` for dropdowns |
| `description` | Label shown in the input prompt |
| `password` | If `true`, masks the input (for tokens/secrets) |

### Server Types

**stdio (Standard I/O)** — The server runs as a child process. VS Code communicates via stdin/stdout. This is the simplest and most common setup for local development:

```json
{
  "type": "stdio",
  "command": "uv",
  "args": ["run", "server.py"]
}
```

**http (Streamable HTTP)** — The server runs independently and VS Code connects via HTTP. Use this for remote servers or shared deployments:

```json
{
  "type": "http",
  "url": "http://localhost:8000/mcp"
}
```

### Verifying the Connection

After configuring `.vscode/mcp.json`:

1. **Open Copilot Chat** — Press `Ctrl+Shift+I` (or `Cmd+Shift+I` on macOS)
2. **Check for the MCP tools indicator** — Look for the 🔧 (wrench) icon in the chat input. Click it to see discovered tools
3. **Test a tool call** — Ask Copilot something that should trigger your tool: *"List the open issues in octocat/Hello-World"*

### Debugging Connection Issues

If your tools don't appear:

1. **Check the Output panel** — Open `View → Output` and select "GitHub Copilot Chat" from the dropdown. Look for MCP-related messages
2. **Verify the command works manually** — Run `uv run server.py` in your terminal to confirm the server starts without errors
3. **Check environment variables** — Ensure the `.env` file exists and contains the required values
4. **Restart the MCP server** — Use the Command Palette (`Ctrl+Shift+P`) and search for "MCP: List Servers" to manage server connections
5. **Check `pyproject.toml`** — Ensure all dependencies are listed and installed

Common issues:

| Symptom | Likely Cause | Fix |
|---|---|---|
| No tools appear | Server not starting | Check command and args |
| Tools appear but fail | Missing env vars | Verify `.env` file |
| "Connection refused" | Wrong port or URL | Check server is running |
| Schema errors | Type hint issues | Verify function signatures |

---

## 2.7 Testing with MCP Inspector

### What is MCP Inspector?

[MCP Inspector](https://github.com/modelcontextprotocol/inspector) is an interactive developer tool for testing and debugging MCP servers. It provides a web-based UI where you can:

- Browse all tools, resources, and prompts your server exposes
- Execute tools with custom parameters and see the results
- Inspect the JSON Schema generated for each tool
- View raw JSON-RPC messages for debugging
- Test without needing an LLM or VS Code

Think of it as **Postman for MCP servers**.

### Starting MCP Inspector

```bash
# Run Inspector, pointing it at your server
npx @modelcontextprotocol/inspector uv run server.py
```

This starts two things:
1. Your MCP server (as a child process via stdio)
2. The Inspector web UI (typically at `http://localhost:6274`)

Open the URL in your browser to access the Inspector interface.

### Testing Tools

In the Inspector UI:

1. Click the **"Tools"** tab to see all registered tools
2. Select a tool (e.g., `list_issues`)
3. Fill in the parameters in the form:
   - `owner`: `"octocat"`
   - `repo`: `"Hello-World"`
   - `state`: `"open"`
4. Click **"Run"** to execute the tool
5. View the result in the response panel

### Verifying Schemas

The Inspector shows the **exact JSON Schema** that gets sent to the LLM. Check that:

- All required parameters are marked correctly
- Default values appear where expected
- Descriptions are clear and helpful
- Types match your intentions (e.g., `integer` not `string` for numeric IDs)

### Testing Resources and Prompts

- **Resources tab** — Browse available resources, fill in URI template variables, and view the returned content
- **Prompts tab** — Select a prompt, fill in arguments, and see the generated prompt text

### Using Inspector for Debugging

The Inspector is particularly useful when:

- A tool works in isolation but fails when called by the LLM — check if the schema matches the LLM's expectations
- You want to see the exact JSON-RPC messages exchanged between client and server
- You need to test with specific edge-case inputs before deploying
- You're developing and want fast feedback without waiting for VS Code to restart

> **Tip:** Keep the Inspector open alongside VS Code during development. Test your changes in the Inspector first (fast feedback), then verify with Copilot Chat (end-to-end).

---

## 2.8 Best Practices

### Tool Naming

Use clear, descriptive names that tell the LLM exactly what the tool does:

```python
# ❌ Bad
@mcp.tool()
def li(): ...       # Cryptic abbreviation

@mcp.tool()
def do_stuff(): ... # Vague

# ✅ Good
@mcp.tool()
def list_issues(): ...    # Clear noun + verb

@mcp.tool()
def search_issues(): ...  # Specific action

@mcp.tool()
def create_issue(): ...   # Unambiguous
```

Use a consistent naming pattern across your server. The `verb_noun` pattern (e.g., `list_issues`, `get_issue`, `create_issue`) works well because it clearly communicates the action and the target.

### Docstrings: Write for the LLM

Your docstrings serve two audiences, but the LLM is the primary one:

1. **First line** — Concise summary of what the tool does (the LLM reads this to decide whether to call the tool)
2. **Args section** — Description of each parameter (the LLM reads this to fill in arguments correctly)
3. **Returns section** — What the tool returns (helps the LLM interpret the response)

```python
@mcp.tool()
async def create_issue(
    owner: str,
    repo: str,
    title: str,
    body: str = "",
    labels: list[str] | None = None,
    assignees: list[str] | None = None,
) -> dict:
    """Create a new issue in a GitHub repository.

    Args:
        owner: Repository owner.
        repo: Repository name.
        title: Issue title.
        body: Issue body in Markdown format.
        labels: List of label names to apply to the issue.
        assignees: List of GitHub usernames to assign.

    Returns:
        The newly created issue object.
    """
```

### Error Handling: Return, Don't Crash

Always wrap external calls in try/except and return errors as data:

```python
# ❌ Bad — unhandled exception crashes the server
@mcp.tool()
async def get_issue(owner: str, repo: str, issue_number: int) -> dict:
    return await github_client.get_issue(owner, repo, issue_number)

# ✅ Good — error returned as tool result
@mcp.tool()
async def get_issue(owner: str, repo: str, issue_number: int) -> dict:
    try:
        return await github_client.get_issue(owner, repo, issue_number)
    except Exception as e:
        return {"error": f"Failed to get issue #{issue_number}: {e}"}
```

### Schema Design

- **Use the most specific type** — `int` for IDs (not `str`), `bool` for flags
- **Provide defaults** — Set sensible defaults so the LLM can call tools with minimal arguments
- **Mark optional parameters** — Use `X | None = None` for truly optional fields
- **Constrain values** — When a parameter has a fixed set of values, document them in the description (e.g., `state: "open", "closed", or "all"`)

### Keep Tools Focused

Each tool should do **one thing well**:

```python
# ❌ Bad — one tool trying to do everything
@mcp.tool()
async def manage_issues(action: str, owner: str, repo: str, ...): ...

# ✅ Good — separate, focused tools
@mcp.tool()
async def list_issues(owner: str, repo: str, ...): ...

@mcp.tool()
async def get_issue(owner: str, repo: str, issue_number: int): ...

@mcp.tool()
async def create_issue(owner: str, repo: str, title: str, ...): ...

@mcp.tool()
async def search_issues(query: str, ...): ...
```

Focused tools are easier for the LLM to understand and select correctly. A tool called `list_issues` is unambiguous; a tool called `manage_issues` with an `action` parameter forces the LLM to understand an additional layer of dispatching.

### Complete Server Structure

Here is the recommended structure for a FastMCP server project:

```
my-mcp-server/
├── server.py              # MCP server with tools, resources, prompts
├── github_client.py       # External API client (separation of concerns)
├── pyproject.toml          # Project metadata and dependencies
├── .env                    # Environment variables (not committed)
├── .env.example            # Template for required environment variables
├── .gitignore              # Includes .env
└── .vscode/
    └── mcp.json            # VS Code MCP server configuration
```

---

## Key Takeaways

1. **FastMCP eliminates boilerplate** — You write Python functions; FastMCP handles JSON-RPC, JSON Schema, and protocol lifecycle
2. **Type hints drive the schema** — Your function signatures are automatically converted to the JSON Schema that LLMs use to understand your tools
3. **Docstrings are for the LLM** — Write clear, descriptive docstrings because they directly affect how well the LLM uses your tools
4. **Three primitives, three purposes** — Tools perform actions, Resources provide context, Prompts encode workflows
5. **Error handling is essential** — Catch exceptions and return errors as data to keep the server running
6. **MCP Inspector is your debugging companion** — Use it for fast, interactive testing during development
7. **VS Code integration is a config file** — `.vscode/mcp.json` connects your server to Copilot Chat with just a few lines of JSON

---

## Exercise

Now put this into practice! Complete the hands-on exercise:

👉 **[Exercise 01: GitHub Issues MCP Server (Python)](../../exercises/01-github-issues-python/README.md)**

You will implement a complete MCP server with:
- 4 tools: `list_issues`, `get_issue`, `create_issue`, `search_issues`
- 2 resources: repository info and labels
- 1 prompt: issue triage workflow

---

## Next Module

In **[Module 3: Build Your First MCP Server — Java + Spring AI MCP](module3-java-spring-ai-mcp.md)**, you will build the same GitHub Issues server in Java using Spring Boot and the Spring AI MCP framework. This demonstrates one of MCP's key advantages: the protocol is language-agnostic, so clients work with any server regardless of implementation language.