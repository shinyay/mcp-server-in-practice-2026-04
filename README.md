# MCP Server Development Workshop

> Build production-ready MCP servers with Python, Java, TypeScript, Go, and C#, deploy to Azure, and supercharge GitHub Copilot.

[![Open in GitHub Codespaces](https://github.com/codespaces/badge.svg)](https://codespaces.new/shinyay/mcp-server-in-practice)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://gist.githubusercontent.com/shinyay/56e54ee4c0e22db8211e05e70a63247e/raw/f3ac65a05ed8c8ea70b653875ccac0c6dbc10ba1/LICENSE)

## Overview

A **2-day hands-on workshop** for building MCP (Model Context Protocol) servers — from local prototypes to cloud-deployed production services.

- **Languages:** Python ([FastMCP](https://gofastmcp.com)), Java/Kotlin ([Spring AI MCP](https://docs.spring.io/spring-ai/reference/api/mcp.html)), TypeScript ([MCP TypeScript SDK](https://github.com/modelcontextprotocol/typescript-sdk)), Go ([MCP Go SDK](https://github.com/mark3labs/mcp-go)), C# ([MCP C# SDK](https://github.com/modelcontextprotocol/csharp-sdk)) — **5 languages supported**
- **Progressive path:** local stdio → remote Streamable HTTP → Azure cloud deployment
- **8 modules, 3 hands-on projects:** GitHub Issues server, Copilot enhancements, RAG knowledge base
- **Target audience:** mixed — beginners to advanced developers

## Prerequisites

- [ ] **GitHub account** with [Copilot](https://github.com/features/copilot) access
- [ ] **VS Code** with Copilot extensions
- [ ] **Python 3.12+** (`python --version`)
- [ ] **JDK 21+** (`java --version`)
- [ ] **Node.js 22+** (`node --version`) — *optional, for TypeScript exercises*
- [ ] **Go 1.22+** (`go version`) — *optional, for Go exercises*
- [ ] **.NET 9+** (`dotnet --version`) — *optional, for C# exercises*
- [ ] **Azure CLI** (`az --version`)
- [ ] **Azure subscription** (free tier works for most exercises)
- [ ] **GitHub Personal Access Token** with `repo` scope
- [ ] **Docker** (for container deployment modules)

## 🚀 Quick Start

```bash
git clone https://github.com/shinyay/mcp-server-in-practice.git
cd mcp-server-in-practice
```

**Option 1: Dev Containers (recommended)**
Click the **"Open in GitHub Codespaces"** badge above, or open the repo in VS Code and select **"Reopen in Container"**.

**Option 2: Manual setup**
See [SETUP.md](SETUP.md) for detailed environment configuration instructions.

## 📅 Workshop Schedule

### Day 1: Foundations & Local MCP Development

| Time | Module | Description |
|------|--------|-------------|
| 60 min | **Module 1 — MCP Protocol Fundamentals** | Architecture, primitives (tools/resources/prompts), transports, lifecycle |
| 90 min | **Module 2 — Python MCP Server with FastMCP** | Build a GitHub Issues MCP server in Python |
| 90 min | **Module 3 — Java MCP Server with Spring AI** | Build the same server in Java/Kotlin, compare SDK patterns |
| 60 min | **Module 4 — Enhance GitHub Copilot** | Custom prompts, agent skills, context enrichment via MCP |

### Day 2: Remote Deployment & Advanced Patterns

| Time | Module | Description |
|------|--------|-------------|
| 75 min | **Module 5 — stdio → Streamable HTTP** | Remote transport migration, OAuth 2.1, Azure Entra ID |
| 90 min | **Module 6 — Deploy to Azure** | Container Apps (hands-on), Functions & AKS (demo) |
| 90 min | **Module 7 — Knowledge Base RAG Server** | Azure AI Search + Cosmos DB MCP server |
| 75 min | **Module 8 — Production Readiness** | Security, observability, CI/CD, architecture patterns |

## 📁 Repository Structure

```
mcp-server-in-practice/
├── docs/               # Module slides and reference materials
├── exercises/          # Hands-on exercise starter code and solutions
│   ├── 01-mcp-fundamentals/
│   ├── 01-github-issues-typescript/   # TypeScript GitHub Issues server
│   ├── 01-github-issues-go/           # Go GitHub Issues server
│   ├── 01-github-issues-csharp/       # C# GitHub Issues server
│   ├── 02-python-mcp-server/
│   ├── 03-java-mcp-server/
│   ├── 04-copilot-enhancement/
│   ├── 05-remote-transport/           # Python, Java, TypeScript, Go, C#
│   ├── 06-azure-deployment/           # Container Apps for all languages
│   ├── 07-rag-knowledge-base/         # Multi-language RAG server
│   └── 08-production-readiness/       # Observability for all languages
├── infrastructure/     # Azure Bicep templates and deployment scripts
├── .devcontainer/      # Dev Container / Codespaces configuration
└── README.md
```

## 🛠️ Exercises

| # | Folder | Description |
|---|--------|-------------|
| 1 | `exercises/01-mcp-fundamentals` | Explore MCP protocol concepts and message flows |
| 2 | `exercises/02-python-mcp-server` | Build a GitHub Issues MCP server with FastMCP |
| 3 | `exercises/03-java-mcp-server` | Build a GitHub Issues MCP server with Spring AI MCP |
| 3b | `exercises/01-github-issues-typescript` | Build a GitHub Issues MCP server with TypeScript SDK |
| 3c | `exercises/01-github-issues-go` | Build a GitHub Issues MCP server with Go SDK |
| 3d | `exercises/01-github-issues-csharp` | Build a GitHub Issues MCP server with C# SDK |
| 4 | `exercises/04-copilot-enhancement` | Enhance GitHub Copilot with custom prompts and skills |
| 5 | `exercises/05-remote-transport` | Migrate from stdio to Streamable HTTP transport |
| 6 | `exercises/06-azure-deployment` | Deploy MCP servers to Azure Container Apps |
| 7 | `exercises/07-rag-knowledge-base` | Build a RAG-powered knowledge base MCP server |

## 🔧 Technology Stack

| Category | Technology |
|----------|------------|
| Protocol | MCP (Model Context Protocol) |
| Python SDK | FastMCP |
| Java SDK | Spring AI MCP |
| TypeScript SDK | MCP TypeScript SDK (`@modelcontextprotocol/sdk`) |
| Go SDK | mcp-go |
| C# SDK | MCP C# SDK (`ModelContextProtocol`) |
| Client | GitHub Copilot / VS Code |
| Cloud | Azure (Container Apps, Functions, AKS) |
| Database | Azure Cosmos DB + Azure AI Search |
| Auth | OAuth 2.1 / Azure Entra ID |
| IaC | Azure Bicep |
| CI/CD | GitHub Actions |
| Observability | OpenTelemetry + Azure Monitor |

## 📚 Additional Resources

- [MCP Specification](https://modelcontextprotocol.io/specification)
- [MCP SDKs](https://modelcontextprotocol.io/docs/sdk)
- [FastMCP Documentation](https://gofastmcp.com)
- [Spring AI MCP Reference](https://docs.spring.io/spring-ai/reference/api/mcp.html)
- [Azure Container Apps](https://learn.microsoft.com/azure/container-apps/)
- [GitHub Blog — How to Build Secure and Scalable Remote MCP Servers](https://github.blog/ai-and-ml/generative-ai/how-to-build-secure-and-scalable-remote-mcp-servers/)

## License

Released under the [MIT license](https://gist.githubusercontent.com/shinyay/56e54ee4c0e22db8211e05e70a63247e/raw/f3ac65a05ed8c8ea70b653875ccac0c6dbc10ba1/LICENSE).

## Author

- github: <https://github.com/shinyay>
- bluesky: <https://bsky.app/profile/yanashin.bsky.social>
- twitter: <https://twitter.com/yanashin18618>
- mastodon: <https://mastodon.social/@yanashin>
- linkedin: <https://www.linkedin.com/in/yanashin/>
