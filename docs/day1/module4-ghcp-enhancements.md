# Module 4: Enhance GitHub Copilot Behavior

> **Duration:** 60 minutes | **Type:** Hands-on Lab + Discussion

## Learning Objectives

After completing this module, participants will be able to:

- Design MCP prompt templates that guide Copilot behavior
- Create Custom Skills (SKILL.md) for reusable workflows
- Write custom instructions (copilot-instructions.md) for project context
- Build context-enrichment MCP servers that feed data to Copilot
- Understand how MCP primitives map to Copilot capabilities

---

## 4.1 The Copilot Customization Stack

### Why Customize Copilot?

Out of the box, GitHub Copilot is a general-purpose coding assistant. It knows many languages, frameworks, and patterns — but it doesn't know *your* project. It doesn't know your team's conventions, your architecture, or your preferred workflows.

Customization bridges that gap. By providing Copilot with project-specific context, reusable skills, and standardized prompt templates, you transform it from a generic assistant into a **team-specific expert** that follows your conventions and workflows.

### The Five Layers

Copilot's customization stack has five layers, ordered from broadest (always active) to most specific (server-defined):

```
┌──────────────────────────────────────────────────────────────────┐
│  Layer 1: Custom Instructions (copilot-instructions.md)          │
│  ► Always-on project context included in every interaction       │
│  ► Coding conventions, architecture, team practices              │
├──────────────────────────────────────────────────────────────────┤
│  Layer 2: Custom Skills (SKILL.md)                               │
│  ► Reusable capability modules activated on demand               │
│  ► Domain-specific workflows with step-by-step guidance          │
├──────────────────────────────────────────────────────────────────┤
│  Layer 3: MCP Prompts                                            │
│  ► Server-defined prompt templates for standardized workflows    │
│  ► Parameterized, reusable across teams and projects             │
├──────────────────────────────────────────────────────────────────┤
│  Layer 4: MCP Resources                                          │
│  ► Dynamic data that enriches Copilot's context                  │
│  ► Live project metadata, conventions, architecture docs         │
├──────────────────────────────────────────────────────────────────┤
│  Layer 5: MCP Tools                                              │
│  ► Actions Copilot can invoke (covered in Modules 2 & 3)         │
│  ► Functions with side effects: create, update, query            │
└──────────────────────────────────────────────────────────────────┘
```

### How the Layers Interact

These layers are **complementary, not competing**. In a typical Copilot interaction, multiple layers work together:

```
User: "Triage the open issues in our repo"

┌─────────────────────────────────┐
│  copilot-instructions.md        │ → Copilot knows the project context,
│  (Layer 1 — always loaded)      │   label taxonomy, and team conventions
├─────────────────────────────────┤
│  Issue Management Skill         │ → Copilot follows the triage workflow:
│  (Layer 2 — activated)          │   search, categorize, label, assign
├─────────────────────────────────┤
│  issue_triage prompt            │ → Standardized output format with
│  (Layer 3 — selected)           │   priority, category, and next steps
├─────────────────────────────────┤
│  project://conventions resource │ → Live coding conventions and
│  (Layer 4 — read)               │   architecture context loaded
├─────────────────────────────────┤
│  list_issues, get_issue tools   │ → Copilot fetches actual issue data
│  (Layer 5 — invoked)            │   from GitHub
└─────────────────────────────────┘
```

### Choosing the Right Layer

| Question | Layer |
|----------|-------|
| Should Copilot always know this? | **Custom Instructions** (Layer 1) |
| Is this a reusable multi-step workflow? | **Custom Skill** (Layer 2) |
| Should this be standardized across teams? | **MCP Prompt** (Layer 3) |
| Does Copilot need live/dynamic data? | **MCP Resource** (Layer 4) |
| Does Copilot need to perform an action? | **MCP Tool** (Layer 5) |

> **💡 Rule of thumb:** Start with Custom Instructions (cheap, always-on). Add Skills when you find yourself repeating workflow instructions. Add MCP Prompts and Resources when you need standardization and dynamic data.

---

