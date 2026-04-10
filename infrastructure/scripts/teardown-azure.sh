#!/bin/bash
# =============================================================================
# Teardown Azure Resources for MCP Workshop
# =============================================================================
# This script deletes the Azure resource group and all resources within it.
# The deletion runs asynchronously in the background.
#
# Usage:
#   ./teardown-azure.sh [RESOURCE_GROUP]
#
# Arguments:
#   RESOURCE_GROUP  Name of the Azure resource group (default: mcp-workshop-rg)
# =============================================================================
set -euo pipefail

RESOURCE_GROUP="${1:-mcp-workshop-rg}"

echo "⚠️  WARNING: This will DELETE all resources in resource group '$RESOURCE_GROUP'"
echo ""
read -p "Are you sure? (yes/no): " confirm

if [ "$confirm" != "yes" ]; then
  echo "❌ Cancelled."
  exit 0
fi

echo "🗑️  Deleting resource group '$RESOURCE_GROUP'..."
az group delete --name "$RESOURCE_GROUP" --yes --no-wait

echo "✅ Resource group deletion initiated (runs in background)"
echo "   Monitor: az group show -n $RESOURCE_GROUP --query provisioningState"
