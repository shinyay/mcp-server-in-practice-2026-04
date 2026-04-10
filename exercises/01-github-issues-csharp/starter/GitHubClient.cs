using System.Net.Http.Headers;
using System.Text;
using System.Text.Json;

public class GitHubClient
{
    private readonly HttpClient _client;
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower,
        WriteIndented = true
    };

    public GitHubClient(string token)
    {
        _client = new HttpClient
        {
            BaseAddress = new Uri("https://api.github.com")
        };
        _client.DefaultRequestHeaders.Authorization =
            new AuthenticationHeaderValue("Bearer", token);
        _client.DefaultRequestHeaders.Accept.Add(
            new MediaTypeWithQualityHeaderValue("application/vnd.github.v3+json"));
        _client.DefaultRequestHeaders.UserAgent.Add(
            new ProductInfoHeaderValue("mcp-workshop", "1.0"));
    }

    public async Task<JsonElement> ListIssuesAsync(string owner, string repo,
        string state = "open", int perPage = 10)
    {
        var response = await _client.GetAsync(
            $"/repos/{owner}/{repo}/issues?state={state}&per_page={perPage}");
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }

    public async Task<JsonElement> GetIssueAsync(string owner, string repo, int issueNumber)
    {
        var response = await _client.GetAsync(
            $"/repos/{owner}/{repo}/issues/{issueNumber}");
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }

    public async Task<JsonElement> CreateIssueAsync(string owner, string repo,
        string title, string body = "", string[]? labels = null)
    {
        var payload = new { title, body, labels = labels ?? Array.Empty<string>() };
        var content = new StringContent(
            JsonSerializer.Serialize(payload), Encoding.UTF8, "application/json");
        var response = await _client.PostAsync(
            $"/repos/{owner}/{repo}/issues", content);
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }

    public async Task<JsonElement> SearchIssuesAsync(string query)
    {
        var response = await _client.GetAsync(
            $"/search/issues?q={Uri.EscapeDataString(query)}");
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }

    public async Task<JsonElement> GetRepoAsync(string owner, string repo)
    {
        var response = await _client.GetAsync($"/repos/{owner}/{repo}");
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }

    public async Task<JsonElement> ListLabelsAsync(string owner, string repo)
    {
        var response = await _client.GetAsync($"/repos/{owner}/{repo}/labels");
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }
}
