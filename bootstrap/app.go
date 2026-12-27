package bootstrap

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/content"
	"app/database/migrations"
	"app/database/schema"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/seo"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if os.Getenv("VERCEL") != "" {
				m.Proxies = []string{"*"}
			}
			if hosts := vercelHosts(cfg); len(hosts) > 0 {
				m.Replace(middleware.TrustHosts{Hosts: hosts})
			}
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
		},
		Head:       seo.HeadConfig(),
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

func vercelHosts(cfg *config.Config) []string {
	preview := os.Getenv("VERCEL_ENV") == "preview"
	urlHost := envHost("VERCEL_URL")
	productionHost := envHost("VERCEL_PROJECT_PRODUCTION_URL")
	if !preview && urlHost == "" && productionHost == "" {
		return nil
	}

	hosts := make([]string, 0, 5)
	if u, err := url.Parse(cfg.App.URL); err == nil && u.Hostname() != "" {
		hosts = append(hosts, u.Hostname(), "*."+u.Hostname())
	}
	if urlHost != "" {
		hosts = append(hosts, urlHost)
	}
	if productionHost != "" {
		hosts = append(hosts, productionHost)
	}
	if preview {
		hosts = append(hosts, "*.vercel.app")
	}

	return hosts
}

func envHost(name string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return ""
	}
	u, err := url.Parse("https://" + strings.TrimPrefix(strings.TrimPrefix(value, "https://"), "http://"))
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func share(r *web.Request) (inertia.Props, error) {
	cfg := config.From(r)
	loader := content.New(filepath.Join(cfg.App.BasePath, "content"))
	site, err := loader.Site()
	if err != nil {
		return nil, err
	}
	preload, err := loader.Preload()
	if err != nil {
		return nil, err
	}
	seo.MergeSiteSchemas(r, loader)
	return inertia.Props{"site": site, "preload": preload}, nil
}
