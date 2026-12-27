package robots

import (
	"fmt"
	"strings"

	"go.laravel.com/web"

	"app/seo"
)

func Show(r *web.Request) *web.Response {
	base := seo.BaseURL(r)
	lines := []string{
		"User-agent: *",
		"Allow: /",
		"Disallow: /up",
		"Disallow: /editor",
		"",
		"# AI and search assistants",
		"User-agent: GPTBot",
		"User-agent: OAI-SearchBot",
		"User-agent: ChatGPT-User",
		"User-agent: ClaudeBot",
		"User-agent: Claude-SearchBot",
		"User-agent: Claude-User",
		"User-agent: PerplexityBot",
		"User-agent: Perplexity-User",
		"User-agent: Google-Extended",
		"User-agent: Applebot-Extended",
		"User-agent: Bingbot",
		"User-agent: DuckAssistBot",
		"Allow: /",
		"",
		fmt.Sprintf("Sitemap: %s/sitemap.xml", base),
		fmt.Sprintf("# LLM guide: %s/llms.txt", base),
	}
	res := web.Text(strings.Join(lines, "\n") + "\n")
	res.Header.Set("Cache-Control", "public, max-age=3600")
	return res
}
