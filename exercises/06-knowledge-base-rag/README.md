# Module 7: Knowledge Base RAG MCP Server

Build an MCP server that provides **Retrieval-Augmented Generation (RAG)** over a knowledge base, powered by Azure AI Search and Azure Cosmos DB.

## Architecture

```
┌──────────────┐     Streamable HTTP     ┌─────────────────────┐
│   GitHub     │◄───────────────────────►│  Knowledge Base     │
│   Copilot    │    MCP Protocol         │  MCP Server         │
│   (Host)     │                         │  (FastMCP)          │
└──────────────┘                         └────────┬────────────┘
                                                  │
                                    ┌─────────────┴─────────────┐
                                    │                           │
                              ┌─────▼──────┐            ┌──────▼───────┐
                              │ Azure AI   │            │ Azure        │
                              │ Search     │            │ Cosmos DB    │
                              │            │            │              │
                              │ Semantic & │            │ Full document│
                              │ keyword    │            │ storage &    │
                              │ search     │            │ metadata     │
                              └────────────┘            └──────────────┘
```

## What You'll Build

An MCP server that exposes:

| Primitive  | Name                        | Description                                      |
|------------|-----------------------------|--------------------------------------------------|
| **Tool**   | `search_knowledge`          | Semantic, keyword, or hybrid search              |
| **Tool**   | `get_document`              | Retrieve full document content by ID             |
| **Tool**   | `list_categories`           | List categories with document counts             |
| **Tool**   | `add_document`              | Add a new document to the knowledge base         |
| **Resource** | `knowledge://documents/{category}` | List documents in a category            |
| **Resource** | `knowledge://stats`       | Knowledge base statistics                        |
| **Prompt** | `knowledge_qa`              | Q&A prompt template with citation guidance       |

## Prerequisites

- Python 3.12+
- Azure subscription with:
  - **Azure AI Search** service (Basic tier or higher for semantic search)
  - **Azure Cosmos DB** account (NoSQL API)
- Azure CLI logged in (`az login`)

## Getting Started

### 1. Set Up Azure Resources

```bash
# Create a resource group
az group create --name rg-knowledge-base --location eastus

# Create Azure AI Search
az search service create \
  --name your-search-service \
  --resource-group rg-knowledge-base \
  --sku basic

# Create Cosmos DB account
az cosmosdb create \
  --name your-cosmos-account \
  --resource-group rg-knowledge-base \
  --kind GlobalDocumentDB
```

### 2. Configure Environment

```bash
cd starter/python
cp .env.example .env
# Edit .env with your Azure resource endpoints
```

### 3. Install Dependencies

```bash
pip install -e .
```

### 4. Seed Sample Data

```bash
cd ../../sample-data
python seed-data.py
```

### 5. Implement the Server

Open `starter/python/server.py` and implement the TODO sections:

1. **`search_knowledge`** — Connect to Azure AI Search, build queries based on `search_type`, apply filters, and return ranked results
2. **`get_document`** — Read a document from Cosmos DB by its ID
3. **`list_categories`** — Query Cosmos DB for distinct categories with counts
4. **`add_document`** — Write to both Cosmos DB and Azure AI Search
5. **`list_documents_by_category`** — Query and format documents as Markdown
6. **`knowledge_stats`** — Aggregate statistics from Cosmos DB
7. **`knowledge_qa`** — Build a prompt that instructs the LLM to search, retrieve, and cite

### 6. Run and Test

```bash
cd starter/python
python server.py
```

Then configure your MCP client to connect:

```json
{
  "mcpServers": {
    "knowledge-base": {
      "url": "http://localhost:8000/mcp"
    }
  }
}
```

## Sample Data

The `sample-data/documents/` directory contains 5 knowledge base articles covering:

| Document                  | Category     | Topic                                |
|---------------------------|--------------|--------------------------------------|
| `mcp-overview.json`       | protocol     | What is MCP and why it matters       |
| `fastmcp-guide.json`      | development  | Building servers with FastMCP        |
| `spring-ai-mcp.json`      | development  | Building servers with Spring AI      |
| `azure-container-apps.json` | deployment | Deploying MCP servers to Azure       |
| `oauth-security.json`     | security     | OAuth 2.1 authentication for MCP     |

## Key Concepts

- **Semantic Search** — Uses vector embeddings to find conceptually related documents, not just keyword matches
- **Hybrid Search** — Combines keyword and semantic search for best recall and precision
- **RAG Pattern** — Retrieve relevant context, then generate answers grounded in that context
- **Citations** — The prompt template instructs the LLM to cite document IDs so users can verify answers

## Solution

See the `solution/` directory for a complete working implementation.
