package adapter

import (
	"html-mcp-server-go/domain/model"
	"html-mcp-server-go/domain/port"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/tidwall/gjson"
)

type HTMLParser struct{}

func NewHTMLParser() port.HTMLParser {
	return &HTMLParser{}
}

func (p *HTMLParser) ParseHTML(html string, extractTextOnly bool) (*model.WebContent, error) {
	content := &model.WebContent{
		Title:       p.ExtractTitle(html),
		TextContent: p.ExtractText(html),
		RawHTML:     html,
	}

	// Check if this is a Docsify page
	if p.IsDocsifyPage(html) {
		content.Metadata.IsDocsify = true
		docsifyData, err := p.ParseDocsify(html)
		if err == nil {
			content.DocsifyData = docsifyData
		}
	}

	return content, nil
}

func (p *HTMLParser) ExtractTitle(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	title := doc.Find("title").Text()
	if title == "" {
		// Fallback to other title sources
		title = doc.Find("h1").First().Text()
		if title == "" {
			title = doc.Find("meta[property='og:title']").AttrOr("content", "")
		}
	}

	return strings.TrimSpace(title)
}

func (p *HTMLParser) ExtractText(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	// Remove script and style elements
	doc.Find("script, style, noscript").Remove()

	// Extract text content
	text := doc.Find("body").Text()
	if text == "" {
		text = doc.Text()
	}

	// Clean up whitespace
	re := regexp.MustCompile(`\s+`)
	text = re.ReplaceAllString(text, " ")
	
	return strings.TrimSpace(text)
}

func (p *HTMLParser) IsDocsifyPage(html string) bool {
	// Check for Docsify indicators
	docsifyIndicators := []string{
		"docsify",
		"window.$docsify",
		"//cdn.jsdelivr.net/npm/docsify",
		"//unpkg.com/docsify",
		"data-name",
		"data-repo",
	}

	htmlLower := strings.ToLower(html)
	for _, indicator := range docsifyIndicators {
		if strings.Contains(htmlLower, strings.ToLower(indicator)) {
			return true
		}
	}

	return false
}

func (p *HTMLParser) ParseDocsify(html string) (*model.DocsifyContent, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, model.NewDocsifyError("Failed to parse Docsify HTML", err)
	}

	docsifyContent := &model.DocsifyContent{
		ConfigData:  make(map[string]interface{}),
		LoadedPages: make([]string, 0),
	}

	// Extract main content
	mainContent := doc.Find("#main, .content, .markdown-section, main").First().Text()
	if mainContent == "" {
		// Fallback to body content excluding scripts
		doc.Find("script, style, nav, aside").Remove()
		mainContent = doc.Find("body").Text()
	}
	docsifyContent.MainContent = strings.TrimSpace(mainContent)

	// Extract sidebar content
	sidebarContent := doc.Find(".sidebar, #sidebar, nav.sidebar").Text()
	docsifyContent.SidebarContent = strings.TrimSpace(sidebarContent)

	// Extract navbar content
	navbarContent := doc.Find(".app-nav, nav.app-nav, .navbar").Text()
	docsifyContent.NavbarContent = strings.TrimSpace(navbarContent)

	// Try to extract Docsify configuration
	p.extractDocsifyConfig(html, docsifyContent)

	return docsifyContent, nil
}

func (p *HTMLParser) extractDocsifyConfig(html string, docsifyContent *model.DocsifyContent) {
	// Look for window.$docsify configuration
	configPattern := regexp.MustCompile(`window\.\$docsify\s*=\s*(\{[^}]*\})`)
	matches := configPattern.FindStringSubmatch(html)
	
	if len(matches) > 1 {
		configJSON := matches[1]
		
		// Parse basic config properties
		if gjson.Valid(configJSON) {
			result := gjson.Parse(configJSON)
			
			// Extract common Docsify config properties
			if name := result.Get("name"); name.Exists() {
				docsifyContent.ConfigData["name"] = name.String()
			}
			if repo := result.Get("repo"); repo.Exists() {
				docsifyContent.ConfigData["repo"] = repo.String()
			}
			if homepage := result.Get("homepage"); homepage.Exists() {
				docsifyContent.ConfigData["homepage"] = homepage.String()
			}
			if loadSidebar := result.Get("loadSidebar"); loadSidebar.Exists() {
				docsifyContent.ConfigData["loadSidebar"] = loadSidebar.Bool()
			}
			if loadNavbar := result.Get("loadNavbar"); loadNavbar.Exists() {
				docsifyContent.ConfigData["loadNavbar"] = loadNavbar.Bool()
			}
		}
	}

	// Look for additional data attributes
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err == nil {
		if name, exists := doc.Find("html, body, #app").Attr("data-name"); exists {
			docsifyContent.ConfigData["data-name"] = name
		}
		if repo, exists := doc.Find("html, body, #app").Attr("data-repo"); exists {
			docsifyContent.ConfigData["data-repo"] = repo
		}
	}
}