package model

import "encoding/json"

type FetchRequest struct {
	URL              string `json:"url" validate:"required,url"`
	ExtractTextOnly  bool   `json:"extract_text_only"`
	FollowRedirects  bool   `json:"follow_redirects"`
	TimeoutSeconds   int    `json:"timeout_seconds"`
	UserAgent        string `json:"user_agent,omitempty"`
	UseJSRendering   bool   `json:"use_js_rendering"`
	ParseDocsify     bool   `json:"parse_docsify"`
	WaitForSelector  string `json:"wait_for_selector,omitempty"`
}

type McpRequest struct {
	ID     string          `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type McpResponse struct {
	ID      string      `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *McpError   `json:"error,omitempty"`
}

type McpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}