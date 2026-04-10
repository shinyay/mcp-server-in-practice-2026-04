package com.example.mcpworkshop.tools;

import org.springframework.beans.factory.annotation.Value;
import org.springframework.core.ParameterizedTypeReference;
import org.springframework.stereotype.Component;
import org.springframework.web.reactive.function.client.WebClient;

import java.util.List;
import java.util.Map;

/**
 * HTTP client for the GitHub REST API.
 * This class is provided — you do NOT need to modify it.
 */
@Component
public class GitHubClient {

    private final WebClient webClient;

    public GitHubClient(
            @Value("${github.token}") String token,
            @Value("${github.api-url}") String apiUrl) {
        this.webClient = WebClient.builder()
                .baseUrl(apiUrl)
                .defaultHeader("Authorization", "Bearer " + token)
                .defaultHeader("Accept", "application/vnd.github+json")
                .defaultHeader("X-GitHub-Api-Version", "2022-11-28")
                .build();
    }

    /**
     * List issues in a repository.
     *
     * @param owner   repository owner (user or org)
     * @param repo    repository name
     * @param state   issue state filter: open, closed, or all
     * @param perPage maximum number of results to return
     * @return list of issue objects
     */
    public List<Map<String, Object>> listIssues(String owner, String repo, String state, int perPage) {
        return webClient.get()
                .uri("/repos/{owner}/{repo}/issues?state={state}&per_page={perPage}",
                        owner, repo, state, perPage)
                .retrieve()
                .bodyToMono(new ParameterizedTypeReference<List<Map<String, Object>>>() {})
                .block();
    }

    /**
     * Get a single issue by number.
     *
     * @param owner       repository owner
     * @param repo        repository name
     * @param issueNumber the issue number
     * @return issue details
     */
    public Map<String, Object> getIssue(String owner, String repo, int issueNumber) {
        return webClient.get()
                .uri("/repos/{owner}/{repo}/issues/{issueNumber}",
                        owner, repo, issueNumber)
                .retrieve()
                .bodyToMono(new ParameterizedTypeReference<Map<String, Object>>() {})
                .block();
    }

    /**
     * Create a new issue.
     *
     * @param owner  repository owner
     * @param repo   repository name
     * @param title  issue title
     * @param body   issue body (Markdown)
     * @param labels labels to apply
     * @return the created issue
     */
    public Map<String, Object> createIssue(String owner, String repo, String title, String body, List<String> labels) {
        Map<String, Object> requestBody = Map.of(
                "title", title,
                "body", body,
                "labels", labels
        );

        return webClient.post()
                .uri("/repos/{owner}/{repo}/issues", owner, repo)
                .bodyValue(requestBody)
                .retrieve()
                .bodyToMono(new ParameterizedTypeReference<Map<String, Object>>() {})
                .block();
    }

    /**
     * Search issues and pull requests.
     *
     * @param query GitHub search query
     * @return search results containing total_count and items
     */
    public Map<String, Object> searchIssues(String query) {
        return webClient.get()
                .uri("/search/issues?q={query}", query)
                .retrieve()
                .bodyToMono(new ParameterizedTypeReference<Map<String, Object>>() {})
                .block();
    }

    /**
     * Get repository information.
     *
     * @param owner repository owner
     * @param repo  repository name
     * @return repository details
     */
    public Map<String, Object> getRepo(String owner, String repo) {
        return webClient.get()
                .uri("/repos/{owner}/{repo}", owner, repo)
                .retrieve()
                .bodyToMono(new ParameterizedTypeReference<Map<String, Object>>() {})
                .block();
    }

    /**
     * List labels for a repository.
     *
     * @param owner repository owner
     * @param repo  repository name
     * @return list of label objects
     */
    public List<Map<String, Object>> listLabels(String owner, String repo) {
        return webClient.get()
                .uri("/repos/{owner}/{repo}/labels", owner, repo)
                .retrieve()
                .bodyToMono(new ParameterizedTypeReference<List<Map<String, Object>>>() {})
                .block();
    }
}
