package com.example.mcpworkshop.prompts;

import org.springframework.ai.tool.annotation.Tool;
import org.springframework.ai.tool.annotation.ToolParam;
import org.springframework.stereotype.Service;

/**
 * MCP Prompt provider for issue triage workflows.
 *
 * Provides a reusable prompt template that guides the LLM through
 * a systematic issue triage process for a GitHub repository.
 */
@Service
public class IssueTriagePromptProvider {

    @Tool(description = "Generate a prompt that guides systematic triage of GitHub issues for a repository")
    public String triageIssues(
            @ToolParam(description = "Repository owner") String owner,
            @ToolParam(description = "Repository name") String repo) {

        return String.format("""
                You are an experienced GitHub issue triage assistant. Your task is to analyze \
                and triage open issues in the repository %s/%s.

                Follow this systematic process:

                1. **Gather Context**
                   - Use the getRepoInfo tool to understand the repository (language, description, purpose).
                   - Use the getLabels tool to see what labels are available.
                   - Use the listIssues tool to fetch open issues (state: "open").

                2. **For Each Issue, Analyze and Determine:**
                   a) **Priority Level** — Assign one of:
                      - 🔴 **Critical**: Security vulnerabilities, data loss, complete feature breakage
                      - 🟠 **High**: Major bugs affecting many users, important feature requests
                      - 🟡 **Medium**: Minor bugs, moderate improvements, non-urgent enhancements
                      - 🟢 **Low**: Cosmetic issues, nice-to-have features, minor documentation updates

                   b) **Issue Type** — Classify as:
                      - 🐛 Bug Report
                      - ✨ Feature Request
                      - ❓ Question / Support
                      - 📝 Documentation
                      - 🔧 Maintenance / Chore

                   c) **Suggested Labels** — Choose from the repository's available labels that best match.

                   d) **Recommended Team/Assignee** — Suggest who should handle it based on the issue content.

                   e) **Summary** — Write a one-line summary of the issue.

                3. **Produce a Triage Report** in this format:

                   ## Issue Triage Report for %s/%s

                   | # | Title | Priority | Type | Suggested Labels | Summary |
                   |---|-------|----------|------|------------------|---------|
                   | (issue number) | (title) | (priority) | (type) | (labels) | (summary) |

                   ### Detailed Analysis
                   For each issue, provide:
                   - **Issue #N: (title)**
                     - Priority: (level with reasoning)
                     - Type: (classification)
                     - Labels: (suggested labels)
                     - Assignee: (recommendation)
                     - Notes: (any additional observations)

                   ### Recommendations
                   - List any patterns noticed across issues
                   - Suggest process improvements if applicable
                   - Highlight any issues that need immediate attention
                """, owner, repo, owner, repo);
    }
}