## 4.2 Custom Instructions (copilot-instructions.md)

### What Are Custom Instructions?

Custom instructions are **always-on project context** that Copilot includes in every interaction within a repository. They are written in a single Markdown file and checked into source control.

**File location:** `.github/copilot-instructions.md`

When this file exists in a repository, GitHub Copilot automatically loads it and includes the content as part of its system context for every chat, code completion, and suggestion in that repository.

### What to Include

Custom instructions should give Copilot the context it needs to behave like a **knowledgeable team member**:

| Category | Examples |
|----------|----------|
| **Project context** | What the project does, who it's for, the business domain |
| **Coding conventions** | Naming patterns, error handling style, import order, line length |
| **Architecture** | System components, how they communicate, deployment targets |
| **Preferred patterns** | Which libraries to use, which patterns to follow |
| **What to avoid** | Anti-patterns, deprecated APIs, known pitfalls |

### What NOT to Include

| ❌ Don't Include | Why |
|-----------------|-----|
| Secrets, tokens, API keys | This file is checked into source control |
| Extremely long instructions | Copilot has context limits — bloated instructions reduce quality |
| Conflicting rules | "Always use semicolons" + "Never use semicolons" confuses the model |
| Version-specific dependencies | These change frequently; link to a lockfile instead |
| Overly generic advice | "Write clean code" is not actionable |

### A Well-Crafted Example

Here is a complete `copilot-instructions.md` for an MCP server project:

```markdown
## Project Context

This is an **MCP (Model Context Protocol) Server workshop** project. It teaches
developers how to build, test, and deploy MCP servers that extend AI assistants
with custom tools, resources, and prompts. The codebase contains exercises and
solutions in **Python** and **Java**.

## Coding Conventions

- **Type hints**: Use Python type hints on all function signatures and return types.
- **Docstrings**: Follow Google-style docstrings for all public functions and classes.
- **Error handling**: Raise custom exception classes (not bare `Exception`).
  Catch specific exceptions, never use bare `except:`.
- **Logging**: Use `logging` module with structured messages.
  Include context (e.g., tool name, resource URI) in log entries.
- **Testing**: Write tests with `pytest`. Use fixtures for setup/teardown.
  Aim for clear `Arrange / Act / Assert` structure.
- **Naming**: Use `snake_case` for functions and variables, `PascalCase` for
  classes, `UPPER_SNAKE_CASE` for constants.
- **Imports**: Group imports in order — stdlib, third-party, local — separated
  by blank lines.

## Architecture

- **MCP Servers**: Built with FastMCP (Python) and Spring AI MCP (Java).
  Each server exposes tools, resources, and/or prompts via MCP.
- **Transport**: Servers communicate over stdio (local) or SSE/HTTP (remote).
- **Deployment Targets**: Azure Container Apps (primary), Azure Functions,
  or AKS for production hosting.
- **Project Layout**:
  - `exercises/` — workshop modules with `starter/` and `solution/` directories.
  - Each exercise is self-contained with its own `pyproject.toml` or `pom.xml`.

## Best Practices

- Keep MCP tool functions small and focused — one tool per action.
- Return structured data (dicts/JSON) from tools so the LLM can reason over results.
- Validate inputs at the start of every tool function.
- Include meaningful descriptions in `@mcp.tool()`, `@mcp.resource()`, and
  `@mcp.prompt()` decorators — these are surfaced to the LLM.
- When writing prompts, be explicit about the expected output format.
```

### Best Practices for Custom Instructions

1. **Keep it concise** — Aim for 30–50 lines. Long instructions dilute important context.
2. **Be specific, not vague** — "Use Google-style docstrings" is better than "Write good docstrings."
3. **Use examples** — Show a snippet of the pattern you want, not just a rule.
4. **Organize with headers** — Copilot reads the structure; clear sections help it find relevant context.
5. **Update when conventions change** — Stale instructions actively mislead Copilot.
6. **Test the effect** — After adding instructions, ask Copilot to generate code and verify it follows your conventions.

---

## 4.3 Custom Skills (SKILL.md)

