using System.ComponentModel;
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
        // TODO: Implement search using Azure AI Search
        // Steps:
        //   1. Create SearchOptions with Size = topK
        //   2. If searchType is "semantic", configure:
        //      - options.QueryType = SearchQueryType.Semantic
        //      - options.SemanticSearch = new SemanticSearchOptions
        //        { SemanticConfigurationName = "default" }
        //   3. If category is provided, set options.Filter = $"category eq '{category}'"
        //   4. Call searchClient.SearchAsync<SearchDocument>(query, options)
        //   5. Iterate results and build a list of { id, title, content, category, score }
        //   6. Return JSON-serialized results

        throw new NotImplementedException("TODO: Implement search_knowledge");
    }

    [McpServerTool(Name = "get_document"),
     Description("Retrieve a specific document from the knowledge base by its ID.")]
    public static async Task<string> GetDocument(
        Container cosmosContainer,
        [Description("Document ID")] string documentId,
        [Description("Partition key (category) of the document")] string category)
    {
        // TODO: Retrieve a document from Cosmos DB
        // Steps:
        //   1. Call cosmosContainer.ReadItemAsync<dynamic>(documentId, new PartitionKey(category))
        //   2. Return the item serialized as JSON
        //   3. Handle CosmosException with StatusCode 404 → return { error: "not found" }

        throw new NotImplementedException("TODO: Implement get_document");
    }

    [McpServerTool(Name = "list_categories"),
     Description("List all available categories in the knowledge base.")]
    public static async Task<string> ListCategories(
        Container cosmosContainer)
    {
        // TODO: Query distinct categories from Cosmos DB
        // Steps:
        //   1. Define query: "SELECT DISTINCT VALUE c.category FROM c"
        //   2. Use cosmosContainer.GetItemQueryIterator<string>(query)
        //   3. Iterate results and collect into a list
        //   4. Return JSON with { categories: [...] }

        throw new NotImplementedException("TODO: Implement list_categories");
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
        // TODO: Add a document to Cosmos DB
        // Steps:
        //   1. Create a document object with:
        //      - id = Guid.NewGuid().ToString()
        //      - title, content, category
        //      - tags = tags?.Split(',').Select(t => t.Trim()).ToArray()
        //      - createdAt = DateTime.UtcNow
        //   2. Call cosmosContainer.CreateItemAsync(document, new PartitionKey(category))
        //   3. Return JSON with { id, message: "Document added successfully" }

        throw new NotImplementedException("TODO: Implement add_document");
    }
}
