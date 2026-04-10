# Module 7: Knowledge Base MCP Server (RAG Pattern)

> **Duration:** 90 minutes | **Type:** Hands-on Lab

## Learning Objectives

After completing this module, participants will be able to:

- Explain the Retrieval-Augmented Generation (RAG) pattern and why it matters for AI assistants
- Design an architecture using Azure AI Search and Azure Cosmos DB behind an MCP server
- Implement semantic, keyword, and hybrid search through MCP tools
- Configure Azure Managed Identity for passwordless authentication
- Build a complete RAG MCP server with tools, resources, and prompt templates
- Test the RAG pipeline end-to-end with GitHub Copilot

---

## 7.1 RAG (Retrieval-Augmented Generation) Overview

### What is RAG?

**Retrieval-Augmented Generation (RAG)** is a pattern that combines information retrieval with LLM text generation. Instead of relying solely on the model's training data, RAG retrieves relevant documents from an external knowledge base and feeds them as context to the LLM — grounding its answers in real, up-to-date information.

```
Traditional LLM:                        RAG-Enhanced LLM:

  Question ──→ LLM ──→ Answer            Question ──→ Retrieve ──→ LLM ──→ Answer
                                                         │              ↑
  (relies on training data only)                    Knowledge Base     │
  (may hallucinate)                                      │             │
                                              Relevant Documents ──────┘
                                              (grounded, cited answer)
```

### Why RAG Matters for AI Assistants

| Problem                     | How RAG Solves It                                              |
|-----------------------------|----------------------------------------------------------------|
| **Stale knowledge**         | Retrieves from a live knowledge base, not frozen training data |
| **Hallucination**           | Grounds answers in actual documents with citations             |
| **Domain specificity**      | Searches your organization's internal docs, not the public web |
| **Verifiability**           | Every claim links back to a source document                    |
| **Access control**          | Knowledge base can enforce permissions per user or role        |

### How MCP Enables RAG

MCP is a natural fit for the RAG pattern because it already defines the primitives needed:

| MCP Primitive | RAG Role                                                     |
|---------------|--------------------------------------------------------------|
| **Tools**     | `search_knowledge` — retrieves relevant documents            |
|               | `get_document` — fetches full content for deep reading       |
|               | `add_document` — ingests new knowledge                       |
| **Resources** | `knowledge://stats` — knowledge base overview for the LLM    |
|               | `knowledge://documents/{category}` — browsable document lists|
| **Prompts**   | `knowledge_qa` — instructs the LLM to search, cite, and synthesize |

The LLM doesn't need to know *how* search works — it just calls the `search_knowledge` tool with a natural-language query and receives ranked results. MCP handles the protocol plumbing; the RAG server handles retrieval.

### The RAG Workflow Through MCP

```
User: "How does MCP handle authentication?"
  │
  ▼
┌──────────────────────────────────────────────────────────────┐
│ 1. LLM calls search_knowledge("MCP authentication")         │
│    → Returns top-5 ranked documents with snippets            │
│                                                              │
│ 2. LLM calls get_document("oauth-security")                 │
│    → Returns the full document content                       │
│                                                              │
│ 3. LLM synthesizes an answer grounded in retrieved docs      │
│    → "According to [oauth-security], MCP uses OAuth 2.1..."  │
└──────────────────────────────────────────────────────────────┘
```

---

## 7.2 Architecture

### System Architecture

```
┌──────────────────┐         Streamable HTTP         ┌──────────────────────┐
│   GitHub         │◄───────────────────────────────►│   Knowledge Base     │
│   Copilot        │         MCP Protocol            │   MCP Server         │
│   (Host)         │                                 │   (FastMCP + Python) │
│                  │                                 │                      │
│  ┌────────────┐  │                                 │  ┌────────────────┐  │
│  │ LLM Engine │  │                                 │  │ Tools:         │  │
│  │            │  │    tools/call                    │  │  search_       │  │
│  │  "Search   │──┼────────────────────────────────►│  │  knowledge     │  │
│  │   for MCP  │  │                                 │  │  get_document  │  │
│  │   auth"    │  │    tool result                   │  │  add_document  │  │
│  │            │◄─┼────────────────────────────────◄│  │  list_         │  │
│  │  "Based on │  │                                 │  │  categories    │  │
│  │   [doc]..."│  │                                 │  ├────────────────┤  │
│  └────────────┘  │                                 │  │ Resources:     │  │
└──────────────────┘                                 │  │  knowledge://  │  │
                                                     │  │  stats         │  │
                                                     │  │  documents/    │  │
                                                     │  ├────────────────┤  │
                                                     │  │ Prompts:       │  │
                                                     │  │  knowledge_qa  │  │
                                                     │  └───────┬────────┘  │
                                                     └─────────┼────────────┘
                                                               │
                                                 ┌─────────────┴─────────────┐
                                                 │                           │
                                           ┌─────▼──────┐            ┌──────▼───────┐
                                           │ Azure AI   │            │ Azure        │
                                           │ Search     │            │ Cosmos DB    │
                                           │            │            │              │
                                           │ • Semantic │            │ • Full docs  │
                                           │   ranking  │            │ • Metadata   │
                                           │ • Keyword  │            │ • Categories │
                                           │ • Hybrid   │            │ • SQL API    │
                                           │ • Filters  │            │ • Partition  │
                                           └────────────┘            │   by /cat    │
                                                                     └──────────────┘
```