### What Are Custom Skills?

Custom Skills are **reusable capability modules** that Copilot activates on demand when they match the user's intent. Unlike custom instructions (always-on), skills are **loaded only when relevant**, keeping Copilot's context focused.

**File location:** `.github/skills/*.md` (one file per skill)

Each skill file teaches Copilot a specific domain expertise — how to manage GitHub issues, deploy to Azure, perform code reviews, or any other multi-step workflow your team uses regularly.

### Skill File Structure

Every SKILL.md file follows a three-part structure:

```
┌─────────────────────────────────────┐
│  # Skill Name                       │
│                                     │
│  ## Description                     │ ← What this skill does (1-2 sentences)
│  Brief explanation of the skill's   │
│  purpose and capabilities.          │
│                                     │
│  ## When to use                     │ ← Trigger conditions (bulleted list)
│  - Condition 1                      │   When should Copilot activate this?
│  - Condition 2                      │
│                                     │
│  ## Instructions                    │ ← Detailed guidance (the main content)
│  Step-by-step workflows, available  │   Everything Copilot needs to execute
│  tools, best practices, pitfalls.   │   the skill correctly
└─────────────────────────────────────┘
```

### Designing Effective Skills

**Do:**
- Make skills **domain-specific** — focused on one area (issue management, deployment, testing)
- Reference **available MCP tools** by name — Copilot needs to know what tools it can call
- Include **step-by-step workflows** — ordered instructions Copilot can follow
- Add **best practices and pitfalls** — prevent common mistakes
- Include **output format guidance** — what should the result look like?

**Don't:**
- Make skills too broad ("Do everything") — they lose specificity
- Make skills too narrow ("Create a bug issue with the label 'p1'") — they lack reusability
- Assume context — reference tools and resources explicitly
- Skip error handling — tell Copilot what to do when things go wrong

### Example 1: GitHub Issue Management Skill

```markdown
# GitHub Issue Management

## Description

Expert at managing GitHub issues using MCP tools. This skill enables Copilot
to create, update, triage, search, and report on issues efficiently by
leveraging the GitHub MCP server's issue-related tools and resources.

## When to use

- Creating new issues with appropriate labels, assignees, and descriptions
- Updating existing issues (status, labels, comments)
- Triaging incoming issues — categorizing, prioritizing, and assigning
- Analyzing issue patterns (e.g., recurring bugs, stale issues)
- Generating issue reports and summaries
- Searching for duplicate or related issues before filing new ones

## Instructions

### Available MCP Tools

Use the following tools from the GitHub MCP server:

| Tool | Purpose |
|------|---------|
| `list_issues` | Retrieve issues for a repository (supports filters) |
| `get_issue` | Fetch full details of a single issue by number |
| `create_issue` | Create a new issue with title, body, labels, assignees |
| `search_issues` | Search issues across repositories using query syntax |

Also check the **labels** resource to see which labels are available.

### Workflows

#### Creating a New Issue

1. **Search first** — use `search_issues` to check for duplicates.
2. **Check labels** — read the labels resource to pick correct labels.
3. **Create the issue** with `create_issue`:
   - Write a clear, actionable title (imperative mood, ≤ 70 chars).
   - Structure the body: Description, Steps to Reproduce, Expected Behavior.
   - Assign relevant labels (e.g., `bug`, `enhancement`, `priority/high`).

#### Triaging Issues

1. Use `list_issues` with `state=open` to find un-triaged issues.
2. For each issue, read it with `get_issue` and:
   - Add a type label: `bug`, `enhancement`, `documentation`, `question`.
   - Add a priority label: `priority/critical`, `priority/high`, etc.
   - Assign to the right person or team.
3. If the issue is a duplicate, comment referencing the original and close it.

### Best Practices

- Always search for duplicates before creating a new issue.
- Use consistent label taxonomy across the repository.
- Write issue titles that can be understood without reading the body.
- Reference related issues and PRs using `#number` syntax.
```

### Example 2: Azure Deployment Skill

```markdown
# Azure MCP Server Deployment

## Description

