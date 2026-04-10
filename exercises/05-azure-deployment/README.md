# Module 6: Deploying MCP Servers on Azure

> **Duration:** ~90 minutes (50 min hands-on + 30 min demos + 10 min discussion)

Deploy MCP servers to Azure using three different hosting options. You will get hands-on experience with Azure Container Apps and see demonstrations of Azure Functions and AKS.

## Prerequisites

- Azure CLI installed and logged in (`az login`)
- An active Azure subscription
- A working MCP server from previous exercises (Python or Java)
- Docker Desktop (optional — ACR Build can build remotely)

```bash
# Verify prerequisites
az account show --query "{subscription: name, user: user.name}" -o table
az provider register --namespace Microsoft.App --wait
az provider register --namespace Microsoft.OperationalInsights --wait
```

---

## Part A: Azure Container Apps (Hands-On — 50 min)

Container Apps is the **recommended** approach for deploying MCP servers on Azure. It supports long-lived HTTP connections required by Streamable HTTP transport, scales to zero to minimize cost, and requires minimal infrastructure configuration.

### Step 1: Review the Dockerfile (5 min)

Examine the Dockerfile for your language:

- **Python:** `container-apps/python/Dockerfile`
- **Java:** `container-apps/java/Dockerfile`

Key points to note:
- Multi-stage build (Java) for smaller images
- Health check configuration for container orchestration
- Port exposure matching the MCP server configuration

### Step 2: Prepare Your Application (5 min)

Copy your MCP server code from the previous exercise into the appropriate language directory:

```bash
# Python example
cp ../03-streamable-http-transport/python/server.py container-apps/python/
cp ../03-streamable-http-transport/python/pyproject.toml container-apps/python/

# Java example
cp -r ../03-streamable-http-transport/java/src container-apps/java/
cp ../03-streamable-http-transport/java/pom.xml container-apps/java/
```

### Step 3: Configure Deployment Variables (5 min)

Edit the deployment script or set environment variables:

```bash
export RESOURCE_GROUP="mcp-workshop-rg"
export LOCATION="japaneast"
export ACR_NAME="mcpworkshopacr$(openssl rand -hex 3)"  # Must be globally unique
export APP_NAME="mcp-server-python"  # or mcp-server-java
export ENVIRONMENT_NAME="mcp-workshop-env"
```

### Step 4: Deploy (15 min)

Run the deployment script:

```bash
# Python
cd container-apps/python
chmod +x deploy.sh
./deploy.sh

# Java
cd container-apps/java
chmod +x deploy.sh
./deploy.sh
```

The script will:
1. Create a resource group
2. Create an Azure Container Registry
3. Build and push the container image
4. Create a Container Apps environment
5. Deploy the container app with external ingress
6. Output the deployed URL

### Step 5: Verify Deployment (10 min)

```bash
# Check the health endpoint
curl https://<YOUR_APP_URL>/health

# Test MCP initialize request
curl -X POST https://<YOUR_APP_URL>/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "initialize",
    "params": {
      "protocolVersion": "2025-03-26",
      "capabilities": {},
      "clientInfo": {"name": "test-client", "version": "1.0.0"}
    }
  }'

# List available tools
curl -X POST https://<YOUR_APP_URL>/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": 2, "method": "tools/list"}'
```

### Step 6: Connect an MCP Client (10 min)

Add your deployed server to an MCP client configuration:

```json
{
  "mcpServers": {
    "github-issues-azure": {
      "url": "https://<YOUR_APP_URL>/mcp"
    }
  }
}
```

Verify the tools are listed and functional from the client.

---

## Part B: Azure Functions (Demo — 15 min)

> ⚠️ **Important Limitation:** Azure Functions have request timeout constraints (230 seconds on Consumption plan) and do not natively support Server-Sent Events. This makes them suitable only for **simple, stateless, tool-only MCP servers** that use basic JSON-RPC request/response patterns.

### Overview

Review the Azure Functions implementation in `functions/python/`:

- `function_app.py` — MCP JSON-RPC handler as an HTTP-triggered function
- `host.json` — Azure Functions host configuration
- `requirements.txt` — Python dependencies

### Key Points

