from fastmcp import FastMCP
from pathlib import Path

mcp = FastMCP("project-context")


# TODO: Implement a resource that returns project coding conventions
# URI: project://conventions
# Return conventions as formatted Markdown
@mcp.resource("project://conventions")
def coding_conventions() -> str:
    """Returns project coding conventions for Copilot to follow."""
    # TODO: Return coding conventions (type hints, docstring style, error handling, etc.)
    pass


# TODO: Implement a resource that returns project architecture overview
# URI: project://architecture
# Read from actual project docs if available, or return a template
@mcp.resource("project://architecture")
def architecture_overview() -> str:
    """Returns project architecture for Copilot to understand the system."""
    # TODO: Return architecture overview
    pass


# TODO: Implement a resource that returns the project's tech stack
# URI: project://tech-stack
@mcp.resource("project://tech-stack")
def tech_stack() -> str:
    """Returns the project's technology stack details."""
    # TODO: Return tech stack information
    pass


# TODO: Implement a tool that fetches recent git history for context
# This helps Copilot understand recent changes
@mcp.tool()
def recent_changes(num_commits: int = 10) -> str:
    """Get recent git commit history for project context."""
    # TODO: Run git log and return formatted results
    pass


if __name__ == "__main__":
    mcp.run()
