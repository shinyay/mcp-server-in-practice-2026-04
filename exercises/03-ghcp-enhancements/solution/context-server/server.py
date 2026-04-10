import subprocess

from fastmcp import FastMCP

mcp = FastMCP("project-context")


@mcp.resource("project://conventions")
def coding_conventions() -> str:
    """Returns project coding conventions for Copilot to follow."""
    return """# Coding Conventions

## Python

- **Type hints**: Required on all function signatures and return types.
- **Docstrings**: Google-style docstrings for every public function, class, and module.
- **Error handling**: Use custom exception classes. Never use bare `except:`. Always catch specific exceptions.
- **Logging**: Use the `logging` module with structured messages. Include relevant context (tool name, resource URI, request ID).
- **Testing**: Use `pytest` with fixtures. Follow Arrange / Act / Assert structure.
- **Naming**: `snake_case` for functions and variables, `PascalCase` for classes, `UPPER_SNAKE_CASE` for constants.
- **Imports**: Group in order — stdlib, third-party, local — separated by blank lines.
- **Line length**: 88 characters (Black default).
- **Formatting**: Use Black for formatting and Ruff for linting.

## Java

- **Style**: Follow Google Java Style Guide.
- **Naming**: `camelCase` for methods and variables, `PascalCase` for classes.
- **Annotations**: Use `@Override`, `@NonNull`, `@Nullable` where applicable.
- **Testing**: Use JUnit 5 with descriptive `@DisplayName` annotations.
"""


@mcp.resource("project://architecture")
def architecture_overview() -> str:
    """Returns project architecture for Copilot to understand the system."""
    return """# Architecture Overview

## System Design

This project implements MCP (Model Context Protocol) servers that extend AI assistants
with custom tools, resources, and prompts.

## Components

- **MCP Servers**: Each server exposes a focused set of capabilities via the MCP protocol.
  - Built with FastMCP (Python) or Spring AI MCP (Java).
  - Communicate over stdio (local development) or SSE/HTTP (remote / production).

- **Tools**: Functions the LLM can invoke to perform actions (e.g., query a database, call an API).
- **Resources**: Read-only data the LLM can retrieve for context (e.g., coding conventions, architecture docs).
- **Prompts**: Reusable prompt templates the LLM can use for structured tasks (e.g., code review, ADR generation).

## Deployment

- **Local**: Servers run as stdio processes launched by the AI assistant.
- **Production**: Deployed to Azure Container Apps, Azure Functions, or AKS.
- **Authentication**: Managed Identity for Azure resource access; API keys or OAuth for external services.

## Project Layout

```
exercises/
  01-basic-server/       — Introduction to MCP servers
  02-advanced-features/  — Tools, resources, and prompts
  03-ghcp-enhancements/  — GitHub Copilot integration (skills, instructions, context)
```
"""


@mcp.resource("project://tech-stack")
def tech_stack() -> str:
    """Returns the project's technology stack details."""
    return """# Technology Stack

## Languages
- **Python** 3.12+ — primary language for MCP server exercises
- **Java** 21+ — alternative implementations using Spring AI MCP

## Frameworks & Libraries
- **FastMCP** ≥ 2.0.0 — Python MCP server framework
- **Spring AI MCP** — Java MCP server framework
- **pytest** — Python testing
- **JUnit 5** — Java testing

## Infrastructure
- **Azure Container Apps** — primary deployment target (scale-to-zero, managed containers)
- **Azure Functions** — event-driven / lightweight deployments
- **Azure Kubernetes Service (AKS)** — complex multi-server deployments
- **Azure Container Registry (ACR)** — container image storage

## Developer Tools
- **uv** — Python package manager and virtual environment tool
- **Black** — Python code formatter
- **Ruff** — Python linter
- **Maven / Gradle** — Java build tools

## Protocols
- **MCP (Model Context Protocol)** — communication between AI assistants and tool servers
- **stdio** — local transport
- **SSE / HTTP** — remote transport
"""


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
        return f"## Recent Changes (last {len(lines)} commits)\n\n" + "\n".join(formatted)
    except FileNotFoundError:
        return "Error: git is not installed or not in PATH."
    except subprocess.TimeoutExpired:
        return "Error: git log command timed out."


if __name__ == "__main__":
    mcp.run()
