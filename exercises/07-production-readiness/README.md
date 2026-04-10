# Exercise 07: Production Readiness

## Overview

Prepare your MCP server for production deployment. This module covers the three pillars of production readiness: **observability**, **CI/CD**, and **security**.

## Objectives

- Add structured logging and health checks for observability
- Set up CI/CD pipelines for automated testing and deployment
- Apply input validation, OAuth scopes, and audit logging for security

## Prerequisites

- Completed Exercise 05 (Azure Deployment) or a running MCP server
- GitHub repository with Actions enabled
- Azure Entra ID tenant (for OAuth sections)

---

## Part 1: Observability

Build confidence that your MCP server is running correctly in production.

📁 **Directory**: [`observability/`](./observability/)

**Topics covered**:
- Structured logging for tool invocations
- Health check endpoints
- Metrics and tracing patterns

---

## Part 2: CI/CD

Automate testing, building, and deploying your MCP server.

📁 **Directory**: [`ci-cd/`](./ci-cd/)

**Key files**:
- [`.github/workflows/ci.yml`](./ci-cd/.github/workflows/ci.yml) — Continuous integration: lint, test, and security scan on every push and PR
- [`.github/workflows/cd.yml`](./ci-cd/.github/workflows/cd.yml) — Continuous deployment: build container image and deploy to Azure Container Apps on merge to `main`

**CI pipeline** runs three parallel jobs:
1. **Python lint & test** — Ruff linting + pytest
2. **Java lint & test** — Maven verify + Checkstyle
3. **Security scan** — Trivy filesystem vulnerability scan

**CD pipeline** triggers on changes to `src/` or `Dockerfile` on `main`:
1. Authenticate to Azure using workload identity federation
2. Build and push container image to Azure Container Registry
3. Deploy to Azure Container Apps
4. Run a post-deployment health check

---

## Part 3: Security

Harden your MCP server against real-world threats.

📁 **Directory**: [`security/`](./security/)

**Key files**:
- [`input-validation-examples.md`](./security/input-validation-examples.md) — Defending against SQL injection, path traversal, and command injection in MCP tool parameters. Includes Python (Pydantic) and Java (Bean Validation) examples, plus rate limiting and audit logging patterns.
- [`oauth-scopes-design.md`](./security/oauth-scopes-design.md) — Designing OAuth scopes for MCP tools, mapping scopes to tools, Azure Entra ID app role configuration, and JWT token validation.

---

## Recommended Order

1. Start with **Observability** to understand what your server is doing
2. Move to **CI/CD** to automate your quality gates
3. Finish with **Security** to lock down access and validate inputs
