// Instrumented MCP Server with OpenTelemetry.
//
// Demonstrates production observability patterns for MCP servers:
//   - Distributed tracing with OpenTelemetry
//   - Custom metrics (counters, histograms)
//   - instrumentTool wrapper middleware
//   - Health check endpoint for monitoring
//   - Azure Monitor integration via OTLP (optional)
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

// ---------------------------------------------------------------------------
// Telemetry Setup
// ---------------------------------------------------------------------------

var (
	tracer trace.Tracer
	meter  metric.Meter

	toolCallCounter  metric.Int64Counter
	toolCallDuration metric.Float64Histogram
	toolErrorCounter metric.Int64Counter
)

// initTelemetry configures OpenTelemetry with either an OTLP exporter
// (for production / Azure Monitor) or a console exporter (for local dev).
func initTelemetry(ctx context.Context) func() {
	res, _ := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String("mcp-server"),
			semconv.ServiceVersionKey.String("1.0.0"),
		),
	)

	// --- Trace provider ---
	var spanExporter sdktrace.SpanExporter
	otlpEndpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")

	if otlpEndpoint != "" {
		// Production: send traces to an OTLP collector (e.g. Azure Monitor)
		exp, err := otlptracehttp.New(ctx,
			otlptracehttp.WithEndpoint(otlpEndpoint),
		)
		if err != nil {
			log.Printf("Warning: OTLP trace exporter init failed: %v", err)
		} else {
			spanExporter = exp
		}
	}

	if spanExporter == nil {
		// Local development: print spans to stdout
		exp, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
		if err != nil {
			log.Fatalf("Failed to create console trace exporter: %v", err)
		}
		spanExporter = exp
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(spanExporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	// --- Metric provider ---
	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
	)
	otel.SetMeterProvider(mp)

	// --- Create tracer & meter ---
	tracer = otel.Tracer("mcp-server", trace.WithInstrumentationVersion("1.0.0"))
	meter = otel.Meter("mcp-server", metric.WithInstrumentationVersion("1.0.0"))

	// --- Custom metrics ---
	var err error
	toolCallCounter, err = meter.Int64Counter("mcp.tool.calls",
		metric.WithDescription("Number of MCP tool invocations"),
		metric.WithUnit("1"),
	)
	if err != nil {
		log.Printf("Warning: failed to create tool call counter: %v", err)
	}

	toolCallDuration, err = meter.Float64Histogram("mcp.tool.duration",
		metric.WithDescription("Duration of MCP tool calls"),
		metric.WithUnit("ms"),
	)
	if err != nil {
		log.Printf("Warning: failed to create tool duration histogram: %v", err)
	}

	toolErrorCounter, err = meter.Int64Counter("mcp.tool.errors",
		metric.WithDescription("Number of MCP tool errors"),
		metric.WithUnit("1"),
	)
	if err != nil {
		log.Printf("Warning: failed to create tool error counter: %v", err)
	}

	// Shutdown function flushes both providers
	return func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = tp.Shutdown(shutdownCtx)
		_ = mp.Shutdown(shutdownCtx)
	}
}

// ---------------------------------------------------------------------------
// Instrumentation Middleware
// ---------------------------------------------------------------------------

// ToolHandlerFunc is a generic MCP tool handler signature.
type ToolHandlerFunc[T any] func(context.Context, *mcp.CallToolRequest, T) (*mcp.CallToolResult, any, error)

// instrumentTool wraps an MCP tool handler with OpenTelemetry tracing and
// metrics. Every invocation creates a span, records call count / error count,
// and measures duration.
func instrumentTool[T any](name string, fn ToolHandlerFunc[T]) ToolHandlerFunc[T] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input T) (*mcp.CallToolResult, any, error) {
		ctx, span := tracer.Start(ctx, fmt.Sprintf("tool.%s", name),
			trace.WithAttributes(
				attribute.String("mcp.tool.name", name),
			),
		)
		defer span.End()

		// Record args as a span attribute (for debugging; truncated for safety)
		if argsJSON, err := json.Marshal(input); err == nil {
			args := string(argsJSON)
			if len(args) > 500 {
				args = args[:500] + "..."
			}
			span.SetAttributes(attribute.String("mcp.tool.args", args))
		}

		startTime := time.Now()

		result, meta, err := fn(ctx, req, input)

		durationMs := float64(time.Since(startTime).Milliseconds())
		toolCallDuration.Record(ctx, durationMs,
			metric.WithAttributes(attribute.String("tool", name)),
		)

		if err != nil {
			span.SetStatus(codes.Error, err.Error())
			span.RecordError(err)
			span.SetAttributes(attribute.Bool("mcp.tool.success", false))
			toolCallCounter.Add(ctx, 1,
				metric.WithAttributes(
					attribute.String("tool", name),
					attribute.String("status", "error"),
				),
			)
			toolErrorCounter.Add(ctx, 1,
				metric.WithAttributes(
					attribute.String("tool", name),
					attribute.String("error_type", fmt.Sprintf("%T", err)),
				),
			)
			log.Printf("Tool call failed: %s: %v (%.1fms)", name, err, durationMs)
		} else {
			span.SetAttributes(attribute.Bool("mcp.tool.success", true))
			toolCallCounter.Add(ctx, 1,
				metric.WithAttributes(
					attribute.String("tool", name),
					attribute.String("status", "success"),
				),
			)
			log.Printf("Tool call succeeded: %s (%.1fms)", name, durationMs)
		}

		return result, meta, err
	}
}

// ---------------------------------------------------------------------------
// Example Tool
// ---------------------------------------------------------------------------

type ExampleToolInput struct {
	Query string `json:"query" jsonschema:"description=A search query to echo back"`
}

func exampleTool(ctx context.Context, _ *mcp.CallToolRequest, input ExampleToolInput) (*mcp.CallToolResult, any, error) {
	// Simulate some work
	time.Sleep(100 * time.Millisecond)
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Result for: %s", input.Query)}},
	}, nil, nil
}

// ---------------------------------------------------------------------------
// Health Check
// ---------------------------------------------------------------------------

var startTime = time.Now()

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	uptime := time.Since(startTime).Seconds()
	fmt.Fprintf(w, `{"status":"healthy","version":"1.0.0","uptime_seconds":%.2f}`, uptime)
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	ctx := context.Background()
	shutdown := initTelemetry(ctx)
	defer shutdown()

	server := mcp.NewServer(
		&mcp.Implementation{Name: "instrumented-server", Version: "1.0.0"},
		nil,
	)

	// Register the example tool with instrumentation wrapper
	mcp.AddTool(server, &mcp.Tool{
		Name:        "example_tool",
		Description: "An example instrumented tool that echoes the query",
	}, instrumentTool("example_tool", exampleTool))

	// Health check tool (no instrumentation — lightweight by design)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "health_check",
		Description: "Health check tool for monitoring systems",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		data, _ := json.Marshal(map[string]interface{}{
			"status":         "healthy",
			"version":        "1.0.0",
			"uptime_seconds": time.Since(startTime).Seconds(),
		})
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
		}, nil, nil
	})

	// --- HTTP Server ---
	mcpHandler := mcp.NewStreamableHTTPHandler(server, nil)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.Handle("/mcp", mcpHandler)
	mux.Handle("/mcp/", mcpHandler)

	addr := ":8000"
	log.Printf("Starting instrumented MCP server on %s", addr)
	log.Printf("  MCP endpoint : http://localhost%s/mcp", addr)
	log.Printf("  Health check : http://localhost%s/health", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
