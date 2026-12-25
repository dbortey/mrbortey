package handler

import (
	"log"
	"net/http"
	"sync"

	laravel "go.laravel.com"

	"app/bootstrap"
)

var (
	once   sync.Once
	app    *laravel.App
	appErr error
)

func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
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
