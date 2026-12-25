package handler

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/viteassets"
)

var (
	once   sync.Once
	app    *laravel.App
	appErr error
)

func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		if err := useEmbeddedManifest(); err != nil {
			appErr = err
			log.Printf("application failed to start: %v", appErr)
			return
		}
		app, appErr = laravel.New(bootstrap.Options())
		if appErr != nil {
			log.Printf("application failed to start: %v", appErr)
		}
	})
	if appErr != nil {
		http.Error(w, "Application unavailable", http.StatusInternalServerError)
		return
	}

	app.ServeHTTP(w, r)
}

func useEmbeddedManifest() error {
	root, err := os.MkdirTemp("", "mrbortey-*")
	if err != nil {
		return err
	}
	path := filepath.Join(root, "public", "build", "manifest.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, viteassets.Manifest, 0o644); err != nil {
		return err
	}
	return os.Setenv("APP_BASE_PATH", root)
}
