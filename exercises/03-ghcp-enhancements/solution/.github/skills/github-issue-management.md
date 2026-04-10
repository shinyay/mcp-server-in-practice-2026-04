# GitHub Issue Management

## Description

Expert at managing GitHub issues using MCP tools. This skill enables Copilot to create, update, triage, search, and report on issues efficiently by leveraging the GitHub MCP server's issue-related tools and resources.

## When to use

- Creating new issues with appropriate labels, assignees, and descriptions
- Updating existing issues (status, labels, comments)
- Triaging incoming issues — categorizing, prioritizing, and assigning
- Analyzing issue patterns (e.g., recurring bugs, stale issues)
- Generating issue reports and summaries
- Searching for duplicate or related issues before filing new ones

## Instructions

### Available MCP Tools

Use the following tools from the GitHub MCP server:

| Tool | Purpose |
|------|---------|
| `list_issues` | Retrieve issues for a repository (supports filters: state, labels, assignee) |
| `get_issue` | Fetch full details of a single issue by number |
| `create_issue` | Create a new issue with title, body, labels, and assignees |
| `search_issues` | Search issues across repositories using query syntax |

Also check the **labels** resource to see which labels are available in the repository before assigning them.

### Workflows

#### Creating a New Issue

1. **Search first** — use `search_issues` to check for duplicates or related issues.
2. **Check labels** — read the labels resource to pick the correct labels.
3. **Create the issue** with `create_issue`:
   - Write a clear, actionable title (imperative mood, ≤ 70 chars).
   - Structure the body with sections: **Description**, **Steps to Reproduce** (for bugs), **Expected Behavior**, **Acceptance Criteria**.
   - Assign relevant labels (e.g., `bug`, `enhancement`, `priority/high`).
   - Assign to the appropriate team member if known.

#### Triaging Issues

1. Use `list_issues` with `state=open` and no label filter to find un-triaged issues.
2. For each issue, read it with `get_issue` and:
   - Add a **type** label: `bug`, `enhancement`, `documentation`, `question`.
   - Add a **priority** label: `priority/critical`, `priority/high`, `priority/medium`, `priority/low`.
   - Add a **component** or **area** label if applicable.
   - Assign to the right person or team.
3. If the issue is a duplicate, comment referencing the original and close it.

#### Analyzing Issue Patterns

1. Use `list_issues` or `search_issues` to gather issues by label or keyword.
2. Group findings by category (component, type, priority).
3. Summarize trends: most common bug areas, average time-to-close, stale issues.
4. Present the analysis in a concise Markdown table or bullet list.

### Best Practices

- Always search for duplicates before creating a new issue.
- Use consistent label taxonomy across the repository.
- Write issue titles that can be understood without reading the body.
- Include reproduction steps and environment details for bugs.
- Reference related issues and PRs using `#number` syntax.
- Follow the issue triage prompt if one is configured in the project.
