package todoist

import "time"

// Task represents a Todoist task
type Task struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"project_id"`
	Content     string    `json:"content"`
	Description string    `json:"description"`
	Labels      []string  `json:"labels"`
	Priority    int       `json:"priority"`
	Due         *Due      `json:"due,omitempty"`
	URL         string    `json:"url"`
	CreatedAt   time.Time `json:"created_at"`
	IsCompleted bool      `json:"is_completed"`
}

// Due represents a task's due date
type Due struct {
	Date        string `json:"date"`
	IsRecurring bool   `json:"is_recurring"`
	String      string `json:"string"`
	Datetime    string `json:"datetime,omitempty"`
	Timezone    string `json:"timezone,omitempty"`
}

// Project represents a Todoist project
type Project struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Comment represents a Todoist comment
type Comment struct {
	ID       string    `json:"id"`
	TaskID   string    `json:"task_id"`
	Content  string    `json:"content"`
	PostedAt time.Time `json:"posted_at"`
}

// CreateCommentRequest represents a request to create a comment
type CreateCommentRequest struct {
	TaskID  string `json:"task_id"`
	Content string `json:"content"`
}
