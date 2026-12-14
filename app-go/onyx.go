// Package onyx is the Go rewrite of the Onyx CMS. A project is a small Go
// program that creates an App, registers its Gomponents renderers and runs it:
//
//	app, err := onyx.New(onyx.ConfigFromEnv())
//	if err != nil { log.Fatal(err) }
//	app.Site(views.Site)
//	app.Node("page", "default", views.PageDefault)
//	log.Fatal(app.Run())
package onyx

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/laposa/onyx/app-go/internal/auth"
	"github.com/laposa/onyx/app-go/internal/bo"
	"github.com/laposa/onyx/app-go/internal/db"
)

// App is an onyx-go application.
type App struct {
	cfg       Config
	db        *db.DB
	log       *slog.Logger
	renderers map[string]NodeRenderer
	site      SiteRenderer
	statics   []static
	sessions  *auth.Sessions
	auth      *auth.Authenticator
	limiter   *auth.Limiter
}

type static struct{ prefix, dir string }

// New validates the configuration and connects to the database.
func New(cfg Config) (*App, error) {
	cfg, err := cfg.withDefaults()
	if err != nil {
		return nil, err
	}
	database, err := db.Open(context.Background(), db.Params{
		Host: cfg.DBHost, Port: cfg.DBPort, Name: cfg.DBName,
		User: cfg.DBUser, Password: cfg.DBPassword,
		SSLMode: cfg.DBSSLMode, Schema: cfg.DBSchema,
	})
	if err != nil {
		return nil, err
	}
	a := &App{
		cfg:       cfg,
		db:        database,
		log:       slog.Default(),
		renderers: map[string]NodeRenderer{},
		sessions: &auth.Sessions{
			Secret:     []byte(cfg.SessionSecret),
			CookieName: cfg.SessionCookie,
			TTL:        8 * time.Hour,
		},
		auth: &auth.Authenticator{
			Store:        database,
			Type:         cfg.AuthType,
			FlatUsername: cfg.EditorUsername,
			FlatPassword: cfg.EditorPassword,
			Host:         cfg.DBHost,
		},
		limiter: auth.NewLimiter(10, 15*time.Minute),
	}
	a.Static("/var/files/", "var/files")
	return a, nil
}

// SetLogger replaces the default slog logger.
func (a *App) SetLogger(l *slog.Logger) { a.log = l }

// Static serves files from dir (relative to the project directory) under
// prefix, e.g. app.Static("/css/", "public_html/css"). Directory listings and
// dot-files are not served.
func (a *App) Static(prefix, dir string) {
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(a.cfg.ProjectDir, dir)
	}
	for i, s := range a.statics {
		if s.prefix == prefix {
			a.statics[i].dir = dir
			return
		}
	}
	a.statics = append(a.statics, static{prefix: prefix, dir: dir})
}

// Handler returns the HTTP handler for the whole application.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()

	boHandler := (&bo.Handler{
		Store:    a.db,
		Auth:     a.auth,
		Sessions: a.sessions,
		Limiter:  a.limiter,
		Log:      a.log,
	}).Routes()
	mux.Handle(bo.Prefix+"/", boHandler)
	mux.Handle(bo.Prefix, http.RedirectHandler(bo.Prefix+"/", http.StatusMovedPermanently))

	for _, s := range a.statics {
		fsys := staticFS{os.DirFS(s.dir)}
		mux.Handle("GET "+s.prefix, http.StripPrefix(s.prefix, http.FileServerFS(fsys)))
	}

	// Method-less so it does not conflict with the /backoffice/ subtree;
	// serveFrontend allows only GET and HEAD.
	mux.HandleFunc("/", a.serveFrontend)
	return mux
}

// Run starts the HTTP server on the configured address and shuts it down
// gracefully on SIGINT/SIGTERM. It closes the database when it returns.
func (a *App) Run() error {
	defer a.Close()
	srv := &http.Server{
		Addr:              a.cfg.Listen,
		Handler:           a.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		a.log.Info("onyx: listening", "addr", a.cfg.Listen)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		a.log.Info("onyx: shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

// Close releases the database connections.
func (a *App) Close() { a.db.Close() }

// staticFS hides directories (no listings) and dot-files.
type staticFS struct{ fs.FS }

func (s staticFS) Open(name string) (fs.File, error) {
	for _, part := range strings.Split(name, "/") {
		if strings.HasPrefix(part, ".") && part != "." {
			return nil, fs.ErrNotExist
		}
	}
	f, err := s.FS.Open(name)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		f.Close()
		return nil, fs.ErrNotExist
	}
	return f, nil
}
