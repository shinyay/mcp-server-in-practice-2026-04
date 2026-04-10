"""GitHub Issues MCP Server — Workshop Exercise.

This is the main file you will edit during the workshop.
Look for TODO comments and implement each tool, resource, and prompt.
"""

import os

from dotenv import load_dotenv
from fastmcp import FastMCP

from github_client import GitHubClient

# Load environment variables from .env file
load_dotenv()

# Create the MCP server instance
mcp = FastMCP("github-issues")

# Create the GitHub API client
github_client = GitHubClient(token=os.environ.get("GITHUB_TOKEN", ""))


# ---------------------------------------------------------------------------
# Tools — These are actions that the LLM can invoke
# ---------------------------------------------------------------------------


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
    # TODO: Implement this tool
    # Use github_client.list_issues() to fetch issues from GitHub
    # Return the list of issues as-is (the MCP framework will serialize them)
    pass


@mcp.tool()
async def get_issue(owner: str, repo: str, issue_number: int) -> dict:
    """Get details of a single GitHub issue.

    Args:
        owner: Repository owner.
        repo: Repository name.
        issue_number: The issue number to retrieve.

    Returns:
        The GitHub issue object with full details.
    """
    # TODO: Implement this tool
    # Use github_client.get_issue() to fetch a single issue
    # Return the issue object
    pass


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
    # TODO: Implement this tool
    # Use github_client.create_issue() to create a new issue
    # Pass through all parameters and return the created issue
    pass


@mcp.tool()
async def search_issues(
    query: str,
    owner: str | None = None,
    repo: str | None = None,
) -> dict:
    """Search GitHub issues and pull requests.

    Args:
        query: Search query (uses GitHub search syntax).
        owner: Optional — limit search to this owner.
        repo: Optional — limit search to this repo (requires owner).

    Returns:
        Search results containing total_count and matching items.
    """
    # TODO: Implement this tool
    # Use github_client.search_issues() to search across issues
    # Return the search results object
    pass


# ---------------------------------------------------------------------------
# Resources — These provide context that the LLM can read
# ---------------------------------------------------------------------------


@mcp.resource("repo://github/{owner}/{repo}/info")
async def get_repo_info(owner: str, repo: str) -> str:
    """Provide repository metadata as context.

    This resource gives the LLM background information about a repository
    so it can make better decisions when working with issues.
    """
    # TODO: Implement this resource
    # Use github_client.get_repo() to fetch repository metadata
    # Format the response as a readable string with key details:
    #   - Name, description, language, stars, forks
    #   - Open issues count, default branch
    #   - Whether it has wiki, pages, discussions enabled
    pass


@mcp.resource("repo://github/{owner}/{repo}/labels")
async def get_labels(owner: str, repo: str) -> str:
    """Provide available labels for a repository.

    This resource helps the LLM know which labels exist so it can
    suggest appropriate labels when triaging or creating issues.
    """
    # TODO: Implement this resource
    # Use github_client.list_labels() to fetch available labels
    # Format as a readable list with label name, color, and description
    pass


# ---------------------------------------------------------------------------
# Prompts — These are reusable prompt templates
# ---------------------------------------------------------------------------


@mcp.prompt()
def issue_triage(owner: str, repo: str) -> str:
    """Generate a prompt that guides systematic issue triage.

    The prompt should instruct the LLM to:
    1. Fetch open issues from the repository
    2. Read repository info and available labels for context
    3. For each issue, analyze and suggest:
       - Priority (critical / high / medium / low)
       - Appropriate labels from the repo's available labels
       - Whether it's a bug, feature request, or question
       - A brief summary of the issue
    4. Return a formatted triage report
    """
    # TODO: Implement this prompt
    # Return a string that acts as a system-level instruction for the LLM
    # Reference the tools and resources defined above so the LLM knows
    # what capabilities it has available for triage
    pass


# ---------------------------------------------------------------------------
# Entry point
# ---------------------------------------------------------------------------

if __name__ == "__main__":
    mcp.run()
