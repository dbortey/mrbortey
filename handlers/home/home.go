package home

import (
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/content"
	"app/seo"
)

func Show(r *web.Request) *web.Response {
	page, err := content.New(filepath.Join(config.From(r).App.BasePath, "content")).Page("home")
	if err != nil {
		return web.Fail(err)
	}
	seo.ApplyPage(r, page)
	return inertia.Render("Home", inertia.Props{"meta": page.Meta, "sections": page.Sections})
}
