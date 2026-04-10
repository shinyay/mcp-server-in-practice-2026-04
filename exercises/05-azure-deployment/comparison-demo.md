# Azure Deployment Options — Detailed Comparison

Side-by-side analysis of the three Azure hosting options for MCP servers.

---

## Azure Container Apps

**Overview:** Serverless container platform built on Kubernetes (KEDA + Envoy) that abstracts away infrastructure management while supporting long-lived HTTP connections.

**Strengths:**
- Full Streamable HTTP support (SSE, long-lived connections)
- Scale-to-zero with event-driven auto-scaling
- Built-in traffic splitting for blue/green and canary deployments
- Managed TLS certificates and custom domains
- Dapr integration for microservices patterns
- Simple CLI/Bicep deployment

**Limitations:**
- Limited to HTTP/TCP ingress (no raw socket support)
- Fewer networking customization options compared to AKS
- Maximum 300-second request timeout on Consumption plan (Dedicated plan has no limit)
- vCPU/memory options are predefined tiers

**Best For:**
- Most MCP server deployments
- Teams that want Kubernetes benefits without Kubernetes complexity
- Development and staging environments
- Production workloads with variable traffic

**Estimated Setup Time:** 10–15 minutes

**Cost Model:** Pay per vCPU-second and GiB-second of active usage. Scale-to-zero means zero cost during idle periods (Consumption plan).

---

## Azure Functions

**Overview:** Event-driven serverless compute. Code runs in response to triggers (HTTP, queue, timer) without managing any infrastructure.

**Strengths:**
- Simplest deployment model (just code + config)
- Excellent scale-to-zero with per-execution billing
- Rich trigger ecosystem (HTTP, Queue, Blob, Timer, Event Grid)
- Built-in bindings for Azure services
- Durable Functions for orchestration workflows

**Limitations:**
- **No SSE/streaming support** — cannot maintain long-lived connections
- Request timeout: 5 minutes (Consumption), 60 minutes (Premium)
- Cold start latency: 1–10 seconds depending on runtime
- Not suitable for Streamable HTTP transport with notifications
- Stateless execution model (no in-memory session state between requests)

**Best For:**
- Simple tool-only MCP servers (no streaming needed)
- Low-traffic or infrequent usage patterns
- Quick prototyping and proof-of-concept
- Event-driven integrations (queue-triggered tool processing)

**Estimated Setup Time:** 5–10 minutes

**Cost Model:** Consumption plan — pay per execution (first 1M free/month). Premium plan — pre-warmed instances with VNET support.

---

## Azure Kubernetes Service (AKS)

**Overview:** Managed Kubernetes cluster providing full container orchestration with maximum flexibility and control.

**Strengths:**
- Full Kubernetes API and ecosystem access
- Custom networking (VNET integration, network policies, service mesh)
- Pod-level security (pod security standards, workload identity)
- Multi-service architecture in a single cluster
- Helm charts for repeatable deployments
- GPU node pools for AI workloads
- Advanced auto-scaling (HPA, VPA, KEDA, Cluster Autoscaler)

**Limitations:**
- Highest operational complexity
- No scale-to-zero for the control plane (always-on cost)
- Requires Kubernetes expertise for operations
- Cluster upgrades and node pool maintenance
- More configuration surface area = more potential misconfiguration

**Best For:**
- Enterprise deployments with strict compliance requirements
- Multi-tenant MCP server platforms
- Architectures requiring service mesh or custom CNI
- Teams already running Kubernetes workloads

**Estimated Setup Time:** 30–60 minutes (cluster creation + configuration)

**Cost Model:** Pay for VM node pools (always running) + optional add-ons. Control plane is free. Node auto-scaling can reduce costs but cannot reach zero.

---

## Feature Comparison Matrix

| Feature | Container Apps | Functions | AKS |
|---|:---:|:---:|:---:|
| **Streamable HTTP (SSE)** | ✅ | ❌ | ✅ |
| **Scale to Zero** | ✅ | ✅ | ❌ |
| **Custom Domain + TLS** | ✅ Managed | ✅ Managed | ✅ Manual / cert-manager |
| **VNET Integration** | ✅ (Workload profiles) | ✅ (Premium) | ✅ Native |
| **Managed Identity** | ✅ | ✅ | ✅ |
| **GPU Support** | ❌ | ❌ | ✅ |
| **Service Mesh** | Dapr (built-in) | ❌ | Istio / Linkerd / OSM |
| **Blue/Green Deploy** | ✅ Traffic splitting | ✅ Deployment slots | ✅ Native |
| **Multi-container Pod** | ✅ (init + sidecar) | ❌ | ✅ Full pod spec |
| **Persistent Storage** | ✅ Azure Files | ❌ | ✅ Full CSI support |
| **Max Request Timeout** | Unlimited (Dedicated) | 60 min (Premium) | Unlimited |
| **Min Infra Knowledge** | Low | Very Low | High |
| **Startup Latency** | 2–5s (cold) | 3–10s (cold) | <1s (warm) |

---

## Decision Flowchart

```
Need to deploy an MCP server on Azure?
│
├─ Does it need SSE / Streamable HTTP?
│  ├─ Yes → Container Apps or AKS
│  └─ No (simple tools only) → Functions (cheapest)
│
├─ Is it enterprise / multi-tenant?
│  ├─ Yes → AKS
│  └─ No → Container Apps
│
├─ Do you need GPU?
│  ├─ Yes → AKS
│  └─ No → Container Apps
│
├─ Is traffic very low / sporadic?
│  ├─ Yes + no SSE → Functions
│  ├─ Yes + SSE → Container Apps (scale-to-zero)
│  └─ No → Container Apps or AKS
│
└─ Do you already run Kubernetes?
   ├─ Yes → AKS (consolidate workloads)
   └─ No → Container Apps (avoid K8s complexity)
```

---

## Cost Estimates (Approximate)

Assumes a single MCP server handling ~1,000 requests/day in Japan East region.

| Scenario | Container Apps | Functions | AKS |
|---|---|---|---|
| **Low traffic** (100 req/day) | ~$0–5/mo | ~$0/mo (free tier) | ~$70/mo |
| **Medium traffic** (1K req/day) | ~$5–15/mo | ~$1–5/mo | ~$70/mo |
| **High traffic** (100K req/day) | ~$30–80/mo | ~$20–60/mo | ~$70–140/mo |
| **Always-on** (24/7 warm) | ~$30–60/mo | ~$50–100/mo | ~$70/mo |

> **Note:** AKS costs are dominated by the node pool VMs, which run continuously regardless of traffic. Container Apps and Functions benefit from scale-to-zero for intermittent workloads.
