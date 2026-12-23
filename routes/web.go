package routes

import (
	"net/http"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/about"
	"app/handlers/contact"
	"app/handlers/home"
	"app/handlers/works"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")

	route.Get("/about", about.Show).Name("about")

	route.Get("/works", works.Index).Name("works.index")
	route.Get("/works/{slug}", works.Show).Name("works.show")

	route.Get("/contact", contact.Page).Name("contact")
	route.Post("/contact", contact.Store).
		Name("contact.store").
		Middleware(middleware.Throttle{Limit: rate.Per(5, time.Minute)})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
