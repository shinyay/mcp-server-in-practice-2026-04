"""Azure Functions wrapper for MCP Server.

This demonstrates running an MCP server as an Azure Function.
Note: Azure Functions have limitations with long-lived connections,
making them best suited for simple, stateless tool-only MCP servers.
"""
import azure.functions as func
import json
import logging

app = func.FunctionApp()


@app.route(route="mcp", methods=["POST"], auth_level=func.AuthLevel.FUNCTION)
async def mcp_handler(req: func.HttpRequest) -> func.HttpResponse:
    """Handle MCP JSON-RPC requests.

    This is a simplified MCP handler for Azure Functions.
    For full Streamable HTTP support, use Azure Container Apps instead.
    """
    try:
        body = req.get_json()
        method = body.get("method", "")
        request_id = body.get("id")

        # Route to appropriate handler based on JSON-RPC method
        if method == "initialize":
            result = {
                "protocolVersion": "2025-03-26",
                "capabilities": {"tools": {"listChanged": False}},
                "serverInfo": {
                    "name": "github-issues-functions",
                    "version": "1.0.0",
                },
            }
        elif method == "tools/list":
            result = {
                "tools": [
                    {
                        "name": "list_issues",
                        "description": "List issues in a GitHub repository",
                        "inputSchema": {
                            "type": "object",
                            "properties": {
                                "owner": {
                                    "type": "string",
                                    "description": "Repository owner",
                                },
                                "repo": {
                                    "type": "string",
                                    "description": "Repository name",
                                },
                            },
                            "required": ["owner", "repo"],
                        },
                    }
                ]
            }
        elif method == "tools/call":
            tool_name = body.get("params", {}).get("name", "")
            result = {
                "content": [
                    {
                        "type": "text",
                        "text": f"Tool {tool_name} called (implement me!)",
                    }
                ]
            }
        else:
            return func.HttpResponse(
                json.dumps(
                    {
                        "jsonrpc": "2.0",
                        "id": request_id,
                        "error": {
                            "code": -32601,
                            "message": f"Method not found: {method}",
                        },
                    }
                ),
                mimetype="application/json",
                status_code=200,
            )

        return func.HttpResponse(
            json.dumps({"jsonrpc": "2.0", "id": request_id, "result": result}),
            mimetype="application/json",
            status_code=200,
        )
    except Exception as e:
        logging.error(f"MCP handler error: {e}")
        return func.HttpResponse(
            json.dumps(
                {
                    "jsonrpc": "2.0",
                    "id": None,
                    "error": {"code": -32603, "message": str(e)},
                }
            ),
            mimetype="application/json",
            status_code=500,
        )
