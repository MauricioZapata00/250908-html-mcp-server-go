package service

import (
	"context"
	"html-mcp-server-go/domain/model"
	"html-mcp-server-go/domain/port"
	"net/url"
	"strings"
)

type ContentFetchService struct {
	fetcher port.ContentFetcher
}

func NewContentFetchService(fetcher port.ContentFetcher) *ContentFetchService {
	return &ContentFetchService{
		fetcher: fetcher,
	}
}

func (s *ContentFetchService) FetchWebContent(ctx context.Context, fetchRequest model.FetchRequest) (*model.WebContent, error) {
	// Validate URL
	if err := s.validateURL(fetchRequest.URL); err != nil {
		return nil, err
	}

	// Prepare fetch options
	options := model.FetchOptions{
		ExtractTextOnly: fetchRequest.ExtractTextOnly,
		FollowRedirects: fetchRequest.FollowRedirects,
		TimeoutSeconds:  fetchRequest.TimeoutSeconds,
		UserAgent:       fetchRequest.UserAgent,
		UseJSRendering:  fetchRequest.UseJSRendering,
		ParseDocsify:    fetchRequest.ParseDocsify,
		WaitForSelector: fetchRequest.WaitForSelector,
	}

	// Set defaults
	if options.TimeoutSeconds <= 0 {
		options.TimeoutSeconds = 30
	}
	if options.TimeoutSeconds > 300 {
		options.TimeoutSeconds = 300
	}

	if options.UserAgent == "" {
		options.UserAgent = "html-mcp-server-go/1.0.0"
	}

	// Choose fetching method based on requirements
	var content *model.WebContent
	var err error

	if options.UseJSRendering {
		content, err = s.fetcher.FetchWithJS(ctx, fetchRequest.URL, options)
	} else {
		content, err = s.fetcher.FetchContent(ctx, fetchRequest.URL, options)
	}

	return content, err
}

func (s *ContentFetchService) validateURL(rawURL string) error {
	if strings.TrimSpace(rawURL) == "" {
		return model.NewInvalidURLError("URL cannot be empty")
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return model.NewInvalidURLError("Invalid URL format")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return model.NewInvalidURLError("URL must use HTTP or HTTPS scheme")
	}

	if parsedURL.Host == "" {
		return model.NewInvalidURLError("URL must have a valid host")
	}

	return nil
}