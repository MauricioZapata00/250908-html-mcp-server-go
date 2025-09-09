package model

import "time"

type WebContent struct {
	URL           string            `json:"url"`
	Title         string            `json:"title"`
	TextContent   string            `json:"text_content"`
	RawHTML       string            `json:"raw_html"`
	Metadata      ContentMetadata   `json:"metadata"`
	DocsifyData   *DocsifyContent   `json:"docsify_data,omitempty"`
}

type ContentMetadata struct {
	ContentType    string    `json:"content_type"`
	StatusCode     int       `json:"status_code"`
	ContentLength  int64     `json:"content_length"`
	LastModified   *time.Time `json:"last_modified,omitempty"`
	Charset        string    `json:"charset,omitempty"`
	IsJSRendered   bool      `json:"is_js_rendered"`
	IsDocsify      bool      `json:"is_docsify"`
}

type DocsifyContent struct {
	SidebarContent string   `json:"sidebar_content"`
	NavbarContent  string   `json:"navbar_content"`
	MainContent    string   `json:"main_content"`
	ConfigData     map[string]interface{} `json:"config_data,omitempty"`
	LoadedPages    []string `json:"loaded_pages,omitempty"`
}

type FetchOptions struct {
	ExtractTextOnly  bool   `json:"extract_text_only"`
	FollowRedirects  bool   `json:"follow_redirects"`
	TimeoutSeconds   int    `json:"timeout_seconds"`
	UserAgent        string `json:"user_agent,omitempty"`
	UseJSRendering   bool   `json:"use_js_rendering"`
	ParseDocsify     bool   `json:"parse_docsify"`
	WaitForSelector  string `json:"wait_for_selector,omitempty"`
}