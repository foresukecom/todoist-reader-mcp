package mcp

import (
	"context"
	"fmt"
	"os"

	"github.com/foresukecom/todoist-reader-mcp/internal/todoist"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Server represents the MCP server
type Server struct {
	todoistClient *todoist.Client
	projectID     string
}

// NewServer creates a new MCP server
func NewServer(todoistClient *todoist.Client, projectID string) *Server {
	return &Server{
		todoistClient: todoistClient,
		projectID:     projectID,
	}
}

// Start initializes and starts the MCP server
func (s *Server) Start(ctx context.Context) error {
	// Create MCP server
	mcpServer := server.NewMCPServer(
		"todoist-reader-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	// Register tools
	if err := s.registerTools(mcpServer); err != nil {
		return fmt.Errorf("failed to register tools: %w", err)
	}

	// Create stdio server and start listening
	stdioServer := server.NewStdioServer(mcpServer)
	if err := stdioServer.Listen(ctx, os.Stdin, os.Stdout); err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

// registerTools registers all available MCP tools
func (s *Server) registerTools(mcpServer *server.MCPServer) error {
	// Register get_articles tool
	getArticlesTool := mcp.NewTool("get_articles",
		mcp.WithDescription("Retrieve articles (tasks) from your Todoist reading list with optional filtering"),
		mcp.WithString("filter",
			mcp.Description("Todoist filter syntax (e.g., 'due before: today', 'priority 1')"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of articles to return (default: 100)"),
		),
	)

	mcpServer.AddTool(getArticlesTool, s.handleGetArticles)

	// Register get_article_by_id tool
	getArticleByIDTool := mcp.NewTool("get_article_by_id",
		mcp.WithDescription("Get detailed information about a specific article by its task ID"),
		mcp.WithString("task_id",
			mcp.Required(),
			mcp.Description("The Todoist task ID of the article"),
		),
	)

	mcpServer.AddTool(getArticleByIDTool, s.handleGetArticleByID)

	return nil
}

// handleGetArticles handles the get_articles tool call
func (s *Server) handleGetArticles(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters
	var filter string
	var limit int = 100

	// Type assert Arguments to map
	if args, ok := request.Params.Arguments.(map[string]any); ok {
		if filterVal, ok := args["filter"].(string); ok {
			filter = filterVal
		}
		if limitVal, ok := args["limit"].(float64); ok {
			limit = int(limitVal)
		}
	}

	// Fetch tasks from Todoist
	tasks, err := s.todoistClient.GetTasks(s.projectID, filter)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to fetch articles: %v", err)), nil
	}

	// Apply limit
	if len(tasks) > limit {
		tasks = tasks[:limit]
	}

	// Format response
	response := formatTasksResponse(tasks)

	return mcp.NewToolResultText(response), nil
}

// handleGetArticleByID handles the get_article_by_id tool call
func (s *Server) handleGetArticleByID(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract task_id parameter
	var taskID string
	if args, ok := request.Params.Arguments.(map[string]any); ok {
		if id, ok := args["task_id"].(string); ok {
			taskID = id
		}
	}

	if taskID == "" {
		return mcp.NewToolResultError("task_id parameter is required"), nil
	}

	// Fetch task from Todoist
	task, err := s.todoistClient.GetTask(taskID)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to fetch article: %v", err)), nil
	}

	// Format response
	response := formatTaskResponse(task)

	return mcp.NewToolResultText(response), nil
}

// formatTasksResponse formats a list of tasks into a readable string
func formatTasksResponse(tasks []todoist.Task) string {
	if len(tasks) == 0 {
		return "No articles found."
	}

	result := fmt.Sprintf("Found %d article(s):\n\n", len(tasks))

	for i, task := range tasks {
		result += fmt.Sprintf("%d. **%s**\n", i+1, task.Content)
		result += fmt.Sprintf("   ID: %s\n", task.ID)

		if task.Description != "" {
			result += fmt.Sprintf("   Description: %s\n", task.Description)
		}

		if len(task.Labels) > 0 {
			result += fmt.Sprintf("   Labels: %v\n", task.Labels)
		}

		if task.Priority > 1 {
			result += fmt.Sprintf("   Priority: %d\n", task.Priority)
		}

		if task.Due != nil {
			result += fmt.Sprintf("   Due: %s\n", task.Due.String)
		}

		result += fmt.Sprintf("   URL: %s\n", task.URL)
		result += "\n"
	}

	return result
}

// formatTaskResponse formats a single task into a readable string
func formatTaskResponse(task *todoist.Task) string {
	result := fmt.Sprintf("**%s**\n\n", task.Content)
	result += fmt.Sprintf("ID: %s\n", task.ID)
	result += fmt.Sprintf("Project ID: %s\n", task.ProjectID)

	if task.Description != "" {
		result += fmt.Sprintf("Description: %s\n", task.Description)
	}

	if len(task.Labels) > 0 {
		result += fmt.Sprintf("Labels: %v\n", task.Labels)
	}

	result += fmt.Sprintf("Priority: %d\n", task.Priority)

	if task.Due != nil {
		result += fmt.Sprintf("Due Date: %s\n", task.Due.String)
		if task.Due.Datetime != "" {
			result += fmt.Sprintf("Due DateTime: %s\n", task.Due.Datetime)
		}
	}

	result += fmt.Sprintf("URL: %s\n", task.URL)
	result += fmt.Sprintf("Created At: %s\n", task.CreatedAt.Format("2006-01-02 15:04:05"))
	result += fmt.Sprintf("Completed: %v\n", task.IsCompleted)

	return result
}
