# todoist-reader-mcp

A Model Context Protocol (MCP) server for managing your read-later articles in Todoist. Built with Go, this server enables AI assistants like Claude to interact with your Todoist reading list through natural language.

Perfect for those migrating from Pocket or looking to manage their reading list with AI assistance.

English | [日本語](README.md)

## Features

### Core Article Management
- 📝 **Add Articles** - Save URLs to your Todoist reading list with metadata
- 📋 **List Articles** - Retrieve articles with filtering and search capabilities
- ✅ **Mark as Read** - Complete articles when finished
- 🗑️ **Delete Articles** - Remove unwanted articles
- 🔍 **Search** - Find articles by keyword, tag, or date

### Organization & Analysis
- 🏷️ **Tag Management** - Add, remove, and filter by labels
- 📊 **Statistics** - Get insights on your reading habits (unread count, overdue articles, etc.)
- ⏰ **Priority Management** - Set and update article priorities
- 📝 **Notes** - Add comments and notes to articles
- 📦 **Bulk Operations** - Archive old articles, bulk tag updates

### Advanced Features
- 🎯 **Smart Prioritization** - AI-powered article priority suggestions
- 📈 **Reading Analytics** - Track reading patterns and productivity
- 🔗 **URL Extraction** - Automatically extract and validate URLs from tasks

## Prerequisites

