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

credential = DefaultAzureCredential()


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


# --- Tools ---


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
        category: Optional category filter (e.g., 'protocol', 'development', 'deployment')
        search_type: Search mode - 'semantic', 'keyword', or 'hybrid' (default: semantic)

    Returns:
        List of matching documents with title, snippet, score, and document ID
    """
    try:
        search_client = _get_search_client()

        search_kwargs: dict = {"top": top_k}

        if category:
            search_kwargs["filter"] = f"category eq '{category}'"

        if search_type == "keyword":
            pass  # plain keyword search — no extra options needed
        else:
            # Both "semantic" and "hybrid" use semantic ranking.
            # Azure AI Search performs hybrid (keyword + vector) by default
            # when semantic configuration is enabled.
            search_kwargs["query_type"] = "semantic"
            search_kwargs["semantic_configuration_name"] = "default"

        results = search_client.search(query, **search_kwargs)

        documents = []
        for result in results:
            content = result.get("content", "")
            documents.append(
                {
                    "id": result["id"],
                    "title": result.get("title", ""),
                    "snippet": content[:200],
                    "score": result.get("@search.score", 0),
                    "category": result.get("category", ""),
                }
            )

        return documents
    except Exception as e:
        return [{"error": f"Search failed: {e}"}]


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
                query="SELECT c.category, COUNT(1) as count FROM c GROUP BY c.category",
                enable_cross_partition_query=True,
            )
        )
        return [{"name": r["category"], "count": r["count"]} for r in results]
    except Exception as e:
        return [{"error": f"Failed to list categories: {e}"}]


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

        # Upsert to Cosmos DB
        container = _get_cosmos_container()
        container.upsert_item(document)

        # Index in Azure AI Search
        search_client = _get_search_client()
        search_client.upload_documents(documents=[document])

        return document
    except Exception as e:
        return {"error": f"Failed to add document: {e}"}


# --- Resources ---


@mcp.resource("knowledge://documents/{category}")
async def list_documents_by_category(category: str) -> str:
    """List all documents in a specific category.

    Returns a formatted list of documents for the LLM to reference.
    """
    try:
        container = _get_cosmos_container()
        items = list(
            container.query_items(
                query=f"SELECT c.id, c.title, c.tags FROM c WHERE c.category = '{category}'",
                enable_cross_partition_query=True,
            )
        )
        if not items:
            return f"No documents found in category '{category}'."

        lines = [f"# Documents in '{category}'\n"]
        for item in items:
            tags = ", ".join(item.get("tags", []))
            lines.append(f"- **{item['title']}** (ID: {item['id']}) — Tags: {tags}")
        return "\n".join(lines)
    except Exception as e:
        return f"Error listing documents: {e}"


@mcp.resource("knowledge://stats")
async def knowledge_stats() -> str:
    """Returns statistics about the knowledge base.

    Provides an overview of the knowledge base contents.
    """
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
                query="SELECT c.category, COUNT(1) as count FROM c GROUP BY c.category",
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


# --- Prompts ---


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


if __name__ == "__main__":
    mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
