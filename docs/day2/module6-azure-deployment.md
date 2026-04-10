# Module 6: Deploy to Azure

> **Duration:** 90 minutes | **Type:** Hands-on Lab + Demo

## Learning Objectives

After completing this module, participants will be able to:

- Evaluate Azure deployment options for MCP servers and choose the right one
- Deploy an MCP server to Azure Container Apps with auto-scaling and HTTPS
- Explain how Azure Functions and AKS work for MCP hosting (via demos)
- Configure Azure Managed Identity for passwordless access to Azure services
- Automate deployments with Bicep templates and GitHub Actions

---

## Module Overview

```
Module 6 — Deploy to Azure (90 min)
│
├─ 6.1  Azure Deployment Overview           (10 min) — Lecture
├─ 6.2  Azure Container Apps                (30 min) — Hands-on Lab ★
├─ 6.3  Azure Functions                     (10 min) — Demo
├─ 6.4  Azure Kubernetes Service            (10 min) — Demo
├─ 6.5  Comparison: Apps vs Functions vs AKS (10 min) — Discussion
├─ 6.6  Azure Managed Identity              (10 min) — Lecture + Demo
└─ 6.7  Deployment Automation               (10 min) — Demo
```

> **★ Hands-on:** Section 6.2 is the primary lab. Participants will deploy their MCP server from Module 5 to Azure Container Apps. Sections 6.3–6.4 are instructor-led demos.

---

## 6.1 Azure Deployment Overview

### From Local to Cloud

In Module 5, we converted our MCP server from stdio to Streamable HTTP. Now it's a standard HTTP service — which means we can deploy it to any cloud platform that runs containers or HTTP endpoints.

```
Module 5 (local)                        Module 6 (Azure)

┌─────────────┐                         ┌─────────────┐
│   VS Code   │                         │   VS Code   │
│  ┌────────┐ │                         │  ┌────────┐ │
│  │ Copilot│ │                         │  │ Copilot│ │
│  └───┬────┘ │                         │  └───┬────┘ │
│      │HTTPS │                         │      │HTTPS │
└──────┼──────┘                         └──────┼──────┘
       │ localhost:8000                        │ Internet
┌──────┴──────┐                         ┌──────┴──────────────────┐
│  MCP Server │                         │        Azure           │
│  (local)    │                         │  ┌───────────────────┐ │
└──────┬──────┘                         │  │  Container Apps   │ │
       │                                │  │  / Functions      │ │
  ┌────┴────┐                           │  │  / AKS            │ │
  │ GitHub  │                           │  └────────┬──────────┘ │
  │   API   │                           │           │            │
  └─────────┘                           │  ┌────────┴──────────┐ │
                                        │  │ Cosmos DB / AI    │ │
                                        │  │ Search / Key Vault│ │
                                        │  └───────────────────┘ │
                                        └────────────────────────┘
```

### Why Azure for MCP Servers?

| Capability | How Azure Helps |
|---|---|
| **Long-lived HTTP** | Container Apps supports Streamable HTTP with SSE natively |
| **Auto-scaling** | KEDA-based scaling, including scale-to-zero |
| **Managed Identity** | Passwordless auth to Cosmos DB, AI Search, Key Vault |
| **Custom domains + TLS** | Automatic HTTPS with managed certificates |
| **Global distribution** | 60+ regions, place servers near your data |
| **CI/CD integration** | GitHub Actions + Azure CLI for fully automated deploys |

### Three Hosting Options at a Glance

```
                    Simplicity ──────────────────► Control

   ┌──────────────┐    ┌──────────────┐    ┌──────────────┐
   │   Azure      │    │   Azure      │    │   Azure      │
   │  Functions   │    │  Container   │    │  Kubernetes  │
   │              │    │  Apps ★      │    │  Service     │
   │  Serverless  │    │  Serverless  │    │  Full K8s    │
   │  Functions   │    │  Containers  │    │  Cluster     │
   └──────────────┘    └──────────────┘    └──────────────┘
   Best for:           Best for:           Best for:
   Simple tools,       Most MCP servers,   Enterprise,
   low traffic         general purpose     multi-tenant

   ⚠️ No SSE support   ✅ Full Streamable   ✅ Full Streamable
                        HTTP support         HTTP support
```

> **💡 Recommendation:** Start with Azure Container Apps. It provides the best balance of simplicity and capability for MCP servers, with full Streamable HTTP support and scale-to-zero pricing.

---

## 6.2 Azure Container Apps (Hands-on Lab)

### Why Container Apps for MCP Servers?

Azure Container Apps is a **serverless container platform** built on Kubernetes (KEDA + Envoy) that abstracts away cluster management. It's the recommended option because it:

