package mcp

import (
	"context"
	"encoding/json"
	"html-mcp-server-go/application/usecase"
	"html-mcp-server-go/domain/model"
	"log"
)

type McpServer struct {
	fetchUseCase *usecase.FetchWebContentUseCase
}

func NewMcpServer(fetchUseCase *usecase.FetchWebContentUseCase) *McpServer {
	return &McpServer{
		fetchUseCase: fetchUseCase,
	}
}

func (s *McpServer) HandleRequest(ctx context.Context, request model.McpRequest) model.McpResponse {
	log.Printf("Handling MCP request: %s", request.Method)

	switch request.Method {
	case "initialize":
		return s.handleInitialize(ctx, request)
	case "notifications/initialized":
		return s.handleInitialized(ctx, request)
	case "tools/list":
		return s.handleToolsList(ctx, request)
	case "tools/call":
		return s.handleToolsCall(ctx, request)
	case "resources/list":
		return s.handleResourcesList(ctx, request)
	case "resources/read":
		return s.handleResourcesRead(ctx, request)
	default:
		return model.McpResponse{
			ID: request.ID,
			Error: &model.McpError{
				Code:    -32601,
				Message: "Method not found: " + request.Method,
			},
		}
	}
}

func (s *McpServer) handleInitialize(ctx context.Context, request model.McpRequest) model.McpResponse {
	result := map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{
				"listChanged": false,
			},
			"resources": map[string]interface{}{
				"listChanged": false,
			},
		},
		"serverInfo": map[string]interface{}{
			"name":    "html-mcp-server-go",
			"version": "1.0.0",
		},
	}

	return model.McpResponse{
		ID:     request.ID,
		Result: result,
	}
}

func (s *McpServer) handleInitialized(ctx context.Context, request model.McpRequest) model.McpResponse {
	// This is a notification, no response needed
	return model.McpResponse{
		ID:     request.ID,
		Result: map[string]interface{}{},
	}
}

func (s *McpServer) handleToolsList(ctx context.Context, request model.McpRequest) model.McpResponse {
	tools := []map[string]interface{}{
		{
			"name":        "fetch_html",
			"description": "Fetch and extract content from web pages, including JavaScript-rendered content and Docsify sites",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"url": map[string]interface{}{
						"type":        "string",
						"description": "The URL to fetch content from",
					},
					"extract_text_only": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to extract only text content (default: true)",
						"default":     true,
					},
					"use_js_rendering": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to use JavaScript rendering with headless browser (default: false)",
						"default":     false,
					},
					"parse_docsify": map[string]interface{}{
						"type":        "boolean",
						"description": "Whether to parse Docsify-specific content (default: auto-detect)",
						"default":     false,
					},
					"timeout_seconds": map[string]interface{}{
						"type":        "integer",
						"description": "Request timeout in seconds (default: 30, max: 300)",
						"default":     30,
						"minimum":     1,
						"maximum":     300,
					},
					"wait_for_selector": map[string]interface{}{
						"type":        "string",
						"description": "CSS selector to wait for when using JS rendering",
					},
				},
				"required": []string{"url"},
			},
		},
	}

	return model.McpResponse{
		ID: request.ID,
		Result: map[string]interface{}{
			"tools": tools,
		},
	}
}

func (s *McpServer) handleToolsCall(ctx context.Context, request model.McpRequest) model.McpResponse {
	var toolCall struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}

	if err := json.Unmarshal(request.Params, &toolCall); err != nil {
		return model.McpResponse{
			ID: request.ID,
			Error: &model.McpError{
				Code:    -32602,
				Message: "Invalid params: " + err.Error(),
			},
		}
	}

	switch toolCall.Name {
	case "fetch_html":
		return s.handleFetchHTML(ctx, request, toolCall.Arguments)
	default:
		return model.McpResponse{
			ID: request.ID,
			Error: &model.McpError{
				Code:    -32601,
				Message: "Tool not found: " + toolCall.Name,
			},
		}
	}
}

func (s *McpServer) handleFetchHTML(ctx context.Context, request model.McpRequest, arguments json.RawMessage) model.McpResponse {
	var fetchRequest model.FetchRequest

	if err := json.Unmarshal(arguments, &fetchRequest); err != nil {
		return model.McpResponse{
			ID: request.ID,
			Error: &model.McpError{
				Code:    -32602,
				Message: "Invalid arguments: " + err.Error(),
			},
		}
	}

	// Set defaults
	if fetchRequest.TimeoutSeconds <= 0 {
		fetchRequest.TimeoutSeconds = 30
	}
	if fetchRequest.UserAgent == "" {
		fetchRequest.UserAgent = "html-mcp-server-go/1.0.0"
	}
	fetchRequest.FollowRedirects = true
	if !fetchRequest.UseJSRendering {
		fetchRequest.ExtractTextOnly = true
	}

	// Execute use case
	content, err := s.fetchUseCase.Execute(ctx, fetchRequest)
	if err != nil {
		if domainErr, ok := err.(*model.DomainError); ok {
			return model.McpResponse{
				ID: request.ID,
				Error: &model.McpError{
					Code:    -32000,
					Message: domainErr.Message,
				},
			}
		}
		return model.McpResponse{
			ID: request.ID,
			Error: &model.McpError{
				Code:    -32000,
				Message: "Internal error: " + err.Error(),
			},
		}
	}

	result := map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": formatContentForMcp(content),
			},
		},
	}

	return model.McpResponse{
		ID:     request.ID,
		Result: result,
	}
}

func (s *McpServer) handleResourcesList(ctx context.Context, request model.McpRequest) model.McpResponse {
	return model.McpResponse{
		ID: request.ID,
		Result: map[string]interface{}{
			"resources": []interface{}{},
		},
	}
}

func (s *McpServer) handleResourcesRead(ctx context.Context, request model.McpRequest) model.McpResponse {
	return model.McpResponse{
		ID: request.ID,
		Error: &model.McpError{
			Code:    -32601,
			Message: "Resource reading not implemented",
		},
	}
}

func formatContentForMcp(content *model.WebContent) string {
	result := ""

	if content.Title != "" {
		result += "# " + content.Title + "\n\n"
	}

	result += "**URL:** " + content.URL + "\n"
	result += "**Status Code:** " + string(rune(content.Metadata.StatusCode)) + "\n"
	result += "**Content Type:** " + content.Metadata.ContentType + "\n"

	if content.Metadata.IsJSRendered {
		result += "**JS Rendered:** Yes\n"
	}

	if content.Metadata.IsDocsify {
		result += "**Docsify Site:** Yes\n"
	}

	result += "\n## Content\n\n"

	if content.DocsifyData != nil {
		if content.DocsifyData.SidebarContent != "" {
			result += "### Sidebar\n" + content.DocsifyData.SidebarContent + "\n\n"
		}
		if content.DocsifyData.NavbarContent != "" {
			result += "### Navigation\n" + content.DocsifyData.NavbarContent + "\n\n"
		}
		if content.DocsifyData.MainContent != "" {
			result += "### Main Content\n" + content.DocsifyData.MainContent + "\n\n"
		}
		if len(content.DocsifyData.ConfigData) > 0 {
			result += "### Configuration\n"
			for key, value := range content.DocsifyData.ConfigData {
				result += "- " + key + ": " + jsonStringify(value) + "\n"
			}
			result += "\n"
		}
	} else {
		result += content.TextContent
	}

	return result
}

func jsonStringify(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, _ := json.Marshal(v)
	return string(b)
}