# Module 3: Build the Same Server — Java + Spring AI MCP

> **Duration:** 90 minutes | **Type:** Hands-on Lab

## Learning Objectives

After completing this module, participants will be able to:

- Set up a Spring Boot + Spring AI MCP server project from scratch
- Understand annotation-based tool, resource, and prompt registration
- Compare Python FastMCP patterns with Java Spring AI MCP patterns
- Test Java MCP servers with GitHub Copilot and the MCP Inspector

---

## 3.1 What is Spring AI MCP?

### Overview

Spring AI MCP is the Java module within the **Spring AI** project that enables building MCP servers (and clients) using the familiar Spring Boot programming model. Rather than writing low-level JSON-RPC handling code, you use annotations and Spring's dependency injection to declare your MCP capabilities.

### Key Characteristics

| Feature | Description |
|---|---|
| **Built on Spring Boot** | Leverages IoC container, auto-configuration, and actuator health endpoints |
| **Annotation-based** | `@Tool` and `@ToolParam` annotations for declarative tool registration |
| **Transport support** | Both **stdio** (local, default) and **HTTP** (SSE / Streamable HTTP for remote) |
| **Type-safe** | Compile-time type checking — errors caught before runtime |
| **Part of Spring AI** | Integrates with the broader Spring AI ecosystem (models, embeddings, vector stores) |

### How It Fits Into the Spring AI Ecosystem

```
┌─────────────────────────────────────────────────────┐
│                    Spring AI                         │
│                                                     │
│  ┌──────────┐  ┌──────────┐  ┌───────────────────┐ │
│  │  Model   │  │  Vector  │  │   MCP Module      │ │
│  │  Clients │  │  Stores  │  │                   │ │
│  │          │  │          │  │  ┌──────────────┐  │ │
│  │ • OpenAI │  │ • Pinecone│  │  │  MCP Server  │  │ │
│  │ • Azure  │  │ • pgvector│  │  │  (this module)│  │ │
│  │ • Ollama │  │ • Chroma │  │  ├──────────────┤  │ │
│  │          │  │          │  │  │  MCP Client   │  │ │
│  └──────────┘  └──────────┘  │  └──────────────┘  │ │
│                              └───────────────────────┘│
└─────────────────────────────────────────────────────┘
```

> **💡 Why Java for MCP?** If your team already runs Spring Boot microservices, adding MCP server capabilities is just a matter of adding a dependency and annotating methods. You keep your existing build pipeline, monitoring, and deployment practices.

---

## 3.2 Project Setup

### Option 1: Spring Initializr

