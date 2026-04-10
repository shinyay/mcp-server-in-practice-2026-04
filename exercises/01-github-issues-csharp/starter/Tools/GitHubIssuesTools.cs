using System.ComponentModel;
using System.Text.Json;
using ModelContextProtocol.Server;

[McpServerToolType]
public static class GitHubIssuesTools
{
    // Note: The GitHubClient is injected via DI. Use the parameter directly.

    // TODO: Implement list_issues tool
    // [McpServerTool(Name = "list_issues"), Description("List issues in a GitHub repository")]
    // public static async Task<string> ListIssues(
    //     GitHubClient github,
    //     [Description("Repository owner")] string owner,
    //     [Description("Repository name")] string repo,
    //     [Description("Filter: open, closed, or all")] string state = "open",
    //     [Description("Max issues to return")] int limit = 10)
    // {
    //     // Call github.ListIssuesAsync(owner, repo, state, limit)
    //     // Return the JSON string
    // }

    // TODO: Implement get_issue tool
    // Similar pattern with issueNumber parameter

    // TODO: Implement create_issue tool
    // Parameters: owner, repo, title, body, labels (string array)

    // TODO: Implement search_issues tool
    // Parameter: query string
}
