package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/server"
)

const (
	serverName    = "ats-mcp-server"
	serverVersion = "1.0.0"
)

func main() {
	trafficCtlPath := flag.String("traffic-ctl", defaultBinary("traffic_ctl"), "Path to traffic_ctl binary")
	trafficServerPath := flag.String("trafficserver", defaultBinary("trafficserver"), "Path to trafficserver binary")
	runRoot := flag.String("run-root", "", "Optional --run-root path passed to traffic_ctl")
	flag.Parse()

	exec := &Executor{
		TrafficCtlPath:    *trafficCtlPath,
		TrafficServerPath: *trafficServerPath,
		RunRoot:           *runRoot,
	}

	s := server.NewMCPServer(serverName, serverVersion,
		server.WithToolCapabilities(true),
	)

	registerConfigTools(s, exec)
	registerMetricTools(s, exec)
	registerServerTools(s, exec)
	registerStorageTools(s, exec)
	registerHostTools(s, exec)
	registerPluginTools(s, exec)
	registerRPCTools(s, exec)
	registerServiceTools(s, exec)

	log.Printf("%s v%s starting (traffic_ctl=%s, trafficserver=%s)",
		serverName, serverVersion, *trafficCtlPath, *trafficServerPath)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

// defaultBinary returns the binary name as-is; the OS PATH will resolve it.
// Users can override via flags if binaries are in non-standard locations.
func defaultBinary(name string) string {
	return name
}

// splitArgs splits a space-separated string into individual arguments,
// handling multiple consecutive spaces.
func splitArgs(s string) []string {
	return strings.Fields(s)
}
