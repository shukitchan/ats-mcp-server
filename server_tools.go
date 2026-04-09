package main

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerServerTools(s *server.MCPServer, exec *Executor) {
	s.AddTool(mcp.NewTool("ats_server_status",
		mcp.WithDescription("Display basic ATS internal running information (version, uptime, config, etc.)"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficCtl("server", "status")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_server_drain",
		mcp.WithDescription("Enable graceful connection draining mode on ATS so no new connections are accepted while existing ones finish"),
		mcp.WithBoolean("undo",
			mcp.Description("Undo drain mode and resume accepting new connections"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := []string{"server", "drain"}
		if undo, ok := req.Params.Arguments["undo"].(bool); ok && undo {
			args = append(args, "--undo")
		}
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Drain mode updated"
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_server_debug_enable",
		mcp.WithDescription("Enable diagnostic debug messages at runtime in ATS"),
		mcp.WithString("tags",
			mcp.Description("Debug tag pattern to enable (e.g. 'http.*|dns.*'). If omitted, enables all debug output."),
		),
		mcp.WithBoolean("append",
			mcp.Description("Append to existing debug tags instead of replacing them"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := []string{"server", "debug", "enable"}
		if tags, ok := req.Params.Arguments["tags"].(string); ok && tags != "" {
			args = append(args, "--tags", tags)
		}
		if append_, ok := req.Params.Arguments["append"].(bool); ok && append_ {
			args = append(args, "--append")
		}
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Debug logging enabled"
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_server_debug_disable",
		mcp.WithDescription("Disable diagnostic debug messages in ATS"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficCtl("server", "debug", "disable")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Debug logging disabled"
		}
		return mcp.NewToolResultText(out), nil
	})
}
