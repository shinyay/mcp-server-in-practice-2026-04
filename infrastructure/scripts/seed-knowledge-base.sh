#!/bin/bash
# =============================================================================
# Seed Knowledge Base with Sample Data
# =============================================================================
# This script retrieves deployed resource endpoints and runs the Python
# seed script to populate Cosmos DB and AI Search with sample documents.
#
# Prerequisites:
#   - Azure CLI installed and authenticated
#   - Resources deployed via setup-azure.sh
#   - Python 3.x installed with required dependencies
#
# Usage:
#   ./seed-knowledge-base.sh [RESOURCE_GROUP] [BASE_NAME]
#
# Arguments:
#   RESOURCE_GROUP  Name of the Azure resource group (default: mcp-workshop-rg)
#   BASE_NAME       Base name prefix used during deployment (default: mcpworkshop)
# =============================================================================
set -euo pipefail

RESOURCE_GROUP="${1:-mcp-workshop-rg}"
BASE_NAME="${2:-mcpworkshop}"

echo "📚 Seeding knowledge base with sample data..."

# Get endpoints from deployed resources
export AZURE_SEARCH_ENDPOINT=$(az search service show \
  --name "${BASE_NAME}-search" \
  --resource-group "$RESOURCE_GROUP" \
  --query "hostName" -o tsv 2>/dev/null | xargs -I{} echo "https://{}")

export COSMOS_DB_ENDPOINT=$(az cosmosdb show \
  --name "${BASE_NAME}-cosmos" \
  --resource-group "$RESOURCE_GROUP" \
  --query "documentEndpoint" -o tsv)

echo "   Search: $AZURE_SEARCH_ENDPOINT"
echo "   Cosmos: $COSMOS_DB_ENDPOINT"

# Run seed script
cd "$(dirname "$0")/../../exercises/06-knowledge-base-rag/sample-data"
python seed-data.py

echo ""
echo "✅ Knowledge base seeded successfully!"