### Data Flow: Search → Retrieve → Respond

The RAG MCP server uses a **two-database pattern**:

| Component           | Role                            | Why Separate?                                    |
|---------------------|---------------------------------|--------------------------------------------------|
| **Azure AI Search** | Fast search and ranking         | Optimized for full-text and semantic queries      |
| **Azure Cosmos DB** | Full document storage           | Rich document model, metadata, cross-partition queries |

A typical request flows through both services:

```
1. search_knowledge("MCP auth", search_type="semantic")
   └──→ Azure AI Search
         • Indexes: title, content, tags (searchable), category (filterable)
         • Returns: document IDs + relevance scores + snippets

2. get_document("oauth-security")
   └──→ Azure Cosmos DB
         • Query: SELECT * FROM c WHERE c.id = 'oauth-security'
         • Returns: full document with content, tags, timestamps

3. LLM reads full document → generates grounded answer with citation
```

> **💡 Why two services?** Azure AI Search excels at ranked retrieval (keyword, semantic, hybrid), while Cosmos DB excels at storing and querying rich JSON documents with metadata. Together, they give you fast search *and* flexible document access.

---

## 7.3 Azure AI Search

### What is Azure AI Search?

**Azure AI Search** (formerly Azure Cognitive Search) is a fully managed search-as-a-service platform. It provides:

- **Full-text search** with BM25 ranking
- **Semantic ranking** powered by Microsoft's language models
- **Vector search** for embedding-based retrieval
- **Hybrid search** combining keyword + vector for best-of-both-worlds
- **Filters and facets** for structured filtering (e.g., by category)

### Search Types Compared

| Search Type    | How It Works                                 | Best For                                  |
|----------------|----------------------------------------------|-------------------------------------------|
| **Keyword**    | BM25 term-frequency matching                 | Exact terms, code names, identifiers      |
| **Semantic**   | Language model re-ranking of keyword results  | Natural-language questions, conceptual search |
| **Hybrid**     | Keyword + semantic combined                   | General-purpose — best recall and precision |

### When to Use Each Search Type

```
                    ┌─────────────────────────────────────────┐
                    │         Choose Your Search Type          │
                    └─────────────┬───────────────────────────┘
                                  │
                    ┌─────────────▼───────────────┐
                    │ Is the query a natural       │
                    │ language question?            │
                    └──┬──────────────────────┬────┘
                       │ Yes                  │ No
                 ┌─────▼──────┐         ┌─────▼──────┐
                 │ Semantic   │         │ Does the    │
                 │ or Hybrid  │         │ query use   │
                 │            │         │ exact terms?│
                 └────────────┘         └──┬──────┬──┘
                                           │ Yes  │ No
                                    ┌──────▼──┐ ┌─▼────────┐
                                    │ Keyword │ │ Hybrid   │
                                    │         │ │ (safest  │
                                    └─────────┘ │  default)│
                                                └──────────┘
```

### Creating a Search Index

The search index defines which fields are searchable, filterable, and sortable. Our knowledge base index has:

```python
from azure.search.documents.indexes.models import (
    SearchIndex, SimpleField, SearchableField, SearchFieldDataType
)

fields = [
    # Key field — unique document identifier
    SimpleField(name="id", type=SearchFieldDataType.String, key=True),

    # Searchable fields — full-text search targets
    SearchableField(name="title", type=SearchFieldDataType.String),
    SearchableField(name="content", type=SearchFieldDataType.String),

    # Filterable field — used in OData $filter expressions
    SimpleField(
        name="category",
        type=SearchFieldDataType.String,
        filterable=True,
        facetable=True,
    ),

    # Collection field — searchable and filterable tags
    SearchableField(
        name="tags",
        type=SearchFieldDataType.Collection(SearchFieldDataType.String),
        filterable=True,
    ),
]

index = SearchIndex(name="knowledge-index", fields=fields)
```

> **Key distinction:** `SearchableField` enables full-text search over a field. `SimpleField` with `filterable=True` enables exact-match filtering (e.g., `category eq 'security'`). Choose based on how users will query each field.

### Semantic Configuration

Semantic ranking requires a configuration that tells Azure AI Search which fields to use for re-ranking:

