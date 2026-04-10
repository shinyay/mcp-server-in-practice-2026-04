using Microsoft.AspNetCore.Authentication.JwtBearer;
using System.Net.Http.Headers;
using System.Text.Json;

var builder = WebApplication.CreateBuilder(args);

// Configure logging
builder.Logging.AddConsole(options =>
    options.LogToStandardErrorThreshold = LogLevel.Trace);

// GitHub client setup
var githubToken = Environment.GetEnvironmentVariable("GITHUB_TOKEN")
    ?? throw new InvalidOperationException("GITHUB_TOKEN environment variable is required");
builder.Services.AddSingleton(new GitHubClient(githubToken));

// TODO: Configure JWT Bearer authentication for Azure Entra ID
// Hints:
//   - Use builder.Services.AddAuthentication(JwtBearerDefaults.AuthenticationScheme)
//   - Set Authority to your Azure Entra ID endpoint:
//       https://login.microsoftonline.com/{TenantId}/v2.0
//   - Set TokenValidationParameters.ValidAudience to your app's Client ID
//   - Read TenantId and ClientId from environment variables
builder.Services.AddAuthentication(JwtBearerDefaults.AuthenticationScheme)
    .AddJwtBearer(options =>
    {
        // TODO: Configure options.Authority
        // TODO: Configure options.TokenValidationParameters
    });

builder.Services.AddAuthorization();

// Register MCP server with HTTP transport
builder.Services
    .AddMcpServer()
    .WithHttpTransport()
    .WithToolsFromAssembly();

var app = builder.Build();

// TODO: Add authentication and authorization middleware
// Hint: app.UseAuthentication(); app.UseAuthorization();

app.MapMcp();

await app.RunAsync();

// ---------- GitHub Client ----------

public class GitHubClient
{
    private readonly HttpClient _http;
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower,
        WriteIndented = true
    };

    public GitHubClient(string token)
    {
        _http = new HttpClient
        {
            BaseAddress = new Uri("https://api.github.com")
        };
        _http.DefaultRequestHeaders.Authorization = new AuthenticationHeaderValue("Bearer", token);
        _http.DefaultRequestHeaders.Accept.Add(new MediaTypeWithQualityHeaderValue("application/vnd.github.v3+json"));
        _http.DefaultRequestHeaders.UserAgent.Add(new ProductInfoHeaderValue("MCP-CSharp-Remote", "1.0"));
    }

    public async Task<JsonElement> ListIssuesAsync(string owner, string repo, string state = "open", int limit = 10)
    {
        var response = await _http.GetAsync($"/repos/{owner}/{repo}/issues?state={state}&per_page={limit}");
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }

    public async Task<JsonElement> GetIssueAsync(string owner, string repo, int issueNumber)
    {
        var response = await _http.GetAsync($"/repos/{owner}/{repo}/issues/{issueNumber}");
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }

    public async Task<JsonElement> SearchIssuesAsync(string query)
    {
        var response = await _http.GetAsync($"/search/issues?q={Uri.EscapeDataString(query)}");
        response.EnsureSuccessStatusCode();
        var json = await response.Content.ReadAsStringAsync();
        return JsonSerializer.Deserialize<JsonElement>(json);
    }
}
