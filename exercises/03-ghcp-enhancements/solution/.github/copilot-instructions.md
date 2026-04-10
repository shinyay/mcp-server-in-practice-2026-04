## Project Context

This is an **MCP (Model Context Protocol) Server workshop** project. It teaches developers how to build, test, and deploy MCP servers that extend AI assistants with custom tools, resources, and prompts. The codebase contains exercises and solutions in **Python** and **Java**.

## Coding Conventions

- **Type hints**: Use Python type hints on all function signatures and return types.
- **Docstrings**: Follow Google-style docstrings for all public functions and classes.
- **Error handling**: Raise custom exception classes (not bare `Exception`). Catch specific exceptions, never use bare `except:`.
- **Logging**: Use `logging` module with structured messages. Include context (e.g., tool name, resource URI) in log entries.
- **Testing**: Write tests with `pytest`. Use fixtures for setup/teardown. Aim for clear `Arrange / Act / Assert` structure.
- **Naming**: Use `snake_case` for functions and variables, `PascalCase` for classes, `UPPER_SNAKE_CASE` for constants.
- **Imports**: Group imports in order — stdlib, third-party, local — separated by blank lines.

## Architecture

- **MCP Servers**: Built with [FastMCP](https://github.com/jlowin/fastmcp) (Python) and Spring AI MCP (Java). Each server exposes tools, resources, and/or prompts via the Model Context Protocol.
- **Transport**: Servers communicate over stdio (local) or SSE/HTTP (remote).
- **Deployment Targets**: Azure Container Apps (primary), Azure Functions, or AKS for production hosting.
- **Project Layout**:
  - `exercises/` — workshop modules with `starter/` and `solution/` directories.
  - Each exercise is self-contained with its own `pyproject.toml` or `pom.xml`.

## Best Practices

- Keep MCP tool functions small and focused — one tool per action.
- Return structured data (dicts/JSON) from tools so the LLM can reason over results.
- Validate inputs at the start of every tool function.
- Include meaningful descriptions in `@mcp.tool()`, `@mcp.resource()`, and `@mcp.prompt()` decorators — these are surfaced to the LLM.
- When writing prompts, be explicit about the expected output format.
