// Knowledge Base MCP Server (Go).
//
// Provides semantic search and document retrieval powered by
// Azure AI Search and Azure Cosmos DB.
//
// Starter — handler functions contain TODOs for you to implement.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---------------------------------------------------------------------------
// Azure Configuration
// ---------------------------------------------------------------------------

var (
	azureSearchEndpoint = envOr("AZURE_SEARCH_ENDPOINT", "")
	azureSearchIndex    = envOr("AZURE_SEARCH_INDEX", "knowledge-index")
	cosmosDBEndpoint    = envOr("COSMOS_DB_ENDPOINT", "")
	cosmosDBDatabase    = envOr("COSMOS_DB_DATABASE", "knowledge-db")
	cosmosDBContainer   = envOr("COSMOS_DB_CONTAINER", "documents")
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// ---------------------------------------------------------------------------
// Tool Input Structs
// ---------------------------------------------------------------------------

type SearchKnowledgeInput struct {
	Query      string `json:"query" jsonschema:"description=Natural language search query"`
	TopK       int    `json:"top_k" jsonschema:"description=Number of results to return,default=5"`
	Category   string `json:"category" jsonschema:"description=Optional category filter (e.g. protocol or deployment)"`
	SearchType string `json:"search_type" jsonschema:"description=Search mode: semantic keyword or hybrid,default=semantic"`
}

type GetDocumentInput struct {
	DocumentID string `json:"document_id" jsonschema:"description=The unique document identifier"`
}

type AddDocumentInput struct {
	Title    string   `json:"title" jsonschema:"description=Document title"`
	Content  string   `json:"content" jsonschema:"description=Document content (Markdown supported)"`
	Category string   `json:"category" jsonschema:"description=Category for the document"`
	Tags     []string `json:"tags" jsonschema:"description=Optional tags for additional classification"`
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func jsonResult(v interface{}) (*mcp.CallToolResult, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
	}, nil
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}
}

func parseCategoryURI(uri string) string {
	trimmed := strings.TrimPrefix(uri, "knowledge://documents/")
	return strings.TrimRight(trimmed, "/")
}

// ---------------------------------------------------------------------------
// Tool Handlers
// ---------------------------------------------------------------------------

func SearchKnowledge(_ context.Context, _ *mcp.CallToolRequest, input SearchKnowledgeInput) (*mcp.CallToolResult, any, error) {
	topK := input.TopK
	if topK <= 0 {
		topK = 5
	}

	// TODO: Implement search using Azure AI Search
	// 1. Create a SearchClient using azidentity.NewDefaultAzureCredential()
	//    and azureSearchEndpoint / azureSearchIndex
	// 2. Build search options based on input.SearchType:
	//    - "semantic": set QueryType to "semantic" and SemanticConfigurationName
	//    - "keyword": plain keyword search (no extra options)
	//    - "hybrid": combine both approaches
	// 3. Apply category filter if input.Category != ""
	//    filter := fmt.Sprintf("category eq '%s'", input.Category)
	// 4. Execute the search with the query and options
	// 5. Iterate over results, build a slice of maps with:
	//    id, title, snippet (first 200 chars of content), score, category
	// 6. Return the results using jsonResult()

	return textResult("SearchKnowledge not implemented"), nil, nil
}

func GetDocument(_ context.Context, _ *mcp.CallToolRequest, input GetDocumentInput) (*mcp.CallToolResult, any, error) {
	// TODO: Implement document retrieval from Cosmos DB
	// 1. Create a CosmosClient using azidentity.NewDefaultAzureCredential()
	//    and cosmosDBEndpoint
	// 2. Get the database client (cosmosDBDatabase) and container client
	//    (cosmosDBContainer)
	// 3. Read the item by input.DocumentID
	//    - Use a cross-partition query:
	//      "SELECT * FROM c WHERE c.id = @id"
	// 4. If no items found, return an error message
	// 5. Return the full document using jsonResult()

	return textResult("GetDocument not implemented"), nil, nil
}

func ListCategories(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	// TODO: Implement category listing from Cosmos DB
	// 1. Create a CosmosClient (same as GetDocument)
	// 2. Query for distinct categories with counts:
	//    "SELECT c.category, COUNT(1) AS count FROM c GROUP BY c.category"
	// 3. Build a slice of maps with: name, count
	// 4. Return using jsonResult()

	return textResult("ListCategories not implemented"), nil, nil
}

