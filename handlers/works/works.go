package works

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/content"
)

type Card struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Cover string `json:"cover"`
}

func Index(r *web.Request) *web.Response {
	projects := content.All()
	cards := make([]Card, len(projects))

	for i, project := range projects {
		cards[i] = Card{Slug: project.Slug, Title: project.Title, Cover: project.Cover}
	}

	return inertia.Render("Works/Index", inertia.Props{"projects": cards})
}

func Show(r *web.Request) *web.Response {
	slug := r.PathValue("slug")

	project, ok := content.Find(slug)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	related := content.Other(slug, 2)

	return inertia.Render("Works/Show", inertia.Props{"project": project, "related": related})
}