1. **Supports Streamable HTTP** — long-lived connections and SSE work natively
2. **Scales to zero** — no cost when idle (Consumption plan)
3. **Handles HTTPS automatically** — managed TLS certificates
4. **Requires minimal configuration** — no Kubernetes knowledge needed
5. **Includes built-in observability** — Log Analytics integration out of the box

### Architecture

```
┌──────────────────────────────────────────────────────────────┐
│                    Azure Container Apps                       │
│                                                              │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │              Container Apps Environment                  │ │
│  │                                                         │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │ │
│  │  │   Replica 1  │  │   Replica 2  │  │   Replica 3  │  │ │
│  │  │ ┌──────────┐ │  │ ┌──────────┐ │  │ ┌──────────┐ │  │ │
│  │  │ │MCP Server│ │  │ │MCP Server│ │  │ │MCP Server│ │  │ │
│  │  │ └──────────┘ │  │ └──────────┘ │  │ └──────────┘ │  │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘  │ │
│  │        ▲                  ▲                  ▲          │ │
│  │        └──────────────────┼──────────────────┘          │ │
│  │                    Envoy Load Balancer                   │ │
│  └─────────────────────────┬───────────────────────────────┘ │
│                            │                                 │
│                     ┌──────┴──────┐                          │
│                     │   Ingress   │ ← HTTPS + Custom Domain  │
│                     │  (managed)  │                          │
│                     └──────┬──────┘                          │
│                            │                                 │
│  ┌─────────────┐   ┌──────┴──────┐   ┌───────────────┐     │
│  │ Log         │   │  ACR        │   │ Managed       │     │
│  │ Analytics   │   │  (images)   │   │ Identity      │     │
│  └─────────────┘   └─────────────┘   └───────────────┘     │
└──────────────────────────────────────────────────────────────┘
```

### Step 1: Review the Dockerfile

Examine the Dockerfile for your language in the exercise files:

- **Python:** [`exercises/05-azure-deployment/container-apps/python/Dockerfile`](../../exercises/05-azure-deployment/container-apps/python/Dockerfile)
- **Java:** [`exercises/05-azure-deployment/container-apps/java/Dockerfile`](../../exercises/05-azure-deployment/container-apps/java/Dockerfile)

**Python Dockerfile:**

```dockerfile
FROM python:3.12-slim

WORKDIR /app

# Install uv for fast dependency management
RUN pip install --no-cache-dir uv

# Copy dependency file and install
COPY pyproject.toml .
RUN uv pip install --system --no-cache -r pyproject.toml 2>/dev/null \
    || uv pip install --system --no-cache fastmcp httpx python-dotenv uvicorn

# Copy application code
COPY . .

# Expose the MCP server port
EXPOSE 8000

# Health check for container orchestration
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD python -c "import httpx; httpx.get('http://localhost:8000/health')" || exit 1

# Run the MCP server with Streamable HTTP transport
CMD ["python", "server.py"]
```

**Java Dockerfile (multi-stage build):**

```dockerfile
FROM maven:3.9-eclipse-temurin-21-alpine AS build
WORKDIR /app
COPY pom.xml .
RUN mvn dependency:go-offline -q
COPY src ./src
RUN mvn package -DskipTests -q

FROM eclipse-temurin:21-jre-alpine
WORKDIR /app
COPY --from=build /app/target/*.jar app.jar
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
  CMD wget -q --spider http://localhost:8080/actuator/health || exit 1

ENTRYPOINT ["java", "-jar", "app.jar"]
```

> **📝 Key Dockerfile Practices for MCP Servers:**
> - Use `HEALTHCHECK` — Container Apps uses this to detect unhealthy replicas
> - Expose only the port your server listens on (8000 for Python, 8080 for Java)
> - Use multi-stage builds (Java) to keep images small (~200MB vs ~800MB)
> - Don't bake secrets into the image — inject them via environment variables

### Step 2: Configure Deployment Variables

Set environment variables before running the deploy script:

```bash
# Required — customize these for your deployment
export RESOURCE_GROUP="mcp-workshop-rg"
export LOCATION="japaneast"
export ACR_NAME="mcpworkshopacr$(openssl rand -hex 3)"  # Must be globally unique
export APP_NAME="mcp-server-python"                      # or mcp-server-java
export ENVIRONMENT_NAME="mcp-workshop-env"

# Optional — pass your GitHub token for the MCP server
export GITHUB_TOKEN="ghp_your_token_here"
```

### Step 3: Deploy with the Script

Run the deployment script from the exercise directory:

```bash
# Navigate to the exercise directory
cd exercises/05-azure-deployment/container-apps/python  # or java

# Make the script executable and run it
chmod +x deploy.sh
./deploy.sh
```

The [`deploy.sh`](../../exercises/05-azure-deployment/container-apps/python/deploy.sh) script performs these steps:

