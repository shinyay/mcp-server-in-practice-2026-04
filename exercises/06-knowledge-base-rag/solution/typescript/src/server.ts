/**
 * Knowledge Base MCP Server.
 *
 * Provides semantic search and document retrieval powered by
 * Azure AI Search and Azure Cosmos DB.
 *
 * Solution — all tools, resources, and prompts are fully implemented.
 */

import express from "express";
import { randomUUID } from "node:crypto";
import { McpServer, ResourceTemplate } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import { SearchClient } from "@azure/search-documents";
import { CosmosClient } from "@azure/cosmos";
import { DefaultAzureCredential } from "@azure/identity";
import { z } from "zod";

// Azure service configuration
const AZURE_SEARCH_ENDPOINT = process.env.AZURE_SEARCH_ENDPOINT ?? "";
const AZURE_SEARCH_INDEX = process.env.AZURE_SEARCH_INDEX ?? "knowledge-index";
const COSMOS_DB_ENDPOINT = process.env.COSMOS_DB_ENDPOINT ?? "";
const COSMOS_DB_DATABASE = process.env.COSMOS_DB_DATABASE ?? "knowledge-db";
const COSMOS_DB_CONTAINER = process.env.COSMOS_DB_CONTAINER ?? "documents";

const credential = new DefaultAzureCredential();

function getSearchClient(): SearchClient<Record<string, unknown>> {
  return new SearchClient(AZURE_SEARCH_ENDPOINT, AZURE_SEARCH_INDEX, credential);
}

