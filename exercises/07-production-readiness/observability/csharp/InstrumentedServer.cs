using System.ComponentModel;
using System.Diagnostics;
using System.Diagnostics.Metrics;
using System.Text.Json;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Hosting;
using Microsoft.Extensions.Logging;
using ModelContextProtocol.Server;
using OpenTelemetry;
using OpenTelemetry.Logs;
using OpenTelemetry.Metrics;
using OpenTelemetry.Resources;
using OpenTelemetry.Trace;

// ──────────────────────────────────────────────
// Telemetry definitions
// ──────────────────────────────────────────────
public static class McpTelemetry
{
    public const string ServiceName = "mcp-github-issues";
    public const string ServiceVersion = "1.0.0";

    // Activity source for distributed tracing
    public static readonly ActivitySource ActivitySource = new(ServiceName, ServiceVersion);

    // Meter for custom metrics
    private static readonly Meter Meter = new(ServiceName, ServiceVersion);

    // Counters
    public static readonly Counter<long> ToolCallsTotal =
        Meter.CreateCounter<long>("mcp.tool.calls.total", "calls", "Total number of MCP tool invocations");

    public static readonly Counter<long> ToolCallErrors =
        Meter.CreateCounter<long>("mcp.tool.calls.errors", "errors", "Total number of failed tool invocations");

    // Histograms
    public static readonly Histogram<double> ToolCallDuration =
        Meter.CreateHistogram<double>("mcp.tool.call.duration", "ms", "Duration of MCP tool calls in milliseconds");

    public static readonly Histogram<long> ToolResponseSize =
        Meter.CreateHistogram<long>("mcp.tool.response.size", "bytes", "Size of tool responses in bytes");

    /// <summary>
    /// Starts a traced tool call, recording metrics on disposal.
    /// </summary>
    public static TracedToolCall StartToolCall(string toolName, IDictionary<string, string>? parameters = null)
    {
        return new TracedToolCall(toolName, parameters);
    }
}

/// <summary>
/// A disposable wrapper that traces an MCP tool call with an Activity and records metrics.
/// </summary>
public sealed class TracedToolCall : IDisposable
{
    private readonly string _toolName;
    private readonly Activity? _activity;
    private readonly long _startTimestamp;
    private bool _faulted;

    public TracedToolCall(string toolName, IDictionary<string, string>? parameters = null)
    {
        _toolName = toolName;
        _startTimestamp = Stopwatch.GetTimestamp();

        _activity = McpTelemetry.ActivitySource.StartActivity(
            $"tool.{toolName}",
            ActivityKind.Server);

        _activity?.SetTag("mcp.tool.name", toolName);

        if (parameters is not null)
        {
            foreach (var (key, value) in parameters)
            {
                _activity?.SetTag($"mcp.tool.param.{key}", value);
            }
        }

        McpTelemetry.ToolCallsTotal.Add(1, new KeyValuePair<string, object?>("tool", toolName));
    }

    public void SetError(Exception ex)
    {
        _faulted = true;
        _activity?.SetStatus(ActivityStatusCode.Error, ex.Message);
        _activity?.RecordException(ex);
        McpTelemetry.ToolCallErrors.Add(1, new KeyValuePair<string, object?>("tool", _toolName));
    }

    public void RecordResponseSize(long bytes)
    {
        McpTelemetry.ToolResponseSize.Record(bytes, new KeyValuePair<string, object?>("tool", _toolName));
    }

    public void Dispose()
    {
        var elapsed = Stopwatch.GetElapsedTime(_startTimestamp).TotalMilliseconds;
        McpTelemetry.ToolCallDuration.Record(elapsed, new KeyValuePair<string, object?>("tool", _toolName));

        if (!_faulted)
        {
            _activity?.SetStatus(ActivityStatusCode.Ok);
        }

        _activity?.Dispose();
    }
}

// ──────────────────────────────────────────────
// Instrumented MCP Tools
// ──────────────────────────────────────────────
[McpServerToolType]
public static class InstrumentedGitHubTools
{
    private static readonly JsonSerializerOptions JsonOptions = new() { WriteIndented = true };

    [McpServerTool(Name = "list_issues"), Description("List issues in a GitHub repository")]
    public static async Task<string> ListIssues(
        GitHubClient github,
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo,
        [Description("Issue state: open, closed, all")] string state = "open",
        [Description("Maximum results")] int limit = 10)
    {
        using var trace = McpTelemetry.StartToolCall("list_issues", new Dictionary<string, string>
        {
            ["owner"] = owner,
            ["repo"] = repo,
            ["state"] = state,
            ["limit"] = limit.ToString()
        });

        try
        {
            var result = await github.ListIssuesAsync(owner, repo, state, limit);
            var json = JsonSerializer.Serialize(result, JsonOptions);
            trace.RecordResponseSize(json.Length);
            return json;
        }
        catch (Exception ex)
        {
            trace.SetError(ex);
            return JsonSerializer.Serialize(new { error = ex.Message }, JsonOptions);
        }
    }

    [McpServerTool(Name = "get_issue"), Description("Get details of a specific GitHub issue")]
    public static async Task<string> GetIssue(
        GitHubClient github,
        [Description("Repository owner")] string owner,
        [Description("Repository name")] string repo,
        [Description("Issue number")] int issueNumber)
    {
        using var trace = McpTelemetry.StartToolCall("get_issue", new Dictionary<string, string>
        {
            ["owner"] = owner,
            ["repo"] = repo,
            ["issue_number"] = issueNumber.ToString()
        });

        try
        {
            var result = await github.GetIssueAsync(owner, repo, issueNumber);
            var json = JsonSerializer.Serialize(result, JsonOptions);
            trace.RecordResponseSize(json.Length);
            return json;
        }
        catch (Exception ex)
        {
            trace.SetError(ex);
            return JsonSerializer.Serialize(new { error = ex.Message }, JsonOptions);
        }
    }

