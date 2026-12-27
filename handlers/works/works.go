package works

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/content"
	"app/seo"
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
	l := loader(r)
	page, err := l.Page("works")
	if err != nil {
		return web.Fail(err)
	}
	projects, err := l.Projects()
	if err != nil {
		return web.Fail(err)
	}

	cards := make([]Card, len(projects))
	for i, project := range projects {
		cards[i] = Card{Slug: project.Slug, Title: project.Title, Cover: project.Cover.Src}
	}

	seo.ApplyPage(r, page)
	return inertia.Render("Works/Index", inertia.Props{"meta": page.Meta, "projects": cards})
}

func Show(r *web.Request) *web.Response {
	l := loader(r)
	page, err := l.Page("work")
	if err != nil {
		return web.Fail(err)
	}

	var template json.RawMessage
	for _, section := range page.Sections {
		if section.Type == "work-template" {
			template = section.Content
			break
		}
	}
	if template == nil {
		return web.Fail(errors.New("works: work page is missing the work-template section"))
	}

	project, ok := l.Find(r.PathValue("slug"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	seo.ApplyWork(r, project)
	return inertia.Render("Works/Show", inertia.Props{
		"template": template,
		"project":  project,
		"related":  l.Other(project.Slug, 2),
	})
}
