package works

import (
	"net/http"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/content"
)

type Card struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Cover string `json:"cover"`
}

func loader(r *web.Request) *content.Loader {
	return content.New(filepath.Join(config.From(r).App.BasePath, "content"))
}

func Index(r *web.Request) *web.Response {
	projects, err := loader(r).Projects()
	if err != nil {
		return web.Fail(err)
	}

	cards := make([]Card, len(projects))
	for i, project := range projects {
		cards[i] = Card{Slug: project.Slug, Title: project.Title, Cover: project.Cover.Src}
	}

	return inertia.Render("Works/Index", inertia.Props{"projects": cards})
}

func Show(r *web.Request) *web.Response {
	l := loader(r)
	slug := r.PathValue("slug")

	project, ok := l.Find(slug)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	related := l.Other(slug, 2)

	return inertia.Render("Works/Show", inertia.Props{"project": project, "related": related})
}
