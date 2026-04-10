"""Seed script for populating the knowledge base.

Usage:
    python seed-data.py

Requires:
    - Azure CLI logged in (az login)
    - AZURE_SEARCH_ENDPOINT and COSMOS_DB_ENDPOINT environment variables set
"""
import json
import os
from pathlib import Path
from azure.identity import DefaultAzureCredential
from azure.cosmos import CosmosClient
from azure.search.documents import SearchClient
from azure.search.documents.indexes import SearchIndexClient
from azure.search.documents.indexes.models import (
    SearchIndex, SimpleField, SearchableField, SearchFieldDataType
)

# Configuration
SEARCH_ENDPOINT = os.environ["AZURE_SEARCH_ENDPOINT"]
INDEX_NAME = os.environ.get("AZURE_SEARCH_INDEX", "knowledge-index")
COSMOS_ENDPOINT = os.environ["COSMOS_DB_ENDPOINT"]
DB_NAME = os.environ.get("COSMOS_DB_DATABASE", "knowledge-db")
CONTAINER_NAME = os.environ.get("COSMOS_DB_CONTAINER", "documents")

credential = DefaultAzureCredential()

def create_search_index():
    """Create the Azure AI Search index if it doesn't exist."""
    index_client = SearchIndexClient(SEARCH_ENDPOINT, credential)
    
    fields = [
        SimpleField(name="id", type=SearchFieldDataType.String, key=True),
        SearchableField(name="title", type=SearchFieldDataType.String),
        SearchableField(name="content", type=SearchFieldDataType.String),
        SimpleField(name="category", type=SearchFieldDataType.String, filterable=True, facetable=True),
        SearchableField(name="tags", type=SearchFieldDataType.Collection(SearchFieldDataType.String), filterable=True),
    ]
    
    index = SearchIndex(name=INDEX_NAME, fields=fields)
    index_client.create_or_update_index(index)
    print(f"✅ Search index '{INDEX_NAME}' created/updated")

def seed_cosmos_db(documents):
    """Upload documents to Cosmos DB."""
    client = CosmosClient(COSMOS_ENDPOINT, credential)
    database = client.create_database_if_not_exists(DB_NAME)
    container = database.create_container_if_not_exists(CONTAINER_NAME, partition_key="/category")
    
    for doc in documents:
        container.upsert_item(doc)
        print(f"  📄 Uploaded: {doc['title']}")
    
    print(f"✅ {len(documents)} documents uploaded to Cosmos DB")

def seed_search_index(documents):
    """Index documents in Azure AI Search."""
    search_client = SearchClient(SEARCH_ENDPOINT, INDEX_NAME, credential)
    
    search_docs = [
        {
            "id": doc["id"],
            "title": doc["title"],
            "content": doc["content"],
            "category": doc["category"],
            "tags": doc.get("tags", []),
        }
        for doc in documents
    ]
    
    result = search_client.upload_documents(search_docs)
    succeeded = sum(1 for r in result if r.succeeded)
    print(f"✅ {succeeded}/{len(search_docs)} documents indexed in Azure AI Search")

def main():
    # Load documents from JSON files
    docs_dir = Path(__file__).parent / "documents"
    documents = []
    for json_file in sorted(docs_dir.glob("*.json")):
        with open(json_file) as f:
            documents.append(json.load(f))
    
    print(f"📚 Found {len(documents)} documents to seed\n")
    
    # Create search index
    create_search_index()
    
    # Seed data
    seed_cosmos_db(documents)
    seed_search_index(documents)
    
    print(f"\n🎉 Knowledge base seeded successfully!")

if __name__ == "__main__":
    main()
