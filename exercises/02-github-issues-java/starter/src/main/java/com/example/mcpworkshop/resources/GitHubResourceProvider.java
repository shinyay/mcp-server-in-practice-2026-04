package com.example.mcpworkshop.resources;

import com.example.mcpworkshop.tools.GitHubClient;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.Map;

/**
 * MCP Resource provider for GitHub repository data.
 *
 * TODO: Expose repository information and labels as MCP resources.
 *
 * Resources are read-only data sources that an MCP client can access.
 * Unlike tools (which perform actions), resources provide context.
 *
 * Suggested resources to implement:
 *   - repo://{owner}/{repo}/info   → repository metadata
 *   - repo://{owner}/{repo}/labels → available labels
 */
@Service
public class GitHubResourceProvider {

    private final GitHubClient gitHubClient;

    public GitHubResourceProvider(GitHubClient gitHubClient) {
        this.gitHubClient = gitHubClient;
    }

    /**
     * TODO: Provide repository information as an MCP resource.
     *
     * Return key repository metadata such as:
     * - full_name, description, language, stars, forks, open_issues_count
     *
     * @param owner repository owner
     * @param repo  repository name
     * @return repository metadata map
     */
    public Map<String, Object> getRepoInfo(String owner, String repo) {
        // TODO: Use gitHubClient.getRepo() to fetch and return repo info
        return Map.of();
    }

    /**
     * TODO: Provide repository labels as an MCP resource.
     *
     * @param owner repository owner
     * @param repo  repository name
     * @return list of label objects
     */
    public List<Map<String, Object>> getLabels(String owner, String repo) {
        // TODO: Use gitHubClient.listLabels() to fetch and return labels
        return List.of();
    }
}
