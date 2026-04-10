# Troubleshooting Guide

A comprehensive troubleshooting reference for common issues during the workshop.

## MCP Server Issues

### Server won't start
- Python: ModuleNotFoundError → install deps with `uv pip install -e .`
- Python: Port already in use → kill process on port 8000: `lsof -ti:8000 | xargs kill`
- Java: Build failure → check JDK version: `java --version` (needs 21+)
- Java: Spring AI version conflict → check pom.xml for correct Spring AI version

### Server starts but tools don't appear in Copilot
- Check .vscode/mcp.json is in the workspace root
- Verify the server type (stdio vs http) matches the configuration
- Check VS Code Output panel → "GitHub Copilot" for error messages
- Restart VS Code / reload window
- For stdio: verify the command and args are correct
- For http: verify the URL is accessible (curl test)

### Tools appear but calls fail
- Check GITHUB_TOKEN is set and has correct scopes
- Check API rate limits (GitHub: 5000/hour for authenticated)
- Look at server logs for error details
- Test with MCP Inspector for better error visibility

## Transport Issues

### stdio transport
- "Connection refused" → server process crashed, check stderr
- "Timeout" → server is blocking on stdin, check for input prompts
- JSON parse errors → check for print() statements polluting stdout

### Streamable HTTP transport
- "Connection refused" → verify host/port, check firewall
- CORS errors → configure CORS headers on server
- 401 Unauthorized → check OAuth token, verify audience/issuer
- 502 Bad Gateway → container not ready, check health endpoint
- Timeout → check connection timeout settings

## Azure Deployment Issues

### Container Apps
- Deployment fails → check ACR login, verify image exists
- Container crashes on start → check logs: `az containerapp logs show`
- Health check fails → verify health endpoint path and port
- Can't connect → check ingress configuration (external vs internal)
- Managed Identity not working → verify role assignments

### Azure Functions
- Cold start delays → expected for Consumption plan, use Premium for lower latency
- Timeout → default 5 min limit, configure in host.json
- SSE not working → Functions don't support persistent connections well

### AKS
- Pod CrashLoopBackOff → check: `kubectl logs <pod>`, look for OOM or config issues
- Service not reachable → verify Service selector matches Pod labels
- Ingress 404 → check Ingress rules and backend service name/port

## Azure AI Search + Cosmos DB Issues (Module 7)

### Azure AI Search
- "Index not found" → run seed script first
- Empty search results → check if documents were indexed (portal)
- Semantic search fails → verify semantic configuration exists on the index
- Permission denied → verify Search Index Data Contributor role on managed identity

### Cosmos DB
- "Database not found" → run seed script to create database/container
- Partition key error → ensure documents have /category field
- Cross-partition query slow → use partition key in queries when possible
- Permission denied → verify Cosmos DB Data Contributor role

## Development Environment Issues

### Dev Container
- Build fails → check Docker is running, sufficient disk space
- Extensions not installed → rebuild container
- Port not forwarded → check forwardPorts in devcontainer.json

### VS Code
- Copilot not showing MCP tools → reload window, check extension version
- MCP server not connecting → check Output panel for errors
- Python/Java not found → check PATH, activate venv

## Quick Diagnostic Commands
```bash
# Check Python environment
python3 --version && pip list | grep fastmcp

# Check Java environment
java --version && mvn --version

# Check Azure CLI
az account show --output table

# Test MCP server (stdio)
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | python server.py

# Test MCP server (HTTP)
curl -X POST http://localhost:8000/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'

# Check Azure Container App logs
az containerapp logs show --name APP --resource-group RG --follow

# Check Azure resource status
az resource list --resource-group mcp-workshop-rg --output table
```
