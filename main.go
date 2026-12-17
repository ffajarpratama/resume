// Fajar Pratama — Resume. Go stdlib + html/template + HTMX fragments + vanilla CSS.
// No database, no external assets, no build step beyond `go build`.
package main

import (
	"context"
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"
)

//go:embed web/templates web/static
var assets embed.FS

type pageData struct {
	Profile     Profile
	Skills      []SkillGroup
	Experiences []Experience
	Education   Education
	Projects    []Project
	Filters     []string
	ActiveTag   string
}

var tmpl *template.Template

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var err error
	tmpl, err = template.ParseFS(assets,
		"web/templates/*.html",
		"web/templates/partials/*.html",
	)
	if err != nil {
		logger.Error("parse templates", "error", err)
		os.Exit(1)
	}

	tag := func(r *http.Request) (string, bool) {
		t := r.URL.Query().Get("tag")
		if t == "" {
			t = "All"
		}
		return t, validTag(t)
	}

	data := func(active string) pageData {
		return pageData{
			Profile:     profile,
			Skills:      skills,
			Experiences: experiences,
			Education:   education,
			Projects:    filterProjects(active),
			Filters:     projectFilters,
			ActiveTag:   active,
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		active, ok := tag(r)
		if !ok {
			http.Error(w, "unknown tag", http.StatusBadRequest)
			return
		}
		render(w, r, logger, "base", data(active))
	})
	mux.HandleFunc("GET /partials/projects", func(w http.ResponseWriter, r *http.Request) {
		active, ok := tag(r)
		if !ok {
			http.Error(w, "unknown tag", http.StatusBadRequest)
			return
		}
		render(w, r, logger, "projects-area", data(active))
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	static, err := fs.Sub(assets, "web/static")
	if err != nil {
		logger.Error("sub static fs", "error", err)
		os.Exit(1)
	}
	fileServer := http.FileServerFS(static)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			// Reject directories: FileServerFS would otherwise list them.
			if info, err := fs.Stat(static, strings.TrimPrefix(r.URL.Path, "/")); err != nil || info.IsDir() {
				http.NotFound(w, r)
				return
			}
			fileServer.ServeHTTP(w, r)
		})))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	logger.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server", "error", err)
		os.Exit(1)
	}
}

func render(w http.ResponseWriter, r *http.Request, logger *slog.Logger, name string, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Buffer first so a template error never leaks a partial page + 200.
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, name, data); err != nil {
		logger.Error("render", "template", name, "path", r.URL.Path, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write([]byte(b.String()))
}
