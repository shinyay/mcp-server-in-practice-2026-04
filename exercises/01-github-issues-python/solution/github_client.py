"""GitHub REST API client using httpx.

This module is PROVIDED to workshop participants — no TODOs here.
It wraps the GitHub REST API and handles authentication, request formatting,
and error handling so participants can focus on building MCP tools.
"""

import httpx


class GitHubClient:
    """Async client for the GitHub REST API."""

    def __init__(self, token: str) -> None:
        self.client = httpx.AsyncClient(
            base_url="https://api.github.com",
            headers={
                "Authorization": f"Bearer {token}",
                "Accept": "application/vnd.github+json",
                "X-GitHub-Api-Version": "2022-11-28",
            },
            timeout=30.0,
        )

    async def list_issues(
        self,
        owner: str,
        repo: str,
        state: str = "open",
        labels: str | None = None,
        per_page: int = 10,
    ) -> list[dict]:
        """List issues for a repository.

        Args:
            owner: Repository owner (user or organization).
            repo: Repository name.
            state: Filter by state — "open", "closed", or "all".
            labels: Comma-separated list of label names to filter by.
            per_page: Number of results per page (max 100).

        Returns:
            A list of issue objects.
        """
        params: dict = {"state": state, "per_page": per_page}
        if labels:
            params["labels"] = labels

        response = self.client.build_request(
            "GET", f"/repos/{owner}/{repo}/issues", params=params
        )
        resp = await self.client.send(response)
        resp.raise_for_status()
        return resp.json()

    async def get_issue(self, owner: str, repo: str, issue_number: int) -> dict:
        """Get a single issue by number.

        Args:
            owner: Repository owner.
            repo: Repository name.
            issue_number: The issue number.

        Returns:
            The issue object.
        """
        resp = await self.client.get(f"/repos/{owner}/{repo}/issues/{issue_number}")
        resp.raise_for_status()
        return resp.json()

    async def create_issue(
        self,
        owner: str,
        repo: str,
        title: str,
        body: str = "",
        labels: list[str] | None = None,
        assignees: list[str] | None = None,
    ) -> dict:
        """Create a new issue.

        Args:
            owner: Repository owner.
            repo: Repository name.
            title: Issue title.
            body: Issue body (Markdown).
            labels: List of label names to apply.
            assignees: List of usernames to assign.

        Returns:
            The created issue object.
        """
        data: dict = {"title": title, "body": body}
        if labels:
            data["labels"] = labels
        if assignees:
            data["assignees"] = assignees

        resp = await self.client.post(f"/repos/{owner}/{repo}/issues", json=data)
        resp.raise_for_status()
        return resp.json()

    async def search_issues(
        self,
        query: str,
        owner: str | None = None,
        repo: str | None = None,
    ) -> dict:
        """Search issues and pull requests.

        Args:
            query: The search query string.
            owner: Optional — scope search to this owner's repos.
            repo: Optional — scope search to this specific repo (requires owner).

        Returns:
            The search results object containing total_count and items.
        """
        q = query
        if owner and repo:
            q = f"repo:{owner}/{repo} {q}"
        elif owner:
            q = f"user:{owner} {q}"

        resp = await self.client.get("/search/issues", params={"q": q})
        resp.raise_for_status()
        return resp.json()

    async def get_repo(self, owner: str, repo: str) -> dict:
        """Get repository metadata.

        Args:
            owner: Repository owner.
            repo: Repository name.

        Returns:
            The repository object.
        """
        resp = await self.client.get(f"/repos/{owner}/{repo}")
        resp.raise_for_status()
        return resp.json()

    async def list_labels(self, owner: str, repo: str) -> list[dict]:
        """List labels for a repository.

        Args:
            owner: Repository owner.
            repo: Repository name.

        Returns:
            A list of label objects.
        """
        resp = await self.client.get(f"/repos/{owner}/{repo}/labels")
        resp.raise_for_status()
        return resp.json()

    async def close(self) -> None:
        """Close the underlying HTTP client."""
        await self.client.aclose()
