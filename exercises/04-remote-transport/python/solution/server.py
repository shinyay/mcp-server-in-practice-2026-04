"""GitHub Issues MCP Server — Remote Transport.

This server is identical to the Module 2 solution but configured to use
Streamable HTTP transport instead of stdio, making it accessible over the
network. This is the first step toward a production-ready remote MCP server.

Key change from Module 2:
  - mcp.run()  →  mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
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
    try:
        issues = await github_client.list_issues(
            owner=owner,
            repo=repo,
            state=state,
            labels=labels,
            per_page=limit,
        )
        return issues
    except Exception as e:
        return [{"error": f"Failed to list issues: {e}"}]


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
    try:
        issue = await github_client.get_issue(
            owner=owner,
            repo=repo,
            issue_number=issue_number,
        )
        return {
            "number": issue["number"],
            "title": issue["title"],
            "state": issue["state"],
            "body": issue.get("body", ""),
            "comments": issue.get("comments", 0),
            "labels": [label["name"] for label in issue.get("labels", [])],
            "assignees": [user["login"] for user in issue.get("assignees", [])],
            "created_at": issue.get("created_at"),
            "updated_at": issue.get("updated_at"),
            "user": issue.get("user", {}).get("login", ""),
            "html_url": issue.get("html_url", ""),
        }
    except Exception as e:
        return {"error": f"Failed to get issue #{issue_number}: {e}"}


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
    try:
        issue = await github_client.create_issue(
            owner=owner,
            repo=repo,
            title=title,
            body=body,
            labels=labels,
            assignees=assignees,
        )
        return {
            "number": issue["number"],
            "title": issue["title"],
            "state": issue["state"],
            "html_url": issue["html_url"],
            "created_at": issue["created_at"],
        }
    except Exception as e:
        return {"error": f"Failed to create issue: {e}"}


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
    try:
        results = await github_client.search_issues(
            query=query,
            owner=owner,
            repo=repo,
        )
        return {
            "total_count": results.get("total_count", 0),
            "items": [
                {
                    "number": item["number"],
                    "title": item["title"],
                    "state": item["state"],
                    "repository": item.get("repository_url", "").split("/")[-1],
                    "user": item.get("user", {}).get("login", ""),
                    "html_url": item.get("html_url", ""),
                }
                for item in results.get("items", [])
            ],
        }
    except Exception as e:
        return {"error": f"Failed to search issues: {e}", "total_count": 0, "items": []}


# ---------------------------------------------------------------------------
# Resources — These provide context that the LLM can read
# ---------------------------------------------------------------------------


@mcp.resource("repo://github/{owner}/{repo}/info")
async def get_repo_info(owner: str, repo: str) -> str:
    """Provide repository metadata as context.

    This resource gives the LLM background information about a repository
    so it can make better decisions when working with issues.
    """
    try:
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
    except Exception as e:
        return f"Error fetching repository info: {e}"


@mcp.resource("repo://github/{owner}/{repo}/labels")
async def get_labels(owner: str, repo: str) -> str:
    """Provide available labels for a repository.

    This resource helps the LLM know which labels exist so it can
    suggest appropriate labels when triaging or creating issues.
    """
    try:
        labels = await github_client.list_labels(owner=owner, repo=repo)

        if not labels:
            return "No labels found for this repository."

        lines: list[str] = [f"# Labels for {owner}/{repo}\n"]
        for label in labels:
            name = label["name"]
            color = label.get("color", "")
            description = label.get("description") or "No description"
            lines.append(f"- **{name}** (`#{color}`) — {description}")

        return "\n".join(lines) + "\n"
    except Exception as e:
        return f"Error fetching labels: {e}"


# ---------------------------------------------------------------------------
# Prompts — These are reusable prompt templates
# ---------------------------------------------------------------------------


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
        f"`owner=\"{owner}\"`, `repo=\"{repo}\"`, `state=\"open\"` to retrieve "
        f"the current open issues.\n\n"
        f"3. **Analyze each issue** — For every issue, determine:\n"
        f"   - **Priority:** Critical, High, Medium, or Low\n"
        f"   - **Category:** Bug, Feature Request, Documentation, or Question\n"
        f"   - **Suggested labels:** Choose from the repository's available labels\n"
        f"   - **Suggested assignee:** Recommend based on the code area affected\n"
        f"   - **Summary:** One-sentence description of the issue\n\n"
        f"4. **Produce a triage report** — Format your findings as a Markdown "
        f"table with columns: Issue #, Title, Priority, Category, Labels, "
        f"Assignee, Summary.\n\n"
        f"## Priority Guidelines\n\n"
        f"- **Critical:** Security vulnerabilities, data loss, complete breakage\n"
        f"- **High:** Major functionality broken, blocking many users\n"
        f"- **Medium:** Non-critical bugs, important feature requests\n"
        f"- **Low:** Minor improvements, cosmetic issues, nice-to-haves\n"
    )


# ---------------------------------------------------------------------------
# Entry point — Streamable HTTP transport for remote access
# ---------------------------------------------------------------------------

if __name__ == "__main__":
    # Changed from mcp.run() (stdio) to Streamable HTTP so the server can be
    # reached over the network. The server listens on all interfaces at port 8000.
    # Endpoint: http://localhost:8000/mcp
    mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
