package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/about"
	"app/handlers/home"
	"app/handlers/works"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")

	route.Get("/about", about.Show).Name("about")

	route.Get("/works", works.Index).Name("works.index")
	route.Get("/works/{slug}", works.Show).Name("works.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