Guides deploying MCP servers to Azure services. Provides step-by-step
instructions for Azure Container Apps, Azure Functions, and AKS, including
Dockerfile creation, Managed Identity, and troubleshooting.

## When to use

- Deploying an MCP server to Azure Container Apps, Functions, or AKS
- Creating Dockerfiles for MCP server containers
- Configuring authentication and Managed Identity
- Troubleshooting Azure deployment failures
- Choosing between Azure deployment targets

## Instructions

### Choosing a Deployment Target

| Criteria | Container Apps | Azure Functions | AKS |
|----------|---------------|-----------------|-----|
| Best for | Stateless HTTP MCP servers | Event-driven / lightweight | Complex multi-server |
| Scaling | Automatic (0 → N) | Consumption-based | Manual or HPA |
| Complexity | Low | Low | High |
| Cost (low traffic) | Very low (scale to zero) | Very low | Higher (always-on) |

**Recommendation**: Start with Azure Container Apps for most MCP servers.

### Deploying to Azure Container Apps

1. Create a Dockerfile
2. Build and push: `az acr build --registry <acr> --image mcp-server:latest .`
3. Create the Container App with `az containerapp create`
4. Configure Managed Identity: `az containerapp identity assign`

### Troubleshooting

| Symptom | Likely Cause | Fix |
|---------|-------------|-----|
| Container fails to start | Bad CMD or missing dep | Check logs with `az containerapp logs show` |
| 502 / 503 errors | Wrong port | Ensure `--target-port` matches server port |
| Permission denied | Missing role | Assign RBAC role to Managed Identity |
```

> **💡 Notice:** Both skills reference specific MCP tools by name, include step-by-step workflows, and provide troubleshooting guidance. This structured format helps Copilot follow a consistent process.

---

## 4.4 MCP Prompt Templates

### How Prompts Differ from Instructions and Skills

All three mechanisms guide Copilot's behavior, but they serve different purposes:

| Feature | Custom Instructions | Custom Skills | MCP Prompts |
|---------|-------------------|---------------|-------------|
| **Where defined** | `.github/copilot-instructions.md` | `.github/skills/*.md` | MCP server code |
| **When active** | Always | On demand (intent match) | On demand (explicit or tool use) |
| **Parameterized** | No | No | Yes (prompt arguments) |
| **Reusable across projects** | No (repo-specific) | Copy between repos | Yes (server-defined) |
| **Dynamic content** | No (static file) | No (static file) | Yes (generated at runtime) |
| **Managed by** | Repository maintainers | Repository maintainers | MCP server developers |

**Key distinction:** MCP Prompts are **server-defined and parameterized**. They live in code, accept arguments, and can generate different content based on inputs. This makes them ideal for standardized workflows that need to work consistently across teams and projects.

### Defining MCP Prompts

MCP prompts are defined in your server code using the `@mcp.prompt()` decorator. Each prompt is a function that accepts parameters and returns a formatted string.

```python
from fastmcp import FastMCP

mcp = FastMCP("copilot-prompts")

@mcp.prompt()
def code_review(
    language: str, focus_areas: str = "security,performance,readability"
) -> str:
    """Structured code review prompt with configurable focus areas."""
    areas = [area.strip() for area in focus_areas.split(",")]
    areas_list = "\n".join(f"- **{area}**" for area in areas)

    return f"""You are an expert {language} code reviewer. Review the provided
code with a focus on the following areas:

{areas_list}

For **each finding**, use this format:

- **Severity**: Critical / Warning / Info
- **Location**: file name and line number(s)
- **Issue**: concise description of the problem
- **Fix**: concrete code or steps to resolve it
- **Why**: explain the impact if left unaddressed

After listing all findings, provide:

## Summary

- **Overall Score**: X / 10
- **Top 3 Action Items**:
  1. (most important fix)
  2. (second most important fix)
  3. (third most important fix)

Be thorough but practical — prioritize findings that affect production
reliability."""
```

### Prompt Design Principles

Designing prompts that produce **consistent, high-quality results** requires deliberate structure:

#### 1. Be Specific About Output Format

```python
# ❌ Vague — results vary every time
"Review this code and tell me what's wrong."

# ✅ Specific — consistent, structured output
"""For each finding, use this format:
- **Severity**: Critical / Warning / Info
- **Location**: file name and line number(s)
- **Issue**: concise description
- **Fix**: concrete steps to resolve"""
```

#### 2. Include Step-by-Step Instructions

```python
# ❌ Open-ended — Copilot may skip important steps
"Triage this issue."

# ✅ Structured — Copilot follows a clear process
"""1. Read the issue title, body, and any comments.
2. Categorize: bug, enhancement, documentation, or question.
3. Assess priority: critical, high, medium, or low.
4. Check for duplicates using search_issues.
5. Recommend labels, assignee, and milestone."""
```

#### 3. Reference Available Tools and Resources

```python
# ❌ Assumes Copilot knows what's available
"Get the issue data and create a report."

# ✅ Explicit — Copilot knows exactly which tools to use
"""Use `list_issues` to retrieve open issues.
Use `get_issue` to fetch details for each.
Read the `project://conventions` resource for label taxonomy."""
```

#### 4. Set Boundaries

```python
# Include what TO do and what NOT to do
"""DO:
- Evaluate at least two alternatives with honest pros and cons.
- Cover both positive and negative consequences.

DO NOT:
- Make up technical details — if unsure, say so.
- Recommend technologies the team hasn't evaluated."""
```

### More Prompt Examples

#### Architecture Decision Record (ADR)

```python
@mcp.prompt()
def adr_template(decision_title: str, context: str) -> str:
    """Generate an Architecture Decision Record."""
    return f"""# ADR: {decision_title}

## Status

Proposed

## Context

{context}

## Decision

[Describe the chosen approach and the key reasons behind it.]

## Alternatives Considered

### Alternative 1: [Name]

- **Pros**: [List advantages]
- **Cons**: [List disadvantages]

### Alternative 2: [Name]

- **Pros**: [List advantages]
- **Cons**: [List disadvantages]

## Consequences

### Positive
- [Positive outcome 1]
- [Positive outcome 2]

### Negative
- [Negative outcome or trade-off 1]
- [Negative outcome or trade-off 2]

---

Please fill in the sections above based on the context provided. Ensure at
least two alternatives are evaluated with honest pros and cons, and that
consequences cover both positive and negative impacts."""
```

#### Documentation Generator

```python
@mcp.prompt()
def generate_docs(doc_type: str = "readme") -> str:
    """Generate documentation based on the specified type."""
    templates = {
        "api": """Generate API documentation in OpenAPI / Swagger style.
Include for each endpoint: Method, Path, Summary, Parameters,
Request Body, Responses, and Authentication.""",

        "readme": """Generate a README.md with: Overview, Features,
Prerequisites, Installation, Usage, Configuration, Development,
and License sections.""",

        "tutorial": """Generate a step-by-step tutorial with:
What You'll Learn, Prerequisites, numbered Steps with code blocks,
Verify It Works, Next Steps, and Troubleshooting.""",

        "changelog": """Generate a changelog following Keep a Changelog
format with: Added, Changed, Deprecated, Removed, Fixed, and
Security sections.""",
    }

    if doc_type not in templates:
        return (
            f"Unknown doc_type '{doc_type}'. "
            f"Supported types: {', '.join(templates.keys())}"
        )

    return templates[doc_type]
```

> **💡 Note:** The `generate_docs` prompt demonstrates a common pattern — using a dictionary to select different templates based on a parameter. This keeps one prompt function flexible while maintaining structured output for each variant.

---

## 4.5 Context Enrichment via MCP Resources

### The Power of Dynamic Context

MCP Resources provide Copilot with **real-time project data** that goes beyond what static files can offer. While `copilot-instructions.md` gives Copilot a fixed snapshot of your project, MCP resources can serve **live data** — current conventions, recent changes, CI status, and more.

Think of it this way:

| Approach | Analogy | Limitation |
|----------|---------|------------|
| **copilot-instructions.md** | A printed employee handbook | Gets outdated, static |
| **MCP Resources** | A live intranet dashboard | Always current, queryable |

### Resource Design Patterns

#### Pattern 1: Project Metadata

Serve your project's conventions, architecture, and tech stack as read-only resources:

```python
from fastmcp import FastMCP

mcp = FastMCP("project-context")

@mcp.resource("project://conventions")
def coding_conventions() -> str:
    """Returns project coding conventions for Copilot to follow."""
    return """# Coding Conventions

## Python
- **Type hints**: Required on all function signatures and return types.
- **Docstrings**: Google-style for every public function and class.
- **Error handling**: Use custom exception classes. Never use bare `except:`.
- **Naming**: snake_case for functions, PascalCase for classes.
- **Formatting**: Use Black (88 chars) and Ruff for linting.

## Java
- **Style**: Follow Google Java Style Guide.
- **Naming**: camelCase for methods, PascalCase for classes.
- **Testing**: JUnit 5 with descriptive @DisplayName annotations.
"""
```

```python
@mcp.resource("project://architecture")
def architecture_overview() -> str:
    """Returns project architecture for Copilot to understand the system."""
    return """# Architecture Overview

## Components

- **MCP Servers**: Each server exposes capabilities via the MCP protocol.
  - Built with FastMCP (Python) or Spring AI MCP (Java).
  - Communicate over stdio (local) or SSE/HTTP (remote / production).
- **Tools**: Functions the LLM can invoke to perform actions.
- **Resources**: Read-only data the LLM can retrieve for context.
- **Prompts**: Reusable templates for structured tasks.

## Deployment

- Local: Servers run as stdio processes launched by the AI assistant.
- Production: Azure Container Apps, Azure Functions, or AKS.
- Authentication: Managed Identity for Azure; API keys for external services.
"""
```

#### Pattern 2: Live Data

Use tools (not resources) when you need to fetch data dynamically:

```python
import subprocess

@mcp.tool()
def recent_changes(num_commits: int = 10) -> str:
    """Get recent git commit history for project context."""
    try:
        result = subprocess.run(
            ["git", "log", "--oneline", "-n", str(num_commits)],
            capture_output=True,
            text=True,
            timeout=10,
        )
        if result.returncode != 0:
            return f"Error running git log: {result.stderr.strip()}"
        output = result.stdout.strip()
        if not output:
            return "No commits found."
        lines = output.split("\n")
        formatted = [f"- {line}" for line in lines]
        return (
            f"## Recent Changes (last {len(lines)} commits)\n\n"
            + "\n".join(formatted)
        )
    except FileNotFoundError:
        return "Error: git is not installed or not in PATH."
    except subprocess.TimeoutExpired:
        return "Error: git log command timed out."
```

#### Pattern 3: Technology Stack

```python
@mcp.resource("project://tech-stack")
def tech_stack() -> str:
    """Returns the project's technology stack details."""
    return """# Technology Stack

## Languages
- Python 3.12+ — primary language for MCP server exercises
- Java 21+ — alternative implementations using Spring AI MCP

## Frameworks
- FastMCP ≥ 2.0.0 — Python MCP server framework
- Spring AI MCP — Java MCP server framework

## Infrastructure
- Azure Container Apps — primary deployment target (scale-to-zero)
- Azure Functions — event-driven / lightweight deployments
- Azure Kubernetes Service (AKS) — complex multi-server deployments

## Developer Tools
- uv — Python package manager
- Black + Ruff — Python formatting and linting
- Maven / Gradle — Java build tools
"""
```

### Static vs Dynamic Resources

| Type | Behavior | When to Use |
|------|----------|-------------|
| **Static** (`@mcp.resource`) | Returns fixed content | Conventions, architecture, tech stack |
| **Dynamic** (`@mcp.tool`) | Executes logic, returns computed content | Git history, CI status, dependency versions |

> **💡 Key Insight:** Use `@mcp.resource` for content that rarely changes (conventions, architecture). Use `@mcp.tool` for content that must be computed at request time (git log, live API data). The distinction matters because resources are read-only and can be cached, while tools are invoked on demand.

### The Complete Context Server

Here is how all three resource patterns come together in a single MCP server:

```python
import subprocess
from fastmcp import FastMCP

mcp = FastMCP("project-context")

@mcp.resource("project://conventions")
def coding_conventions() -> str:
    """Returns project coding conventions."""
    return "..."  # Convention content

@mcp.resource("project://architecture")
def architecture_overview() -> str:
    """Returns architecture overview."""
    return "..."  # Architecture content

@mcp.resource("project://tech-stack")
def tech_stack() -> str:
    """Returns technology stack details."""
    return "..."  # Tech stack content

@mcp.tool()
def recent_changes(num_commits: int = 10) -> str:
    """Get recent git commit history for project context."""
    # ... git log execution

if __name__ == "__main__":
    mcp.run()
```

**Configuration in `.vscode/mcp.json`:**

```json
{
  "mcpServers": {
    "project-context": {
      "command": "python",
      "args": ["context-server/server.py"]
    }
  }
}
```

Once configured, Copilot can access all resources and tools from this server, enriching its context with live project data every time you interact with it.

---

## 4.6 Putting It All Together

### A Real Scenario: Developer Asks Copilot to Triage Issues

Let's trace how all five layers of the customization stack work together when a developer asks: **"Triage the open issues in our repo."**

```
Developer: "Triage the open issues in our repo"
                    │
                    ▼
┌─── Layer 1: copilot-instructions.md ──────────────────────────┐
│ Copilot reads project context:                                 │
│ • This is an MCP workshop project                              │
│ • Label taxonomy: bug, enhancement, priority/high, etc.        │
│ • Error handling conventions (catch specific exceptions)       │
└──────────────────────────────────────────────────────────────────┘
                    │
                    ▼
┌─── Layer 2: GitHub Issue Management Skill ────────────────────┐
│ Skill activates because the intent matches "triaging issues":  │
│ • Provides the triage workflow (list → read → categorize)      │
│ • Lists available tools: list_issues, get_issue, etc.          │
│ • Provides best practices: check for duplicates, use labels    │
└──────────────────────────────────────────────────────────────────┘
                    │
                    ▼
┌─── Layer 3: issue_triage Prompt Template ─────────────────────┐
│ Prompt standardizes the output format:                         │
│ • Priority assessment with reasoning                           │
│ • Category assignment                                          │
│ • Recommended labels and assignee                              │
│ • Structured markdown output                                   │
└──────────────────────────────────────────────────────────────────┘
                    │
                    ▼
┌─── Layer 4: MCP Resources ───────────────────────────────────┐
│ Resources provide live project data:                           │
│ • project://conventions → label taxonomy, naming conventions   │
│ • project://architecture → system components, owners           │
│ • recent_changes tool → recent commits for context             │
└──────────────────────────────────────────────────────────────────┘
                    │
                    ▼
┌─── Layer 5: MCP Tools ───────────────────────────────────────┐
│ Tools execute the actual work:                                 │
│ • list_issues(state="open") → fetches open issues              │
│ • get_issue(number=42) → reads issue details                   │
│ • search_issues(query="login bug") → checks for duplicates     │
└──────────────────────────────────────────────────────────────────┘
                    │
                    ▼
        Copilot delivers a structured triage report
```

### Discussion: Designing Your Own Customization Stack

Consider your own projects and teams. How would you design a customization stack?

**Questions to discuss:**

1. **What project context does your team's Copilot need?** Think about conventions that new team members need weeks to learn — those should go in `copilot-instructions.md`.

2. **What repetitive workflows could become skills?** If you find yourself explaining the same multi-step process to Copilot repeatedly, it's a candidate for a SKILL.md.

3. **What workflows need standardization across teams?** If multiple teams should produce consistent output (code reviews, ADRs, incident reports), MCP prompts provide that consistency.

4. **What live data would improve Copilot's suggestions?** Recent changes, CI status, dependency versions — anything that changes frequently and affects code decisions.

5. **How do you keep customizations maintained?** Stale instructions are worse than no instructions. Who owns updates?

---

## 4.7 Best Practices

### Start Simple, Add Layers as Needed

```
Week 1:  Add copilot-instructions.md (project context + conventions)
         → Verify Copilot follows your conventions

Week 2:  Add your first SKILL.md (most-repeated workflow)
         → Verify Copilot follows the workflow correctly

Week 3:  Add MCP prompts for standardized outputs
         → Verify consistency across team members

Week 4:  Add a context-enrichment server for live data
         → Verify Copilot uses the dynamic context
```

### Keep Customizations Maintained

| Problem | Impact | Solution |
|---------|--------|----------|
| Stale conventions in instructions | Copilot suggests deprecated patterns | Review instructions quarterly |
| Outdated tool names in skills | Copilot tries to call non-existent tools | Update skills when MCP servers change |
| Bloated instructions file | Important context gets lost in noise | Keep to 30–50 lines; move details to skills |
| No testing | You don't know if customizations actually help | Test with real tasks; compare before/after |

### Test Your Customizations

After adding or updating any customization layer:

1. **Ask Copilot a relevant question** — Does it follow your conventions?
2. **Try the workflow** — Does it follow the skill's step-by-step process?
3. **Compare output** — Is the output more consistent with the prompt template?
4. **Check context** — Does it reference information from your resources?

### Team Alignment

- **Agree on conventions** before putting them in `copilot-instructions.md` — the file should reflect team consensus, not one person's preferences.
- **Review skills as a team** — Walk through skill workflows together to ensure they match how the team actually works.
- **Version control everything** — All customization files are checked into the repo. Use PRs to review changes to instructions and skills.

### File Organization

```
your-repo/
├── .github/
│   ├── copilot-instructions.md          # Always-on project context
│   └── skills/
│       ├── github-issue-management.md   # Issue triage skill
│       ├── azure-deployment.md          # Deployment guidance skill
│       └── code-review.md              # Code review workflow skill
├── .vscode/
│   └── mcp.json                        # MCP server configuration
├── mcp-servers/
│   ├── prompts/server.py               # MCP prompt templates
│   └── context-server/server.py        # Context enrichment resources
└── src/
    └── ...                             # Your application code
```

---

## Key Takeaways

| Concept | Summary |
|---------|---------|
| **Custom Instructions** | Always-on project context in `.github/copilot-instructions.md` |
| **Custom Skills** | Reusable workflow modules in `.github/skills/*.md`, activated on demand |
| **MCP Prompts** | Server-defined, parameterized templates for standardized workflows |
| **MCP Resources** | Dynamic data that enriches Copilot's context (conventions, architecture) |
| **Customization Stack** | Five complementary layers from broad (instructions) to specific (tools) |

### Remember These Key Points

1. **Start with custom instructions** — they're the simplest way to improve Copilot for your project
2. **Skills encode domain expertise** — multi-step workflows that Copilot can follow consistently
3. **MCP prompts standardize output** — parameterized templates ensure consistent results across teams
4. **Resources feed live context** — give Copilot access to dynamic project data, not just static files
5. **Don't over-customize** — start simple, measure the impact, and add layers only when they provide clear value

---

## Exercise

Now put this into practice! Complete the hands-on exercise:

👉 **[Exercise 03: Enhance GitHub Copilot Behavior](../../exercises/03-ghcp-enhancements/README.md)**

You will:
- **Part A:** Implement 3 MCP prompt templates (code review, ADR, documentation)
- **Part B:** Write 2 custom skills (GitHub Issue Management, Azure Deployment)
- **Part C:** Create a project-specific `copilot-instructions.md`
- **Part D:** Build a context enrichment MCP server with resources and tools

---

## Next Module

**→ [Module 5: Remote Transport & Production Deployment](../day2/module5-remote-transport.md)**

In the next module (Day 2), you'll learn how to deploy MCP servers beyond local stdio transport — using Streamable HTTP for remote access, adding authentication, and deploying to production on Azure.