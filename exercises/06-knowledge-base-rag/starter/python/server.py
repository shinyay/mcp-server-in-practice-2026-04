"""Knowledge Base MCP Server.

Provides semantic search and document retrieval powered by
Azure AI Search and Azure Cosmos DB.
"""
import os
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


# --- Tools ---

@mcp.tool()
async def search_knowledge(
    query: str,
    top_k: int = 5,
    category: str | None = None,
    search_type: str = "semantic"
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
    # TODO: Implement search using Azure AI Search
    # 1. Create SearchClient with DefaultAzureCredential
    # 2. Build search options based on search_type:
    #    - semantic: use semantic ranking configuration
    #    - keyword: use standard keyword search
    #    - hybrid: combine both
    # 3. Apply category filter if provided
    # 4. Execute search and return top_k results
    # 5. Format results as list of dicts with: id, title, snippet, score, category
    pass


@mcp.tool()
async def get_document(document_id: str) -> dict:
    """Retrieve the full content of a knowledge base document.
    
    Args:
        document_id: The unique document identifier
    
    Returns:
        Full document with title, content, category, tags, and metadata
    """
    # TODO: Implement document retrieval from Cosmos DB
    # 1. Create CosmosClient with DefaultAzureCredential
    # 2. Get the database and container clients
    # 3. Read the item by document_id
    # 4. Return the full document content
    pass


@mcp.tool()
async def list_categories() -> list[dict]:
    """List all available categories in the knowledge base with document counts.
    
    Returns:
        List of categories with name and document count
    """
    # TODO: Implement category listing
    # 1. Query Cosmos DB for distinct categories
    # 2. Count documents per category
    # 3. Return as list of dicts with: name, count
    pass


@mcp.tool()
async def add_document(
    title: str,
    content: str,
    category: str,
    tags: list[str] | None = None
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
    # TODO: Implement document creation
    # 1. Generate a unique document ID
    # 2. Create the document in Cosmos DB
    # 3. Index the document in Azure AI Search
    # 4. Return the created document
    pass


# --- Resources ---

@mcp.resource("knowledge://documents/{category}")
async def list_documents_by_category(category: str) -> str:
    """List all documents in a specific category.
    
    Returns a formatted list of documents for the LLM to reference.
    """
    # TODO: Query Cosmos DB for documents in the given category
    # Format as Markdown list with: title, ID, tags, snippet
    pass


@mcp.resource("knowledge://stats")
async def knowledge_stats() -> str:
    """Returns statistics about the knowledge base.
    
    Provides an overview of the knowledge base contents.
    """
    # TODO: Query Cosmos DB for aggregate statistics
    # Return: total documents, categories with counts, last updated date
    pass


# --- Prompts ---

@mcp.prompt()
def knowledge_qa(topic: str) -> str:
    """Prompt template for Q&A with the knowledge base.
    
    Args:
        topic: The topic or area to focus questions on
    """
    # TODO: Return a comprehensive prompt template that instructs the LLM to:
    # 1. Use search_knowledge to find relevant documents
    # 2. Use get_document for detailed content when needed
    # 3. Synthesize answers with citations (document IDs)
    # 4. Note any gaps in available knowledge
    pass


if __name__ == "__main__":
    mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
