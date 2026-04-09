package main

import (
	"context"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerHostTools(s *server.MCPServer, exec *Executor) {
	s.AddTool(mcp.NewTool("ats_host_status",
		mcp.WithDescription("Get the current status of specified hosts for ATS parent/next-hop selection"),
		mcp.WithString("hosts",
			mcp.Required(),
			mcp.Description("Space-separated list of hostnames to query"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		hosts := req.Params.Arguments["hosts"].(string)
		args := append([]string{"host", "status"}, splitArgs(hosts)...)
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_host_down",
		mcp.WithDescription("Mark hosts as down for ATS next-hop parent selection"),
		mcp.WithString("hosts",
			mcp.Required(),
			mcp.Description("Space-separated list of hostnames to mark as down"),
		),
		mcp.WithNumber("time",
			mcp.Description("Duration in seconds to mark the host down (0 = indefinite)"),
		),
		mcp.WithString("reason",
			mcp.Description("Reason for marking down: 'active', 'local', or 'manual' (default: 'manual')"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		hosts := req.Params.Arguments["hosts"].(string)
		args := []string{"host", "down"}

		if t, ok := req.Params.Arguments["time"].(float64); ok {
			args = append(args, "--time", strconv.Itoa(int(t)))
		}
		if reason, ok := req.Params.Arguments["reason"].(string); ok && reason != "" {
			args = append(args, "--reason", reason)
		}

		args = append(args, splitArgs(hosts)...)
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Hosts marked down: " + hosts
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_host_up",
		mcp.WithDescription("Mark hosts as available for ATS next-hop parent selection"),
		mcp.WithString("hosts",
			mcp.Required(),
			mcp.Description("Space-separated list of hostnames to mark as up/available"),
		),
		mcp.WithString("reason",
			mcp.Description("Reason to clear: 'active', 'local', or 'manual' (default: 'manual')"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		hosts := req.Params.Arguments["hosts"].(string)
		args := []string{"host", "up"}

		if reason, ok := req.Params.Arguments["reason"].(string); ok && reason != "" {
			args = append(args, "--reason", reason)
		}

		args = append(args, splitArgs(hosts)...)
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Hosts marked up: " + hosts
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_hostdb_status",
		mcp.WithDescription("Get the current HostDB status, optionally filtered by hostname"),
		mcp.WithString("hostname",
			mcp.Description("Optional hostname to filter results"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := []string{"hostdb", "status"}
		if hostname, ok := req.Params.Arguments["hostname"].(string); ok && hostname != "" {
			args = append(args, hostname)
		}
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})
}
