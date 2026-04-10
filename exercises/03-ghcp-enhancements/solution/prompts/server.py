from fastmcp import FastMCP

mcp = FastMCP("copilot-prompts")


@mcp.prompt()
def code_review(
    language: str, focus_areas: str = "security,performance,readability"
) -> str:
    """Structured code review prompt with configurable focus areas."""
    areas = [area.strip() for area in focus_areas.split(",")]
    areas_list = "\n".join(f"- **{area}**" for area in areas)

    return f"""You are an expert {language} code reviewer. Review the provided code
with a focus on the following areas:

{areas_list}

For **each finding**, use this format:

- **Severity**: Critical / Warning / Info
- **Location**: file name and line number(s)
- **Issue**: concise description of the problem
- **Fix**: concrete code or steps to resolve it
- **Why**: explain the impact if left unaddressed

After listing all findings, provide:

## Summary

- **Overall Score**: X / 10
- **Top 3 Action Items**:
  1. (most important fix)
  2. (second most important fix)
  3. (third most important fix)

Be thorough but practical — prioritize findings that affect production reliability."""


@mcp.prompt()
def adr_template(decision_title: str, context: str) -> str:
    """Generate an Architecture Decision Record."""
    return f"""# ADR: {decision_title}

## Status

Proposed

## Context

{context}

## Decision

<!-- Clearly state the decision that was made. -->

[Describe the chosen approach and the key reasons behind it.]

## Alternatives Considered

### Alternative 1: [Name]

- **Pros**: [List advantages]
- **Cons**: [List disadvantages]

### Alternative 2: [Name]

- **Pros**: [List advantages]
- **Cons**: [List disadvantages]

## Consequences

### Positive

- [Positive outcome 1]
- [Positive outcome 2]

### Negative

- [Negative outcome or trade-off 1]
- [Negative outcome or trade-off 2]

---

Please fill in the sections above based on the context provided. Ensure at least two
alternatives are evaluated with honest pros and cons, and that consequences cover both
positive and negative impacts of the decision."""


@mcp.prompt()
def generate_docs(doc_type: str = "readme") -> str:
    """Generate documentation based on the specified type."""
    templates = {
        "api": """Generate API documentation in OpenAPI / Swagger style for the provided code.

Include the following for each endpoint:

- **Method** and **Path** (e.g., `GET /api/users`)
- **Summary**: one-line description
- **Parameters**: name, location (path/query/header/body), type, required, description
- **Request Body**: schema with example JSON
- **Responses**: status code, description, and example response body
- **Authentication**: required auth method

Wrap examples in fenced code blocks with the appropriate language tag.""",

        "readme": """Generate a README.md with the following structure:

# Project Name

## Overview
Brief description of what the project does and why it exists.

## Features
- Key feature 1
- Key feature 2

## Prerequisites
List required tools, runtimes, and minimum versions.

## Installation
Step-by-step setup instructions with shell commands.

## Usage
Common usage examples with code snippets.

## Configuration
Environment variables and config files with descriptions.

## Development
How to run tests, lint, and contribute.

## License
License type and link.

Fill in each section based on the project context provided.""",

        "tutorial": """Generate a step-by-step tutorial with the following structure:

# Tutorial: [Title]

## What You'll Learn
Bullet list of learning objectives.

## Prerequisites
What the reader needs before starting.

## Steps

### Step 1: [Title]
Explanation, then a code block or command.

### Step 2: [Title]
Explanation, then a code block or command.

*(Continue with as many steps as needed.)*

## Verify It Works
How to confirm success (expected output, test command, screenshot description).

## Next Steps
Links or suggestions for further learning.

## Troubleshooting
Common issues and their solutions.

Keep language clear and beginner-friendly. Show expected output after each step.""",

        "changelog": """Generate a changelog following the [Keep a Changelog](https://keepachangelog.com/) format:

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- New features

### Changed
- Changes to existing functionality

### Deprecated
- Features that will be removed in future versions

### Removed
- Features that were removed

### Fixed
- Bug fixes

### Security
- Vulnerability fixes

## [X.Y.Z] - YYYY-MM-DD

(Repeat the categories above for each release.)

Populate the sections based on the commit history or changes described.""",
    }

    if doc_type not in templates:
        return (
            f"Unknown doc_type '{doc_type}'. "
            f"Supported types: {', '.join(templates.keys())}"
        )

    return templates[doc_type]


if __name__ == "__main__":
    mcp.run()
