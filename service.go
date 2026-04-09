package main

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerServiceTools(s *server.MCPServer, exec *Executor) {
	s.AddTool(mcp.NewTool("ats_service_start",
		mcp.WithDescription("Start all Apache Traffic Server processes (traffic_manager, traffic_server, etc.)"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficServer("start")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Apache Traffic Server started"
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_service_stop",
		mcp.WithDescription("Stop all Apache Traffic Server processes gracefully"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficServer("stop")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Apache Traffic Server stopped"
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_service_restart",
		mcp.WithDescription("Restart all Apache Traffic Server processes"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficServer("restart")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Apache Traffic Server restarted"
		}
		return mcp.NewToolResultText(out), nil
	})
}
