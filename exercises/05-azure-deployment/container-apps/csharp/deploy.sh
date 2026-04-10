#!/usr/bin/env bash
set -euo pipefail

# ──────────────────────────────────────────────
# Configuration
# ──────────────────────────────────────────────
RESOURCE_GROUP="${RESOURCE_GROUP:-mcp-server-rg}"
LOCATION="${LOCATION:-eastus}"
ACR_NAME="${ACR_NAME:-mcpserveracr}"
APP_NAME="${APP_NAME:-github-issues-mcp-csharp}"
ENVIRONMENT_NAME="${ENVIRONMENT_NAME:-mcp-server-env}"
IMAGE_TAG="${IMAGE_TAG:-latest}"
CONTAINER_PORT=8080

# ──────────────────────────────────────────────
# Helpers
# ──────────────────────────────────────────────
log()  { echo "▶ $*"; }
ok()   { echo "✔ $*"; }
fail() { echo "✖ $*" >&2; exit 1; }

# ──────────────────────────────────────────────
# Pre-flight checks
# ──────────────────────────────────────────────
command -v az >/dev/null 2>&1 || fail "Azure CLI is not installed. See https://aka.ms/install-azure-cli"
az account show >/dev/null 2>&1 || fail "Not logged in to Azure. Run 'az login' first."

log "Deploying C# MCP server to Azure Container Apps"
log "  Resource Group : $RESOURCE_GROUP"
log "  Location       : $LOCATION"
log "  ACR            : $ACR_NAME"
log "  App Name       : $APP_NAME"
log "  Port           : $CONTAINER_PORT"
echo ""

# ──────────────────────────────────────────────
# 1. Resource Group
# ──────────────────────────────────────────────
log "Creating resource group..."
az group create \
  --name "$RESOURCE_GROUP" \
  --location "$LOCATION" \
  --output none
ok "Resource group ready"

# ──────────────────────────────────────────────
# 2. Azure Container Registry
# ──────────────────────────────────────────────
log "Creating Azure Container Registry..."
az acr create \
  --resource-group "$RESOURCE_GROUP" \
  --name "$ACR_NAME" \
  --sku Basic \
  --admin-enabled true \
  --output none 2>/dev/null || ok "ACR already exists"
ok "ACR ready"

# ──────────────────────────────────────────────
# 3. Build & push container image
# ──────────────────────────────────────────────
log "Building and pushing container image via ACR..."
az acr build \
  --registry "$ACR_NAME" \
  --image "${APP_NAME}:${IMAGE_TAG}" \
  --file Dockerfile \
  . \
  --output none
ok "Image pushed to ${ACR_NAME}.azurecr.io/${APP_NAME}:${IMAGE_TAG}"

# ──────────────────────────────────────────────
# 4. Container Apps environment
# ──────────────────────────────────────────────
log "Creating Container Apps environment..."
az containerapp env create \
  --name "$ENVIRONMENT_NAME" \
  --resource-group "$RESOURCE_GROUP" \
  --location "$LOCATION" \
  --output none 2>/dev/null || ok "Environment already exists"
ok "Container Apps environment ready"

# ──────────────────────────────────────────────
# 5. Get ACR credentials
# ──────────────────────────────────────────────
log "Retrieving ACR credentials..."
ACR_LOGIN_SERVER=$(az acr show --name "$ACR_NAME" --query loginServer -o tsv)
ACR_USERNAME=$(az acr credential show --name "$ACR_NAME" --query username -o tsv)
ACR_PASSWORD=$(az acr credential show --name "$ACR_NAME" --query "passwords[0].value" -o tsv)
ok "ACR credentials retrieved"

# ──────────────────────────────────────────────
# 6. Deploy / update Container App
# ──────────────────────────────────────────────
log "Deploying container app..."
if az containerapp show --name "$APP_NAME" --resource-group "$RESOURCE_GROUP" >/dev/null 2>&1; then
  log "Updating existing container app..."
  az containerapp update \
    --name "$APP_NAME" \
    --resource-group "$RESOURCE_GROUP" \
    --image "${ACR_LOGIN_SERVER}/${APP_NAME}:${IMAGE_TAG}" \
    --output none
else
  log "Creating new container app..."
  az containerapp create \
    --name "$APP_NAME" \
    --resource-group "$RESOURCE_GROUP" \
    --environment "$ENVIRONMENT_NAME" \
    --image "${ACR_LOGIN_SERVER}/${APP_NAME}:${IMAGE_TAG}" \
    --target-port "$CONTAINER_PORT" \
    --ingress external \
    --registry-server "$ACR_LOGIN_SERVER" \
    --registry-username "$ACR_USERNAME" \
    --registry-password "$ACR_PASSWORD" \
    --env-vars "ASPNETCORE_URLS=http://+:${CONTAINER_PORT}" \
    --min-replicas 0 \
    --max-replicas 3 \
    --output none
fi
ok "Container app deployed"

# ──────────────────────────────────────────────
# 7. Set GITHUB_TOKEN secret
# ──────────────────────────────────────────────
if [ -n "${GITHUB_TOKEN:-}" ]; then
  log "Setting GITHUB_TOKEN secret..."
  az containerapp secret set \
    --name "$APP_NAME" \
    --resource-group "$RESOURCE_GROUP" \
    --secrets "github-token=${GITHUB_TOKEN}" \
    --output none
  az containerapp update \
    --name "$APP_NAME" \
    --resource-group "$RESOURCE_GROUP" \
    --set-env-vars "GITHUB_TOKEN=secretref:github-token" \
    --output none
  ok "GITHUB_TOKEN secret configured"
else
  log "⚠ GITHUB_TOKEN not set — skipping secret configuration"
fi

# ──────────────────────────────────────────────
# 8. Output results
# ──────────────────────────────────────────────
FQDN=$(az containerapp show \
  --name "$APP_NAME" \
  --resource-group "$RESOURCE_GROUP" \
  --query "properties.configuration.ingress.fqdn" \
  -o tsv)

echo ""
echo "════════════════════════════════════════════"
echo "  Deployment complete!"
echo "════════════════════════════════════════════"
echo "  URL : https://${FQDN}"
echo ""
echo "  Test with:"
echo "    curl https://${FQDN}/mcp"
echo ""
echo "  VS Code MCP config:"
echo "    {"
echo "      \"servers\": {"
echo "        \"github-issues-csharp-remote\": {"
echo "          \"type\": \"http\","
echo "          \"url\": \"https://${FQDN}/mcp\""
echo "        }"
echo "      }"
echo "    }"
echo "════════════════════════════════════════════"
