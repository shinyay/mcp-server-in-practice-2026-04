// Knowledge Base MCP Server (Go).
//
// Solution — all TODO items are implemented.
//
// Provides semantic search and document retrieval powered by
// Azure AI Search and Azure Cosmos DB.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/data/azcosmos"
	"github.com/google/uuid"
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

var credential azcore.TokenCredential

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func initCredential() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Printf("Warning: Azure credential init failed: %v", err)
		return
	}
	credential = cred
}

// ---------------------------------------------------------------------------
// Azure Client Helpers
// ---------------------------------------------------------------------------

func getCosmosContainer() (*azcosmos.ContainerClient, error) {
	client, err := azcosmos.NewClient(cosmosDBEndpoint, credential, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create Cosmos client: %w", err)
	}
	db, err := client.NewDatabase(cosmosDBDatabase)
	if err != nil {
		return nil, fmt.Errorf("failed to get database: %w", err)
	}
	container, err := db.NewContainer(cosmosDBContainer)
	if err != nil {
		return nil, fmt.Errorf("failed to get container: %w", err)
	}
	return container, nil
}

// searchAzureAISearch performs a search query against Azure AI Search.
// It uses the REST API directly since the Go SDK for Azure AI Search
// is still in preview.
func searchAzureAISearch(ctx context.Context, query, searchType, category string, topK int) ([]map[string]interface{}, error) {
	searchBody := map[string]interface{}{
		"search": query,
		"top":    topK,
	}

	if category != "" {
		searchBody["filter"] = fmt.Sprintf("category eq '%s'", category)
	}

	if searchType == "semantic" || searchType == "hybrid" {
		searchBody["queryType"] = "semantic"
		searchBody["semanticConfiguration"] = "default"
	}

	bodyBytes, err := json.Marshal(searchBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search body: %w", err)
	}

	url := fmt.Sprintf("%s/indexes/%s/docs/search?api-version=2024-07-01",
		azureSearchEndpoint, azureSearchIndex)

	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Use bearer token auth from DefaultAzureCredential
	token, err := credential.GetToken(ctx, azcore.AccessTokenRequestOptions{
		Scopes: []string{"https://search.azure.com/.default"},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get auth token: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token.Token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search returned status %d", resp.StatusCode)
	}

	var searchResult struct {
		Value []map[string]interface{} `json:"value"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&searchResult); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	return searchResult.Value, nil
}

// indexDocumentInSearch indexes a document in Azure AI Search via REST API.
func indexDocumentInSearch(ctx context.Context, doc map[string]interface{}) error {
	body := map[string]interface{}{
		"value": []map[string]interface{}{
			{
				"@search.action": "upload",
				"id":             doc["id"],
				"title":          doc["title"],
				"content":        doc["content"],
				"category":       doc["category"],
				"tags":           doc["tags"],
			},
		},
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal index body: %w", err)
	}

	url := fmt.Sprintf("%s/indexes/%s/docs/index?api-version=2024-07-01",
		azureSearchEndpoint, azureSearchIndex)

	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return fmt.Errorf("failed to create index request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	token, err := credential.GetToken(ctx, azcore.AccessTokenRequestOptions{
		Scopes: []string{"https://search.azure.com/.default"},
	})
	if err != nil {
		return fmt.Errorf("failed to get auth token: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token.Token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("index request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("index returned status %d", resp.StatusCode)
	}
	return nil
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

func SearchKnowledge(ctx context.Context, _ *mcp.CallToolRequest, input SearchKnowledgeInput) (*mcp.CallToolResult, any, error) {
	topK := input.TopK
	if topK <= 0 {
		topK = 5
	}
	searchType := input.SearchType
	if searchType == "" {
		searchType = "semantic"
	}

	results, err := searchAzureAISearch(ctx, input.Query, searchType, input.Category, topK)
	if err != nil {
		return textResult(fmt.Sprintf("Search failed: %v", err)), nil, nil
	}

	documents := make([]map[string]interface{}, 0, len(results))
	for _, result := range results {
		content, _ := result["content"].(string)
		snippet := content
		if len(snippet) > 200 {
			snippet = snippet[:200]
		}
		documents = append(documents, map[string]interface{}{
			"id":       result["id"],
			"title":    result["title"],
			"snippet":  snippet,
			"score":    result["@search.score"],
			"category": result["category"],
		})
	}

	r, err := jsonResult(documents)
	return r, nil, err
}

func GetDocument(ctx context.Context, _ *mcp.CallToolRequest, input GetDocumentInput) (*mcp.CallToolResult, any, error) {
	container, err := getCosmosContainer()
	if err != nil {
		return textResult(fmt.Sprintf("Failed to connect to Cosmos DB: %v", err)), nil, nil
	}

	pk := azcosmos.NewPartitionKeyString(input.DocumentID)
	itemResp, err := container.ReadItem(ctx, pk, input.DocumentID, nil)
	if err != nil {
		return textResult(fmt.Sprintf("Document '%s' not found: %v", input.DocumentID, err)), nil, nil
	}

	var doc map[string]interface{}
	if err := json.Unmarshal(itemResp.Value, &doc); err != nil {
		return textResult(fmt.Sprintf("Failed to parse document: %v", err)), nil, nil
	}

	r, err := jsonResult(doc)
	return r, nil, err
}

func ListCategories(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	container, err := getCosmosContainer()
	if err != nil {
		return textResult(fmt.Sprintf("Failed to connect to Cosmos DB: %v", err)), nil, nil
	}

	query := "SELECT c.category, COUNT(1) AS count FROM c GROUP BY c.category"
	queryOpts := &azcosmos.QueryOptions{
		QueryParameters: []azcosmos.QueryParameter{},
	}

	pager := container.NewQueryItemsPager(query, azcosmos.NewPartitionKeyBool(true), queryOpts)
	categories := make([]map[string]interface{}, 0)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return textResult(fmt.Sprintf("Query failed: %v", err)), nil, nil
		}
		for _, item := range page.Items {
			var row map[string]interface{}
			if err := json.Unmarshal(item, &row); err != nil {
				continue
			}
			categories = append(categories, map[string]interface{}{
				"name":  row["category"],
				"count": row["count"],
			})
		}
	}

	r, err := jsonResult(categories)
	return r, nil, err
}

func AddDocument(ctx context.Context, _ *mcp.CallToolRequest, input AddDocumentInput) (*mcp.CallToolResult, any, error) {
	tags := input.Tags
	if tags == nil {
		tags = []string{}
	}

	doc := map[string]interface{}{
		"id":         uuid.New().String(),
		"title":      input.Title,
		"content":    input.Content,
		"category":   input.Category,
		"tags":       tags,
		"created_at": time.Now().UTC().Format(time.RFC3339),
	}

	// Upsert to Cosmos DB
	container, err := getCosmosContainer()
	if err != nil {
		return textResult(fmt.Sprintf("Failed to connect to Cosmos DB: %v", err)), nil, nil
	}

	docBytes, err := json.Marshal(doc)
	if err != nil {
		return textResult(fmt.Sprintf("Failed to marshal document: %v", err)), nil, nil
	}

	pk := azcosmos.NewPartitionKeyString(doc["id"].(string))
	_, err = container.UpsertItem(ctx, pk, docBytes, nil)
	if err != nil {
		return textResult(fmt.Sprintf("Failed to upsert document: %v", err)), nil, nil
	}

	// Index in Azure AI Search
	if err := indexDocumentInSearch(ctx, doc); err != nil {
		log.Printf("Warning: search indexing failed: %v", err)
	}

	r, err := jsonResult(doc)
	return r, nil, err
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
	initCredential()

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
		func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			category := parseCategoryURI(req.Params.URI)
			if category == "" {
				return nil, fmt.Errorf("invalid URI: %s", req.Params.URI)
			}

			container, err := getCosmosContainer()
			if err != nil {
				return nil, fmt.Errorf("failed to connect to Cosmos DB: %w", err)
			}

			query := "SELECT c.id, c.title, c.tags FROM c WHERE c.category = @cat"
			queryOpts := &azcosmos.QueryOptions{
				QueryParameters: []azcosmos.QueryParameter{
					{Name: "@cat", Value: category},
				},
			}

			pager := container.NewQueryItemsPager(query, azcosmos.NewPartitionKeyBool(true), queryOpts)
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("# Documents in '%s'\n\n", category))

			found := false
			for pager.More() {
				page, err := pager.NextPage(ctx)
				if err != nil {
					return nil, fmt.Errorf("query failed: %w", err)
				}
				for _, item := range page.Items {
					var doc map[string]interface{}
					if err := json.Unmarshal(item, &doc); err != nil {
						continue
					}
					found = true
					tags := ""
					if t, ok := doc["tags"].([]interface{}); ok {
						tagStrs := make([]string, len(t))
						for i, v := range t {
							tagStrs[i] = fmt.Sprintf("%v", v)
						}
						tags = strings.Join(tagStrs, ", ")
					}
					sb.WriteString(fmt.Sprintf("- **%v** (ID: %v) — Tags: %s\n", doc["title"], doc["id"], tags))
				}
			}

			if !found {
				sb.Reset()
				sb.WriteString(fmt.Sprintf("No documents found in category '%s'.", category))
			}

			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: sb.String()}},
			}, nil
		},
	)

	server.AddResource(
		&mcp.Resource{
			URI:         "knowledge://stats",
			Name:        "knowledge-stats",
			Description: "Statistics about the knowledge base",
		},
		func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			container, err := getCosmosContainer()
			if err != nil {
				return nil, fmt.Errorf("failed to connect to Cosmos DB: %w", err)
			}

			// Total count
			countQuery := "SELECT VALUE COUNT(1) FROM c"
			countPager := container.NewQueryItemsPager(countQuery, azcosmos.NewPartitionKeyBool(true), nil)
			totalCount := 0
			for countPager.More() {
				page, err := countPager.NextPage(ctx)
				if err != nil {
					break
				}
				for _, item := range page.Items {
					var count int
					if err := json.Unmarshal(item, &count); err == nil {
						totalCount = count
					}
				}
			}

			// Categories with counts
			catQuery := "SELECT c.category, COUNT(1) AS count FROM c GROUP BY c.category"
			catPager := container.NewQueryItemsPager(catQuery, azcosmos.NewPartitionKeyBool(true), nil)

			var sb strings.Builder
			sb.WriteString("# Knowledge Base Statistics\n\n")
			sb.WriteString(fmt.Sprintf("**Total Documents:** %d\n\n", totalCount))
			sb.WriteString("## Categories\n\n")
			sb.WriteString("| Category | Documents |\n")
			sb.WriteString("|----------|----------|\n")

			for catPager.More() {
				page, err := catPager.NextPage(ctx)
				if err != nil {
					break
				}
				for _, item := range page.Items {
					var row map[string]interface{}
					if err := json.Unmarshal(item, &row); err == nil {
						sb.WriteString(fmt.Sprintf("| %v | %.0f |\n", row["category"], row["count"]))
					}
				}
			}

			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: sb.String()}},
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
			text := fmt.Sprintf(
				"You are a knowledgeable assistant with access to an internal knowledge base.\n"+
					"Your goal is to answer questions about **%s** using the available tools.\n\n"+
					"Follow this workflow:\n\n"+
					"1. **Search** — Call `search_knowledge` with a relevant query about \"%s\" to find\n"+
					"   matching documents. Try semantic search first for best results.\n"+
					"2. **Deep dive** — For the most relevant results, call `get_document` with the\n"+
					"   document ID to retrieve the full content.\n"+
					"3. **Synthesize** — Combine information from multiple documents into a clear,\n"+
					"   comprehensive answer. Always cite your sources using the document ID in\n"+
					"   brackets, e.g. [doc_id].\n"+
					"4. **Identify gaps** — If the knowledge base does not contain sufficient\n"+
					"   information, clearly state what is missing.\n"+
					"5. **Follow-up** — Suggest 2–3 follow-up questions the user might want to\n"+
					"   explore next.\n\n"+
					"Guidelines:\n"+
					"- Prefer information from the knowledge base over your general knowledge.\n"+
					"- When documents disagree, present both perspectives and note the discrepancy.\n"+
					"- Use Markdown formatting for readability.\n"+
					"- Always include at least one citation per claim.\n",
				topic, topic,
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