```python
from azure.search.documents.indexes.models import (
    SemanticConfiguration,
    SemanticField,
    SemanticPrioritizedFields,
    SemanticSearch,
)

semantic_config = SemanticConfiguration(
    name="default",
    prioritized_fields=SemanticPrioritizedFields(
        title_field=SemanticField(field_name="title"),
        content_fields=[SemanticField(field_name="content")],
    ),
)

semantic_search = SemanticSearch(configurations=[semantic_config])
```

When a search request specifies `query_type="semantic"`, Azure AI Search first performs a keyword search, then re-ranks the results using a language model that understands the *meaning* of the query — not just matching keywords.

---

## 7.4 Azure Cosmos DB

### What is Azure Cosmos DB?

**Azure Cosmos DB** is a globally distributed, multi-model NoSQL database. For this module, we use the **NoSQL (SQL API)** which stores JSON documents and lets you query them with a SQL-like syntax.

### Why Cosmos DB for the Document Store?

| Feature                    | Benefit for RAG                                       |
|----------------------------|-------------------------------------------------------|
| **Schemaless JSON**        | Documents can have varying structures and metadata    |
| **SQL-like queries**       | Familiar syntax: `SELECT * FROM c WHERE c.category = 'protocol'` |
| **Global distribution**    | Low-latency reads from the nearest Azure region       |
| **Serverless tier**        | Pay only for consumed RUs — ideal for dev/workshop    |
| **Integrated change feed** | Future: auto-sync new documents to the search index   |

### Partition Key Strategy

Every Cosmos DB container requires a **partition key** — a field that determines how data is physically distributed across partitions. Our knowledge base uses `/category`:

```
Container: "documents"
Partition Key: /category

┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐
│ Partition:       │  │ Partition:       │  │ Partition:       │
│ "protocol"       │  │ "development"    │  │ "security"       │
│                  │  │                  │  │                  │
│ • mcp-overview   │  │ • fastmcp-guide  │  │ • oauth-security │
│                  │  │ • spring-ai-mcp  │  │                  │
└──────────────────┘  └──────────────────┘  └──────────────────┘
```

**Why `/category`?** Most queries filter by category (e.g., "show me all protocol docs"), so co-locating documents with the same category in the same partition makes those queries efficient — no cross-partition fan-out.

> **⚠️ Cross-partition queries:** When you need to query across all categories (e.g., `list_categories`), set `enable_cross_partition_query=True`. This is slower because Cosmos DB must fan out to all partitions, but it's acceptable for infrequent aggregation queries.

### Querying with the SQL API

Cosmos DB supports a subset of SQL for querying JSON documents:

```sql
-- Get a specific document
SELECT * FROM c WHERE c.id = 'mcp-overview'

-- List documents in a category (single-partition — fast!)
SELECT c.id, c.title, c.tags FROM c WHERE c.category = 'protocol'

-- Count documents per category (cross-partition aggregation)
SELECT c.category, COUNT(1) as count FROM c GROUP BY c.category

-- Total document count
SELECT VALUE COUNT(1) FROM c
```

### Serverless Tier

For workshops and development, use the **serverless** tier:

- **No hourly charges** — pay only for consumed Request Units (RUs)
- **No capacity planning** — auto-scales to demand
- **400 RU/s base** — sufficient for hundreds of queries per minute
- **Ideal for**: development, testing, low-traffic production workloads

```bash
az cosmosdb create \
  --name your-cosmos-account \
  --resource-group rg-knowledge-base \
  --kind GlobalDocumentDB \
  --capabilities EnableServerless
```

---

## 7.5 Building the RAG MCP Server

### Project Structure

```
exercises/06-knowledge-base-rag/
├── starter/python/
│   ├── server.py           ← Your starting point (TODOs to implement)
│   ├── pyproject.toml      ← Dependencies
│   └── .env.example        ← Azure configuration template
├── solution/python/
│   ├── server.py           ← Complete reference implementation
│   ├── pyproject.toml
│   └── .env.example
└── sample-data/
    ├── seed-data.py         ← Seeds both Cosmos DB and AI Search
    └── documents/
        ├── mcp-overview.json
        ├── fastmcp-guide.json
        ├── spring-ai-mcp.json
        ├── azure-container-apps.json
        └── oauth-security.json
```

### Dependencies

```toml
# pyproject.toml
[project]
name = "knowledge-base-mcp"
version = "0.1.0"
requires-python = ">=3.12"
dependencies = [
    "fastmcp>=2.0.0",
    "azure-search-documents>=11.6.0",
    "azure-cosmos>=4.7.0",
    "azure-identity>=1.17.0",
    "python-dotenv>=1.0.0",
    "uvicorn>=0.30.0",
]
```

### Server Initialization

