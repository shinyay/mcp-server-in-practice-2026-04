package com.example.mcpworkshop.resources;

import com.example.mcpworkshop.tools.GitHubClient;
import org.springframework.ai.tool.annotation.Tool;
import org.springframework.ai.tool.annotation.ToolParam;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;

/**
 * MCP Resource provider for GitHub repository data.
 *
 * Resources are read-only data sources that an MCP client can access.
 * Exposed as @Tool methods that serve as resource-like endpoints,
 * providing repository context information.
 */
@Service
public class GitHubResourceProvider {

    private final GitHubClient gitHubClient;

    public GitHubResourceProvider(GitHubClient gitHubClient) {
        this.gitHubClient = gitHubClient;
    }

    @Tool(description = "Get repository metadata including name, description, language, stars, forks, and open issues count")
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
        sb.append("Has Wiki: ").append(repoData.getOrDefault("has_wiki", false)).append("\n");
        sb.append("Has Pages: ").append(repoData.getOrDefault("has_pages", false)).append("\n");
        sb.append("Has Discussions: ").append(repoData.getOrDefault("has_discussions", false)).append("\n");

        return sb.toString();
    }

    @Tool(description = "Get available labels for a GitHub repository with their names, colors, and descriptions")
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
                    String description = String.valueOf(label.getOrDefault("description", ""));
                    return String.format("- %s (color: #%s)%s",
                            name, color,
                            description.isEmpty() || "null".equals(description) ? "" : " — " + description);
                })
                .collect(Collectors.joining("\n", "Labels for " + owner + "/" + repo + ":\n", ""));
    }
}
