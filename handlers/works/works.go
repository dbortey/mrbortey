package works

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/content"
)

func Index(r *web.Request) *web.Response {
	projects, err := content.All()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Works/Index", inertia.Props{"projects": projects})
}

func Show(r *web.Request) *web.Response {
	project, ok := content.Find(r.PathValue("slug"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Works/Show", inertia.Props{"project": project})
}
