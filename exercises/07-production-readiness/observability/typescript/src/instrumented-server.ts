/**
 * Instrumented MCP Server with OpenTelemetry + Azure Monitor.
 *
 * Demonstrates production observability patterns for MCP servers:
 * - Distributed tracing with OpenTelemetry
 * - Custom metrics (counters, histograms)
 * - Structured logging with correlation IDs
 * - Azure Monitor integration (optional)
 * - Health check endpoint for monitoring
 */

import express from "express";
import { randomUUID } from "node:crypto";
import { McpServer } from "@modelcontextprotocol/sdk/server/mcp.js";
import { StreamableHTTPServerTransport } from "@modelcontextprotocol/sdk/server/streamableHttp.js";
import { z } from "zod";

import { trace, metrics, Span, SpanStatusCode } from "@opentelemetry/api";
import { NodeSDK } from "@opentelemetry/sdk-node";
import { ConsoleSpanExporter } from "@opentelemetry/sdk-trace-node";
import {
  PeriodicExportingMetricReader,
  ConsoleMetricExporter,
} from "@opentelemetry/sdk-metrics";

// ---------------------------------------------------------------------------
// Telemetry setup: Azure Monitor in production, console exporter locally
// ---------------------------------------------------------------------------

const connectionString = process.env.APPLICATIONINSIGHTS_CONNECTION_STRING;

if (connectionString) {
  // Production: send telemetry to Azure Application Insights
  const { useAzureMonitor } = await import("@azure/monitor-opentelemetry");
  useAzureMonitor({ azureMonitorExporterOptions: { connectionString } });
  console.error("Telemetry: Azure Monitor configured");
} else {
  // Local development: print spans and metrics to console
  const sdk = new NodeSDK({
    traceExporter: new ConsoleSpanExporter(),
    metricReader: new PeriodicExportingMetricReader({
      exporter: new ConsoleMetricExporter(),
      exportIntervalMillis: 30_000,
    }),
  });
  sdk.start();
  console.error("Telemetry: Console exporter configured (dev mode)");
}

// ---------------------------------------------------------------------------
// Tracer & meter — used throughout the application
// ---------------------------------------------------------------------------

const tracer = trace.getTracer("mcp-server", "1.0.0");
const meter = metrics.getMeter("mcp-server", "1.0.0");

// Custom metrics for MCP tool observability
const toolCallCounter = meter.createCounter("mcp.tool.calls", {
  description: "Number of MCP tool invocations",
  unit: "1",
});
const toolCallDuration = meter.createHistogram("mcp.tool.duration", {
  description: "Duration of MCP tool calls",
  unit: "ms",
});
const toolErrorCounter = meter.createCounter("mcp.tool.errors", {
  description: "Number of MCP tool errors",
  unit: "1",
});

// ---------------------------------------------------------------------------
// Structured logger (simple console-based for portability)
// ---------------------------------------------------------------------------

function log(level: string, message: string, extra?: Record<string, unknown>) {
  const entry = {
    timestamp: new Date().toISOString(),
    level,
    name: "mcp-server",
    message,
    ...extra,
  };
  if (level === "error") {
    console.error(JSON.stringify(entry));
  } else {
    console.error(JSON.stringify(entry));
  }
}

// ---------------------------------------------------------------------------
// Instrumentation wrapper — adds tracing & metrics to any MCP tool handler
// ---------------------------------------------------------------------------

type ToolHandler<P> = (params: P) => Promise<{
  content: Array<{ type: "text"; text: string }>;
  isError?: boolean;
}>;

/**
 * Wrap an MCP tool handler with OpenTelemetry instrumentation.
 *
 * Every invocation:
 * - Creates an OpenTelemetry span with tool metadata
 * - Records call count and error count via counters
 * - Records call duration via a histogram
 * - Logs success / failure with structured context
 */
