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
	"app/handlers/home"
	"app/handlers/homemail"
	"app/handlers/startproject"
	"app/handlers/works"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Post("/mail-me", homemail.Store).
		Name("mail-me.store").
		Middleware(middleware.Throttle{Limit: rate.Per(5, time.Minute)})

	route.Get("/about", about.Show).Name("about")

	route.Get("/works", works.Index).Name("works.index")
	route.Get("/works/{slug}", works.Show).Name("works.show")

	route.Get("/start-project", startproject.Show).Name("start-project")
	route.Post("/start-project", startproject.Store).
		Name("start-project.store").
		Middleware(middleware.Throttle{Limit: rate.Per(5, time.Minute)})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
