# Azure Services Comparison for MCP Servers

> Quick reference for choosing between Azure Container Apps, Azure Functions, and Azure Kubernetes Service (AKS) when deploying MCP servers.

---

## Feature Matrix

| Feature | Container Apps | Functions | AKS |
|---|:---:|:---:|:---:|
| **Streamable HTTP (SSE)** | ✅ Full support | ❌ Request/response only | ✅ Full support |
| **Scale to Zero** | ✅ Consumption plan | ✅ Consumption plan | ❌ Control plane always on |
| **Custom Domain + TLS** | ✅ Managed certs (free) | ✅ Managed certs | ✅ cert-manager (manual) |
| **VNET Integration** | ✅ Workload profiles plan | ✅ Premium plan | ✅ Native CNI |
| **Managed Identity** | ✅ System + User-assigned | ✅ System + User-assigned | ✅ Workload Identity (federated) |
| **GPU Support** | ❌ | ❌ | ✅ GPU node pools (NC/ND series) |
| **Service Mesh** | Dapr (built-in) | ❌ | Istio / Linkerd / OSM |
| **Blue/Green Deploys** | ✅ Traffic splitting (%) | ✅ Deployment slots | ✅ Native K8s (rollout) |
| **Canary Releases** | ✅ Revision-based | ✅ Slot-based | ✅ Ingress-based / Flagger |
| **Multi-container Pods** | ✅ Init + sidecar containers | ❌ Single function | ✅ Full pod spec |
| **Persistent Storage** | ✅ Azure Files mounts | ❌ Ephemeral only | ✅ Full CSI driver support |
| **Max Request Timeout** | 300s (Consumption) / Unlimited (Dedicated) | 5 min (Consumption) / 60 min (Premium) | Unlimited |
| **WebSocket Support** | ✅ | ❌ | ✅ |
| **gRPC Support** | ✅ | ❌ | ✅ |
| **Private Endpoints** | ✅ Workload profiles | ✅ Premium plan | ✅ Native |
| **Built-in Monitoring** | ✅ Log Analytics | ✅ Application Insights | ✅ Azure Monitor + Prometheus |
| **Container Image Support** | ✅ Any OCI image | ❌ Language runtimes only | ✅ Any OCI image |
| **Configuration Injection** | Env vars + secrets | App settings + Key Vault refs | ConfigMaps + Secrets + CSI |
| **Multi-region** | Per-app (Front Door for LB) | Per-app (Front Door for LB) | Per-cluster (Fleet Manager) |
| **RBAC Granularity** | App-level | Function-level auth keys | Namespace + pod-level RBAC |
| **Setup Time** | 10–15 minutes | 5–10 minutes | 30–60 minutes |
| **Operational Complexity** | Low | Very Low | High |
| **K8s Knowledge Required** | None | None | Expert level |

---

## Cost Analysis

### Pricing Models

| Service | Pricing Model | Billing Unit | Free Tier |
|---|---|---|---|
| **Container Apps** | Pay-per-use (Consumption) or reserved (Dedicated) | vCPU-second + GiB-second | First 180K vCPU-s and 360K GiB-s/month |
| **Functions** | Pay-per-execution (Consumption) or reserved (Premium) | Execution count + execution time (GB-s) | First 1M executions + 400K GB-s/month |
| **AKS** | Pay for VM node pools | VM hours (always running) | Control plane is free |

### Cost by Traffic Scenario (Japan East, single MCP server)

| Scenario | Container Apps | Functions | AKS (2× B2s nodes) |
|---|---|---|---|
| **Idle** (0 requests) | **$0/mo** ★ | **$0/mo** ★ | ~$70/mo |
| **Low** (100 req/day, 50ms avg) | ~$0–2/mo | ~$0/mo (free tier) | ~$70/mo |
| **Medium** (1K req/day, 100ms avg) | ~$5–15/mo | ~$1–3/mo | ~$70/mo |
| **High** (100K req/day, 100ms avg) | ~$30–80/mo | ~$20–50/mo | ~$70–140/mo |
| **Very High** (1M req/day, 100ms avg) | ~$150–300/mo | ~$200–400/mo | ~$140–280/mo |
| **Always-on** (1 replica 24/7, low traffic) | ~$30–60/mo | ~$50–100/mo (Premium) | ~$70/mo |