```
Step 1 → Create resource group
Step 2 → Create Azure Container Registry (ACR)
Step 3 → Build and push image via ACR Build (no local Docker needed!)
Step 4 → Create Container Apps environment
Step 5 → Retrieve ACR credentials
Step 6 → Deploy the container app with external ingress
Step 7 → Configure secrets (GITHUB_TOKEN)
Step 8 → Output the deployed URL
```

> **💡 No local Docker required!** The script uses `az acr build` which builds the container image remotely in Azure Container Registry. This works even from machines without Docker Desktop.

### Step 4: Verify the Deployment

```bash
# Get the deployed URL
FQDN=$(az containerapp show \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --query "properties.configuration.ingress.fqdn" -o tsv)

echo "App URL: https://${FQDN}"

# Test the health endpoint
curl https://${FQDN}/health

# Send an MCP initialize request
curl -X POST https://${FQDN}/mcp \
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
curl -X POST https://${FQDN}/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": 2, "method": "tools/list"}'
```

### Step 5: Connect from VS Code

Add the deployed server to your MCP client configuration:

```json
// .vscode/mcp.json or VS Code settings
{
  "mcpServers": {
    "github-issues-azure": {
      "url": "https://<YOUR_APP_FQDN>/mcp"
    }
  }
}
```

Then verify in VS Code:
1. Open Copilot Chat
2. Click the **🔧 Tools** icon
3. Confirm your deployed MCP server's tools appear
4. Try calling a tool to verify end-to-end connectivity

### Step 6: Configure Custom Domain + HTTPS

Container Apps provides automatic HTTPS with the default `*.azurecontainerapps.io` domain. For a custom domain:

```bash
# Add a custom domain (requires DNS CNAME setup first)
az containerapp hostname add \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --hostname "mcp.yourdomain.com"

# Bind a managed certificate (free, auto-renewed)
az containerapp hostname bind \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --hostname "mcp.yourdomain.com" \
  --environment "${ENVIRONMENT_NAME}" \
  --validation-method CNAME
```

### Step 7: Configure Auto-Scaling

The deploy script sets `--min-replicas 0 --max-replicas 3` by default. Customize scaling rules:

```bash
# Scale based on concurrent HTTP requests
az containerapp update \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --min-replicas 0 \
  --max-replicas 10 \
  --scale-rule-name "http-rule" \
  --scale-rule-type "http" \
  --scale-rule-http-concurrency 50

# Or keep at least one replica warm (avoid cold starts)
az containerapp update \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --min-replicas 1
```

```
                Auto-Scaling Behavior (KEDA)

Replicas
   5 │                    ┌────┐
   4 │                 ┌──┘    └──┐
   3 │              ┌──┘          └──┐
   2 │           ┌──┘                └──┐
   1 │        ┌──┘                      └──┐
   0 │────────┘  ← Scale-to-zero           └──────
     └──────────────────────────────────────────────► Time
      Idle    Traffic spike          Traffic drops
```

> **⏱️ Cold Start Note:** When scaling from 0 → 1, expect 2–5 seconds of startup latency. If this is unacceptable, set `--min-replicas 1` to keep one instance warm at all times (~$30/month).

### Step 8: View Logs and Monitor

```bash
# Stream real-time logs
az containerapp logs show \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --type console \
  --follow

# View system logs (scaling events, health checks)
az containerapp logs show \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  --type system

# Check current revision status
az containerapp revision list \
  --name "${APP_NAME}" \
  --resource-group "${RESOURCE_GROUP}" \
  -o table
```

---

## 6.3 Azure Functions (Demo)

> **⚠️ This section is a demo — follow along, no hands-on required.**

### Event-Driven Serverless for MCP

Azure Functions provides the simplest deployment model: just code and configuration. However, it has an important limitation for MCP servers.

### The Limitation: No SSE Support

```
Container Apps (full MCP):              Functions (limited MCP):

Client          Server                  Client          Server
  │  POST /mcp    │                       │  POST /mcp    │
  │───────────────►│                      │───────────────►│
  │  SSE stream    │                      │  JSON response │
  │◄═══════════════│ ← streaming          │◄───────────────│ ← single response
  │  event         │    notifications     │                │
  │◄═══════════════│    over time         │  POST /mcp     │
  │  event         │                      │───────────────►│ ← must poll
  │◄═══════════════│                      │  JSON response │
  │  ...           │                      │◄───────────────│
```

Azure Functions **cannot** maintain long-lived SSE connections, which means:
- ❌ No streaming notifications
- ❌ No server-initiated events
- ❌ No real-time progress updates
- ✅ Basic request/response tool calls **do work**

### When to Use Functions for MCP

