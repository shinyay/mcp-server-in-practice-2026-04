/**
 * Knowledge Base MCP Server.
 *
 * Provides semantic search and document retrieval powered by
 * Azure AI Search and Azure Cosmos DB.
 */

import express from "express";
import { randomUUID } from "node:crypto";
import { McpServer, ResourceTemplate } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import { z } from "zod";

// Azure service configuration
const AZURE_SEARCH_ENDPOINT = process.env.AZURE_SEARCH_ENDPOINT ?? "";
const AZURE_SEARCH_INDEX = process.env.AZURE_SEARCH_INDEX ?? "knowledge-index";
const COSMOS_DB_ENDPOINT = process.env.COSMOS_DB_ENDPOINT ?? "";
const COSMOS_DB_DATABASE = process.env.COSMOS_DB_DATABASE ?? "knowledge-db";
const COSMOS_DB_CONTAINER = process.env.COSMOS_DB_CONTAINER ?? "documents";

// ---------------------------------------------------------------------------
// MCP Server factory
// ---------------------------------------------------------------------------

function createMcpServer(): McpServer {
  const server = new McpServer({
    name: "knowledge-base",
    version: "1.0.0",
  });

  // ── Tools ──────────────────────────────────────────────────────────────

  server.tool(
    "search_knowledge",
    "Search the knowledge base using semantic or keyword search",
    {
      query: z.string().describe("Natural language search query"),
      top_k: z
        .number()
        .default(5)
        .describe("Number of results to return (default: 5)"),
      category: z
        .string()
        .optional()
        .describe("Optional category filter (e.g., 'protocol', 'development', 'deployment')"),
      search_type: z
        .enum(["semantic", "keyword", "hybrid"])
        .default("semantic")
        .describe("Search mode (default: semantic)"),
    },
    async ({ query, top_k, category, search_type }) => {
      // TODO: Implement search using Azure AI Search
      // 1. Create SearchClient with DefaultAzureCredential:
      //    import { SearchClient } from "@azure/search-documents";
      //    import { DefaultAzureCredential } from "@azure/identity";
      //    const credential = new DefaultAzureCredential();
      //    const searchClient = new SearchClient(AZURE_SEARCH_ENDPOINT, AZURE_SEARCH_INDEX, credential);
      //
      // 2. Build search options based on search_type:
      //    const searchOptions: any = { top: top_k };
      //    if (category) searchOptions.filter = `category eq '${category}'`;
      //    if (search_type !== "keyword") {
      //      searchOptions.queryType = "semantic";
      //      searchOptions.semanticSearchOptions = { configurationName: "default" };
      //    }
      //
      // 3. Execute search:
      //    const results = await searchClient.search(query, searchOptions);
      //
      // 4. Format results:
      //    const documents = [];
      //    for await (const result of results.results) {
      //      documents.push({
      //        id: result.document.id,
      //        title: result.document.title ?? "",
      //        snippet: (result.document.content ?? "").slice(0, 200),
      //        score: result.score ?? 0,
      //        category: result.document.category ?? "",
      //      });
      //    }
      //
      // 5. Return as JSON text content
      return {
        content: [{ type: "text" as const, text: "TODO: Implement search_knowledge" }],
        isError: true,
      };
    },
  );

  server.tool(
    "get_document",
    "Retrieve the full content of a knowledge base document",
    {
      document_id: z.string().describe("The unique document identifier"),
    },
    async ({ document_id }) => {
      // TODO: Implement document retrieval from Cosmos DB
      // 1. Create CosmosClient with DefaultAzureCredential:
      //    import { CosmosClient } from "@azure/cosmos";
      //    import { DefaultAzureCredential } from "@azure/identity";
      //    const credential = new DefaultAzureCredential();
      //    const cosmosClient = new CosmosClient({ endpoint: COSMOS_DB_ENDPOINT, aadCredentials: credential });
      //
      // 2. Get the database and container:
      //    const container = cosmosClient.database(COSMOS_DB_DATABASE).container(COSMOS_DB_CONTAINER);
      //
      // 3. Query by document_id:
      //    const { resources } = await container.items
      //      .query({ query: "SELECT * FROM c WHERE c.id = @id", parameters: [{ name: "@id", value: document_id }] })
      //      .fetchAll();
      //
      // 4. Return the document or an error
      return {
        content: [{ type: "text" as const, text: "TODO: Implement get_document" }],
        isError: true,
      };
    },
  );

  server.tool(
    "list_categories",
    "List all available categories in the knowledge base with document counts",
    {},
    async () => {
      // TODO: Implement category listing
      // 1. Create CosmosClient (same as get_document)
      // 2. Query for distinct categories with counts:
      //    const { resources } = await container.items
      //      .query("SELECT c.category, COUNT(1) as count FROM c GROUP BY c.category")
      //      .fetchAll();
      // 3. Format and return results
      return {
        content: [{ type: "text" as const, text: "TODO: Implement list_categories" }],
        isError: true,
      };
    },
  );

  server.tool(
    "add_document",
    "Add a new document to the knowledge base",
    {
      title: z.string().describe("Document title"),
      content: z.string().describe("Document content (Markdown supported)"),
      category: z.string().describe("Category for the document"),
      tags: z
        .array(z.string())
        .optional()
        .describe("Optional tags for additional classification"),
    },
    async ({ title, content, category, tags }) => {
      // TODO: Implement document creation
      // 1. Generate a unique document ID: const id = randomUUID();
      // 2. Create the document object with id, title, content, category, tags, created_at
      // 3. Upsert to Cosmos DB: await container.items.upsert(document);
      // 4. Index in Azure AI Search: await searchClient.uploadDocuments([document]);
      // 5. Return the created document
      return {
        content: [{ type: "text" as const, text: "TODO: Implement add_document" }],
        isError: true,
      };
    },
  );

  // ── Resources ──────────────────────────────────────────────────────────

  server.resource(
    "documents-by-category",
    new ResourceTemplate("knowledge://documents/{category}", { list: undefined }),
    async (uri, params) => {
      const category = String(params.category);
      // TODO: Query Cosmos DB for documents in the given category
      // 1. Create CosmosClient
      // 2. Query: SELECT c.id, c.title, c.tags FROM c WHERE c.category = @category
      // 3. Format as Markdown list with: title, ID, tags
      return {
        contents: [{
          uri: uri.href,
          text: `TODO: Implement list documents for category '${category}'`,
        }],
      };
    },
  );

  server.resource(
    "knowledge-stats",
    new ResourceTemplate("knowledge://stats", { list: undefined }),
    async (uri) => {
      // TODO: Query Cosmos DB for aggregate statistics
      // 1. Get total document count: SELECT VALUE COUNT(1) FROM c
      // 2. Get categories with counts: SELECT c.category, COUNT(1) as count FROM c GROUP BY c.category
      // 3. Return formatted Markdown with stats table
      return {
        contents: [{
          uri: uri.href,
          text: "TODO: Implement knowledge base statistics",
        }],
      };
    },
  );

  // ── Prompts ────────────────────────────────────────────────────────────

  server.prompt(
    "knowledge_qa",
    "Prompt template for Q&A with the knowledge base",
    {
      topic: z.string().describe("The topic or area to focus questions on"),
    },
    async ({ topic }) => {
      // TODO: Return a comprehensive prompt template that instructs the LLM to:
      // 1. Use search_knowledge to find relevant documents
      // 2. Use get_document for detailed content when needed
      // 3. Synthesize answers with citations (document IDs)
      // 4. Note any gaps in available knowledge
      // 5. Suggest follow-up questions
      const text = `TODO: Implement knowledge_qa prompt for topic: ${topic}`;
      return {
        messages: [{ role: "user" as const, content: { type: "text" as const, text } }],
      };
    },
  );

  return server;
}

