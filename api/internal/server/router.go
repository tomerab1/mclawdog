package server

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"com.tomerab1.mclawdog/internal/app"
	"com.tomerab1.mclawdog/internal/contracts"
	"com.tomerab1.mclawdog/internal/server/middlewares"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// spaHandler serves static files from a directory, falling back to index.html
// for any path that doesn't match a file (SPA client-side routing).
func spaHandler(uiDir string) http.HandlerFunc {
	fsys := os.DirFS(uiDir)
	fileServer := http.FileServer(http.FS(fsys))

	return func(w http.ResponseWriter, r *http.Request) {
		// Clean the path and try to find the file
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}

		// Check if the file exists
		if _, err := fs.Stat(fsys, path); err == nil {
			fileServer.ServeHTTP(w, r)
			return
		}

		// SPA fallback: serve index.html for any unmatched route
		http.ServeFile(w, r, filepath.Join(uiDir, "index.html"))
	}
}

func NewRouter(a *app.App) chi.Router {
	rootRouter := chi.NewMux()

	rootRouter.Use(corsMiddleware)
	rootRouter.Use(middleware.RequestID)
	rootRouter.Use(middlewares.RequestIDHeader)
	rootRouter.Use(middleware.Recoverer)
	rootRouter.Use(middlewares.RequestLogger(a.Logger))

	rootRouter.Route("/api/v1", func(r chi.Router) {
		r.Route("/healtz", func(healthRouter chi.Router) {
			healthRouter.Get("/", handleHealtz(a))
		})

		r.Route("/sessions", func(sessionRouter chi.Router) {
			sessionRouter.Use(middleware.Timeout(30 * time.Second))
			sessionRouter.Get("/", getSessions(a))
			sessionRouter.With(middlewares.PayloadValidator[contracts.CreateSessionReq](a)).Post("/", addSession(a))
			sessionRouter.Get("/{sessionId}", getSession(a))
			sessionRouter.Post("/{sessionId}/kill", killSession(a))
			sessionRouter.Delete("/{sessionId}", delSession(a))
			sessionRouter.Get("/{sessionId}/logs", getSessionLogs(a))
			sessionRouter.With(middlewares.PayloadValidator[contracts.SendInputReq](a)).Post("/{sessionId}/input", sendSessionInput(a))
		})

		// SSE stream outside timeout middleware
		r.Get("/sessions/{sessionId}/logs/stream", streamSessionLogs(a))
	})

	// Serve built UI as SPA (catch-all after API routes)
	if a.UIDir != "" {
		if _, err := os.Stat(filepath.Join(a.UIDir, "index.html")); err == nil {
			rootRouter.NotFound(spaHandler(a.UIDir))
		}
	}

	return rootRouter
}