### Cost Comparison Chart

```
Monthly Cost ($)
$300 │
     │                                              ╱ Functions
$250 │                                           ╱
     │                                        ╱
$200 │                                     ╱
     │                             ╱──── Container Apps
$150 │                          ╱
     │                       ╱            ┌─────── AKS (flat base)
$100 │                    ╱               │
     │─────────────────╱──────────────────┤
 $70 │                                    │
     │                                    │
 $50 │                                    │
     │             ╱                      │
  $0 │════════════╱═══════════════════════╧═══════════
     └──────────────────────────────────────────────── Requests/day
     0    100    1K     10K    100K    500K    1M
```

### Key Cost Insights

| Insight | Detail |
|---|---|
| **Cheapest at low traffic** | Functions (free tier covers most dev/staging scenarios) |
| **Best value at medium traffic** | Container Apps (scale-to-zero + pay-per-use) |
| **Crossover point** | AKS becomes cost-competitive above ~50K req/day |
| **Hidden Functions cost** | Premium plan ($50+/mo) required for VNET, longer timeouts |
| **Hidden AKS cost** | Node pools run 24/7 even at zero traffic |
| **Container Apps sweet spot** | Variable traffic with idle periods (dev tools, team MCP servers) |

---

## Decision Flowchart

```
                    ┌──────────────────────────┐
                    │ Deploy MCP Server on     │
                    │ Azure?                   │
                    └────────────┬─────────────┘
                                 │
                    ┌────────────▼─────────────┐
                    │ Need Streamable HTTP      │
               ┌───┤ (SSE / long connections)? ├───┐
               │   └──────────────────────────-┘   │
              Yes                                  No
               │                                   │
               │                          ┌────────▼────────┐
               │                          │ Simple tools +   │
               │                          │ low traffic?     │
               │                          └───┬──────────┬───┘
               │                             Yes         No
               │                              │          │
               │                    ┌─────────▼──┐       │
               │                    │  Azure     │       │
               │                    │  Functions │       │
               │                    │  ★ Cheapest│       │
               │                    └────────────┘       │
               │                                         │
     ┌─────────▼──────────┐                             │
     │ Enterprise needs?   │◄────────────────────────────┘
     │ • Multi-tenant      │
     │ • Service mesh      │
     │ • GPU workloads     │
     │ • Custom networking │
     │ • Existing K8s      │
     └───┬──────────┬──────┘
        Yes         No
         │          │
  ┌──────▼──────┐  ┌▼─────────────────┐
  │    AKS      │  │ Azure Container  │
  │  Full K8s   │  │ Apps             │
  │  control    │  │ ★ Recommended    │
  └─────────────┘  └──────────────────┘
```

### Quick Decision Table

| Your Situation | Recommendation | Why |
|---|---|---|
| Building your first MCP server | **Container Apps** | Simplest path with full MCP support |
| Prototype / proof-of-concept | **Functions** | Deploy in 5 minutes, free tier |
| Team MCP server (5–50 developers) | **Container Apps** | Scale-to-zero, managed HTTPS, easy CI/CD |
| Enterprise with compliance requirements | **AKS** | Pod security, network policies, audit logs |
| Multiple MCP servers sharing infrastructure | **AKS** | Shared cluster, namespace isolation |
| Event-driven tool (queue/timer triggered) | **Functions** | Rich trigger ecosystem |
| MCP server with GPU model inference | **AKS** | GPU node pools |
| Already running Kubernetes workloads | **AKS** | Consolidate in existing cluster |
| Variable traffic with long idle periods | **Container Apps** | True scale-to-zero, pay nothing when idle |
| Need WebSocket or gRPC transport | **Container Apps** or **AKS** | Functions doesn't support these |

