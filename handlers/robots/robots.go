package robots

import (
	"fmt"

	"go.laravel.com/web"

	"app/seo"
)

func Show(r *web.Request) *web.Response {
	body := fmt.Sprintf("User-agent: *\nAllow: /\nDisallow: /up\nDisallow: /editor\n\nSitemap: %s/sitemap.xml\n", seo.BaseURL(r))
	res := web.Text(body)
	res.Header.Set("Cache-Control", "public, max-age=3600")
	return res
}
