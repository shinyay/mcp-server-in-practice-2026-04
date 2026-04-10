#!/bin/bash
# =============================================================================
# Setup Azure Resources for MCP Workshop
# =============================================================================
# This script creates an Azure resource group and deploys the Bicep
# infrastructure template for the MCP Server workshop environment.
#
# Prerequisites:
#   - Azure CLI installed and authenticated (az login)
#   - GITHUB_TOKEN environment variable set
#
# Usage:
#   ./setup-azure.sh [RESOURCE_GROUP] [LOCATION] [BASE_NAME]
#
# Arguments:
#   RESOURCE_GROUP  Name of the Azure resource group (default: mcp-workshop-rg)
#   LOCATION        Azure region for deployment (default: japaneast)
#   BASE_NAME       Base name prefix for all resources (default: mcpworkshop)
# =============================================================================
set -euo pipefail

RESOURCE_GROUP="${1:-mcp-workshop-rg}"
LOCATION="${2:-japaneast}"
BASE_NAME="${3:-mcpworkshop}"

echo "🚀 Setting up Azure resources for MCP Workshop"
echo "   Resource Group: $RESOURCE_GROUP"
echo "   Location: $LOCATION"
echo "   Base Name: $BASE_NAME"
echo ""

# Validate that GITHUB_TOKEN is set
if [ -z "${GITHUB_TOKEN:-}" ]; then
  echo "❌ Error: GITHUB_TOKEN environment variable is not set"
  echo "   Export it with: export GITHUB_TOKEN=ghp_your_token_here"
  exit 1
fi

# Create resource group
echo "📦 Creating resource group..."
az group create --name "$RESOURCE_GROUP" --location "$LOCATION" --output none

# Deploy Bicep template
echo "🏗️  Deploying infrastructure (this may take 5-10 minutes)..."
az deployment group create \
  --resource-group "$RESOURCE_GROUP" \
  --template-file "$(dirname "$0")/../bicep/main.bicep" \
  --parameters baseName="$BASE_NAME" \
  --parameters githubToken="$GITHUB_TOKEN" \
  --output none

# Get outputs
echo ""
echo "✅ Deployment complete!"
echo ""
echo "📋 Resource Details:"
az deployment group show \
  --resource-group "$RESOURCE_GROUP" \
  --name "main" \
  --query "properties.outputs" \
  --output table 2>/dev/null || echo "  (run 'az deployment group show' to see outputs)"

echo ""
echo "🎉 Azure setup complete! Next steps:"
echo "   1. Run 'infrastructure/scripts/seed-knowledge-base.sh' to populate sample data"
echo "   2. Build and deploy your MCP server to Container Apps"