```python
"""Knowledge Base MCP Server.

Provides semantic search and document retrieval powered by
Azure AI Search and Azure Cosmos DB.
"""
import os
import uuid
from datetime import datetime, timezone

from azure.cosmos import CosmosClient
from azure.identity import DefaultAzureCredential
from azure.search.documents import SearchClient
from dotenv import load_dotenv
from fastmcp import FastMCP

load_dotenv()

mcp = FastMCP("knowledge-base")

# Azure service configuration
AZURE_SEARCH_ENDPOINT = os.environ.get("AZURE_SEARCH_ENDPOINT", "")
AZURE_SEARCH_INDEX = os.environ.get("AZURE_SEARCH_INDEX", "knowledge-index")
COSMOS_DB_ENDPOINT = os.environ.get("COSMOS_DB_ENDPOINT", "")
COSMOS_DB_DATABASE = os.environ.get("COSMOS_DB_DATABASE", "knowledge-db")
COSMOS_DB_CONTAINER = os.environ.get("COSMOS_DB_CONTAINER", "documents")

# Passwordless auth — DefaultAzureCredential (see Section 7.6)
credential = DefaultAzureCredential()
```

### Helper Functions

These factory functions create clients for each Azure service. Using `DefaultAzureCredential` means no connection strings or API keys in code.

```python
def _get_search_client() -> SearchClient:
    return SearchClient(
        endpoint=AZURE_SEARCH_ENDPOINT,
        index_name=AZURE_SEARCH_INDEX,
        credential=credential,
    )

def _get_cosmos_container():
    client = CosmosClient(url=COSMOS_DB_ENDPOINT, credential=credential)
    database = client.get_database_client(COSMOS_DB_DATABASE)
    return database.get_container_client(COSMOS_DB_CONTAINER)
```

### Tool 1: `search_knowledge`

The primary retrieval tool. Supports semantic, keyword, and hybrid search with optional category filtering.

```python
@mcp.tool()
async def search_knowledge(
    query: str,
    top_k: int = 5,
    category: str | None = None,
    search_type: str = "semantic",
) -> list[dict]:
    """Search the knowledge base using semantic or keyword search.

    Args:
        query: Natural language search query
        top_k: Number of results to return (default: 5)
        category: Optional category filter (e.g., 'protocol', 'development')
        search_type: 'semantic', 'keyword', or 'hybrid' (default: semantic)

    Returns:
        List of matching documents with title, snippet, score, and document ID
    """
    try:
        search_client = _get_search_client()

        search_kwargs: dict = {"top": top_k}

        # Apply category filter using OData syntax
        if category:
            search_kwargs["filter"] = f"category eq '{category}'"

        if search_type == "keyword":
            pass  # plain keyword search — no extra options needed
        else:
            # Both "semantic" and "hybrid" use semantic ranking.
            search_kwargs["query_type"] = "semantic"
            search_kwargs["semantic_configuration_name"] = "default"

        results = search_client.search(query, **search_kwargs)

        documents = []
        for result in results:
            content = result.get("content", "")
            documents.append({
                "id": result["id"],
                "title": result.get("title", ""),
                "snippet": content[:200],
                "score": result.get("@search.score", 0),
                "category": result.get("category", ""),
            })

        return documents
    except Exception as e:
        return [{"error": f"Search failed: {e}"}]
```

**Key implementation details:**

| Detail | Explanation |
|--------|-------------|
| `search_type` parameter | Lets the LLM choose the best search strategy per query |
| `query_type="semantic"` | Enables semantic re-ranking on top of keyword results |
| `semantic_configuration_name` | References the config that maps title/content fields |
| `category` filter | OData `$filter` for exact-match filtering by partition |
| `snippet: content[:200]` | Returns a preview, not the full content — saves context window |

### Tool 2: `get_document`

After search returns IDs and snippets, the LLM calls this tool to read full documents it finds relevant.

```python
@mcp.tool()
async def get_document(document_id: str) -> dict:
    """Retrieve the full content of a knowledge base document.

    Args:
        document_id: The unique document identifier

    Returns:
        Full document with title, content, category, tags, and metadata
    """
    try:
        container = _get_cosmos_container()
        items = list(
            container.query_items(
                query=f"SELECT * FROM c WHERE c.id = '{document_id}'",
                enable_cross_partition_query=True,
            )
        )
        if not items:
            return {"error": f"Document '{document_id}' not found"}
        return items[0]
    except Exception as e:
        return {"error": f"Failed to retrieve document: {e}"}
```

> **💡 Why `enable_cross_partition_query=True`?** Since we partition by `/category`, and the caller only provides a document `id`, Cosmos DB doesn't know which partition to look in. Cross-partition query fans out to all partitions. For single-document lookups this is acceptable; for bulk queries, consider caching the category alongside the ID.

### Tool 3: `list_categories`