1. **No SSE support** — Functions use request/response only, so features like streaming notifications are not available
2. **Timeout limits** — Consumption plan has a 5-minute max; Premium plan extends to 60 minutes
3. **Cold starts** — First request after idle may take several seconds
4. **Cost efficient** — Pay only for execution time; excellent for low-traffic scenarios

### Deployment (Demo)

```bash
# Create a Function App
az functionapp create \
  --resource-group mcp-workshop-rg \
  --consumption-plan-location japaneast \
  --runtime python \
  --runtime-version 3.12 \
  --functions-version 4 \
  --name mcp-functions-demo \
  --storage-account mcpworkshopstorage

# Deploy the function
cd functions/python
func azure functionapp publish mcp-functions-demo
```

---

## Part C: Azure Kubernetes Service (Demo — 15 min)

> AKS provides the most control and is suited for **enterprise deployments** where you need custom networking, service mesh, advanced scaling policies, or multi-service architectures.

### Overview

Review the Kubernetes manifests in `aks/k8s-manifests/`:

- `deployment.yaml` — Pod spec with health probes, resource limits, and config injection
- `service.yaml` — ClusterIP Service (port 80 → 8000)
- `ingress.yaml` — Ingress with TLS termination via nginx

### Key Points

1. **Full control** — Custom networking, RBAC, pod security policies
2. **Service mesh ready** — Integrate with Istio, Linkerd, or Open Service Mesh
3. **Multi-service** — Run multiple MCP servers in a single cluster
4. **Higher complexity** — Requires Kubernetes expertise and ongoing cluster management
5. **Cost** — Cluster runs continuously (no scale-to-zero for the control plane)

### Deployment (Demo)

```bash
# Create AKS cluster
az aks create \
  --resource-group mcp-workshop-rg \
  --name mcp-workshop-aks \
  --node-count 2 \
  --node-vm-size Standard_B2s \
  --generate-ssh-keys

# Get credentials
az aks get-credentials --resource-group mcp-workshop-rg --name mcp-workshop-aks

# Apply manifests
kubectl apply -f aks/k8s-manifests/
```

---

## Part D: Comparison Discussion (10 min)

| Aspect | Container Apps | Functions | AKS |
|---|---|---|---|
| **Best For** | Most MCP servers | Simple, low-traffic tools | Enterprise / multi-service |
| **Streamable HTTP** | ✅ Full support | ❌ Request/response only | ✅ Full support |
| **Scale to Zero** | ✅ Yes | ✅ Yes | ❌ No (control plane always on) |
| **Cold Start** | ~2-5s | ~3-10s | N/A (always warm) |
| **Setup Complexity** | Low | Low | High |
| **Cost (Low Traffic)** | $ | $ | $$$ |
| **Cost (High Traffic)** | $$ | $$$ | $$ |
| **Max Timeout** | Unlimited | 5-60 min | Unlimited |
| **Custom Networking** | Limited | Limited | Full control |

### Discussion Questions

1. Which deployment option would you choose for a team of 5 developers using MCP tools daily?
2. How would you handle authentication for a production MCP server?
3. What monitoring and observability would you add?

---

## Cleanup

Remove all Azure resources created during this exercise:

```bash
# Delete the entire resource group (removes all resources inside)
az group delete --name mcp-workshop-rg --yes --no-wait
```

---

## Troubleshooting

### Container Apps

| Issue | Solution |
|---|---|
| Image build fails | Check Dockerfile path and context with `az acr build --debug` |
| App not responding | Check logs: `az containerapp logs show --name <app> -g <rg>` |
| 502 Bad Gateway | Verify `--target-port` matches your app's listening port |
| Scale issues | Check min/max replicas: `az containerapp show --name <app> -g <rg>` |

### Azure Functions

| Issue | Solution |
|---|---|
| Timeout errors | Switch to Premium plan or use Container Apps |
| Cold start latency | Enable "Always On" (requires App Service plan) |
| Missing dependencies | Verify `requirements.txt` and run `pip install -r requirements.txt` |

### AKS

| Issue | Solution |
|---|---|
| Pod CrashLoopBackOff | Check logs: `kubectl logs <pod>` |
| Service unreachable | Verify service selector matches pod labels |
| Ingress not working | Check ingress controller is installed: `kubectl get pods -n ingress-nginx` |
