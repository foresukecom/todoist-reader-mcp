package scraper

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// ArticleContent represents the extracted content from a web page
type ArticleContent struct {
	Title   string
	Content string
	URL     string
}

// FetchArticle fetches and extracts the main content from a URL
func FetchArticle(url string) (*ArticleContent, error) {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Fetch the page
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Extract title
	title := doc.Find("title").First().Text()
	if title == "" {
		title = doc.Find("h1").First().Text()
	}

	// Extract main content
	content := extractMainContent(doc)

	return &ArticleContent{
		Title:   strings.TrimSpace(title),
		Content: strings.TrimSpace(content),
		URL:     url,
	}, nil
}

// extractMainContent attempts to extract the main article content
func extractMainContent(doc *goquery.Document) string {
	var content strings.Builder

	// Try common article selectors
	selectors := []string{
		"article",
		"main",
		".article-content",
		".post-content",
		".entry-content",
		"[role='main']",
	}

	found := false
	for _, selector := range selectors {
		selection := doc.Find(selector).First()
		if selection.Length() > 0 {
			// Extract text from paragraphs
			selection.Find("p").Each(func(i int, s *goquery.Selection) {
				text := s.Text()
				if len(text) > 20 { // Filter out very short paragraphs
					content.WriteString(text)
					content.WriteString("\n\n")
				}
			})
			found = true
			break
		}
	}

	// Fallback: extract all paragraphs
	if !found || content.Len() < 100 {
		content.Reset()
		doc.Find("p").Each(func(i int, s *goquery.Selection) {
			text := s.Text()
			if len(text) > 20 {
				content.WriteString(text)
				content.WriteString("\n\n")
			}
		})
	}

	result := content.String()

	// Limit content length to avoid very large texts
	if len(result) > 50000 {
		result = result[:50000] + "..."
	}

	return result
}