Gives the LLM awareness of what's in the knowledge base, so it can filter searches effectively.

```python
@mcp.tool()
async def list_categories() -> list[dict]:
    """List all available categories in the knowledge base with document counts.

    Returns:
        List of categories with name and document count
    """
    try:
        container = _get_cosmos_container()
        results = list(
            container.query_items(
                query="SELECT c.category, COUNT(1) as count "
                      "FROM c GROUP BY c.category",
                enable_cross_partition_query=True,
            )
        )
        return [{"name": r["category"], "count": r["count"]} for r in results]
    except Exception as e:
        return [{"error": f"Failed to list categories: {e}"}]
```

### Tool 4: `add_document`

Writes to **both** Cosmos DB and Azure AI Search to keep them in sync.

```python
@mcp.tool()
async def add_document(
    title: str,
    content: str,
    category: str,
    tags: list[str] | None = None,
) -> dict:
    """Add a new document to the knowledge base.

    Args:
        title: Document title
        content: Document content (Markdown supported)
        category: Category for the document
        tags: Optional tags for additional classification

    Returns:
        The created document with its assigned ID
    """
    try:
        document = {
            "id": str(uuid.uuid4()),
            "title": title,
            "content": content,
            "category": category,
            "tags": tags or [],
            "created_at": datetime.now(timezone.utc).isoformat(),
        }

        # Step 1: Store in Cosmos DB (source of truth)
        container = _get_cosmos_container()
        container.upsert_item(document)

        # Step 2: Index in Azure AI Search (makes it searchable)
        search_client = _get_search_client()
        search_client.upload_documents(documents=[document])

        return document
    except Exception as e:
        return {"error": f"Failed to add document: {e}"}
```

**Dual-write pattern:** Every `add_document` call writes to both stores. This ensures the document is immediately available for both full-text retrieval (via Search) and direct access (via Cosmos DB). In production, you'd typically use Cosmos DB Change Feed to keep Search in sync asynchronously (see Section 7.8).

### Resource: `knowledge://documents/{category}`

Resources provide *data* the LLM can read without performing an action. This resource lists all documents in a category.

```python
@mcp.resource("knowledge://documents/{category}")
async def list_documents_by_category(category: str) -> str:
    """List all documents in a specific category."""
    try:
        container = _get_cosmos_container()
        items = list(
            container.query_items(
                query=f"SELECT c.id, c.title, c.tags "
                      f"FROM c WHERE c.category = '{category}'",
                enable_cross_partition_query=True,
            )
        )
        if not items:
            return f"No documents found in category '{category}'."

        lines = [f"# Documents in '{category}'\n"]
        for item in items:
            tags = ", ".join(item.get("tags", []))
            lines.append(
                f"- **{item['title']}** (ID: {item['id']}) — Tags: {tags}"
            )
        return "\n".join(lines)
    except Exception as e:
        return f"Error listing documents: {e}"
```

### Resource: `knowledge://stats`

Provides a high-level overview of the knowledge base contents.

```python
@mcp.resource("knowledge://stats")
async def knowledge_stats() -> str:
    """Returns statistics about the knowledge base."""
    try:
        container = _get_cosmos_container()

        total_results = list(
            container.query_items(
                query="SELECT VALUE COUNT(1) FROM c",
                enable_cross_partition_query=True,
            )
        )
        total_count = total_results[0] if total_results else 0

        category_results = list(
            container.query_items(
                query="SELECT c.category, COUNT(1) as count "
                      "FROM c GROUP BY c.category",
                enable_cross_partition_query=True,
            )
        )

        lines = [
            "# Knowledge Base Statistics\n",
            f"**Total Documents:** {total_count}\n",
            "## Categories\n",
            "| Category | Documents |",
            "|----------|-----------|",
        ]
        for cat in category_results:
            lines.append(f"| {cat['category']} | {cat['count']} |")

        return "\n".join(lines)
    except Exception as e:
        return f"Error fetching stats: {e}"
```

### Prompt: `knowledge_qa`

The prompt template instructs the LLM how to use the RAG tools effectively. This is the glue that turns separate tools into a cohesive Q&A experience.

```python
@mcp.prompt()
def knowledge_qa(topic: str) -> str:
    """Prompt template for Q&A with the knowledge base.

    Args:
        topic: The topic or area to focus questions on
    """
    return f"""You are a knowledgeable assistant with access to an internal knowledge base.
Your goal is to answer questions about **{topic}** using the available tools.

Follow this workflow:

1. **Search** — Call `search_knowledge` with a relevant query about "{topic}" to find
   matching documents. Try semantic search first for best results.
2. **Deep dive** — For the most relevant results, call `get_document` with the document ID
   to retrieve the full content. Read the content carefully.
3. **Synthesize** — Combine information from multiple documents into a clear, comprehensive
   answer. Always cite your sources using the document ID in brackets, e.g. [doc_id].
4. **Identify gaps** — If the knowledge base does not contain sufficient information to fully
   answer a question, clearly state what is missing and what you could not verify.
5. **Follow-up** — Suggest 2-3 follow-up questions the user might want to explore next,
   based on what you found in the knowledge base.

Guidelines:
- Prefer information from the knowledge base over your general knowledge.
- When documents disagree, present both perspectives and note the discrepancy.
- Use Markdown formatting for readability (headings, bullet points, code blocks).
- Always include at least one citation per claim.
"""
```

