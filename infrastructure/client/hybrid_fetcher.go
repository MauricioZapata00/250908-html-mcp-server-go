package client

import (
	"context"
	"html-mcp-server-go/domain/model"
	"html-mcp-server-go/domain/port"
	"html-mcp-server-go/infrastructure/adapter"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

type HybridContentFetcher struct {
	httpClient *http.Client
	parser     port.HTMLParser
	chromeCtx  context.Context
	chromeCancel context.CancelFunc
}

func NewHybridContentFetcher() (*HybridContentFetcher, error) {
	parser := adapter.NewHTMLParser()
	
	// Initialize Chrome context for JS rendering
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("no-sandbox", true),
	)

	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	chromeCtx, chromeCancel := chromedp.NewContext(allocCtx)

	return &HybridContentFetcher{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		parser:       parser,
		chromeCtx:    chromeCtx,
		chromeCancel: chromeCancel,
	}, nil
}

func (f *HybridContentFetcher) FetchContent(ctx context.Context, url string, options model.FetchOptions) (*model.WebContent, error) {
	// Set up HTTP client with options
	client := &http.Client{
		Timeout: time.Duration(options.TimeoutSeconds) * time.Second,
	}

	if !options.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, model.NewFetchError("Failed to create request", err)
	}

	// Set User-Agent
	if options.UserAgent != "" {
		req.Header.Set("User-Agent", options.UserAgent)
	}

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return nil, model.NewFetchError("Failed to fetch content", err)
	}
	defer resp.Body.Close()

	// Read response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, model.NewFetchError("Failed to read response body", err)
	}

	html := string(bodyBytes)

	// Parse HTML
	content, err := f.parser.ParseHTML(html, options.ExtractTextOnly)
	if err != nil {
		return nil, err
	}

	// Set metadata
	content.URL = url
	content.Metadata = model.ContentMetadata{
		ContentType:   resp.Header.Get("Content-Type"),
		StatusCode:    resp.StatusCode,
		ContentLength: resp.ContentLength,
		Charset:       f.extractCharset(resp.Header.Get("Content-Type")),
		IsJSRendered:  false,
	}

	// Parse Last-Modified header
	if lastModStr := resp.Header.Get("Last-Modified"); lastModStr != "" {
		if lastMod, err := time.Parse(time.RFC1123, lastModStr); err == nil {
			content.Metadata.LastModified = &lastMod
		}
	}

	// Auto-detect if Docsify parsing is needed
	if options.ParseDocsify || f.parser.IsDocsifyPage(html) {
		content.Metadata.IsDocsify = true
		if content.DocsifyData == nil {
			docsifyData, err := f.parser.ParseDocsify(html)
			if err == nil {
				content.DocsifyData = docsifyData
			}
		}
	}

	return content, nil
}

func (f *HybridContentFetcher) FetchWithJS(ctx context.Context, url string, options model.FetchOptions) (*model.WebContent, error) {
	// Create a timeout context
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(options.TimeoutSeconds)*time.Second)
	defer cancel()

	// Create a new context for this specific request
	requestCtx, requestCancel := chromedp.NewContext(timeoutCtx)
	defer requestCancel()

	var html string
	var title string

	// Build tasks
	tasks := chromedp.Tasks{
		chromedp.Navigate(url),
	}

	// If we have a wait selector, wait for it
	if options.WaitForSelector != "" {
		tasks = append(tasks, chromedp.WaitVisible(options.WaitForSelector, chromedp.ByQuery))
	} else {
		// Wait for the page to load
		tasks = append(tasks, chromedp.WaitReady("body"))
	}

	// Additional wait for Docsify if needed
	if options.ParseDocsify || strings.Contains(strings.ToLower(url), "docsify") {
		tasks = append(tasks, 
			chromedp.Sleep(2*time.Second), // Give Docsify time to render
			chromedp.WaitVisible("#main, .content, .markdown-section", chromedp.ByQuery),
		)
	}

	// Get HTML and title
	tasks = append(tasks,
		chromedp.Title(&title),
		chromedp.OuterHTML("html", &html),
	)

	// Execute tasks
	err := chromedp.Run(requestCtx, tasks)
	if err != nil {
		return nil, model.NewJSError("Failed to render page with JavaScript", err)
	}

	// Parse HTML
	content, err := f.parser.ParseHTML(html, options.ExtractTextOnly)
	if err != nil {
		return nil, err
	}

	// Override title with one from JS context if available
	if title != "" {
		content.Title = title
	}

	// Set metadata
	content.URL = url
	content.Metadata = model.ContentMetadata{
		ContentType:   "text/html",
		StatusCode:    200, // Assuming success if we got here
		ContentLength: int64(len(html)),
		IsJSRendered:  true,
	}

	// Auto-detect if Docsify parsing is needed
	if options.ParseDocsify || f.parser.IsDocsifyPage(html) {
		content.Metadata.IsDocsify = true
		if content.DocsifyData == nil {
			docsifyData, err := f.parser.ParseDocsify(html)
			if err == nil {
				content.DocsifyData = docsifyData
			}
		}
	}

	return content, nil
}

func (f *HybridContentFetcher) Close() error {
	if f.chromeCancel != nil {
		f.chromeCancel()
	}
	return nil
}

func (f *HybridContentFetcher) extractCharset(contentType string) string {
	parts := strings.Split(contentType, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(strings.ToLower(part), "charset=") {
			return strings.TrimPrefix(strings.ToLower(part), "charset=")
		}
	}
	return ""
}