| Use Case | Functions? | Why |
|---|---|---|
| Simple tool-only server (list issues, search docs) | ✅ Yes | Basic JSON-RPC works fine |
| Server with streaming notifications | ❌ No | No SSE support |
| Very low traffic (< 100 calls/day) | ✅ Yes | Cheapest option (free tier) |
| Server needing > 5 min processing | ❌ No | Consumption plan timeout |
| Quick prototype / proof-of-concept | ✅ Yes | Fastest to deploy |

### Example: Function App Code

See [`exercises/05-azure-deployment/functions/python/function_app.py`](../../exercises/05-azure-deployment/functions/python/function_app.py):

```python
import azure.functions as func
import json

app = func.FunctionApp()

@app.route(route="mcp", methods=["POST"], auth_level=func.AuthLevel.FUNCTION)
async def mcp_handler(req: func.HttpRequest) -> func.HttpResponse:
    """Handle MCP JSON-RPC requests (no SSE)."""
    body = req.get_json()
    method = body.get("method", "")
    request_id = body.get("id")

    if method == "initialize":
        result = {
            "protocolVersion": "2025-03-26",
            "capabilities": {"tools": {"listChanged": False}},
            "serverInfo": {"name": "mcp-functions", "version": "1.0.0"},
        }
    elif method == "tools/list":
        result = {"tools": [
            {
                "name": "list_issues",
                "description": "List issues in a GitHub repository",
                "inputSchema": {
                    "type": "object",
                    "properties": {
                        "owner": {"type": "string"},
                        "repo": {"type": "string"},
                    },
                    "required": ["owner", "repo"],
                },
            }
        ]}
    elif method == "tools/call":
        tool_name = body.get("params", {}).get("name", "")
        result = {"content": [
            {"type": "text", "text": f"Tool {tool_name} called (implement me!)"}
        ]}
    else:
        return func.HttpResponse(
            json.dumps({"jsonrpc": "2.0", "id": request_id,
                        "error": {"code": -32601, "message": f"Method not found: {method}"}}),
            mimetype="application/json", status_code=200,
        )

    return func.HttpResponse(
        json.dumps({"jsonrpc": "2.0", "id": request_id, "result": result}),
        mimetype="application/json", status_code=200,
    )
```

### Demo: Deploy to Azure Functions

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
cd exercises/05-azure-deployment/functions/python
func azure functionapp publish mcp-functions-demo

# Test it
curl -X POST "https://mcp-functions-demo.azurewebsites.net/mcp?code=<FUNCTION_KEY>" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}'
```

---

## 6.4 Azure Kubernetes Service (Demo)

> **⚠️ This section is a demo — follow along, no hands-on required.**

### Enterprise-Grade MCP with AKS

AKS provides a full Kubernetes cluster — maximum control and flexibility, but also maximum complexity. Choose AKS when you need enterprise features that Container Apps doesn't offer.

### MCP Gateway Pattern

For enterprise deployments, use an **MCP Gateway** that routes requests to multiple specialized MCP servers:

```
┌─────────────────────────────────────────────────────────────┐
│                     AKS Cluster                              │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐    │
│  │              Ingress Controller (nginx)              │    │
│  │         TLS termination + rate limiting              │    │
│  └───────────────────┬─────────────────────────────────┘    │
│                      │                                      │
│  ┌───────────────────┴─────────────────────────────────┐    │
│  │              MCP Gateway Service                     │    │
│  │    Route by tool name → appropriate MCP server      │    │
│  └──┬──────────────┬──────────────────┬────────────────┘    │
│     │              │                  │                      │
│  ┌──┴───────┐  ┌───┴────────┐  ┌─────┴──────┐              │
│  │ GitHub   │  │ Knowledge  │  │ DevOps     │              │
│  │ Issues   │  │ Base RAG   │  │ Pipelines  │              │
│  │ MCP      │  │ MCP        │  │ MCP        │              │
│  │ Server   │  │ Server     │  │ Server     │              │
│  └──────────┘  └────────────┘  └────────────┘              │
│     2 pods        3 pods          2 pods                    │
│                                                             │
│  ┌───────────┐  ┌────────────┐  ┌───────────────┐          │
│  │ ConfigMap │  │  Secrets   │  │ Persistent    │          │
│  │           │  │ (K8s/AKV)  │  │ Volumes       │          │
│  └───────────┘  └────────────┘  └───────────────┘          │
└─────────────────────────────────────────────────────────────┘
```

### Kubernetes Manifests

See [`exercises/05-azure-deployment/aks/k8s-manifests/`](../../exercises/05-azure-deployment/aks/k8s-manifests/) for the full manifests.

**Deployment** — Pod spec with health probes and resource limits:

```yaml
# exercises/05-azure-deployment/aks/k8s-manifests/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: mcp-server
spec:
  replicas: 2
  selector:
    matchLabels:
      app: mcp-server
  template:
    spec:
      containers:
        - name: mcp-server
          image: mcpworkshopacr.azurecr.io/mcp-server-python:latest
          ports:
            - containerPort: 8000
          resources:
            requests:
              memory: "128Mi"
              cpu: "250m"
            limits:
              memory: "256Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /health
              port: 8000
            initialDelaySeconds: 10
            periodSeconds: 30
          readinessProbe:
            httpGet:
              path: /health
              port: 8000
            initialDelaySeconds: 5
            periodSeconds: 10