**Why this prompt matters:** Without explicit instructions, an LLM might answer questions from its general knowledge and ignore the tools entirely. The prompt template ensures the LLM follows the search-then-synthesize workflow — the core of the RAG pattern.

### Running the Server

```python
if __name__ == "__main__":
    mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
```

Configure your MCP client to connect:

```json
{
  "mcpServers": {
    "knowledge-base": {
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

---

## 7.6 Azure Managed Identity

### Why Passwordless Authentication?

Traditional approaches use connection strings or API keys stored in environment variables. This creates security risks:

```
❌ Traditional (key-based):               ✅ Managed Identity (passwordless):

.env file:                                .env file:
SEARCH_API_KEY=abc123secret               AZURE_SEARCH_ENDPOINT=https://...
COSMOS_KEY=xyz789secret                   COSMOS_DB_ENDPOINT=https://...

• Keys can leak in logs, commits, errors  • No secrets to leak
• Keys must be rotated manually           • Credentials auto-rotate
• Keys shared across team members         • Each identity has its own access
• Hard to audit who did what              • Full audit trail per identity
```

### DefaultAzureCredential

`DefaultAzureCredential` from the `azure-identity` SDK is a credential chain that automatically tries multiple authentication methods in order:

```
DefaultAzureCredential tries (in order):

1. Environment variables     ← CI/CD pipelines
2. Workload Identity         ← Kubernetes pods
3. Managed Identity          ← Azure-hosted apps (Container Apps, VMs)
4. Azure CLI                 ← Local development (az login)
5. Azure PowerShell          ← Local development (Connect-AzAccount)
6. Azure Developer CLI       ← Local development (azd auth login)
7. Interactive browser       ← Fallback for local dev
```

This means the **same code** works everywhere:

```python
from azure.identity import DefaultAzureCredential

credential = DefaultAzureCredential()

# Works locally (uses az login)
# Works in Azure (uses managed identity)
# Works in CI/CD (uses environment variables)
# No code changes needed!
```

### Required Role Assignments

For the knowledge base server to access Azure services, assign these roles to the identity running the server:

| Azure Service    | Required Role                          | What It Grants                        |
|------------------|----------------------------------------|---------------------------------------|
| **Cosmos DB**    | `Cosmos DB Built-in Data Contributor`  | Read/write documents and containers   |
| **AI Search**    | `Search Index Data Contributor`        | Read/write search index documents     |
| **AI Search**    | `Search Service Contributor`           | Create/manage search indexes (for seed script) |

### Assigning Roles via Azure CLI

```bash
# Get your current user's Object ID
USER_ID=$(az ad signed-in-user show --query id -o tsv)

# Cosmos DB — Data Contributor
az cosmosdb sql role assignment create \
  --account-name your-cosmos-account \
  --resource-group rg-knowledge-base \
  --role-definition-name "Cosmos DB Built-in Data Contributor" \
  --principal-id $USER_ID \
  --scope "/"

# Azure AI Search — Index Data Contributor
az role assignment create \
  --assignee $USER_ID \
  --role "Search Index Data Contributor" \
  --scope "/subscriptions/<sub-id>/resourceGroups/rg-knowledge-base/providers/Microsoft.Search/searchServices/your-search-service"
```

### How It Works: Local vs Azure

```
Local Development:                      Azure (Container Apps):

Developer runs: az login                Container App has:
  │                                       Managed Identity (system-assigned)
  ▼                                       │
DefaultAzureCredential                  DefaultAzureCredential
  │ tries Azure CLI → ✅ success          │ tries Managed Identity → ✅
  ▼                                       ▼
Token for Cosmos DB / AI Search         Token for Cosmos DB / AI Search
  │                                       │
  ▼                                       ▼