// ---------------------------------------------------------------------------
// Express app — Streamable HTTP transport on port 3000
// ---------------------------------------------------------------------------

const app = express();
app.use(express.json());

const transports = new Map<string, StreamableHTTPServerTransport>();

app.post("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;

  if (sessionId && transports.has(sessionId)) {
    const transport = transports.get(sessionId)!;
    await transport.handleRequest(req, res);
    return;
  }

  const transport = new StreamableHTTPServerTransport({
    sessionIdGenerator: () => randomUUID(),
  });

  transport.onclose = () => {
    const sid = transport.sessionId;
    if (sid) transports.delete(sid);
  };

  const sessionServer = createMcpServer();
  await sessionServer.connect(transport);

  if (transport.sessionId) {
    transports.set(transport.sessionId, transport);
  }

  await transport.handleRequest(req, res);
});

app.get("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;
  if (!sessionId || !transports.has(sessionId)) {
    res.status(400).json({ error: "Invalid or missing session ID" });
    return;
  }
  const transport = transports.get(sessionId)!;
  await transport.handleRequest(req, res);
});

app.delete("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;
  if (sessionId && transports.has(sessionId)) {
    const transport = transports.get(sessionId)!;
    await transport.handleRequest(req, res);
    transports.delete(sessionId);
  } else {
    res.status(400).json({ error: "Invalid or missing session ID" });
  }
});

const PORT = parseInt(process.env.PORT ?? "3000", 10);
app.listen(PORT, "0.0.0.0", () => {
  console.error(`Knowledge Base MCP server (Streamable HTTP) listening on port ${PORT}`);
  console.error(`Endpoint: http://localhost:${PORT}/mcp`);
});