Visit [start.spring.io](https://start.spring.io) and select:

- **Project:** Maven
- **Language:** Java
- **Spring Boot:** 3.4.x
- **Java:** 21
- **Dependencies:**
  - Spring Web
  - Spring AI MCP Server (or add manually)

### Option 2: Manual `pom.xml`

Here's the minimal `pom.xml` for a Spring AI MCP server:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0
         https://maven.apache.org/xsd/maven-4.0.0.xsd">
    <modelVersion>4.0.0</modelVersion>

    <parent>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-starter-parent</artifactId>
        <version>3.4.13</version>
        <relativePath/>
    </parent>

    <groupId>com.example</groupId>
    <artifactId>github-issues-mcp</artifactId>
    <version>0.0.1-SNAPSHOT</version>
    <name>GitHub Issues MCP Server</name>

    <properties>
        <java.version>21</java.version>
        <spring-ai.version>1.0.0</spring-ai.version>
    </properties>

    <dependencies>
        <!-- Web support (needed for HTTP transport) -->
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-web</artifactId>
        </dependency>

        <!-- Spring AI MCP Server -->
        <dependency>
            <groupId>org.springframework.ai</groupId>
            <artifactId>spring-ai-starter-mcp-server</artifactId>
            <version>${spring-ai.version}</version>
        </dependency>

        <!-- WebFlux for reactive HTTP client (GitHub API calls) -->
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-webflux</artifactId>
        </dependency>

        <!-- Test dependencies -->
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-test</artifactId>
            <scope>test</scope>
        </dependency>
    </dependencies>

    <build>
        <plugins>
            <plugin>
                <groupId>org.springframework.boot</groupId>
                <artifactId>spring-boot-maven-plugin</artifactId>
            </plugin>
        </plugins>
    </build>
</project>
```

### Key Dependencies Explained

| Dependency | Purpose |
|---|---|
| `spring-boot-starter-web` | Provides embedded Tomcat, REST support, and HTTP transport for MCP |
| `spring-ai-starter-mcp-server` | Auto-configures the MCP server, wires up tool/resource/prompt registration |
| `spring-boot-starter-webflux` | WebClient for non-blocking HTTP calls (used by our GitHub API client) |

### `application.yml` Configuration

```yaml
spring:
  ai:
    mcp:
      server:
        name: github-issues-java       # Server name reported during initialization
        version: 1.0.0                  # Server version

github:
  token: ${GITHUB_TOKEN}               # GitHub PAT from environment variable
  api-url: https://api.github.com       # GitHub API base URL
```

The `spring.ai.mcp.server.*` properties control the MCP server identity — the name and version are sent to the client during the initialization handshake (recall Module 1's capability negotiation).

### Application Entry Point

```java
package com.example.mcpworkshop;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class McpServerApplication {
    public static void main(String[] args) {
        SpringApplication.run(McpServerApplication.class, args);
    }
}
```

That's it — no special MCP bootstrapping code. The `spring-ai-starter-mcp-server` auto-configuration detects your `@Tool` beans and registers them automatically.

### Running the Server

```bash
# Set your GitHub token
export GITHUB_TOKEN=ghp_your_token_here

# Run with Maven
cd exercises/02-github-issues-java/starter
mvn spring-boot:run
```

> **📝 Note:** The default transport is **stdio**, which means the server communicates over standard input/output — exactly like our Python server from Module 2. MCP clients (VS Code, Claude Desktop) launch the process and pipe JSON-RPC messages through stdin/stdout.

---

## 3.3 Implementing Tools with `@Tool`

### The `@Tool` Annotation

In Spring AI MCP, you define tools by annotating methods on Spring-managed beans (`@Service`, `@Component`):

```java
@Service
public class GitHubIssuesTool {

    private final GitHubClient gitHubClient;

    public GitHubIssuesTool(GitHubClient gitHubClient) {
        this.gitHubClient = gitHubClient;
    }

    @Tool(description = "List issues in a GitHub repository")
    public List<Map<String, Object>> listIssues(
            @ToolParam(description = "Repository owner (username or org)") String owner,
            @ToolParam(description = "Repository name") String repo,
            @ToolParam(description = "Filter by state: open, closed, or all") String state,
            @ToolParam(description = "Maximum number of issues to return") int limit) {
        return gitHubClient.listIssues(owner, repo, state, limit);
    }
}
```

### How `@Tool` Works

1. **Discovery:** Spring AI scans for beans containing `@Tool`-annotated methods
2. **Schema generation:** Java types (parameter types + `@ToolParam` descriptions) are converted into JSON Schema automatically
3. **Registration:** Tools are registered with the MCP server and exposed via `tools/list`
4. **Invocation:** When a client calls `tools/call`, Spring routes to the correct method and serializes the return value

### The `@ToolParam` Annotation

`@ToolParam` provides metadata for each parameter — most importantly the `description` that tells the LLM what the parameter expects:

```java
@Tool(description = "Get detailed information about a specific issue")
public Map<String, Object> getIssue(
        @ToolParam(description = "Repository owner") String owner,
        @ToolParam(description = "Repository name") String repo,
        @ToolParam(description = "Issue number") int issueNumber) {
    return gitHubClient.getIssue(owner, repo, issueNumber);
}
```

The generated JSON Schema for this tool looks like:

```json
{
  "name": "getIssue",
  "description": "Get detailed information about a specific issue",
  "inputSchema": {
    "type": "object",
    "properties": {
      "owner": {
        "type": "string",
        "description": "Repository owner"
      },
      "repo": {
        "type": "string",
        "description": "Repository name"
      },
      "issueNumber": {
        "type": "integer",
        "description": "Issue number"
      }
    },
    "required": ["owner", "repo", "issueNumber"]
  }
}
```

### Return Types

Spring AI auto-serializes return values to JSON:

| Java Return Type | JSON Result |
|---|---|
| `String` | Text content |
| `Map<String, Object>` | JSON object |
| `List<Map<String, Object>>` | JSON array |
| Custom POJO | Serialized via Jackson |

### Complete Tool Class

Here is the full `GitHubIssuesTool` with all four tools:

```java
@Service
public class GitHubIssuesTool {

    private final GitHubClient gitHubClient;

    public GitHubIssuesTool(GitHubClient gitHubClient) {
        this.gitHubClient = gitHubClient;
    }

    @Tool(description = "List issues in a GitHub repository")
    public List<Map<String, Object>> listIssues(
            @ToolParam(description = "Repository owner (username or org)") String owner,
            @ToolParam(description = "Repository name") String repo,
            @ToolParam(description = "Filter by state: open, closed, or all") String state,
            @ToolParam(description = "Maximum number of issues to return") int limit) {
        return gitHubClient.listIssues(owner, repo, state, limit);
    }

    @Tool(description = "Get detailed information about a specific issue")
    public Map<String, Object> getIssue(
            @ToolParam(description = "Repository owner") String owner,
            @ToolParam(description = "Repository name") String repo,
            @ToolParam(description = "Issue number") int issueNumber) {
        return gitHubClient.getIssue(owner, repo, issueNumber);
    }

    @Tool(description = "Create a new issue in a GitHub repository")
    public Map<String, Object> createIssue(
            @ToolParam(description = "Repository owner") String owner,
            @ToolParam(description = "Repository name") String repo,
            @ToolParam(description = "Issue title") String title,
            @ToolParam(description = "Issue body in Markdown") String body,
            @ToolParam(description = "Labels to apply") List<String> labels) {
        return gitHubClient.createIssue(owner, repo, title, body,
                labels != null ? labels : List.of());
    }

    @Tool(description = "Search for issues using GitHub search syntax")
    public Map<String, Object> searchIssues(
            @ToolParam(description = "Search query using GitHub search syntax") String query) {
        return gitHubClient.searchIssues(query);
    }
}
```

### Side-by-Side: Python vs Java Tool Definition

**Python (FastMCP):**

```python
@mcp.tool()
async def list_issues(owner: str, repo: str, state: str = "open", limit: int = 10) -> list[dict]:
    """List issues in a GitHub repository."""
    return await github_client.list_issues(owner, repo, state, limit)
```

**Java (Spring AI MCP):**

```java
@Tool(description = "List issues in a GitHub repository")
public List<Map<String, Object>> listIssues(
        @ToolParam(description = "Repository owner (username or org)") String owner,
        @ToolParam(description = "Repository name") String repo,
        @ToolParam(description = "Filter by state: open, closed, or all") String state,
        @ToolParam(description = "Maximum number of issues to return") int limit) {
    return gitHubClient.listIssues(owner, repo, state, limit);
}
```

> **🔍 Key difference:** Python uses docstrings and type hints for tool metadata. Java uses explicit annotations (`@Tool`, `@ToolParam`) for descriptions and relies on compile-time types for schema generation.

---

## 3.4 Implementing Resources

### Resources in Spring AI MCP

In the MCP protocol, **Resources** are read-only data sources — they provide context to the LLM without side effects (recall Module 1's distinction: Tools *do things*, Resources *expose data*).

In Spring AI MCP, resources are typically implemented as `@Tool`-annotated methods that act as **resource-like endpoints** — they return read-only data formatted for LLM consumption:

```java
@Service
public class GitHubResourceProvider {

    private final GitHubClient gitHubClient;

    public GitHubResourceProvider(GitHubClient gitHubClient) {
        this.gitHubClient = gitHubClient;
    }

    @Tool(description = "Get repository metadata including name, description, "
            + "language, stars, forks, and open issues count")
    public String getRepoInfo(
            @ToolParam(description = "Repository owner") String owner,
            @ToolParam(description = "Repository name") String repo) {
        Map<String, Object> repoData = gitHubClient.getRepo(owner, repo);

        StringBuilder sb = new StringBuilder();
        sb.append("Repository: ").append(repoData.getOrDefault("full_name", "N/A")).append("\n");
        sb.append("Description: ").append(repoData.getOrDefault("description", "No description")).append("\n");
        sb.append("Language: ").append(repoData.getOrDefault("language", "N/A")).append("\n");
        sb.append("Stars: ").append(repoData.getOrDefault("stargazers_count", 0)).append("\n");
        sb.append("Forks: ").append(repoData.getOrDefault("forks_count", 0)).append("\n");
        sb.append("Open Issues: ").append(repoData.getOrDefault("open_issues_count", 0)).append("\n");
        sb.append("Default Branch: ").append(repoData.getOrDefault("default_branch", "main")).append("\n");

        return sb.toString();
    }

    @Tool(description = "Get available labels for a GitHub repository "
            + "with their names, colors, and descriptions")
    public String getLabels(
            @ToolParam(description = "Repository owner") String owner,
            @ToolParam(description = "Repository name") String repo) {
        List<Map<String, Object>> labels = gitHubClient.listLabels(owner, repo);

        if (labels == null || labels.isEmpty()) {
            return "No labels found for " + owner + "/" + repo;
        }

        return labels.stream()
                .map(label -> {
                    String name = String.valueOf(label.getOrDefault("name", "unnamed"));
                    String color = String.valueOf(label.getOrDefault("color", ""));
                    String desc = String.valueOf(label.getOrDefault("description", ""));
                    return String.format("- %s (color: #%s)%s",
                            name, color,
                            desc.isEmpty() || "null".equals(desc) ? "" : " — " + desc);
                })
                .collect(Collectors.joining("\n",
                        "Labels for " + owner + "/" + repo + ":\n", ""));
    }
}
```

### Why Return Strings?

Notice both methods return `String` rather than raw JSON objects. This is intentional:

- **LLMs consume text** — a human-readable, structured text format is often more useful than raw JSON
- **Control over formatting** — you decide exactly what the LLM sees
- **Reduced token usage** — curated text is typically more concise than full API responses

### Resource vs Tool — Design Intent

Even though both resources and actions use `@Tool` in Spring AI MCP, they differ in **design intent**:

| Aspect | Resource-like methods | Action-like methods |
|---|---|---|
| **Purpose** | Provide context / read-only data | Perform operations with side effects |
| **Side effects** | None | Creates, updates, or deletes data |
| **Return type** | Formatted `String` for LLM | Structured `Map` / `List` for processing |
| **Examples** | `getRepoInfo`, `getLabels` | `createIssue`, `searchIssues` |

> **💡 Tip:** When naming your methods, use "get" / "list" prefixes for resources and action verbs for tools. This helps both the LLM and human developers understand the intent.

---

## 3.5 Implementing Prompts

### Prompt Templates in Spring AI MCP

**Prompts** are reusable instruction templates that guide the LLM through a specific workflow. In Spring AI MCP, prompts are implemented as `@Tool` methods that return structured instruction text:

```java
@Service
public class IssueTriagePromptProvider {

    @Tool(description = "Generate a prompt that guides systematic triage "
            + "of GitHub issues for a repository")
    public String triageIssues(
            @ToolParam(description = "Repository owner") String owner,
            @ToolParam(description = "Repository name") String repo) {

        return String.format("""
                You are an experienced GitHub issue triage assistant. \
                Your task is to analyze and triage open issues in the \
                repository %s/%s.

                Follow this systematic process:

                1. **Gather Context**
                   - Use the getRepoInfo tool to understand the repository.
                   - Use the getLabels tool to see what labels are available.
                   - Use the listIssues tool to fetch open issues.

                2. **For Each Issue, Determine:**
                   a) **Priority Level** — one of:
                      - 🔴 Critical: Security, data loss, complete breakage
                      - 🟠 High: Major bugs, important features
                      - 🟡 Medium: Minor bugs, moderate improvements
                      - 🟢 Low: Cosmetic, nice-to-have

                   b) **Issue Type** — classify as:
                      - 🐛 Bug Report
                      - ✨ Feature Request
                      - ❓ Question / Support
                      - 📝 Documentation
                      - 🔧 Maintenance / Chore

                   c) **Suggested Labels** from available labels
                   d) **Summary** — one-line summary

                3. **Produce a Triage Report** as a Markdown table.
                """, owner, repo);
    }
}
```

### Why Prompt Templates Matter

Prompt templates encapsulate domain expertise:

1. **Consistency** — every triage follows the same process
2. **Reusability** — any user can invoke the prompt without knowing the workflow
3. **Composability** — the prompt references other tools (`getRepoInfo`, `getLabels`, `listIssues`), creating a multi-step workflow
4. **Maintainability** — update the triage process in one place

### Python vs Java Prompt Comparison

**Python (FastMCP):**

```python
@mcp.prompt()
async def triage_issues(owner: str, repo: str) -> str:
    """Generate a prompt that guides systematic issue triage."""
    return f"You are an issue triage assistant for {owner}/{repo}..."
```

**Java (Spring AI MCP):**

```java
@Tool(description = "Generate a prompt that guides systematic issue triage")
public String triageIssues(
        @ToolParam(description = "Repository owner") String owner,
        @ToolParam(description = "Repository name") String repo) {
    return String.format("""
            You are an issue triage assistant for %s/%s...
            """, owner, repo);
}
```

> **🔍 Key difference:** In Python FastMCP, prompts have a dedicated `@mcp.prompt()` decorator and appear under the `prompts/` namespace in the MCP protocol. In Spring AI MCP, prompts are exposed as `@Tool` methods — functionally similar, but registered as tools rather than as a separate primitive type.

---

## 3.6 MCP Server Configuration

### The `McpServerConfig` Class

Spring AI MCP needs to know which beans contain `@Tool` methods. This is done via a `ToolCallbackProvider` bean:

```java
@Configuration
public class McpServerConfig {

    @Bean
    public ToolCallbackProvider toolCallbackProvider(
            GitHubIssuesTool issuesTool,
            GitHubResourceProvider resourceProvider,
            IssueTriagePromptProvider promptProvider) {
        return MethodToolCallbackProvider.builder()
                .toolObjects(issuesTool, resourceProvider, promptProvider)
                .build();
    }
}
```

### How Tool Discovery Works

```
┌──────────────────────────────────────────────────────┐
│                  Spring IoC Container                 │
│                                                      │
│  @Service GitHubIssuesTool ───┐                      │
│  @Service GitHubResourceProvider ─┤                  │
│  @Service IssueTriagePromptProvider ─┤               │
│                                      ▼               │
│  @Configuration McpServerConfig                      │
│    └─ @Bean ToolCallbackProvider                     │
│         └─ MethodToolCallbackProvider.builder()      │
│              .toolObjects(tool1, tool2, tool3)       │
│              .build()                                │
│                        │                             │
│                        ▼                             │
│            ┌─── Scans @Tool methods ───┐             │
│            │   Generates JSON Schema   │             │
│            │   Registers with MCP      │             │
│            └───────────────────────────┘             │
│                        │                             │
│                        ▼                             │
│              MCP Server (auto-configured)            │
│              Responds to tools/list, tools/call      │
└──────────────────────────────────────────────────────┘
```

### Step by Step

1. **Spring Boot starts** and creates beans for all `@Service` classes
2. **`McpServerConfig`** injects those beans into `MethodToolCallbackProvider`
3. **`MethodToolCallbackProvider`** scans each bean for `@Tool`-annotated methods
4. **JSON Schema is generated** from Java method signatures and `@ToolParam` descriptions
5. **The MCP server auto-configuration** picks up the `ToolCallbackProvider` bean and registers all discovered tools
6. **Clients can call `tools/list`** and see all registered tools with their schemas

### Configuration Properties Reference

| Property | Description | Default |
|---|---|---|
| `spring.ai.mcp.server.name` | Server name for initialization handshake | Application name |
| `spring.ai.mcp.server.version` | Server version | `1.0.0` |

---

## 3.7 Pattern Comparison: Python vs Java

### Detailed Comparison Table

| Aspect | Python FastMCP | Java Spring AI MCP |
|---|---|---|
| **Tool registration** | `@mcp.tool()` decorator | `@Tool` annotation on Spring bean methods |
| **Parameter docs** | Docstring + type hints | `@ToolParam(description = "...")` |
| **Resource registration** | `@mcp.resource("uri://...")` decorator | `@Tool` method (resource-like) |
| **Prompt registration** | `@mcp.prompt()` decorator | `@Tool` method returning prompt text |
| **Dependency injection** | Manual / context-based | Spring IoC container (`@Service`, `@Autowired`) |
| **Async model** | `asyncio` — native coroutines | Blocking (standard) or Reactive (WebFlux) |
| **Configuration** | Python code / env vars | `application.yml` + `@Configuration` beans |
| **Build tool** | uv / pip | Maven / Gradle |
| **Startup time** | ~1 second | ~3–5 seconds (JVM cold start) |
| **Type safety** | Runtime only (type hints are advisory) | Compile-time (compiler catches type errors) |
| **Lines of code** | Fewer (concise syntax) | More (but more structured and explicit) |
| **Testing** | pytest | JUnit 5 + Spring Boot Test |
| **IDE support** | Good (PyCharm, VS Code) | Excellent (IntelliJ, VS Code, Eclipse) |
| **Deployment** | Script / container | JAR / container / native image (GraalVM) |
| **Ecosystem** | Rich data science / AI libraries | Enterprise-grade frameworks and libraries |

### Side-by-Side: Complete Server Comparison

**Python — complete MCP server:**

```python
from mcp.server.fastmcp import FastMCP

mcp = FastMCP("github-issues")

@mcp.tool()
async def list_issues(owner: str, repo: str, state: str = "open") -> list[dict]:
    """List issues in a GitHub repository."""
    async with httpx.AsyncClient() as client:
        resp = await client.get(f"https://api.github.com/repos/{owner}/{repo}/issues")
        return resp.json()

@mcp.resource("repo://{owner}/{repo}/info")
async def repo_info(owner: str, repo: str) -> str:
    """Get repository metadata."""
    # ... fetch and format repo info
    return formatted_info

@mcp.prompt()
async def triage_issues(owner: str, repo: str) -> str:
    """Generate issue triage prompt."""
    return f"Triage issues for {owner}/{repo}..."
```

**Java — complete MCP server requires:**

```
McpServerApplication.java        ← Entry point
GitHubIssuesTool.java            ← @Tool methods
GitHubResourceProvider.java      ← @Tool resource-like methods
IssueTriagePromptProvider.java   ← @Tool prompt methods
McpServerConfig.java             ← ToolCallbackProvider registration
GitHubClient.java                ← HTTP client
application.yml                  ← Configuration
pom.xml                          ← Dependencies
```

### When to Choose Which?

| Choose Python When... | Choose Java When... |
|---|---|
| You need rapid prototyping | You're in a Java/Spring shop already |
| Your team knows Python best | You need compile-time type safety |
| Data science / ML integration | Enterprise requirements (monitoring, security) |
| Quick internal tools | Long-running, production-grade servers |
| Minimal infrastructure | Existing Spring Boot microservices ecosystem |
| You want fewest lines of code | You want maximum IDE tooling support |

> **💡 Bottom line:** The MCP protocol doesn't care what language your server is written in. A Java MCP server and a Python MCP server expose the same JSON-RPC interface — clients can't tell the difference. Choose the language that fits your team and infrastructure.

---

## 3.8 Testing

### Step 1: Running the Server

```bash
# Set environment variable
export GITHUB_TOKEN=ghp_your_token_here

# Run with Maven
cd exercises/02-github-issues-java/starter
mvn spring-boot:run
```

The server starts on stdio by default — you'll see Spring Boot's startup banner, then it waits for JSON-RPC input on stdin.

### Step 2: VS Code MCP Configuration

Create or verify `.vscode/mcp.json` at the project root:

```json
{
  "servers": {
    "github-issues-java": {
      "type": "stdio",
      "command": "mvn",
      "args": [
        "-f", "exercises/02-github-issues-java/starter/pom.xml",
        "spring-boot:run",
        "-q"
      ],
      "env": {
        "GITHUB_TOKEN": "${env:GITHUB_TOKEN}"
      }
    }
  }
}
```

> **📝 Note:** The `-q` (quiet) flag suppresses Maven's build output so only the MCP server's JSON-RPC messages go through stdio. Without it, Maven's log output would corrupt the JSON-RPC stream.

### Step 3: Testing with GitHub Copilot

Once the server is configured in VS Code:

1. Open **Copilot Chat** in **Agent mode**
2. The `github-issues-java` server should appear in the available tools
3. Try these prompts:
   - *"List open issues in microsoft/vscode"*
   - *"Get details for issue #1 in my-org/my-repo"*
   - *"Search for issues about memory leaks"*
   - *"Triage the issues in my-org/my-repo"*

### Step 4: Testing with MCP Inspector

The MCP Inspector provides an interactive UI to test your server:

```bash
npx @modelcontextprotocol/inspector \
  mvn -f exercises/02-github-issues-java/starter/pom.xml spring-boot:run -q
```

In the Inspector:

1. **Tools tab** — see all registered tools with their JSON schemas
2. **Call a tool** — fill in parameters and execute
3. **Messages tab** — inspect the raw JSON-RPC request/response pairs
4. Verify each tool works correctly before moving on

### Step 5: Debugging Tips

| Issue | Solution |
|---|---|
| Server won't start | Check `GITHUB_TOKEN` is set; check Java 21 is installed (`java --version`) |
| Maven output in stdio | Add `-q` flag to suppress build logs |
| Tool not appearing | Verify `McpServerConfig` includes the bean in `toolObjects()` |
| `@Tool` method not found | Ensure the class is annotated with `@Service` or `@Component` |
| GitHub API 401 | Token is missing or expired; check `application.yml` and env vars |
| JSON serialization error | Check return types are serializable (no circular references) |

---

## Key Takeaways

| Concept | Summary |
|---|---|
| **Spring AI MCP** | Java module for building MCP servers using Spring Boot conventions |
| **`@Tool` annotation** | Declares a method as an MCP tool with a description |
| **`@ToolParam`** | Provides parameter descriptions for JSON Schema generation |
| **`MethodToolCallbackProvider`** | Scans beans for `@Tool` methods and registers them with the MCP server |
| **Resources in Spring AI** | Implemented as `@Tool` methods that return read-only formatted data |
| **Prompts in Spring AI** | Implemented as `@Tool` methods that return instruction templates |
| **Same protocol, different language** | Java and Python MCP servers expose identical JSON-RPC interfaces |
| **Choose by team and context** | Python for speed; Java for enterprise structure and type safety |

### Remember These Key Points

1. **`@Tool` + `@ToolParam` is all you need** — Spring AI handles JSON Schema generation and MCP registration
2. **`MethodToolCallbackProvider` is the glue** — it connects your annotated beans to the MCP server
3. **Resources and prompts use `@Tool` too** — Spring AI MCP exposes everything as tools under the hood
4. **stdio is the default transport** — use the `-q` flag with Maven to keep the stream clean
5. **The MCP protocol is language-agnostic** — clients can't tell if your server is Python or Java

---

## Exercise

**→ [Exercise: GitHub Issues MCP Server — Java](../../exercises/02-github-issues-java/README.md)**

Complete the hands-on exercise to implement the same GitHub Issues MCP server from Module 2, now using Java and Spring AI MCP. You'll implement tools, resources, and a prompt template, then test everything with the MCP Inspector and VS Code.

---

## Next Module

**→ [Module 4: Enhancing GitHub Copilot with MCP](./module4-ghcp-enhancements.md)**

In the next module, you'll see how MCP servers integrate with GitHub Copilot — adding custom tools and context to your AI-powered development workflow.