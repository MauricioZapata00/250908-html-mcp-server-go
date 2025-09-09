package port

import (
	"context"
	"html-mcp-server-go/domain/model"
)

type ContentFetcher interface {
	FetchContent(ctx context.Context, url string, options model.FetchOptions) (*model.WebContent, error)
	FetchWithJS(ctx context.Context, url string, options model.FetchOptions) (*model.WebContent, error)
	Close() error
}

type HTMLParser interface {
	ParseHTML(html string, extractTextOnly bool) (*model.WebContent, error)
	ExtractTitle(html string) string
	ExtractText(html string) string
	IsDocsifyPage(html string) bool
	ParseDocsify(html string) (*model.DocsifyContent, error)
}