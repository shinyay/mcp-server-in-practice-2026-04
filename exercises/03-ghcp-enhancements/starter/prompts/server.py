from fastmcp import FastMCP

mcp = FastMCP("copilot-prompts")


# TODO: Implement a code review prompt
# The prompt should accept: language (str), focus_areas (str, default "security,performance,readability")
# It should return a structured review template instructing the LLM to:
# - Review code for the specified focus areas
# - For each finding, provide: Severity, Location, Issue, Fix, Why
# - End with a summary score (1-10) and top 3 action items
@mcp.prompt()
def code_review(
    language: str, focus_areas: str = "security,performance,readability"
) -> str:
    """Structured code review prompt with configurable focus areas."""
    # TODO: Return the prompt template string
    pass


# TODO: Implement an Architecture Decision Record (ADR) prompt
# Accept: decision_title (str), context (str)
# Return a template following ADR format: Status, Context, Decision, Alternatives, Consequences
@mcp.prompt()
def adr_template(decision_title: str, context: str) -> str:
    """Generate an Architecture Decision Record."""
    # TODO: Return the ADR template string
    pass


# TODO: Implement a documentation generation prompt
# Accept: doc_type (str) — one of "api", "readme", "tutorial", "changelog"
# Return appropriate documentation template
@mcp.prompt()
def generate_docs(doc_type: str = "readme") -> str:
    """Generate documentation based on the specified type."""
    # TODO: Return the documentation template
    pass


if __name__ == "__main__":
    mcp.run()
