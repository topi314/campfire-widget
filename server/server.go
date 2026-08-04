package server

import (
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/topi314/goreload"

	"github.com/topi314/campfire-widget/internal/middlewares"
)

const ReloadRoute = "/dev/reload"

var (
	//go:embed web/static
	static embed.FS

	//go:embed web
	templates embed.FS
)

func New(cfg Config) (*Server, error) {
	reloader := goreload.New(goreload.Config{
		Logger:  slog.Default(),
		Route:   ReloadRoute,
		Enabled: cfg.Dev,
		MaxAge:  time.Hour,
	})

	var staticFS http.FileSystem
	var t func() *template.Template
	var styles []string

	if cfg.Dev {
		root, err := os.OpenRoot("server/web/")
		if err != nil {
			return nil, fmt.Errorf("failed to open static directory: %w", err)
		}
		staticFS = http.FS(root.FS())
		t = func() *template.Template {
			return reloader.MustParseTemplate(template.Must(template.New("templates").
				Funcs(templateFuncs).
				ParseFS(root.FS(), "templates/*.gohtml")))
		}
		reloader.Start(root.FS())
		styles, err = listStyles(root.FS(), "static/styles")
		if err != nil {
			return nil, fmt.Errorf("failed to list styles: %w", err)
		}
	} else {
		subStaticFS, err := fs.Sub(static, "web")
		if err != nil {
			return nil, fmt.Errorf("failed to create sub FS for static files: %w", err)
		}
		staticFS = http.FS(subStaticFS)

		st := reloader.MustParseTemplate(template.Must(template.New("templates").
			Funcs(templateFuncs).
			ParseFS(templates, "web/templates/*.gohtml"),
		))

		t = func() *template.Template {
			return st
		}

		styles, err = listStyles(static, "web/static/styles")
		if err != nil {
			return nil, fmt.Errorf("failed to list styles: %w", err)
		}
	}

	s := &Server{
		Cfg: cfg,
		HTTPServer: &http.Server{
			Addr: cfg.Server.Addr,
		},
		Client:    NewClient(cfg.API.BaseURL),
		Templates: t,
		StaticFS:  staticFS,
		Styles:    styles,
		Reloader:  reloader,
	}

	return s, nil
}

func listStyles(fsys fs.FS, dir string) ([]string, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}

	var styles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".css") {
			continue
		}
		styles = append(styles, strings.TrimSuffix(name, ".css"))
	}
	if len(styles) == 0 {
		return nil, fmt.Errorf("no stylesheets found in %s", dir)
	}
	return styles, nil
}

func cleanPathMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = path.Clean(r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

type Server struct {
	Cfg        Config
	HTTPServer *http.Server
	Client     *Client
	Templates  func() *template.Template
	StaticFS   http.FileSystem
	Styles     []string
	Reloader   *goreload.Reloader
}

func (s *Server) Start() {
	s.HTTPServer.Handler = cleanPathMiddleware(middlewares.CORS(s.routes()))
	if err := s.HTTPServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("Server failed", slog.Any("err", err))
	}
}

func (s *Server) Stop() {
	if s.Reloader != nil {
		s.Reloader.Close()
	}
}

func (s *Server) routes() http.Handler {
	staticHandler := s.Reloader.CacheMiddleware(http.FileServer(s.StaticFS))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.Widget)
	mux.HandleFunc("GET /widget", s.Widget)
	mux.Handle("GET /static/", staticHandler)

	if s.Cfg.Dev {
		mux.Handle(ReloadRoute, s.Reloader.Handler())
	}

	return mux
}

var templateFuncs = template.FuncMap{
	"formatTime": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.Format("Mon, 2 Jan 2006 · 15:04")
	},
}