function instrumentTool<P>(toolName: string, handler: ToolHandler<P>): ToolHandler<P> {
  return async (params: P) => {
    return tracer.startActiveSpan(`tool.${toolName}`, async (span: Span) => {
      span.setAttribute("mcp.tool.name", toolName);
      span.setAttribute("mcp.tool.args", JSON.stringify(params));

      const startTime = performance.now();
      try {
        const result = await handler(params);

        span.setAttribute("mcp.tool.success", true);
        span.setStatus({ code: SpanStatusCode.OK });
        toolCallCounter.add(1, { tool: toolName, status: "success" });
        log("info", `Tool call succeeded: ${toolName}`, { tool: toolName });

        return result;
      } catch (error) {
        const errorMessage = error instanceof Error ? error.message : String(error);

        span.setAttribute("mcp.tool.success", false);
        span.setAttribute("mcp.tool.error", errorMessage);
        span.setStatus({ code: SpanStatusCode.ERROR, message: errorMessage });
        if (error instanceof Error) {
          span.recordException(error);
        }

        toolCallCounter.add(1, { tool: toolName, status: "error" });
        toolErrorCounter.add(1, {
          tool: toolName,
          error_type: error instanceof Error ? error.constructor.name : "Unknown",
        });
        log("error", `Tool call failed: ${toolName}: ${errorMessage}`, {
          tool: toolName,
          error: errorMessage,
        });

        throw error;
      } finally {
        const durationMs = performance.now() - startTime;
        toolCallDuration.record(durationMs, { tool: toolName });
        span.end();
      }
    });
  };
}

// ---------------------------------------------------------------------------
// MCP server & tools
// ---------------------------------------------------------------------------

const START_TIME = Date.now();

function createMcpServer(): McpServer {
  const server = new McpServer({
    name: "instrumented-server",
    version: "1.0.0",
  });

  // Example instrumented tool
  server.tool(
    "example_tool",
    "An example instrumented tool that echoes the query",
    {
      query: z.string().describe("Query string to echo"),
    },
    instrumentTool("example_tool", async ({ query }) => {
      // Simulate async work (e.g., a database or API call)
      await new Promise((resolve) => setTimeout(resolve, 100));
      return {
        content: [{ type: "text" as const, text: `Result for: ${query}` }],
      };
    }),
  );

  // Health check tool for monitoring systems
  server.tool(
    "health_check",
    "Health check tool for monitoring systems. Returns server status, version, and uptime.",
    {},
    async () => {
      const result = {
        status: "healthy",
        version: "1.0.0",
        uptime_seconds: Math.round((Date.now() - START_TIME) / 1000),
      };
      return {
        content: [{ type: "text" as const, text: JSON.stringify(result, null, 2) }],
      };
    },
  );

  return server;
}

// ---------------------------------------------------------------------------
// Express app — Streamable HTTP transport on port 3000
// ---------------------------------------------------------------------------

const app = express();
app.use(express.json());

// HTTP health endpoint (separate from MCP tool) for load balancers / k8s probes
app.get("/health", (_req, res) => {
  res.json({
    status: "healthy",
    version: "1.0.0",
    uptime_seconds: Math.round((Date.now() - START_TIME) / 1000),
  });
});

const transports = new Map<string, StreamableHTTPServerTransport>();

app.post("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;

  if (sessionId && transports.has(sessionId)) {
    const transport = transports.get(sessionId)!;
    await transport.handleRequest(req, res);
    return;
  }

  const transport = new StreamableHTTPServerTransport({
    sessionIdGenerator: () => randomUUID(),
  });

  transport.onclose = () => {
    const sid = transport.sessionId;
    if (sid) transports.delete(sid);
  };

  const sessionServer = createMcpServer();
  await sessionServer.connect(transport);

  if (transport.sessionId) {
    transports.set(transport.sessionId, transport);
  }

  await transport.handleRequest(req, res);
});

app.get("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;
  if (!sessionId || !transports.has(sessionId)) {
    res.status(400).json({ error: "Invalid or missing session ID" });
    return;
  }
  const transport = transports.get(sessionId)!;
  await transport.handleRequest(req, res);
});

app.delete("/mcp", async (req, res) => {
  const sessionId = req.headers["mcp-session-id"] as string | undefined;
  if (sessionId && transports.has(sessionId)) {
    const transport = transports.get(sessionId)!;
    await transport.handleRequest(req, res);
    transports.delete(sessionId);
  } else {
    res.status(400).json({ error: "Invalid or missing session ID" });
  }
});

const PORT = parseInt(process.env.PORT ?? "3000", 10);

log("info", "Starting instrumented MCP server");
app.listen(PORT, "0.0.0.0", () => {
  log("info", `Instrumented MCP server listening on port ${PORT}`, { port: PORT });
  console.error(`Endpoint: http://localhost:${PORT}/mcp`);
  console.error(`Health:   http://localhost:${PORT}/health`);
});
