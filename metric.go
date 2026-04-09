package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func registerMetricTools(s *server.MCPServer, exec *Executor) {
	s.AddTool(mcp.NewTool("ats_metric_get",
		mcp.WithDescription("Display the current value of one or more ATS metrics/statistics"),
		mcp.WithString("metrics",
			mcp.Required(),
			mcp.Description("Space-separated list of metric names (e.g. 'proxy.process.http.incoming_requests')"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metrics := req.Params.Arguments["metrics"].(string)
		args := append([]string{"metric", "get"}, splitArgs(metrics)...)
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_metric_match",
		mcp.WithDescription("Display ATS metrics whose names match a regular expression"),
		mcp.WithString("regex",
			mcp.Required(),
			mcp.Description("Regular expression to match against metric names"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		regex := req.Params.Arguments["regex"].(string)
		out, err := exec.trafficCtl("metric", "match", regex)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_metric_describe",
		mcp.WithDescription("Display all known information about an ATS metric"),
		mcp.WithString("metric",
			mcp.Required(),
			mcp.Description("Metric name"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metric := req.Params.Arguments["metric"].(string)
		out, err := exec.trafficCtl("metric", "describe", metric)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	})

	s.AddTool(mcp.NewTool("ats_metric_monitor",
		mcp.WithDescription("Repeatedly display ATS metric values at a given interval"),
		mcp.WithString("metrics",
			mcp.Required(),
			mcp.Description("Space-separated list of metric names to monitor"),
		),
		mcp.WithNumber("interval",
			mcp.Description("Polling interval in seconds (default: 1)"),
		),
		mcp.WithNumber("count",
			mcp.Description("Number of samples to collect (default: 1)"),
		),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		metrics := req.Params.Arguments["metrics"].(string)
		args := []string{"metric", "monitor"}

		if interval, ok := req.Params.Arguments["interval"].(float64); ok {
			args = append(args, "--interval", strconv.Itoa(int(interval)))
		}
		if count, ok := req.Params.Arguments["count"].(float64); ok {
			args = append(args, "--count", strconv.Itoa(int(count)))
		}

		args = append(args, splitArgs(metrics)...)
		out, err := exec.trafficCtl(args...)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if out == "" {
			out = fmt.Sprintf("Monitoring %s", metrics)
		}
		return mcp.NewToolResultText(out), nil
	})
}
