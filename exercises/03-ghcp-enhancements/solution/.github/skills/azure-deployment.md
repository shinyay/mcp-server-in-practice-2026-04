# Azure MCP Server Deployment

## Description

Guides deploying MCP servers to Azure services. Provides step-by-step instructions for Azure Container Apps, Azure Functions, and Azure Kubernetes Service (AKS), including Dockerfile creation, Managed Identity configuration, and troubleshooting.

## When to use

- Deploying an MCP server to Azure Container Apps, Azure Functions, or AKS
- Creating Dockerfiles for MCP server containers
- Configuring authentication and Managed Identity for Azure-hosted MCP servers
- Troubleshooting Azure deployment failures
- Choosing between Azure deployment targets

## Instructions

### Choosing a Deployment Target

| Criteria | Container Apps | Azure Functions | AKS |
|----------|---------------|-----------------|-----|
| Best for | Stateless HTTP MCP servers | Event-driven / lightweight tools | Complex multi-server deployments |
| Scaling | Automatic (0 → N) | Consumption-based auto-scale | Manual or HPA-based |
| Complexity | Low | Low | High |
| Cost (low traffic) | Very low (scale to zero) | Very low (consumption plan) | Higher (always-on nodes) |
| Container support | Native | Custom handler or container | Native |

**Recommendation**: Start with **Azure Container Apps** for most MCP servers. Use **Azure Functions** for lightweight, event-driven tools. Use **AKS** only for large-scale or multi-server deployments.

### Deploying to Azure Container Apps

#### 1. Create a Dockerfile

```dockerfile
FROM python:3.12-slim

WORKDIR /app
COPY pyproject.toml .
RUN pip install --no-cache-dir .
COPY . .

EXPOSE 8000
CMD ["python", "server.py"]
```

#### 2. Build and push the container image

```bash
az acr create --name <acr-name> --resource-group <rg> --sku Basic
az acr build --registry <acr-name> --image mcp-server:latest .
```

#### 3. Create the Container App

```bash
az containerapp env create \
  --name <env-name> \
  --resource-group <rg> \
  --location <region>

az containerapp create \
  --name <app-name> \
  --resource-group <rg> \
  --environment <env-name> \
  --image <acr-name>.azurecr.io/mcp-server:latest \
  --target-port 8000 \
  --ingress external \
  --registry-server <acr-name>.azurecr.io
```

#### 4. Configure Managed Identity

```bash
az containerapp identity assign \
  --name <app-name> \
  --resource-group <rg> \
  --system-assigned
```

Grant the identity access to required resources (e.g., Key Vault, Storage):

```bash
az role assignment create \
  --assignee <identity-principal-id> \
  --role "Key Vault Secrets User" \
  --scope <keyvault-resource-id>
```

### Deploying to Azure Functions

#### 1. Create a Function App (Python)

```bash
func init mcp-function --python
cd mcp-function
func new --name McpHandler --template "HTTP trigger"
```

#### 2. Implement the function

Wrap your MCP server logic inside the HTTP trigger function. Use the `functions.http_type` decorators for request/response handling.

#### 3. Deploy

```bash
az functionapp create \
  --name <func-name> \
  --resource-group <rg> \
  --consumption-plan-location <region> \
  --runtime python \
  --runtime-version 3.12 \
  --os-type Linux \
  --storage-account <storage-name>

func azure functionapp publish <func-name>
```

#### 4. Configure Managed Identity

```bash
az functionapp identity assign \
  --name <func-name> \
  --resource-group <rg>
```

### Deploying to AKS

#### 1. Create an AKS cluster (if needed)

```bash
az aks create \
  --name <aks-name> \
  --resource-group <rg> \
  --node-count 2 \
  --enable-managed-identity \
  --generate-ssh-keys

az aks get-credentials --name <aks-name> --resource-group <rg>
```

#### 2. Deploy the MCP server

Create a Kubernetes deployment and service:

```yaml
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
    metadata:
      labels:
        app: mcp-server
    spec:
      containers:
        - name: mcp-server
          image: <acr-name>.azurecr.io/mcp-server:latest
          ports:
            - containerPort: 8000
---
apiVersion: v1
kind: Service
metadata:
  name: mcp-server
spec:
  type: LoadBalancer
  ports:
    - port: 80
      targetPort: 8000
  selector:
    app: mcp-server
```

```bash
kubectl apply -f deployment.yaml
```

#### 3. Enable Workload Identity

```bash
az aks update --name <aks-name> --resource-group <rg> --enable-oidc-issuer --enable-workload-identity
```

### Troubleshooting

| Symptom | Likely Cause | Fix |
|---------|-------------|-----|
| Container fails to start | Missing dependency or bad CMD | Check `az containerapp logs show` output; verify Dockerfile CMD |
| 502 / 503 errors | App not listening on the right port | Ensure `--target-port` matches the port your server binds to |
| Permission denied to Azure resource | Managed Identity missing role | Assign the required RBAC role to the identity |
| Image pull error | ACR not linked or wrong image tag | Run `az containerapp registry set` or verify image name |
| Cold-start latency (Functions) | Consumption plan spin-up | Switch to Premium plan or add a warm-up trigger |
