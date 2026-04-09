package main

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerConfigTools(s *server.MCPServer, exec *Executor) {
	s.AddTool(mcp.NewTool("ats_config_get",
		mcp.WithDescription("Display the current value of one or more ATS configuration records"),
		mcp.WithString("records",
			mcp.Required(),
			mcp.Description("Space-separated list of configuration record names (e.g. 'proxy.config.http.server_ports')"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		records := req.Params.Arguments["records"].(string)
		args := append([]string{"config", "get"}, splitArgs(records)...)
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_set",
		mcp.WithDescription("Set an ATS configuration record to a specified value"),
		mcp.WithString("record",
			mcp.Required(),
			mcp.Description("Configuration record name (e.g. 'proxy.config.http.server_ports')"),
		),
		mcp.WithString("value",
			mcp.Required(),
			mcp.Description("Value to set"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		record := req.Params.Arguments["record"].(string)
		value := req.Params.Arguments["value"].(string)
		out, err := exec.trafficCtl("config", "set", record, value)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_describe",
		mcp.WithDescription("Display all known information about an ATS configuration record"),
		mcp.WithString("record",
			mcp.Required(),
			mcp.Description("Configuration record name"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		record := req.Params.Arguments["record"].(string)
		out, err := exec.trafficCtl("config", "describe", record)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_match",
		mcp.WithDescription("Display ATS configuration records whose names match a regular expression"),
		mcp.WithString("regex",
			mcp.Required(),
			mcp.Description("Regular expression to match against record names"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		regex := req.Params.Arguments["regex"].(string)
		out, err := exec.trafficCtl("config", "match", regex)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_diff",
		mcp.WithDescription("Display ATS configuration records that have non-default values"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficCtl("config", "diff")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_defaults",
		mcp.WithDescription("Display the default values for all ATS configuration records"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficCtl("config", "defaults")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_reload",
		mcp.WithDescription("Initiate an ATS configuration reload without restarting the server"),
		mcp.WithBoolean("monitor",
			mcp.Description("Monitor the reload until it completes"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := []string{"config", "reload"}
		if monitor, ok := req.Params.Arguments["monitor"].(bool); ok && monitor {
			args = append(args, "--monitor")
		}
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = "Configuration reload initiated successfully"
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_status",
		mcp.WithDescription("Display the status of the most recent ATS configuration reload"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficCtl("config", "status")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_reset",
		mcp.WithDescription("Reset one or more ATS configuration records to their default values"),
		mcp.WithString("records",
			mcp.Required(),
			mcp.Description("Space-separated list of configuration record names to reset"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		records := req.Params.Arguments["records"].(string)
		args := append([]string{"config", "reset"}, splitArgs(records)...)
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = fmt.Sprintf("Reset %s to default", records)
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_config_registry",
		mcp.WithDescription("Display registered files information in ATS"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		out, err := exec.trafficCtl("config", "registry")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})
}
