package bootstrap

import (
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/content"
	"app/database/migrations"
	"app/database/schema"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
		},
		Views:      resources.Views,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Services:   laravel.BuildServices(services.New),
		Register: func(app *laravel.Registrar) error {
			env := app.Env()
			app.Mailer("smtp", mails.SMTP{
				Host:     env.String("MAIL_HOST"),
				Port:     env.Int("MAIL_PORT", 587),
				Username: env.String("MAIL_USERNAME"),
				Password: env.String("MAIL_PASSWORD"),
			})
			return nil
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	cfg := config.From(r)
	site, err := content.New(filepath.Join(cfg.App.BasePath, "content")).Site()
	if err != nil {
		return nil, err
	}
	return inertia.Props{"site": site}, nil
}
