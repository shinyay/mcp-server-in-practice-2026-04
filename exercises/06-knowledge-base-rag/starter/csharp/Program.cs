using Azure.Identity;
using Azure.Search.Documents;
using Microsoft.Azure.Cosmos;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Hosting;
using Microsoft.Extensions.Logging;

var builder = Host.CreateApplicationBuilder(args);

builder.Logging.AddConsole(options =>
    options.LogToStandardErrorThreshold = LogLevel.Trace);

// Azure credential for all services
var credential = new DefaultAzureCredential();

// Azure AI Search client
var searchEndpoint = Environment.GetEnvironmentVariable("AZURE_SEARCH_ENDPOINT")
    ?? throw new InvalidOperationException("AZURE_SEARCH_ENDPOINT environment variable is required");
var searchIndex = Environment.GetEnvironmentVariable("AZURE_SEARCH_INDEX") ?? "knowledge-base";

builder.Services.AddSingleton(_ =>
    new SearchClient(new Uri(searchEndpoint), searchIndex, credential));

// Cosmos DB client
var cosmosEndpoint = Environment.GetEnvironmentVariable("COSMOS_DB_ENDPOINT")
    ?? throw new InvalidOperationException("COSMOS_DB_ENDPOINT environment variable is required");
var cosmosDatabase = Environment.GetEnvironmentVariable("COSMOS_DB_DATABASE") ?? "knowledge";
var cosmosContainer = Environment.GetEnvironmentVariable("COSMOS_DB_CONTAINER") ?? "documents";

builder.Services.AddSingleton(_ =>
{
    var client = new CosmosClient(cosmosEndpoint, credential);
    return client.GetContainer(cosmosDatabase, cosmosContainer);
});

// MCP server
builder.Services
    .AddMcpServer()
    .WithStdioServerTransport()
    .WithToolsFromAssembly();

await builder.Build().RunAsync();