---

## When to Use Each Service

### Azure Container Apps ★ (Recommended Default)

**Choose Container Apps when:**
- You want the simplest deployment that supports full MCP (Streamable HTTP + SSE)
- Your team doesn't have Kubernetes expertise
- Traffic is variable and you want scale-to-zero
- You need managed TLS and custom domains with minimal setup
- You're deploying 1–5 MCP servers

**Don't choose Container Apps when:**
- You need GPU workloads
- You require a full service mesh (Istio/Linkerd)
- You need custom CNI plugins or advanced network policies
- You're running 20+ microservices that benefit from shared K8s infrastructure

### Azure Functions

**Choose Functions when:**
- Your MCP server only provides simple tools (no streaming/SSE)
- Traffic is very low or sporadic (< 1K requests/day)
- You want the fastest path to deployment (code-only, no Dockerfile)
- You're building a quick prototype or proof-of-concept
- You want event-driven triggers (queue, timer, blob)

**Don't choose Functions when:**
- You need Streamable HTTP with SSE (hard blocker)
- Tool calls take longer than 5 minutes (Consumption plan limit)
- You need persistent in-memory state between requests
- You need WebSocket or gRPC support

### Azure Kubernetes Service (AKS)

**Choose AKS when:**
- You're building an enterprise MCP platform with multiple servers
- You need service mesh for mTLS, traffic management, or observability
- Compliance requires pod-level security policies and network isolation
- You need GPU node pools for AI model inference
- Your team already operates Kubernetes clusters
- You want to run the MCP Gateway pattern (routing to multiple servers)

**Don't choose AKS when:**
- You're deploying a single MCP server for a small team
- You don't have Kubernetes expertise on the team
- You want scale-to-zero to minimize costs
- You want minimal operational overhead

---

## Migration Paths

### Functions → Container Apps

The most common migration — triggered when you need SSE support or longer timeouts.

```
Step 1: Containerize
   • Create a Dockerfile for your MCP server
   • Replace function bindings with HTTP endpoints
   • Add health check endpoint

Step 2: Update transport
   • Add Streamable HTTP support (FastMCP / Spring AI MCP)
   • Replace request/response with SSE streaming

Step 3: Deploy
   • Create Container Apps environment
   • Deploy via az containerapp create
   • Update MCP client URLs

Effort: ~2–4 hours
Risk: Low (additive changes)
```

**Key code changes:**

```python
# BEFORE: Azure Functions handler
@app.route(route="mcp", methods=["POST"])
async def mcp_handler(req: func.HttpRequest) -> func.HttpResponse:
    body = req.get_json()
    result = handle_jsonrpc(body)
    return func.HttpResponse(json.dumps(result), mimetype="application/json")

# AFTER: FastMCP with Streamable HTTP (Container Apps)
from fastmcp import FastMCP
mcp = FastMCP("github-issues")

@mcp.tool()
async def list_issues(owner: str, repo: str) -> str:
    """List issues in a GitHub repository."""
    # Same logic as before
    ...

mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
```

### Container Apps → AKS

Triggered when you outgrow Container Apps — typically for multi-service architectures or compliance needs.

```
Step 1: Create K8s manifests
   • Deployment (your existing Dockerfile works as-is!)
   • Service (ClusterIP)
   • Ingress (with SSE timeout annotations)
   • ConfigMap + Secrets

Step 2: Set up AKS cluster
   • Create cluster with appropriate node pools
   • Install ingress controller (nginx / AGIC)
   • Install cert-manager for TLS

Step 3: Deploy and migrate
   • kubectl apply -f manifests/
   • Update DNS records
   • Verify SSE connectivity
   • Decommission Container App

Effort: ~1–2 days
Risk: Medium (infrastructure change, DNS migration)
```

### AKS → Container Apps