Same Python code, same permissions      Same Python code, same permissions
```

---

## 7.7 Testing the RAG Pattern

### Step 1: Seed Sample Data

The exercise includes a seed script that populates both Cosmos DB and Azure AI Search:

```bash
cd exercises/06-knowledge-base-rag/sample-data
python seed-data.py
```

This uploads five sample documents:

| Document                     | Category       | Topics Covered                          |
|------------------------------|----------------|-----------------------------------------|
| `mcp-overview.json`          | `protocol`     | What is MCP, architecture, N×M problem  |
| `fastmcp-guide.json`         | `development`  | Building servers with Python FastMCP    |
| `spring-ai-mcp.json`         | `development`  | Building servers with Java Spring AI    |
| `azure-container-apps.json`  | `deployment`   | Deploying MCP servers to Azure          |
| `oauth-security.json`        | `security`     | OAuth 2.1 authentication for MCP        |

### Step 2: Start the Server

```bash
cd exercises/06-knowledge-base-rag/solution/python
uv run server.py
```

Verify it's running:

```bash
curl http://localhost:8000/mcp -X POST \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

### Step 3: Test with GitHub Copilot

Add the server to your VS Code MCP configuration, then try these example conversations:

**Example 1: Semantic Search**

```
User: "How does MCP handle authentication?"

Copilot's expected workflow:
  1. Calls search_knowledge("MCP authentication", search_type="semantic")
  2. Gets results including oauth-security document
  3. Calls get_document("oauth-security") for full content
  4. Responds: "According to [oauth-security], MCP uses OAuth 2.1
     with PKCE for authentication..."
```

**Example 2: Category Browsing**

```
User: "What development guides are available?"

Copilot's expected workflow:
  1. Calls list_categories() to see what exists
  2. Calls search_knowledge("development guides", category="development")
  3. Returns: "There are 2 development guides: FastMCP [fastmcp-guide]
     and Spring AI [spring-ai-mcp]..."
```

**Example 3: Cross-Topic Synthesis**

```
User: "Give me a complete guide to deploying an MCP server,
       including security considerations."

Copilot's expected workflow:
  1. search_knowledge("deploying MCP server")
  2. search_knowledge("MCP security authentication")
  3. get_document("azure-container-apps")
  4. get_document("oauth-security")
  5. Synthesizes a comprehensive answer citing both documents
```

### Step 4: Verify Citations and Accuracy

When testing, check for:

| Verification Point     | What to Look For                                              |
|------------------------|---------------------------------------------------------------|
| **Citations present**  | Answer includes `[document-id]` references                    |
| **Factual accuracy**   | Claims match the content in the cited documents               |
| **Gap acknowledgment** | LLM states when it can't find information                     |
| **No hallucination**   | LLM doesn't invent facts not in the knowledge base            |
| **Follow-up questions**| Suggests relevant next questions                              |

---

## 7.8 Advanced Patterns

### Chunking Strategies for Large Documents

When documents exceed the LLM's context window or contain too much information, split them into smaller, semantically meaningful chunks:

```
Original Document (5,000 words):
┌──────────────────────────────────────────┐
│ # Introduction                           │
│ MCP is a protocol for...                 │
│                                          │
│ ## Architecture                          │
│ The three-layer architecture...          │
│                                          │
│ ## Tools                                 │
│ Tools are functions that...              │
│                                          │
│ ## Resources                             │
│ Resources provide read-only...           │
└──────────────────────────────────────────┘

After Chunking (4 chunks × ~1,250 words):
┌──────────────┐ ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
│ Chunk 1      │ │ Chunk 2      │ │ Chunk 3      │ │ Chunk 4      │
│ Introduction │ │ Architecture │ │ Tools        │ │ Resources    │
│              │ │              │ │              │ │              │
│ parent_id:   │ │ parent_id:   │ │ parent_id:   │ │ parent_id:   │
│  "mcp-doc"   │ │  "mcp-doc"   │ │  "mcp-doc"   │ │  "mcp-doc"   │
│ chunk: 1/4   │ │ chunk: 2/4   │ │ chunk: 3/4   │ │ chunk: 4/4   │
└──────────────┘ └──────────────┘ └──────────────┘ └──────────────┘
```

**Common chunking strategies:**

| Strategy              | Description                                     | Best For                        |
|-----------------------|-------------------------------------------------|---------------------------------|
| **Fixed-size**        | Split every N characters/tokens                  | Simple, predictable chunk sizes |
| **Section-based**     | Split on Markdown headings (`##`)                | Structured documents            |
| **Sliding window**    | Overlapping chunks with N tokens overlap         | Preserving context across boundaries |
| **Semantic**          | Split at paragraph/topic boundaries              | Maintaining meaning coherence   |

### Embedding Models for Vector Search

For true semantic search, generate vector embeddings and store them in the search index:

```python
from azure.search.documents.indexes.models import (
    SearchField, SearchFieldDataType, VectorSearch,
    HnswAlgorithmConfiguration, VectorSearchProfile,
)

# Add a vector field to the index
vector_field = SearchField(
    name="content_vector",
    type=SearchFieldDataType.Collection(SearchFieldDataType.Single),
    searchable=True,
    vector_search_dimensions=1536,  # text-embedding-3-small
    vector_search_profile_name="default-profile",
)

# Configure vector search algorithm
vector_search = VectorSearch(
    algorithms=[HnswAlgorithmConfiguration(name="default-algorithm")],
    profiles=[
        VectorSearchProfile(
            name="default-profile",
            algorithm_configuration_name="default-algorithm",
        )
    ],
)
```

