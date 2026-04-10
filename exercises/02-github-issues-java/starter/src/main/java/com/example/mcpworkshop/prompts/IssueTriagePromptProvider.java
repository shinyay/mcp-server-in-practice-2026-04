package com.example.mcpworkshop.prompts;

import org.springframework.stereotype.Service;

/**
 * MCP Prompt provider for issue triage workflows.
 *
 * TODO: Create an MCP prompt that helps triage GitHub issues.
 *
 * Prompts are reusable prompt templates that an MCP client can invoke.
 * They provide structured guidance for LLM interactions.
 *
 * Suggested prompt to implement:
 *   - "triage-issue" — Analyzes a GitHub issue and suggests:
 *       • Priority level (critical / high / medium / low)
 *       • Suggested labels
 *       • Recommended assignee or team
 *       • Summary of the issue
 *
 * The prompt should accept parameters like:
 *   - owner: repository owner
 *   - repo: repository name
 *   - issueNumber: the issue to triage
 */
@Service
public class IssueTriagePromptProvider {

    // TODO: Implement an MCP prompt for issue triage
    //
    // Hint: Use Spring AI's prompt annotations to define a prompt template.
    // The prompt should instruct the LLM to analyze a given issue and
    // produce a structured triage recommendation.
}