Triggered when you want to reduce operational overhead.

```
Step 1: Simplify configuration
   • Extract app config from K8s manifests
   • Map Secrets → Container Apps secrets
   • Map ConfigMaps → environment variables

Step 2: Deploy to Container Apps
   • Same Docker image works — no code changes!
   • Configure ingress and scaling rules

Step 3: Migrate traffic
   • Update DNS / load balancer
   • Monitor for SSE compatibility
   • Decommission K8s resources

Effort: ~4–8 hours
Risk: Low (same container image)
```

---

## Architecture Patterns

### Single MCP Server (Container Apps)

```
┌──────────┐     HTTPS     ┌─────────────────────┐
│ VS Code  │──────────────►│  Azure Container    │
│ (client) │               │  Apps               │
└──────────┘               │  ┌───────────────┐  │
                           │  │  MCP Server   │  │
                           │  │  (0–3 replicas)│  │
                           │  └───────┬───────┘  │
                           └──────────┼──────────┘
                                      │
                              ┌───────┴───────┐
                              │  GitHub API   │
                              └───────────────┘
```

### Multi-Server with Gateway (AKS)

```
┌──────────┐     HTTPS     ┌──────────────────────────────┐
│ VS Code  │──────────────►│  AKS Cluster                 │
│ (client) │               │  ┌────────────────────────┐  │
└──────────┘               │  │  MCP Gateway           │  │
                           │  │  (routes by tool name) │  │
                           │  └──┬────────┬────────┬───┘  │
                           │     │        │        │      │
                           │  ┌──▼──┐  ┌──▼──┐  ┌──▼──┐  │
                           │  │GH   │  │RAG  │  │DevOps│  │
                           │  │Issues│  │KB   │  │Tools │  │
                           │  └─────┘  └─────┘  └──────┘  │
                           └──────────────────────────────┘
```

### Hybrid (Container Apps + Functions)

```
┌──────────┐     HTTPS     ┌───────────────────┐
│ VS Code  │──────────────►│  Container Apps   │  ← Primary MCP (SSE)
│ (client) │               │  (Streamable HTTP)│
└──────────┘               └────────┬──────────┘
                                    │ Queue trigger
                              ┌─────▼─────────┐
                              │ Azure Function │  ← Async processing
                              │ (background)   │
                              └────────────────┘
```

---

## Performance Benchmarks

| Metric | Container Apps | Functions (Consumption) | AKS (2× B2s) |
|---|---|---|---|
| **Cold start** (first request) | 2–5 seconds | 3–10 seconds | N/A (always warm) |
| **Warm latency** (p50) | 5–15 ms | 10–30 ms | 3–10 ms |
| **Warm latency** (p99) | 30–80 ms | 50–200 ms | 15–50 ms |
| **Max concurrent connections** | ~1000/replica | ~200/instance | ~5000/pod (tunable) |
| **SSE stream duration** | Unlimited (Dedicated plan) | Not supported | Unlimited |
| **Throughput** (req/s per replica) | ~500–1000 | ~100–300 | ~1000–3000 |

> **Note:** These are approximate values based on a simple MCP server. Actual performance depends on your server's complexity, dependencies, and the Azure region.

---

## Related Resources

- [Module 6: Deploy to Azure](../day2/module6-azure-deployment.md) — Full lecture notes
- [Exercise 05: Azure Deployment](../../exercises/05-azure-deployment/README.md) — Hands-on lab
- [Exercise comparison demo](../../exercises/05-azure-deployment/comparison-demo.md) — Detailed side-by-side analysis
- [Infrastructure Bicep templates](../../infrastructure/bicep/main.bicep) — Full IaC templates
- [Azure Container Apps documentation](https://learn.microsoft.com/azure/container-apps/)
- [Azure Functions documentation](https://learn.microsoft.com/azure/azure-functions/)
- [Azure Kubernetes Service documentation](https://learn.microsoft.com/azure/aks/)