func AddDocument(_ context.Context, _ *mcp.CallToolRequest, input AddDocumentInput) (*mcp.CallToolResult, any, error) {
	tags := input.Tags
	if tags == nil {
		tags = []string{}
	}

	// TODO: Implement document creation
	// 1. Generate a unique document ID (e.g., uuid.New().String())
	// 2. Build the document map with: id, title, content, category, tags,
	//    created_at (time.Now().UTC().Format(time.RFC3339))
	// 3. Upsert the document into Cosmos DB
	// 4. Index the document in Azure AI Search
	//    - Use the search client's IndexDocuments/UploadDocuments method
	// 5. Return the created document using jsonResult()

	return textResult("AddDocument not implemented"), nil, nil
}

// ---------------------------------------------------------------------------
// Health Check
// ---------------------------------------------------------------------------

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, `{"status":"healthy","version":"1.0.0"}`)
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	server := mcp.NewServer(
		&mcp.Implementation{Name: "knowledge-base", Version: "1.0.0"},
		nil,
	)

	// --- Tools ---
	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_knowledge",
		Description: "Search the knowledge base using semantic or keyword search",
	}, SearchKnowledge)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_document",
		Description: "Retrieve the full content of a knowledge base document",
	}, GetDocument)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_categories",
		Description: "List all available categories in the knowledge base with document counts",
	}, ListCategories)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "add_document",
		Description: "Add a new document to the knowledge base",
	}, AddDocument)

	// --- Resources ---
	server.AddResourceTemplate(
		&mcp.ResourceTemplate{
			URITemplate: "knowledge://documents/{category}",
			Name:        "documents-by-category",
			Description: "List all documents in a specific category",
		},
		func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			category := parseCategoryURI(req.Params.URI)
			if category == "" {
				return nil, fmt.Errorf("invalid URI: %s", req.Params.URI)
			}

			// TODO: Query Cosmos DB for documents in the given category
			// 1. Query: "SELECT c.id, c.title, c.tags FROM c WHERE c.category = @cat"
			// 2. Format as Markdown list with: title, ID, tags
			text := fmt.Sprintf("# Documents in '%s'\n\n(Not yet implemented)", category)
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: text}},
			}, nil
		},
	)

	server.AddResource(
		&mcp.Resource{
			URI:         "knowledge://stats",
			Name:        "knowledge-stats",
			Description: "Statistics about the knowledge base",
		},
		func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			// TODO: Query Cosmos DB for aggregate statistics
			// 1. Total document count
			// 2. Categories with counts
			// 3. Format as Markdown
			text := "# Knowledge Base Statistics\n\n(Not yet implemented)"
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: text}},
			}, nil
		},
	)

	// --- Prompts ---
	server.AddPrompt(
		&mcp.Prompt{
			Name:        "knowledge_qa",
			Description: "Prompt template for Q&A with the knowledge base",
			Arguments: []*mcp.PromptArgument{
				{Name: "topic", Description: "The topic or area to focus questions on", Required: true},
			},
		},
		func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			topic := req.Params.Arguments["topic"]

			// TODO: Return a comprehensive prompt template that instructs the LLM to:
			// 1. Use search_knowledge to find relevant documents
			// 2. Use get_document for detailed content when needed
			// 3. Synthesize answers with citations (document IDs)
			// 4. Note any gaps in available knowledge
			text := fmt.Sprintf(
				"You are a knowledgeable assistant with access to an internal knowledge base.\n"+
					"Your goal is to answer questions about **%s** using the available tools.\n\n"+
					"(TODO: Expand this prompt with detailed workflow instructions.)\n",
				topic,
			)
			return &mcp.GetPromptResult{
				Description: fmt.Sprintf("Knowledge Q&A about %s", topic),
				Messages: []*mcp.PromptMessage{
					{Role: "user", Content: &mcp.TextContent{Text: text}},
				},
			}, nil
		},
	)

	// --- HTTP Server ---
	mcpHandler := mcp.NewStreamableHTTPHandler(server, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.Handle("/mcp", mcpHandler)
	mux.Handle("/mcp/", mcpHandler)

	addr := ":8000"
	log.Printf("Starting Knowledge Base MCP server on %s (Streamable HTTP)", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
