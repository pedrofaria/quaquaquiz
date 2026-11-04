// Package httpapi is the HTTP server: health, API and the embedded SPA.
//
// In this milestone (M0) only /healthz, static assets and the SPA fallback exist.
// API routes arrive in later milestones; this package is their home.
package httpapi

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"quaquaquiz/internal/admin"
	"quaquaquiz/internal/session"
)

// HeaderNoStore prevents caching of API responses.
const HeaderNoStore = "no-store"

// Deps are the server dependencies, injected to make testing easy.
type Deps struct {
	// Assets is the compiled frontend filesystem (dist).
	Assets fs.FS
	// Version is reported by /healthz.
	Version string
	// Token is the boot token that unlocks the panel (specs/17 §1).
	Token string
	// Store holds the scanned quizzes and their state.
	Store *admin.Store
	// Hub holds the live rooms (memory only).
	Hub *session.Hub
	// sockets is the registry of live connections (one per identity).
	sockets *registry
	// results remembers the last report written per quiz, so a repeated stop
	// never writes a second file (D-42).
	results *resultLog
	// Now lets tests freeze the clock.
	Now func() time.Time
}

// Server builds the handler with every route and middleware.
func Server(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.sockets == nil {
		d.sockets = newRegistry()
	}
	if d.results == nil {
		d.results = newResultLog()
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"version": d.Version,
		})
	})

	// Any unknown /api or /ws path answers JSON, never HTML.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusNotFound, "NOT_FOUND", "Rota não encontrada.")
	})
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		writeProblem(w, http.StatusNotImplemented, "WS_NOT_READY",
			"Tempo real chega na M4.")
	})

	if d.Store != nil {
		d.registerAdmin(mux)
		d.registerAdminRoutes(mux)
		d.registerPlayer(mux)
	}
	mux.HandleFunc("GET /ws", d.handleWS)

	spa := spaHandler(d.Assets)
	mux.Handle("/", spa)

	return withHeaders(mux)
}

// spaHandler serves assets and returns index.html for navigation routes
// (reloading /q/1234 on a phone must work). API, WS, health and /assets
// prefixes never fall back to index.html.
func spaHandler(assets fs.FS) http.Handler {
	if assets == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "frontend não embutido", http.StatusInternalServerError)
		})
	}
	dist, err := fs.Sub(assets, "dist")
	if err != nil {
		dist = assets
	}
	files := http.FileServerFS(dist)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeProblem(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Método não suportado.")
			return
		}
		clean := path(r.URL.Path)
		if clean != "/" {
			if _, statErr := fs.Stat(dist, strings.TrimPrefix(clean, "/")); statErr == nil {
				if strings.HasPrefix(clean, "/assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		serveIndex(w, r, dist)
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request, dist fs.FS) {
	data, err := fs.ReadFile(dist, "index.html")
	if err != nil {
		http.Error(w, "index.html ausente no binário", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data)
}

// withHeaders applies the security headers defined in specs/05 §8.
func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; "+
				"connect-src 'self' ws: wss:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/healthz" {
			h.Set("Cache-Control", HeaderNoStore)
		}
		next.ServeHTTP(w, r)
	})
}

func path(p string) string {
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		return "/" + p
	}
	return p
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// writeProblem follows RFC 9457 with a stable "code" (specs/05 §3).
func writeProblem(w http.ResponseWriter, status int, code, detail string) {
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"type":   "about:blank",
		"title":  http.StatusText(status),
		"status": status,
		"code":   code,
		"detail": detail,
	})
}