```

**Service** — ClusterIP mapping port 80 → 8000:

```yaml
# exercises/05-azure-deployment/aks/k8s-manifests/service.yaml
apiVersion: v1
kind: Service
metadata:
  name: mcp-server
spec:
  type: ClusterIP
  selector:
    app: mcp-server
  ports:
    - port: 80
      targetPort: 8000
```

**Ingress** — TLS termination with cert-manager:

```yaml
# exercises/05-azure-deployment/aks/k8s-manifests/ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: mcp-server
  annotations:
    nginx.ingress.kubernetes.io/proxy-read-timeout: "3600"   # SSE support
    nginx.ingress.kubernetes.io/proxy-send-timeout: "3600"
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
    - hosts:
        - mcp-server.example.com
      secretName: mcp-server-tls
  rules:
    - host: mcp-server.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: mcp-server
                port:
                  number: 80
```

> **📝 Key AKS Detail:** Note the `proxy-read-timeout: "3600"` annotation — this is critical for Streamable HTTP. Without it, nginx will close SSE connections after 60 seconds by default.

### When to Use AKS

| Scenario | AKS? | Why |
|---|---|---|
| Multiple MCP servers in one cluster | ✅ | Shared infrastructure, efficient resource use |
| Service mesh required (Istio, Linkerd) | ✅ | Full mesh support |
| GPU workloads (AI model inference) | ✅ | GPU node pools |
| Custom network policies | ✅ | Full CNI control |
| Compliance requiring pod-level isolation | ✅ | Pod security standards |
| Single MCP server, small team | ❌ | Use Container Apps instead |

### Demo: Deploy to AKS

```bash
# Create AKS cluster (takes ~5 minutes)
az aks create \
  --resource-group mcp-workshop-rg \
  --name mcp-workshop-aks \
  --node-count 2 \
  --node-vm-size Standard_B2s \
  --enable-managed-identity \
  --generate-ssh-keys

# Get credentials
az aks get-credentials \
  --resource-group mcp-workshop-rg \
  --name mcp-workshop-aks

# Apply manifests
kubectl apply -f exercises/05-azure-deployment/aks/k8s-manifests/

# Or use Helm for templated deployments
helm install mcp-server exercises/05-azure-deployment/aks/helm/mcp-server/ \
  --set image.repository=mcpworkshopacr.azurecr.io/mcp-server-python \
  --set image.tag=latest

# Verify
kubectl get pods -l app=mcp-server
kubectl get ingress mcp-server
```

---

## 6.5 Comparison: Container Apps vs Functions vs AKS

### Feature Matrix

| Feature | Container Apps | Functions | AKS |
|---|:---:|:---:|:---:|
| **Streamable HTTP (SSE)** | ✅ Full | ❌ Request/response only | ✅ Full |
| **Scale to Zero** | ✅ | ✅ | ❌ (control plane always on) |
| **Custom Domain + TLS** | ✅ Managed certs | ✅ Managed certs | ✅ cert-manager (manual) |
| **VNET Integration** | ✅ Workload profiles | ✅ Premium plan | ✅ Native |
| **Managed Identity** | ✅ | ✅ | ✅ Workload Identity |
| **GPU Support** | ❌ | ❌ | ✅ GPU node pools |
| **Service Mesh** | Dapr (built-in) | ❌ | Istio / Linkerd |
| **Blue/Green Deploys** | ✅ Traffic splitting | ✅ Deployment slots | ✅ Native K8s |
| **Multi-container** | ✅ Init + sidecar | ❌ | ✅ Full pod spec |
| **Persistent Storage** | ✅ Azure Files | ❌ | ✅ Full CSI support |
| **Max Request Timeout** | Unlimited (Dedicated) | 60 min (Premium) | Unlimited |
| **Setup Complexity** | Low | Very Low | High |
| **Cold Start Latency** | 2–5s | 3–10s | < 1s (always warm) |
| **Min Infrastructure Knowledge** | Low | Very Low | High |

### Cost Comparison

| Scenario | Container Apps | Functions | AKS |
|---|---|---|---|
| **Low traffic** (100 req/day) | ~$0–5/mo | ~$0/mo (free tier) | ~$70/mo |
| **Medium traffic** (1K req/day) | ~$5–15/mo | ~$1–5/mo | ~$70/mo |
| **High traffic** (100K req/day) | ~$30–80/mo | ~$20–60/mo | ~$70–140/mo |
| **Always-on** (24/7 warm) | ~$30–60/mo | ~$50–100/mo | ~$70/mo |

> **💰 Key Insight:** AKS has a flat base cost (~$70/mo for the cluster) regardless of traffic. Container Apps and Functions scale costs with usage, making them cheaper for low-to-medium traffic. At very high traffic, AKS becomes cost-competitive.

### Decision Flowchart

```
Need to deploy an MCP server on Azure?
│
├── Does it need Streamable HTTP (SSE)?
│   ├── Yes ─────────────────────────────────────┐
│   └── No (simple tools only) → Azure Functions │
│                                   (cheapest)   │
│                                                │
│   ┌────────────────────────────────────────────┘
│   │
├── Is it enterprise / multi-tenant?
│   ├── Yes → AKS (full Kubernetes control)
│   └── No ──┐
│            │
├── Need GPU or service mesh?
│   ├── Yes → AKS
│   └── No ──┐
│            │
├── Already running Kubernetes?
│   ├── Yes → AKS (consolidate workloads)
│   └── No → Azure Container Apps ★ (recommended)
│
└── Start with Container Apps, migrate to AKS
    only when you outgrow it.
