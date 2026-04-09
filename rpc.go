package main

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerRPCTools(s *server.MCPServer, exec *Executor) {
	s.AddTool(mcp.NewTool("ats_rpc_get_api",
		mcp.WithDescription("Request the entire ATS admin JSONRPC 2.0 API and list all registered methods"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficCtl("rpc", "get-api")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_rpc_invoke",
		mcp.WithDescription("Call an ATS JSONRPC 2.0 remote method by name with optional parameters"),
		mcp.WithString("method",
			mcp.Required(),
			mcp.Description("Name of the JSONRPC method to invoke"),
		),
		mcp.WithString("params",
			mcp.Description("Optional parameters as YAML or JSON string"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		method := req.Params.Arguments["method"].(string)
		args := []string{"rpc", "invoke", method}
		if params, ok := req.Params.Arguments["params"].(string); ok && params != "" {
			args = append(args, "--params", params)
		}
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})
}
