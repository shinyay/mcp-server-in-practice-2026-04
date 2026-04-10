package com.example.mcpworkshop.tools;

import org.springframework.ai.tool.annotation.Tool;
import org.springframework.ai.tool.annotation.ToolParam;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.Map;

/**
 * MCP Tool definitions for GitHub Issues operations.
 *
 * TODO: Implement each method by delegating to the GitHubClient.
 * Each @Tool method is automatically exposed as an MCP tool.
 */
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
        // TODO: Use gitHubClient to list issues
        // Return the list of issues
        return List.of();
    }

    @Tool(description = "Get detailed information about a specific issue")
    public Map<String, Object> getIssue(
            @ToolParam(description = "Repository owner") String owner,
            @ToolParam(description = "Repository name") String repo,
            @ToolParam(description = "Issue number") int issueNumber) {
        // TODO: Use gitHubClient to get issue details
        return Map.of();
    }

    @Tool(description = "Create a new issue in a GitHub repository")
    public Map<String, Object> createIssue(
            @ToolParam(description = "Repository owner") String owner,
            @ToolParam(description = "Repository name") String repo,
            @ToolParam(description = "Issue title") String title,
            @ToolParam(description = "Issue body in Markdown") String body,
            @ToolParam(description = "Labels to apply") List<String> labels) {
        // TODO: Use gitHubClient to create an issue
        return Map.of();
    }

    @Tool(description = "Search for issues using GitHub search syntax")
    public Map<String, Object> searchIssues(
            @ToolParam(description = "Search query using GitHub search syntax") String query) {
        // TODO: Use gitHubClient to search issues
        return Map.of();
    }
}