```

> **📖 Full comparison:** See the [Azure Services Comparison reference](../reference/azure-services-comparison.md) for detailed cost analysis, migration paths, and more decision criteria.

---

## 6.6 Azure Managed Identity

### The Problem with Secrets

Traditional approaches require managing connection strings, API keys, and tokens:

```
❌ BAD: Secrets everywhere

┌──────────┐    Connection String    ┌───────────┐
│MCP Server│ ──────────────────────► │ Cosmos DB │
│          │    "AccountEndpoint=... │           │
│ .env file│     AccountKey=abc..." │           │
│ contains │                        └───────────┘
│ secrets! │    API Key
│          │ ──────────────────────► ┌───────────┐
└──────────┘    "abc123secret..."    │ AI Search │
                                    └───────────┘
```

**Problems:** Keys can leak, must be rotated manually, stored in multiple places.

### The Solution: Managed Identity

Azure Managed Identity provides **passwordless authentication** using Azure AD tokens:

```
✅ GOOD: Managed Identity (passwordless)

┌──────────┐    Azure AD Token       ┌───────────┐
│MCP Server│ ──────────────────────► │ Cosmos DB │
│          │    (auto-rotated,       │           │
│ No .env  │     short-lived)        │           │
│ No keys! │                         └───────────┘
│          │    Azure AD Token
│          │ ──────────────────────► ┌───────────┐
└──────────┘    (auto-rotated)       │ AI Search │
                                    └───────────┘

The identity is attached to the      RBAC roles grant
Container App / AKS pod.             specific permissions.
No secrets to manage!                "Cosmos DB Data Contributor"
```

### How It Works

1. **Create a Managed Identity** — Azure creates an identity in Azure AD
2. **Assign to your app** — Attach the identity to your Container App / AKS pod
3. **Grant RBAC roles** — Give the identity permission to specific resources
4. **Use `DefaultAzureCredential`** — Your code automatically picks up the identity

### Setting Up Managed Identity

```bash
# 1. Create a user-assigned managed identity
az identity create \
  --name "mcp-server-identity" \
  --resource-group mcp-workshop-rg \
  --location japaneast

# 2. Get the identity's principal ID and client ID
IDENTITY_ID=$(az identity show \
  --name "mcp-server-identity" \
  --resource-group mcp-workshop-rg \
  --query id -o tsv)

PRINCIPAL_ID=$(az identity show \
  --name "mcp-server-identity" \
  --resource-group mcp-workshop-rg \
  --query principalId -o tsv)

CLIENT_ID=$(az identity show \
  --name "mcp-server-identity" \
  --resource-group mcp-workshop-rg \
  --query clientId -o tsv)

# 3. Assign the identity to your Container App
az containerapp identity assign \
  --name "${APP_NAME}" \
  --resource-group mcp-workshop-rg \
  --user-assigned "${IDENTITY_ID}"

# 4. Grant RBAC roles to Azure services
# Cosmos DB Data Contributor
az cosmosdb sql role assignment create \
  --account-name mcpworkshop-cosmos \
  --resource-group mcp-workshop-rg \
  --scope "/" \
  --principal-id "${PRINCIPAL_ID}" \
  --role-definition-id "00000000-0000-0000-0000-000000000002"

# AI Search Index Data Contributor
az role assignment create \
  --assignee "${PRINCIPAL_ID}" \
  --role "Search Index Data Contributor" \
  --scope "/subscriptions/<sub-id>/resourceGroups/mcp-workshop-rg/providers/Microsoft.Search/searchServices/mcpworkshop-search"

