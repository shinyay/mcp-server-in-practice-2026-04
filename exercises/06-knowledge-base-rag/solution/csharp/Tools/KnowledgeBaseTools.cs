using System.ComponentModel;
using System.Net;
using System.Text.Json;
using Azure.Search.Documents;
using Azure.Search.Documents.Models;
using Microsoft.Azure.Cosmos;
using ModelContextProtocol.Server;

[McpServerToolType]
public static class KnowledgeBaseTools
{
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.CamelCase,
        WriteIndented = true
    };

    [McpServerTool(Name = "search_knowledge"),
     Description("Search the knowledge base using semantic or keyword search. Returns relevant documents with relevance scores.")]
    public static async Task<string> SearchKnowledge(
        SearchClient searchClient,
        Container cosmosContainer,
        [Description("Search query text")] string query,
        [Description("Number of results to return")] int topK = 5,
        [Description("Filter by document category")] string? category = null,
        [Description("Search type: 'semantic' or 'keyword'")] string searchType = "semantic")
    {
        try
        {
            var options = new SearchOptions
            {
                Size = topK,
                IncludeTotalCount = true
            };

            if (searchType == "semantic")
            {
                options.QueryType = SearchQueryType.Semantic;
                options.SemanticSearch = new SemanticSearchOptions
                {
                    SemanticConfigurationName = "default"
                };
            }

            if (!string.IsNullOrEmpty(category))
            {
                options.Filter = $"category eq '{category}'";
            }

            var searchResults = await searchClient.SearchAsync<SearchDocument>(query, options);

            var results = new List<object>();
            await foreach (var result in searchResults.Value.GetResultsAsync())
            {
                results.Add(new
                {
                    id = result.Document.TryGetValue("id", out var id) ? id : null,
                    title = result.Document.TryGetValue("title", out var title) ? title : null,
                    content = result.Document.TryGetValue("content", out var content) ? content : null,
                    category = result.Document.TryGetValue("category", out var cat) ? cat : null,
                    score = result.Score
                });
            }

            return JsonSerializer.Serialize(new
            {
                query,
                totalCount = searchResults.Value.TotalCount,
                results
            }, JsonOptions);
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = ex.Message }, JsonOptions);
        }
    }

    [McpServerTool(Name = "get_document"),
     Description("Retrieve a specific document from the knowledge base by its ID.")]
    public static async Task<string> GetDocument(
        Container cosmosContainer,
        [Description("Document ID")] string documentId,
        [Description("Partition key (category) of the document")] string category)
    {
        try
        {
            var response = await cosmosContainer.ReadItemAsync<JsonElement>(
                documentId,
                new PartitionKey(category));

            return JsonSerializer.Serialize(response.Resource, JsonOptions);
        }
        catch (CosmosException ex) when (ex.StatusCode == HttpStatusCode.NotFound)
        {
            return JsonSerializer.Serialize(new
            {
                error = "Document not found",
                documentId,
                category
            }, JsonOptions);
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = ex.Message }, JsonOptions);
        }
    }

    [McpServerTool(Name = "list_categories"),
     Description("List all available categories in the knowledge base.")]
    public static async Task<string> ListCategories(
        Container cosmosContainer)
    {
        try
        {
            var query = new QueryDefinition("SELECT DISTINCT VALUE c.category FROM c");
            var iterator = cosmosContainer.GetItemQueryIterator<string>(query);

            var categories = new List<string>();
            while (iterator.HasMoreResults)
            {
                var batch = await iterator.ReadNextAsync();
                categories.AddRange(batch);
            }

            return JsonSerializer.Serialize(new { categories }, JsonOptions);
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = ex.Message }, JsonOptions);
        }
    }

    [McpServerTool(Name = "add_document"),
     Description("Add a new document to the knowledge base.")]
    public static async Task<string> AddDocument(
        Container cosmosContainer,
        [Description("Document title")] string title,
        [Description("Document content")] string content,
        [Description("Document category")] string category,
        [Description("Comma-separated tags")] string? tags = null)
    {
        try
        {
            var document = new
            {
                id = Guid.NewGuid().ToString(),
                title,
                content,
                category,
                tags = tags?.Split(',', StringSplitOptions.TrimEntries | StringSplitOptions.RemoveEmptyEntries)
                    ?? Array.Empty<string>(),
                createdAt = DateTime.UtcNow
            };

            var response = await cosmosContainer.CreateItemAsync(
                document,
                new PartitionKey(category));

            return JsonSerializer.Serialize(new
            {
                document.id,
                message = "Document added successfully",
                requestCharge = response.RequestCharge
            }, JsonOptions);
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = ex.Message }, JsonOptions);
        }
    }
}
