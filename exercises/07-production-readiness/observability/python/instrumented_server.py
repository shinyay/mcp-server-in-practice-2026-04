"""Instrumented MCP Server with OpenTelemetry + Azure Monitor.

Demonstrates production observability patterns for MCP servers:
- Distributed tracing with OpenTelemetry
- Custom metrics (counters, histograms)
- Structured logging with correlation IDs
- Azure Monitor integration (optional)
- Health check endpoint for monitoring
"""

import asyncio
import os
import time
import logging
from functools import wraps

from fastmcp import FastMCP
from opentelemetry import trace, metrics
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.metrics import MeterProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor
from opentelemetry.sdk.metrics.export import PeriodicExportingMetricReader

# ---------------------------------------------------------------------------
# Telemetry setup: Azure Monitor in production, console exporter locally
# ---------------------------------------------------------------------------
connection_string = os.environ.get("APPLICATIONINSIGHTS_CONNECTION_STRING")

if connection_string:
    # Production: send telemetry to Azure Application Insights
    from azure.monitor.opentelemetry import configure_azure_monitor

    configure_azure_monitor(connection_string=connection_string)
else:
    # Local development: print spans to the console for debugging
    from opentelemetry.sdk.trace.export import ConsoleSpanExporter

    provider = TracerProvider()
    provider.add_span_processor(BatchSpanProcessor(ConsoleSpanExporter()))
    trace.set_tracer_provider(provider)

# ---------------------------------------------------------------------------
# Tracer & meter – used throughout the application
# ---------------------------------------------------------------------------
tracer = trace.get_tracer("mcp-server", "1.0.0")
meter = metrics.get_meter("mcp-server", "1.0.0")

# Custom metrics for MCP tool observability
tool_call_counter = meter.create_counter(
    "mcp.tool.calls",
    description="Number of MCP tool invocations",
    unit="1",
)
tool_call_duration = meter.create_histogram(
    "mcp.tool.duration",
    description="Duration of MCP tool calls",
    unit="ms",
)
tool_error_counter = meter.create_counter(
    "mcp.tool.errors",
    description="Number of MCP tool errors",
    unit="1",
)

# ---------------------------------------------------------------------------
# Structured logging
# ---------------------------------------------------------------------------
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s %(levelname)s %(name)s %(message)s",
)
logger = logging.getLogger("mcp-server")


# ---------------------------------------------------------------------------
# Instrumentation decorator – adds tracing & metrics to any MCP tool
# ---------------------------------------------------------------------------
def instrument_tool(func):
    """Decorator to add tracing and metrics to MCP tools.

    Wraps an async tool function so that every invocation:
    - Creates an OpenTelemetry span with tool metadata
    - Records call count and error count via counters
    - Records call duration via a histogram
    - Logs success / failure with structured context
    """

    @wraps(func)
    async def wrapper(*args, **kwargs):
        tool_name = func.__name__

        with tracer.start_as_current_span(f"tool.{tool_name}") as span:
            span.set_attribute("mcp.tool.name", tool_name)
            span.set_attribute("mcp.tool.args", str(kwargs))

            start_time = time.time()
            try:
                result = await func(*args, **kwargs)

                span.set_attribute("mcp.tool.success", True)
                tool_call_counter.add(1, {"tool": tool_name, "status": "success"})
                logger.info(
                    "Tool call succeeded: %s",
                    tool_name,
                    extra={"tool": tool_name, "args": kwargs},
                )
                return result

            except Exception as e:
                span.set_attribute("mcp.tool.success", False)
                span.set_attribute("mcp.tool.error", str(e))
                span.record_exception(e)

                tool_call_counter.add(1, {"tool": tool_name, "status": "error"})
                tool_error_counter.add(
                    1,
                    {"tool": tool_name, "error_type": type(e).__name__},
                )
                logger.error(
                    "Tool call failed: %s: %s",
                    tool_name,
                    e,
                    extra={"tool": tool_name, "error": str(e)},
                )
                raise

            finally:
                duration_ms = (time.time() - start_time) * 1000
                tool_call_duration.record(duration_ms, {"tool": tool_name})

    return wrapper


# ---------------------------------------------------------------------------
# MCP server & tools
# ---------------------------------------------------------------------------
mcp = FastMCP("instrumented-server")

# Record server start time for uptime reporting
START_TIME = time.time()


@mcp.tool()
@instrument_tool
async def example_tool(query: str) -> str:
    """An example instrumented tool that echoes the query."""
    # Simulate some async work (e.g., a database or API call)
    await asyncio.sleep(0.1)
    return f"Result for: {query}"


@mcp.tool()
async def health_check() -> dict:
    """Health check tool for monitoring systems.

    Returns server status, version, and uptime so external probes
    (e.g., Kubernetes liveness/readiness) can verify the server is alive.
    """
    return {
        "status": "healthy",
        "version": "1.0.0",
        "uptime_seconds": round(time.time() - START_TIME, 2),
    }


# ---------------------------------------------------------------------------
# Entry point
# ---------------------------------------------------------------------------
if __name__ == "__main__":
    logger.info("Starting instrumented MCP server")
    mcp.run(transport="streamable-http", host="0.0.0.0", port=8000)