# Key Vault Secrets User
az role assignment create \
  --assignee "${PRINCIPAL_ID}" \
  --role "Key Vault Secrets User" \
  --scope "/subscriptions/<sub-id>/resourceGroups/mcp-workshop-rg/providers/Microsoft.KeyVault/vaults/mcpworkshop-kv"
```

### Using DefaultAzureCredential in Code

**Python:**

```python
from azure.identity import DefaultAzureCredential
from azure.cosmos import CosmosClient
from azure.search.documents import SearchClient

# DefaultAzureCredential automatically uses:
# - Managed Identity (in Azure)
# - Azure CLI credentials (local development)
# - Environment variables (CI/CD)
credential = DefaultAzureCredential()

# Connect to Cosmos DB — no connection string needed!
cosmos_client = CosmosClient(
    url="https://mcpworkshop-cosmos.documents.azure.com:443/",
    credential=credential,
)

# Connect to AI Search — no API key needed!
search_client = SearchClient(
    endpoint="https://mcpworkshop-search.search.windows.net",
    index_name="knowledge-base",
    credential=credential,
)
```

**Java (Spring Boot):**

```java
import com.azure.identity.DefaultAzureCredentialBuilder;
import com.azure.cosmos.CosmosClientBuilder;

@Configuration
public class AzureConfig {
    @Bean
    public CosmosClient cosmosClient() {
        return new CosmosClientBuilder()
            .endpoint("https://mcpworkshop-cosmos.documents.azure.com:443/")
            .credential(new DefaultAzureCredentialBuilder().build())
            .buildClient();
    }
}
```

### Bicep: Infrastructure as Code for Managed Identity

The workshop includes Bicep modules that automate identity setup. See [`infrastructure/bicep/modules/managed-identity.bicep`](../../infrastructure/bicep/modules/managed-identity.bicep):

```bicep
// User-Assigned Managed Identity
resource identity 'Microsoft.ManagedIdentity/userAssignedIdentities@2023-01-31' = {
  name: name
  location: location
}

// Cosmos DB Data Contributor role
resource cosmosRoleAssignment 'Microsoft.DocumentDB/databaseAccounts/sqlRoleAssignments@2023-04-15' = {
  parent: cosmosAccount
  name: guid(cosmosAccount.id, identity.id, 'cosmos-data-contributor')
  properties: {
    roleDefinitionId: '${cosmosAccount.id}/sqlRoleDefinitions/00000000-0000-0000-0000-000000000002'
    principalId: identity.properties.principalId
    scope: cosmosAccount.id
  }
}

// AI Search Index Data Contributor role
resource searchRoleAssignment 'Microsoft.Authorization/roleAssignments@2022-04-01' = {
  name: guid(searchService.id, identity.id, 'search-index-data-contributor')
  scope: searchService
  properties: {
    roleDefinitionId: subscriptionResourceId(
      'Microsoft.Authorization/roleDefinitions',
      '8bbe5a00-799e-43f5-93ac-243d3dce84a7'
    )
    principalId: identity.properties.principalId
    principalType: 'ServicePrincipal'
  }
}
```

> **💡 DefaultAzureCredential Chain:** This class tries multiple authentication methods in order: Environment Variables → Workload Identity → Managed Identity → Azure CLI → Azure PowerShell → Interactive Browser. This means the same code works in Azure (Managed Identity) and locally (Azure CLI login).

---

## 6.7 Deployment Automation

### Option A: Azure CLI Scripts

The simplest approach — wrap `az` commands in a shell script. This is what the exercise scripts use.

```bash
# Full deployment in one command (from exercise)
cd exercises/05-azure-deployment/container-apps/python
./deploy.sh

# Or run individual steps
az group create --name mcp-workshop-rg --location japaneast
az acr create --resource-group mcp-workshop-rg --name mcpworkshopacr --sku Basic
az acr build --registry mcpworkshopacr --image mcp-server:latest .
az containerapp create \
  --name mcp-server \
  --resource-group mcp-workshop-rg \
  --environment mcp-workshop-env \
  --image mcpworkshopacr.azurecr.io/mcp-server:latest \
  --target-port 8000 \
  --ingress external \
  --min-replicas 0 \
  --max-replicas 5
```

### Option B: Bicep Templates (Infrastructure as Code)

Bicep provides declarative, repeatable infrastructure. See [`infrastructure/bicep/main.bicep`](../../infrastructure/bicep/main.bicep):

```bicep
// infrastructure/bicep/main.bicep — deploys the full stack
targetScope = 'resourceGroup'

param location string = resourceGroup().location
param baseName string = 'mcpworkshop'

@secure()
param githubToken string

module acr 'modules/container-registry.bicep' = {
  name: 'acr-deployment'
  params: { name: '${baseName}acr', location: location }
}

module containerApp 'modules/container-app.bicep' = {
  name: 'container-app-deployment'
  params: {
    name: '${baseName}-mcp'
    location: location
    containerRegistryName: acr.outputs.name
    githubToken: githubToken
  }
}