- Go 1.21 or higher (with Nix, `direnv allow` or `nix develop` provides it; see [BUILD.md](BUILD.md))
- A Todoist account
- Todoist API token ([Get it here](https://todoist.com/prefs/integrations))
- Claude Desktop or another MCP-compatible client

## Installation

### Option 1: Build with Makefile (Recommended)
```bash
# Clone the repository
git clone https://github.com/foresukecom/todoist-reader-mcp.git
cd todoist-reader-mcp

# Install dependencies
make install

# Build for macOS (Apple Silicon)
make build-darwin

# Or build for all platforms
make build-all

# Move to a directory in your PATH (optional)
sudo mv todoist-reader-mcp-darwin-arm64 /usr/local/bin/todoist-reader-mcp
```

### Option 2: Manual build
```bash
# Clone the repository
git clone https://github.com/foresukecom/todoist-reader-mcp.git
cd todoist-reader-mcp

# Build the server (for macOS Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o todoist-reader-mcp ./cmd/server

# Move to a directory in your PATH (optional)
sudo mv todoist-reader-mcp /usr/local/bin/
```

### Option 3: Install with go install
```bash
go install github.com/foresukecom/todoist-reader-mcp/cmd/server@latest
```

See [BUILD.md](BUILD.md) for detailed build instructions.

## Configuration

### Get Your Todoist API Token

1. Go to [Todoist Settings → Integrations](https://todoist.com/prefs/integrations)
2. Scroll down to "Developer" section
3. Copy your API token

### Claude Desktop Setup

Add the following to your Claude Desktop configuration file:

**macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`  
**Windows**: `%APPDATA%\Claude\claude_desktop_config.json`  
**Linux**: `~/.config/Claude/claude_desktop_config.json`
```json
{
  "mcpServers": {
    "todoist-reader": {
      "command": "/usr/local/bin/todoist-reader-mcp",
      "env": {
        "TODOIST_API_TOKEN": "your_api_token_here",
        "TODOIST_PROJECT_ID": "your_reading_list_project_id"
      }
    }
  }
}
```

**Note**: If you built from source and didn't move the binary, use the full path to where you built it.

### Get Your Project ID

To find your reading list project ID:

1. Open Todoist in a web browser
2. Navigate to your reading list project
3. Look at the URL: `https://todoist.com/app/project/1234567890`
4. The number at the end is your project ID

Alternatively, leave `TODOIST_PROJECT_ID` empty to work with all projects.

## Usage

Once configured, restart Claude Desktop. You can now interact with your Todoist reading list naturally:

### Example Interactions
```
User: "Show me my unread articles"
Claude: [Uses get_articles tool to fetch your reading list]

User: "Add this article to my reading list: https://example.com/article"
Claude: [Uses add_article tool to save the URL]

User: "Mark the article about Go programming as read"
Claude: [Uses mark_article_read tool to complete the task]

User: "Archive all articles older than 30 days"
Claude: [Uses archive_old_articles tool]

User: "What are my reading statistics?"
Claude: [Uses get_article_statistics tool to show insights]
```

## Available Tools

### Article Management

#### `get_articles`
Retrieve articles from your reading list with optional filtering.

**Parameters:**
- `project_id` (string, optional): Filter by project
- `filter` (string, optional): Todoist filter syntax (e.g., "due before: today")
- `limit` (int, optional): Maximum number of articles to return (default: 100)

#### `get_article_by_id`
Get detailed information about a specific article.

**Parameters:**
- `task_id` (string, required): The Todoist task ID

#### `add_article`
Add a new article to your reading list.

**Parameters:**
- `url` (string, required): Article URL
- `title` (string, optional): Custom title (extracted from URL if not provided)
- `tags` ([]string, optional): Labels to add
- `priority` (int, optional): Priority level (1-4)
- `due_date` (string, optional): Due date in natural language or YYYY-MM-DD

#### `mark_article_read`
Mark an article as read (complete the task).

**Parameters:**
- `task_id` (string, required): The Todoist task ID

#### `delete_article`
Delete an article from your reading list.

**Parameters:**
- `task_id` (string, required): The Todoist task ID

### Organization

#### `search_articles`
Search articles by keyword.

**Parameters:**
- `query` (string, required): Search keywords
- `project_id` (string, optional): Limit search to specific project

#### `filter_by_tags`
Get articles filtered by specific tags/labels.

**Parameters:**
- `tags` ([]string, required): List of label names
- `match_all` (bool, optional): Require all tags (default: false)

#### `bulk_update_tags`
Update tags for multiple articles at once.

**Parameters:**
- `task_ids` ([]string, required): List of task IDs
- `add_tags` ([]string, optional): Tags to add
- `remove_tags` ([]string, optional): Tags to remove

### Analytics

#### `get_article_statistics`
Get reading statistics and insights.

**Parameters:**
- `project_id` (string, optional): Filter by project

Returns: Total articles, unread count, overdue count, read this week, etc.

#### `archive_old_articles`
Archive articles older than specified days.

**Parameters:**
- `days_old` (int, required): Archive articles older than this many days
- `project_id` (string, optional): Limit to specific project

### Advanced

#### `update_article_priority`
Update the priority of an article.

**Parameters:**
- `task_id` (string, required): The Todoist task ID
- `priority` (int, required): New priority (1-4, where 4 is highest)

#### `add_article_note`
Add a note/comment to an article.

**Parameters:**
- `task_id` (string, required): The Todoist task ID
- `note` (string, required): Note content

## Development

### Prerequisites for Development

- Go 1.21+
- Git

### Setup Development Environment
```bash
# Clone the repository
git clone https://github.com/foresukecom/todoist-reader-mcp.git
cd todoist-reader-mcp

# Install dependencies
go mod download

# Run tests
go test ./...

# Run the server locally
export TODOIST_API_TOKEN="your_token"
export TODOIST_PROJECT_ID="your_project_id"
go run ./cmd/server
```

### Project Structure
```
todoist-reader-mcp/
├── cmd/
│   └── server/           # Main application entry point
│       └── main.go
├── internal/
│   ├── mcp/             # MCP server implementation
│   │   ├── server.go
│   │   └── tools.go
│   ├── todoist/         # Todoist API client
│   │   ├── client.go
│   │   └── models.go
│   └── handlers/        # Tool handlers
│       ├── articles.go
│       ├── analytics.go
│       └── bulk.go
├── go.mod
├── go.sum
├── README.md            # Japanese README
├── README.en.md         # English README
└── LICENSE
```

### Running Tests
```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with race detection
go test -race ./...
```

### Building
```bash
# Build for current platform
go build -o todoist-reader-mcp ./cmd/server

# Build for multiple platforms
GOOS=darwin GOARCH=arm64 go build -o todoist-reader-mcp-darwin-arm64 ./cmd/server
GOOS=linux GOARCH=amd64 go build -o todoist-reader-mcp-linux-amd64 ./cmd/server
GOOS=windows GOARCH=amd64 go build -o todoist-reader-mcp-windows-amd64.exe ./cmd/server
```

## Debugging with MCP Inspector

You can use the MCP Inspector to test your server:
```bash
# Install the inspector
npm install -g @modelcontextprotocol/inspector

# Run your server through the inspector
npx @modelcontextprotocol/inspector todoist-reader-mcp
```

Then open your browser to `http://localhost:5173` to interact with the server.

## Troubleshooting

### Server not connecting

1. Check that your Todoist API token is correct
2. Verify the binary path in your MCP configuration
3. Check Claude Desktop logs: `~/Library/Logs/Claude/` (macOS)

### Project not found

Make sure your `TODOIST_PROJECT_ID` is correct. You can omit it to work with all projects.

### API rate limits

Todoist has rate limits. If you hit them:
- Reduce the frequency of requests
- Use batch operations when possible
- Wait a few minutes before retrying

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Roadmap

- [ ] Support for multiple Todoist projects
- [ ] AI-powered article summarization
- [ ] Reading time estimation
- [ ] Integration with web scraping for full-text extraction
- [ ] Export to Markdown/Obsidian
- [ ] Recurring reading goals and reminders
- [ ] Support for PDF articles

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with the [Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk)
- Todoist API client inspired by [todoist-api-go](https://github.com/CnTeng/todoist-api-go)
- Thanks to the MCP community for inspiration from other read-later servers (Pocket MCP, Raindrop.io MCP)

## Related Projects

- [Pocket MCP](https://github.com/kazuph/mcp-pocket) - MCP server for Pocket
- [Raindrop.io MCP](https://github.com/adeze/raindrop-mcp) - MCP server for Raindrop.io
- [Todoist API Go Client](https://github.com/CnTeng/todoist-api-go)

## Support

If you encounter any issues or have questions:
- Open an issue on [GitHub](https://github.com/foresukecom/todoist-reader-mcp/issues)
- Check the [MCP documentation](https://modelcontextprotocol.io)
- Review [Todoist API docs](https://developer.todoist.com)

---
