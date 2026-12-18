package main

import (
	"net/http"

	"github.com/JUSTINS88/zaps/internal/server/middleware"
	"github.com/JUSTINS88/zaps/internal/web"
)

func (app *Application) Routes() http.Handler {
	mux := http.NewServeMux()
	optionalAuth := middleware.OptionalAuth(app.config.jwtSecretKey, app.authService)
	requiredAuth := middleware.IsAuthenticated(app.config.jwtSecretKey, app.authService)

	mux.Handle("GET /{$}", http.FileServerFS(web.Assets))
	mux.HandleFunc("GET /zaps-mark.svg", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, web.Assets, "zaps-mark.svg")
	})
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, web.Assets, "stats.html")
	})
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, web.Assets, "login.html")
	})
	mux.HandleFunc("GET /register", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, web.Assets, "register.html")
	})
	mux.HandleFunc("GET /dashboard", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, web.Assets, "dashboard.html")
	})

	mux.Handle("POST /api/links", optionalAuth(http.HandlerFunc(app.CreateNewLink)))
	mux.Handle("GET /api/links/{slug}/stats", optionalAuth(http.HandlerFunc(app.GetLinksStats)))
	mux.HandleFunc("GET /api/links/count", app.GetLinksCount)
	mux.HandleFunc("GET /api/links/{slug}/continue", app.IncrementClick)
	mux.HandleFunc("GET /{slug}", app.GetLink)
	mux.HandleFunc("POST /register", app.RegisterHandler)
	mux.HandleFunc("POST /login", app.LoginHandler)
	mux.Handle("POST /api/key", requiredAuth(http.HandlerFunc(app.SetUserAPIKey)))
	mux.Handle("GET /dashboard/history", requiredAuth(http.HandlerFunc(app.GetUserLinksHistory)))
	mux.HandleFunc("POST /api/refresh-token", app.RefreshTokenHandler)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == "s.justinsep.me" {
			http.Redirect(w, r, "https://zaps.my.id"+r.URL.RequestURI(), http.StatusMovedPermanently)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
