package main

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerStorageTools(s *server.MCPServer, exec *Executor) {
	s.AddTool(mcp.NewTool("ats_storage_status",
		mcp.WithDescription("Show ATS cache storage configuration and status"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficCtl("storage", "status")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_storage_offline",
		mcp.WithDescription("Mark a cache storage device as offline in ATS"),
		mcp.WithString("device",
			mcp.Required(),
			mcp.Description("Path to the cache storage device to mark offline (e.g. '/dev/sdb')"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		device := req.Params.Arguments["device"].(string)
		out, err := exec.trafficCtl("storage", "offline", device)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Storage device marked offline: " + device
		}
		return mcp.NewToolResultText(out), nil
	})
}
