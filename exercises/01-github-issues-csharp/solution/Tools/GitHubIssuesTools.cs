using System.ComponentModel;
using System.Text.Json;
using ModelContextProtocol.Server;

[McpServerToolType]
public static class GitHubIssuesTools
{
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        WriteIndented = true
    };

    [McpServerTool(Name = "list_issues"), Description("List issues in a GitHub repository")]
    public static async Task<string> ListIssues(
        GitHubClient github,
        [Description("Repository owner (e.g. \"octocat\")")] string owner,
        [Description("Repository name (e.g. \"Hello-World\")")] string repo,
        [Description("Filter by state: open, closed, or all")] string state = "open",
        [Description("Maximum number of issues to return")] int limit = 10)
    {
        try
        {
            var issues = await github.ListIssuesAsync(owner, repo, state, limit);
            return JsonSerializer.Serialize(issues, JsonOptions);
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = $"Failed to list issues: {ex.Message}" });
        }
    }

    [McpServerTool(Name = "get_issue"), Description("Get details of a single GitHub issue")]
    public static async Task<string> GetIssue(
        GitHubClient github,
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo,
        [Description("Issue number to retrieve")] int issueNumber)
    {
        try
        {
            var issue = await github.GetIssueAsync(owner, repo, issueNumber);
            return JsonSerializer.Serialize(issue, JsonOptions);
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = $"Failed to get issue #{issueNumber}: {ex.Message}" });
        }
    }

    [McpServerTool(Name = "create_issue"), Description("Create a new issue in a GitHub repository")]
    public static async Task<string> CreateIssue(
        GitHubClient github,
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo,
        [Description("Issue title")] string title,
        [Description("Issue body in Markdown format")] string body = "",
        [Description("Labels to apply to the issue")] string[]? labels = null)
    {
        try
        {
            var issue = await github.CreateIssueAsync(owner, repo, title, body, labels);
            return JsonSerializer.Serialize(issue, JsonOptions);
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = $"Failed to create issue: {ex.Message}" });
        }
    }

    [McpServerTool(Name = "search_issues"), Description("Search GitHub issues and pull requests")]
    public static async Task<string> SearchIssues(
        GitHubClient github,
        [Description("Search query using GitHub search syntax")] string query)
    {
        try
        {
            var results = await github.SearchIssuesAsync(query);
            return JsonSerializer.Serialize(results, JsonOptions);
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = $"Failed to search issues: {ex.Message}" });
        }
    }
}
