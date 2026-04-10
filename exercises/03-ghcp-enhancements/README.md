# Exercise 03: Enhance GitHub Copilot Behavior

## Overview

Learn to customize GitHub Copilot using MCP prompt templates, custom skills (SKILL.md), custom instructions, and context enrichment servers.

## Objectives

- Design MCP prompt templates that standardize Copilot workflows
- Create Custom Skills (SKILL.md) for reusable capabilities
- Write custom instructions (`copilot-instructions.md`) for project context
- Build a context enrichment MCP server

## Prerequisites

- Completed Exercises 01 and 02
- Python 3.12+ with `fastmcp` installed
- GitHub Copilot extension in VS Code

## Parts

### Part A: MCP Prompt Templates (20 min)

Open `starter/prompts/server.py` and implement 3 prompt templates:

1. **`code_review`** — A structured code review prompt that accepts a language and configurable focus areas, returning a template that instructs the LLM to provide severity, location, issue, fix, and reasoning for each finding.

2. **`adr_template`** — An Architecture Decision Record prompt that generates a structured ADR with Status, Context, Decision, Alternatives Considered, and Consequences sections.

3. **`generate_docs`** — A documentation generator prompt that produces different templates based on the doc type (api, readme, tutorial, changelog).

**Test your prompts:**

```bash
cd starter/prompts
fastmcp dev server.py
```

### Part B: Custom Skills — SKILL.md (15 min)

Open the SKILL.md files in `starter/.github/skills/` and complete them:

1. **`github-issue-management.md`** — Write a skill that makes Copilot an expert at managing GitHub issues. Include when to activate, available MCP tools, step-by-step workflows, and best practices.

2. **`azure-deployment.md`** — Write a skill that guides deploying MCP servers to Azure. Cover Container Apps, Functions, and AKS deployment options.

**Key principles for SKILL.md:**

- Write clear trigger conditions (when should the skill activate?)
- Provide step-by-step instructions Copilot can follow
- Reference specific MCP tools by name
- Include error handling guidance

### Part C: Custom Instructions (10 min)

Open `starter/.github/copilot-instructions.md` and write project-specific instructions:

- **Project Context** — Describe what this project does
- **Coding Conventions** — Define type hints, docstring style, error handling patterns
- **Architecture** — Describe the system architecture so Copilot understands the codebase

These instructions are automatically included in every Copilot interaction within the repository.

### Part D: Context Enrichment Server (15 min)

Open `starter/context-server/server.py` and implement resources and tools that provide project context to Copilot:

1. **`coding_conventions`** resource — Return project coding conventions as Markdown
2. **`architecture_overview`** resource — Return the system architecture overview
3. **`tech_stack`** resource — Return technology stack details
4. **`recent_changes`** tool — Run `git log` and return formatted commit history

**Test your server:**

```bash
cd starter/context-server
fastmcp dev server.py
```

## Validation Checklist

- [ ] Prompt templates return well-structured strings (not `None`)
- [ ] SKILL.md files have clear descriptions, triggers, and instructions
- [ ] `copilot-instructions.md` covers project context, conventions, and architecture
- [ ] Context server resources return meaningful content
- [ ] Context server `recent_changes` tool executes `git log` successfully

## Solution

Reference solutions are available in the `solution/` directory.