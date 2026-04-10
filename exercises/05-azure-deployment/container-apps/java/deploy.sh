#!/usr/bin/env bash
set -euo pipefail

###############################################################################
# Deploy MCP Server (Java / Spring Boot) to Azure Container Apps
#
# Prerequisites:
#   - Azure CLI installed and logged in (az login)
#   - Docker (optional, az acr build handles remote builds)
###############################################################################

# ── Configuration ────────────────────────────────────────────────────────────
RESOURCE_GROUP="${RESOURCE_GROUP:-mcp-workshop-rg}"
LOCATION="${LOCATION:-japaneast}"
ACR_NAME="${ACR_NAME:-mcpworkshopacr}"
APP_NAME="${APP_NAME:-mcp-server-java}"
ENVIRONMENT_NAME="${ENVIRONMENT_NAME:-mcp-workshop-env}"
IMAGE_TAG="${IMAGE_TAG:-latest}"
CONTAINER_PORT=8080

# ── Helper Functions ─────────────────────────────────────────────────────────
log()   { echo "▶ $*"; }
ok()    { echo "✅ $*"; }
fail()  { echo "❌ $*" >&2; exit 1; }

# ── Pre-flight Checks ───────────────────────────────────────────────────────
command -v az >/dev/null 2>&1 || fail "Azure CLI (az) is not installed."
az account show >/dev/null 2>&1 || fail "Not logged in to Azure. Run 'az login' first."

log "Deploying MCP Server (Java) to Azure Container Apps"
log "  Resource Group : ${RESOURCE_GROUP}"
log "  Location       : ${LOCATION}"
log "  ACR            : ${ACR_NAME}"
log "  App Name       : ${APP_NAME}"
log "  Environment    : ${ENVIRONMENT_NAME}"
echo ""

# ── Step 1: Resource Group ───────────────────────────────────────────────────
log "Creating resource group (if not exists)..."
az group create \
  --name "${RESOURCE_GROUP}" \
  --location "${LOCATION}" \
  --output none
ok "Resource group '${RESOURCE_GROUP}' ready"

# ── Step 2: Azure Container Registry ────────────────────────────────────────
log "Creating Azure Container Registry (if not exists)..."
az acr create \
  --resource-group "${RESOURCE_GROUP}" \
  --name "${ACR_NAME}" \
  --sku Basic \
  --admin-enabled true \
  --output none 2>/dev/null || ok "ACR '${ACR_NAME}' already exists"
ok "ACR '${ACR_NAME}' ready"

# ── Step 3: Build and Push Container Image ───────────────────────────────────
IMAGE="${ACR_NAME}.azurecr.io/${APP_NAME}:${IMAGE_TAG}"
log "Building and pushing container image via ACR Build..."
az acr build \
  --registry "${ACR_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --image "${APP_NAME}:${IMAGE_TAG}" \
  --file Dockerfile \
  . \
  --output none
ok "Image '${IMAGE}' built and pushed"

# ── Step 4: Container Apps Environment ───────────────────────────────────────
log "Creating Container Apps environment (if not exists)..."
az containerapp env create \
  --name "${ENVIRONMENT_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --location "${LOCATION}" \
  --output none 2>/dev/null || ok "Environment '${ENVIRONMENT_NAME}' already exists"
ok "Container Apps environment '${ENVIRONMENT_NAME}' ready"

# ── Step 5: Retrieve ACR Credentials ────────────────────────────────────────
log "Retrieving ACR credentials..."
ACR_USERNAME=$(az acr credential show --name "${ACR_NAME}" --query "username" -o tsv)
ACR_PASSWORD=$(az acr credential show --name "${ACR_NAME}" --query "passwords[0].value" -o tsv)

# ── Step 6: Deploy Container App ────────────────────────────────────────────
log "Deploying container app..."
EXISTING_APP=$(az containerapp show \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --query "name" -o tsv 2>/dev/null || true)

if [ -n "${EXISTING_APP}" ]; then
  log "Updating existing container app..."
  az containerapp update \
    --name "${APP_NAME}" \
    --resource-group "${RESOURCE_GROUP}" \
    --image "${IMAGE}" \
    --output none
else
  log "Creating new container app..."
  az containerapp create \
    --name "${APP_NAME}" \
    --resource-group "${RESOURCE_GROUP}" \
    --environment "${ENVIRONMENT_NAME}" \
    --image "${IMAGE}" \
    --registry-server "${ACR_NAME}.azurecr.io" \
    --registry-username "${ACR_USERNAME}" \
    --registry-password "${ACR_PASSWORD}" \
    --target-port "${CONTAINER_PORT}" \
    --ingress external \
    --min-replicas 0 \
    --max-replicas 3 \
    --cpu 1.0 \
    --memory 2.0Gi \
    --env-vars "MCP_TRANSPORT=streamable-http" "SPRING_PROFILES_ACTIVE=azure" \
    --output none
fi
ok "Container app '${APP_NAME}' deployed"

# ── Step 7: Configure Secrets (optional GITHUB_TOKEN) ───────────────────────
if [ -n "${GITHUB_TOKEN:-}" ]; then
  log "Setting GITHUB_TOKEN as a container app secret..."
  az containerapp secret set \
    --name "${APP_NAME}" \
    --resource-group "${RESOURCE_GROUP}" \
    --secrets "github-token=${GITHUB_TOKEN}" \
    --output none

  az containerapp update \
    --name "${APP_NAME}" \
    --resource-group "${RESOURCE_GROUP}" \
    --set-env-vars "GITHUB_TOKEN=secretref:github-token" \
    --output none
  ok "GITHUB_TOKEN secret configured"
else
  log "⚠️  GITHUB_TOKEN not set. Set it later with:"
  echo "   az containerapp secret set --name ${APP_NAME} --resource-group ${RESOURCE_GROUP} --secrets 'github-token=<YOUR_TOKEN>'"
  echo "   az containerapp update --name ${APP_NAME} --resource-group ${RESOURCE_GROUP} --set-env-vars 'GITHUB_TOKEN=secretref:github-token'"
fi

# ── Step 8: Get Deployed URL ────────────────────────────────────────────────
FQDN=$(az containerapp show \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --query "properties.configuration.ingress.fqdn" -o tsv)

echo ""
echo "════════════════════════════════════════════════════════════════"
ok "Deployment complete!"
echo ""
echo "  🌐 App URL  : https://${FQDN}"
echo "  🔌 MCP URL  : https://${FQDN}/mcp"
echo ""
echo "  Test with:"
echo "    curl https://${FQDN}/actuator/health"
echo ""
echo "  Add to MCP client config:"
echo "    {"
echo "      \"mcpServers\": {"
echo "        \"github-issues\": {"
echo "          \"url\": \"https://${FQDN}/mcp\""
echo "        }"
echo "      }"
echo "    }"
echo "════════════════════════════════════════════════════════════════"