function getCosmosContainer() {
  const client = new CosmosClient({ endpoint: COSMOS_DB_ENDPOINT, aadCredentials: credential });
  const database = client.database(COSMOS_DB_DATABASE);
  return database.container(COSMOS_DB_CONTAINER);
}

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
      try {
        const searchClient = getSearchClient();

        const searchOptions: Record<string, any> = { top: top_k };

        if (category) {
          searchOptions.filter = `category eq '${category}'`;
        }

        if (search_type !== "keyword") {
          searchOptions.queryType = "semantic";
          searchOptions.semanticSearchOptions = { configurationName: "default" };
        }

        const results = searchClient.search(query, searchOptions);

        const documents: Record<string, unknown>[] = [];
        for await (const result of results.results) {
          const doc = result.document as Record<string, any>;
          const content = (doc.content as string) ?? "";
          documents.push({
            id: doc.id,
            title: doc.title ?? "",
            snippet: content.slice(0, 200),
            score: result.score ?? 0,
            category: doc.category ?? "",
          });
        }

        return {
          content: [{ type: "text" as const, text: JSON.stringify(documents, null, 2) }],
        };
      } catch (error) {
        return {
          content: [{ type: "text" as const, text: `Search failed: ${error}` }],
          isError: true,
        };
      }
    },
  );

  server.tool(
    "get_document",
    "Retrieve the full content of a knowledge base document",
    {
      document_id: z.string().describe("The unique document identifier"),
    },
    async ({ document_id }) => {
      try {
        const container = getCosmosContainer();
        const { resources } = await container.items
          .query({
            query: "SELECT * FROM c WHERE c.id = @id",
            parameters: [{ name: "@id", value: document_id }],
          })
          .fetchAll();

        if (resources.length === 0) {
          return {
            content: [{
              type: "text" as const,
              text: JSON.stringify({ error: `Document '${document_id}' not found` }),
            }],
            isError: true,
          };
        }

        return {
          content: [{ type: "text" as const, text: JSON.stringify(resources[0], null, 2) }],
        };
      } catch (error) {
        return {
          content: [{
            type: "text" as const,
            text: JSON.stringify({ error: `Failed to retrieve document: ${error}` }),
          }],
          isError: true,
        };
      }
    },
  );

  server.tool(
    "list_categories",
    "List all available categories in the knowledge base with document counts",
    {},
    async () => {
      try {
        const container = getCosmosContainer();
        const { resources } = await container.items
          .query("SELECT c.category, COUNT(1) as count FROM c GROUP BY c.category")
          .fetchAll();

        const categories = resources.map((r: any) => ({
          name: r.category,
          count: r.count,
        }));

        return {
          content: [{ type: "text" as const, text: JSON.stringify(categories, null, 2) }],
        };
      } catch (error) {
        return {
          content: [{
            type: "text" as const,
            text: JSON.stringify({ error: `Failed to list categories: ${error}` }),
          }],
          isError: true,
        };
      }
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
      try {
        const document = {
          id: randomUUID(),
          title,
          content,
          category,
          tags: tags ?? [],
          created_at: new Date().toISOString(),
        };

        // Upsert to Cosmos DB
        const container = getCosmosContainer();
        await container.items.upsert(document);

        // Index in Azure AI Search
        const searchClient = getSearchClient();
        await searchClient.uploadDocuments([document]);

        return {
          content: [{ type: "text" as const, text: JSON.stringify(document, null, 2) }],
        };
      } catch (error) {
        return {
          content: [{
            type: "text" as const,
            text: JSON.stringify({ error: `Failed to add document: ${error}` }),
          }],
          isError: true,
        };
      }
    },
  );

  // ── Resources ──────────────────────────────────────────────────────────

  server.resource(
    "documents-by-category",
    new ResourceTemplate("knowledge://documents/{category}", { list: undefined }),
    async (uri, params) => {
      const category = String(params.category);
      try {
        const container = getCosmosContainer();
        const { resources } = await container.items
          .query({
            query: "SELECT c.id, c.title, c.tags FROM c WHERE c.category = @category",
            parameters: [{ name: "@category", value: category }],
          })
          .fetchAll();

        if (resources.length === 0) {
          return {
            contents: [{
              uri: uri.href,
              text: `No documents found in category '${category}'.`,
            }],
          };
        }

        const lines = [`# Documents in '${category}'\n`];
        for (const item of resources) {
          const tags = (item.tags ?? []).join(", ");
          lines.push(`- **${item.title}** (ID: ${item.id}) — Tags: ${tags}`);
        }

        return { contents: [{ uri: uri.href, text: lines.join("\n") }] };
      } catch (error) {
        return {
          contents: [{ uri: uri.href, text: `Error listing documents: ${error}` }],
        };
      }
    },
  );

  server.resource(
    "knowledge-stats",
    new ResourceTemplate("knowledge://stats", { list: undefined }),
    async (uri) => {
      try {
        const container = getCosmosContainer();

        const { resources: totalResults } = await container.items
          .query("SELECT VALUE COUNT(1) FROM c")
          .fetchAll();
        const totalCount = totalResults[0] ?? 0;

        const { resources: categoryResults } = await container.items
          .query("SELECT c.category, COUNT(1) as count FROM c GROUP BY c.category")
          .fetchAll();

        const lines = [
          "# Knowledge Base Statistics\n",
          `**Total Documents:** ${totalCount}\n`,
          "## Categories\n",
          "| Category | Documents |",
          "|----------|-----------|",
        ];
        for (const cat of categoryResults) {
          lines.push(`| ${cat.category} | ${cat.count} |`);
        }

        return { contents: [{ uri: uri.href, text: lines.join("\n") }] };
      } catch (error) {
        return {
          contents: [{ uri: uri.href, text: `Error fetching stats: ${error}` }],
        };
      }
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
      const text =
        `You are a knowledgeable assistant with access to an internal knowledge base.\n` +
        `Your goal is to answer questions about **${topic}** using the available tools.\n\n` +
        `Follow this workflow:\n\n` +
        `1. **Search** — Call \`search_knowledge\` with a relevant query about "${topic}" to find\n` +
        `   matching documents. Try semantic search first for best results.\n` +
        `2. **Deep dive** — For the most relevant results, call \`get_document\` with the document ID\n` +
        `   to retrieve the full content. Read the content carefully.\n` +
        `3. **Synthesize** — Combine information from multiple documents into a clear, comprehensive\n` +
        `   answer. Always cite your sources using the document ID in brackets, e.g. [doc_id].\n` +
        `4. **Identify gaps** — If the knowledge base does not contain sufficient information to fully\n` +
        `   answer a question, clearly state what is missing and what you could not verify.\n` +
        `5. **Follow-up** — Suggest 2-3 follow-up questions the user might want to explore next,\n` +
        `   based on what you found in the knowledge base.\n\n` +
        `Guidelines:\n` +
        `- Prefer information from the knowledge base over your general knowledge.\n` +
        `- When documents disagree, present both perspectives and note the discrepancy.\n` +
        `- Use Markdown formatting for readability (headings, bullet points, code blocks).\n` +
        `- Always include at least one citation per claim.\n`;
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
