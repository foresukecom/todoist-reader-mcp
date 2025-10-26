package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/foresukecom/todoist-reader-mcp/internal/config"
	"github.com/foresukecom/todoist-reader-mcp/internal/mcp"
	"github.com/foresukecom/todoist-reader-mcp/internal/todoist"
)

func main() {
	// Determine config file path
	configPath := os.Getenv("TODOIST_MCP_CONFIG")
	if configPath == "" {
		configPath = "config.toml"
	}

	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create Todoist client
	todoistClient := todoist.NewClient(cfg.Todoist.APIToken)

	// Create MCP server
	mcpServer := mcp.NewServer(todoistClient, cfg.Todoist.ProjectID)

	fmt.Fprintf(os.Stderr, "Starting Todoist Reader MCP Server...\n")
	fmt.Fprintf(os.Stderr, "Project ID: %s\n", cfg.Todoist.ProjectID)

	// Setup context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Fprintf(os.Stderr, "\nShutting down...\n")
		cancel()
	}()

	// Start the server
	if err := mcpServer.Start(ctx); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
