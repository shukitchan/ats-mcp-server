package main

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerPluginTools(s *server.MCPServer, exec *Executor) {
	s.AddTool(mcp.NewTool("ats_plugin_msg",
		mcp.WithDescription("Send a message to ATS plugins via a tag and optional data payload"),
		mcp.WithString("tag",
			mcp.Required(),
			mcp.Description("Message tag that the plugin listens for"),
		),
		mcp.WithString("data",
			mcp.Description("Optional data payload to send with the message"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tag := req.Params.Arguments["tag"].(string)
		args := []string{"plugin", "msg", tag}
		if data, ok := req.Params.Arguments["data"].(string); ok && data != "" {
			args = append(args, data)
		}
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Plugin message sent"
		}
		return mcp.NewToolResultText(out), nil
	})
}