Then at query time:

```python
from azure.search.documents.models import VectorizedQuery

# Generate embedding for the query
query_vector = embedding_model.embed(query)

results = search_client.search(
    search_text=query,  # keyword component
    vector_queries=[
        VectorizedQuery(
            vector=query_vector,
            k_nearest_neighbors=top_k,
            fields="content_vector",
        )
    ],
    query_type="semantic",  # semantic re-ranking on top
)
```

### Hybrid Retrieval

The most effective RAG systems combine multiple retrieval strategies:

```
Query: "How do I deploy an MCP server?"
        │
        ├──→ Keyword Search (BM25)
        │      Matches: "deploy", "MCP", "server"
        │      Good at: exact terms, code identifiers
        │
        ├──→ Vector Search (embeddings)
        │      Matches: conceptually similar content
        │      Good at: paraphrased questions, synonyms
        │
        └──→ Semantic Re-ranking
               Re-ranks combined results using language understanding
               Good at: picking the most relevant results from both sets
```

### Caching Search Results

For frequently asked questions, cache search results to reduce latency and Azure costs:

```python
from functools import lru_cache
from hashlib import sha256

# Simple in-memory cache with TTL
_search_cache: dict[str, tuple[float, list]] = {}
CACHE_TTL_SECONDS = 300  # 5 minutes

async def search_knowledge_cached(query: str, **kwargs) -> list[dict]:
    cache_key = sha256(f"{query}{kwargs}".encode()).hexdigest()

    if cache_key in _search_cache:
        cached_time, cached_results = _search_cache[cache_key]
        if time.time() - cached_time < CACHE_TTL_SECONDS:
            return cached_results

    results = await search_knowledge(query, **kwargs)
    _search_cache[cache_key] = (time.time(), results)
    return results
```

### Multi-Index Search

For organizations with multiple knowledge bases, search across several indexes in parallel:

```python
@mcp.tool()
async def search_all_knowledge_bases(query: str, top_k: int = 5) -> list[dict]:
    """Search across all organizational knowledge bases."""
    indexes = ["engineering-docs", "product-specs", "runbooks"]
    all_results = []

    for index in indexes:
        client = SearchClient(AZURE_SEARCH_ENDPOINT, index, credential)
        results = client.search(
            query, top=top_k,
            query_type="semantic",
            semantic_configuration_name="default",
        )
        for r in results:
            all_results.append({**format_result(r), "source_index": index})

    # Re-rank combined results by score
    all_results.sort(key=lambda x: x["score"], reverse=True)
    return all_results[:top_k]
```

---

## Key Takeaways

| Concept                     | Summary                                                              |
|-----------------------------|----------------------------------------------------------------------|
| **RAG pattern**             | Retrieve relevant docs, then generate answers grounded in evidence   |
| **MCP + RAG**               | Tools for search/retrieval, Resources for browsing, Prompts for guidance |
| **Azure AI Search**         | Supports keyword, semantic, and hybrid search with filters           |
| **Azure Cosmos DB**         | Schemaless JSON store with SQL-like queries and partition-based scaling |
| **DefaultAzureCredential**  | Passwordless auth that works locally (az login) and in Azure (managed identity) |
| **Dual-write pattern**      | Write to both Cosmos DB and Search to keep stores in sync            |
| **Prompt engineering**      | The `knowledge_qa` prompt is critical — it tells the LLM *how* to do RAG |
| **Citations**               | Grounded answers with document IDs so users can verify claims        |

### Remember These Key Points

1. **RAG reduces hallucination** — the LLM answers from retrieved documents, not imagination
2. **MCP primitives map naturally to RAG** — search (tool), browse (resource), guide (prompt)
3. **Semantic search finds meaning, not just keywords** — "How do I authenticate?" matches "OAuth 2.1 security"
4. **Passwordless auth is the default** — `DefaultAzureCredential` eliminates key management
5. **The prompt template is the RAG orchestrator** — without it, the LLM won't use the tools correctly

---

## Hands-on Exercise

**→ [Exercise 06: Knowledge Base RAG MCP Server](../../exercises/06-knowledge-base-rag/)**

Build the complete RAG server from the starter template. Implement all four tools, two resources, and the prompt template — then test it with GitHub Copilot using the provided sample data.

---

## Next Module

**→ [Module 8: Production Readiness](./module8-production-readiness.md)**

In the next module, you'll learn how to prepare MCP servers for production: observability, error handling, rate limiting, health checks, and operational best practices.