    [McpServerTool(Name = "search_issues"), Description("Search for GitHub issues")]
    public static async Task<string> SearchIssues(
        GitHubClient github,
        [Description("Search query")] string query)
    {
        using var trace = McpTelemetry.StartToolCall("search_issues", new Dictionary<string, string>
        {
            ["query"] = query
        });

        try
        {
            var result = await github.SearchIssuesAsync(query);
            var json = JsonSerializer.Serialize(result, JsonOptions);
            trace.RecordResponseSize(json.Length);
            return json;
        }
        catch (Exception ex)
        {
            trace.SetError(ex);
            return JsonSerializer.Serialize(new { error = ex.Message }, JsonOptions);
        }
    }
}

// ──────────────────────────────────────────────
// GitHub Client (reused from other exercises)
// ──────────────────────────────────────────────
public class GitHubClient
{
    private readonly HttpClient _http;

    public GitHubClient(string token)
    {
        _http = new HttpClient { BaseAddress = new Uri("https://api.github.com") };
        _http.DefaultRequestHeaders.Authorization =
            new System.Net.Http.Headers.AuthenticationHeaderValue("Bearer", token);
        _http.DefaultRequestHeaders.Accept.Add(
            new System.Net.Http.Headers.MediaTypeWithQualityHeaderValue("application/vnd.github.v3+json"));
        _http.DefaultRequestHeaders.UserAgent.Add(
            new System.Net.Http.Headers.ProductInfoHeaderValue("MCP-CSharp-OTel", "1.0"));
    }

    public async Task<JsonElement> ListIssuesAsync(string owner, string repo, string state, int limit)
    {
        var response = await _http.GetAsync($"/repos/{owner}/{repo}/issues?state={state}&per_page={limit}");
        response.EnsureSuccessStatusCode();
        return JsonSerializer.Deserialize<JsonElement>(await response.Content.ReadAsStringAsync());
    }

    public async Task<JsonElement> GetIssueAsync(string owner, string repo, int issueNumber)
    {
        var response = await _http.GetAsync($"/repos/{owner}/{repo}/issues/{issueNumber}");
        response.EnsureSuccessStatusCode();
        return JsonSerializer.Deserialize<JsonElement>(await response.Content.ReadAsStringAsync());
    }

    public async Task<JsonElement> SearchIssuesAsync(string query)
    {
        var response = await _http.GetAsync($"/search/issues?q={Uri.EscapeDataString(query)}");
        response.EnsureSuccessStatusCode();
        return JsonSerializer.Deserialize<JsonElement>(await response.Content.ReadAsStringAsync());
    }
}

// ──────────────────────────────────────────────
// Application bootstrap with OpenTelemetry
// ──────────────────────────────────────────────
public static class InstrumentedServerProgram
{
    public static async Task Main(string[] args)
    {
        var builder = Host.CreateApplicationBuilder(args);

        // GitHub client
        var githubToken = Environment.GetEnvironmentVariable("GITHUB_TOKEN")
            ?? throw new InvalidOperationException("GITHUB_TOKEN environment variable is required");
        builder.Services.AddSingleton(new GitHubClient(githubToken));

        // OpenTelemetry resource
        var otelResource = ResourceBuilder.CreateDefault()
            .AddService(McpTelemetry.ServiceName, serviceVersion: McpTelemetry.ServiceVersion);

        var otlpEndpoint = Environment.GetEnvironmentVariable("OTEL_EXPORTER_OTLP_ENDPOINT");
        var appInsightsConnectionString = Environment.GetEnvironmentVariable("APPLICATIONINSIGHTS_CONNECTION_STRING");

        // Tracing
        builder.Services.AddOpenTelemetry()
            .ConfigureResource(r => r.AddService(McpTelemetry.ServiceName, serviceVersion: McpTelemetry.ServiceVersion))
            .WithTracing(tracing =>
            {
                tracing.AddSource(McpTelemetry.ServiceName);
                tracing.AddHttpClientInstrumentation();

                if (!string.IsNullOrEmpty(otlpEndpoint))
                    tracing.AddOtlpExporter();

                if (!string.IsNullOrEmpty(appInsightsConnectionString))
                    tracing.AddAzureMonitorTraceExporter(o => o.ConnectionString = appInsightsConnectionString);
            })
            .WithMetrics(metrics =>
            {
                metrics.AddMeter(McpTelemetry.ServiceName);
                metrics.AddHttpClientInstrumentation();

                if (!string.IsNullOrEmpty(otlpEndpoint))
                    metrics.AddOtlpExporter();

                if (!string.IsNullOrEmpty(appInsightsConnectionString))
                    metrics.AddAzureMonitorMetricExporter(o => o.ConnectionString = appInsightsConnectionString);
            });

        // Logging with OpenTelemetry
        builder.Logging.AddConsole(options =>
            options.LogToStandardErrorThreshold = LogLevel.Trace);
        builder.Logging.AddOpenTelemetry(logging =>
        {
            logging.SetResourceBuilder(otelResource);
            logging.IncludeFormattedMessage = true;
            logging.IncludeScopes = true;

            if (!string.IsNullOrEmpty(otlpEndpoint))
                logging.AddOtlpExporter();
        });

        // MCP server with stdio transport
        builder.Services
            .AddMcpServer()
            .WithStdioServerTransport()
            .WithToolsFromAssembly();

        await builder.Build().RunAsync();
    }
}