module cosmosDb 'modules/cosmos-db.bicep' = { /* ... */ }
module aiSearch 'modules/ai-search.bicep' = { /* ... */ }
module identity 'modules/managed-identity.bicep' = { /* ... */ }
```

Deploy with:

```bash
# Create resource group
az group create --name mcp-workshop-rg --location japaneast

# Deploy all infrastructure
az deployment group create \
  --resource-group mcp-workshop-rg \
  --template-file infrastructure/bicep/main.bicep \
  --parameters baseName=mcpworkshop githubToken="${GITHUB_TOKEN}"

# View outputs
az deployment group show \
  --resource-group mcp-workshop-rg \
  --name main \
  --query properties.outputs
```

### Option C: GitHub Actions CD Pipeline

Automate deployments on every push to `main`:

```yaml
# .github/workflows/deploy-mcp-server.yml
name: Deploy MCP Server

on:
  push:
    branches: [main]
    paths:
      - 'exercises/05-azure-deployment/container-apps/**'

permissions:
  id-token: write    # For OIDC login to Azure
  contents: read

jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: production

    steps:
      - uses: actions/checkout@v4

      - name: Login to Azure
        uses: azure/login@v2
        with:
          client-id: ${{ secrets.AZURE_CLIENT_ID }}
          tenant-id: ${{ secrets.AZURE_TENANT_ID }}
          subscription-id: ${{ secrets.AZURE_SUBSCRIPTION_ID }}

      - name: Build and push to ACR
        run: |
          az acr build \
            --registry ${{ vars.ACR_NAME }} \
            --image mcp-server:${{ github.sha }} \
            --file exercises/05-azure-deployment/container-apps/python/Dockerfile \
            exercises/05-azure-deployment/container-apps/python/

      - name: Deploy to Container Apps
        run: |
          az containerapp update \
            --name ${{ vars.APP_NAME }} \
            --resource-group ${{ vars.RESOURCE_GROUP }} \
            --image ${{ vars.ACR_NAME }}.azurecr.io/mcp-server:${{ github.sha }}

      - name: Verify deployment
        run: |
          FQDN=$(az containerapp show \
            --name ${{ vars.APP_NAME }} \
            --resource-group ${{ vars.RESOURCE_GROUP }} \
            --query "properties.configuration.ingress.fqdn" -o tsv)
          curl -sf "https://${FQDN}/health" || exit 1
          echo "✅ Deployment verified: https://${FQDN}"
```

### Automation Comparison

| Approach | Best For | Pros | Cons |
|---|---|---|---|
| **az CLI scripts** | Quick deploys, workshops | Simple, immediate | Imperative, no state tracking |
| **Bicep templates** | Repeatable infra | Declarative, idempotent | Learning curve |
| **GitHub Actions** | Production CI/CD | Automated, audited, OIDC auth | Requires initial setup |

> **💡 Workshop Approach:** We use CLI scripts for speed during the lab. In production, combine Bicep (infrastructure) + GitHub Actions (application) for a fully automated pipeline.

---

## Key Takeaways

1. **Azure Container Apps is the recommended choice** for most MCP servers — it supports Streamable HTTP, scales to zero, and requires minimal configuration
2. **Azure Functions works for simple tools** but cannot maintain SSE connections needed for full MCP
3. **AKS provides maximum control** for enterprise scenarios with service mesh, GPU, and custom networking needs
4. **Managed Identity eliminates secrets** — use `DefaultAzureCredential` for passwordless access to Cosmos DB, AI Search, and Key Vault
5. **Automate everything** — use Bicep for infrastructure, GitHub Actions for application deployments

---

## Cleanup

Remove all Azure resources created during this module:

```bash
# Delete the entire resource group (removes ALL resources inside)
az group delete --name mcp-workshop-rg --yes --no-wait

# Verify deletion is in progress
az group show --name mcp-workshop-rg --query "properties.provisioningState" 2>/dev/null \
  || echo "✅ Resource group deleted"
```

> **⚠️ Warning:** This deletes everything — Container Apps, ACR, Functions, AKS, Cosmos DB, AI Search. Only run this when you're done with all exercises.

---

## Exercise

Complete the hands-on exercise: **[Exercise 05 — Azure Deployment](../../exercises/05-azure-deployment/README.md)**

The exercise covers:
- Deploying your MCP server to Azure Container Apps
- Verifying the deployment with curl and VS Code
- (Bonus) Configuring auto-scaling and managed identity

---

## Next Module

**[Module 7: Knowledge Base & RAG →](module7-knowledge-base-rag.md)**

Build an MCP server that connects to Azure AI Search and Cosmos DB to provide a RAG-powered knowledge base to GitHub Copilot.