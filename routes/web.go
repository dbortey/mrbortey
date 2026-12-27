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
	"app/handlers/editor"
	"app/handlers/home"
	"app/handlers/homemail"
	"app/handlers/llms"
	"app/handlers/robots"
	"app/handlers/sitemap"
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
	route.Get("/robots.txt", robots.Show).Name("robots")
	route.Get("/sitemap.xml", sitemap.Show).Name("sitemap")
	route.Get("/llms.txt", llms.Show).Name("llms")
	route.Get("/llms-full.txt", llms.Full).Name("llms.full")
	route.Post("/start-project", startproject.Store).
		Name("start-project.store").
		Middleware(middleware.Throttle{Limit: rate.Per(5, time.Minute)})

	if cfg.App.Env == config.Local {
		local := web.MiddlewareFunc(editor.Local)
		route.Get("/editor", editor.Page).Name("editor").Middleware(local)
		route.Get("/editor/api/state", editor.State).Middleware(local)
		route.Put("/editor/api/site", editor.SaveSite).Middleware(local)
		route.Put("/editor/api/pages/{page}", editor.SavePage).Middleware(local)
		route.Put("/editor/api/works", editor.SaveWorks).Middleware(local)
		route.Put("/editor/api/tokens", editor.SaveTokens).Middleware(local)
		route.Post("/editor/api/media", editor.UploadMedia).Middleware(local)
		route.Get("/editor/api/history/{target}", editor.History).Middleware(local)
		route.Post("/editor/api/history/{target}/restore", editor.Restore).Middleware(local)
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
