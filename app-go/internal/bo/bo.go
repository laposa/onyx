// Package bo implements the back office: login and the read-only content
// explorer.
package bo

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"

	g "maragu.dev/gomponents"

	"github.com/laposa/onyx/app-go/internal/auth"
	"github.com/laposa/onyx/app-go/internal/model"
	"github.com/laposa/onyx/app-go/internal/settings"
)

//go:embed assets
var assetsFS embed.FS

// Prefix is the URL prefix of the back office.
const Prefix = "/backoffice"

// Store is the data access the back office needs.
type Store interface {
	TreeRoots(ctx context.Context) ([]model.TreeItem, error)
	TreeChildren(ctx context.Context, parentID int) ([]model.TreeItem, error)
	PublicURIs(ctx context.Context, ids []int) (map[int]string, error)
	Configuration(ctx context.Context) ([]model.ConfigRow, error)
}

// Handler serves everything under /backoffice.
type Handler struct {
	Store    Store
	Auth     *auth.Authenticator
	Sessions *auth.Sessions
	Limiter  *auth.Limiter
	Log      *slog.Logger
}

// Routes returns the back office handler with cross-origin protection for
// state-changing requests.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	assets, _ := fs.Sub(assetsFS, "assets")
	mux.Handle("GET "+Prefix+"/assets/", cacheForever(http.StripPrefix(Prefix+"/assets/", http.FileServerFS(assets))))

	mux.HandleFunc("GET "+Prefix+"/login", h.loginForm)
	mux.HandleFunc("POST "+Prefix+"/login", h.login)
	mux.HandleFunc("POST "+Prefix+"/logout", h.logout)

	mux.Handle("GET "+Prefix+"/{$}", h.requireUser(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, Prefix+"/content", http.StatusSeeOther)
	})))
	mux.Handle("GET "+Prefix+"/content", h.requireUser(http.HandlerFunc(h.content)))
	mux.Handle("GET "+Prefix+"/content/children/{id}", h.requireUser(http.HandlerFunc(h.children)))

	return securityHeaders(http.NewCrossOriginProtection().Handler(mux))
}

type ctxKey struct{}

func userFrom(r *http.Request) *auth.User {
	u, _ := r.Context().Value(ctxKey{}).(*auth.User)
	return u
}

func (h *Handler) requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := h.Sessions.User(r)
		if u == nil {
			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", Prefix+"/login")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, Prefix+"/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Referrer-Policy", "same-origin")
		if !strings.HasPrefix(r.URL.Path, Prefix+"/assets/") {
			hd.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

func cacheForever(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Asset file names are versioned.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) render(w http.ResponseWriter, status int, n g.Node) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := n.Render(w); err != nil {
		h.Log.Error("bo: render", "err", err)
	}
}

func (h *Handler) serverError(w http.ResponseWriter, r *http.Request, err error) {
	h.Log.Error("bo: request failed", "path", r.URL.Path, "err", err)
	http.Error(w, "Internal server error", http.StatusInternalServerError)
}

func (h *Handler) loginForm(w http.ResponseWriter, r *http.Request) {
	if h.Sessions.User(r) != nil {
		http.Redirect(w, r, Prefix+"/content", http.StatusSeeOther)
		return
	}
	h.render(w, http.StatusOK, loginPage("", ""))
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	ip := clientIP(r)
	keys := []string{"ip:" + ip, "user:" + strings.ToLower(username)}

	if !h.Limiter.Allowed(keys...) {
		h.Log.Warn("bo: login rate limited", "ip", ip)
		h.render(w, http.StatusTooManyRequests, loginPage(username, "Too many failed attempts. Please try again later."))
		return
	}

	user, err := h.Auth.Authenticate(r.Context(), username, password)
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	if user == nil {
		h.Limiter.Fail(keys...)
		h.Log.Info("bo: login failed", "ip", ip)
		h.render(w, http.StatusUnauthorized, loginPage(username, "Invalid username or password."))
		return
	}
	h.Limiter.Reset(keys[1])
	if err := h.Sessions.Start(w, r, *user); err != nil {
		h.serverError(w, r, err)
		return
	}
	h.Log.Info("bo: login", "user_id", user.ID, "superuser", user.Superuser, "ip", ip)
	http.Redirect(w, r, Prefix+"/content", http.StatusSeeOther)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	h.Sessions.End(w, r)
	http.Redirect(w, r, Prefix+"/login", http.StatusSeeOther)
}

func (h *Handler) content(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roots, err := h.Store.TreeRoots(ctx)
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	// Expand the roots straight away; their children are the top sections.
	children := map[int][]model.TreeItem{}
	all := append([]model.TreeItem(nil), roots...)
	for _, root := range roots {
		c, err := h.Store.TreeChildren(ctx, root.ID)
		if err != nil {
			h.serverError(w, r, err)
			return
		}
		children[root.ID] = c
		all = append(all, c...)
	}
	links, err := h.viewLinks(ctx, all)
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	h.render(w, http.StatusOK, contentPage(userFrom(r), tree(roots, children, links)))
}

func (h *Handler) children(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	items, err := h.Store.TreeChildren(r.Context(), id)
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	links, err := h.viewLinks(r.Context(), items)
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	h.render(w, http.StatusOK, treeItems(items, nil, links))
}

// viewLinks returns front-end URLs for the page nodes among items.
func (h *Handler) viewLinks(ctx context.Context, items []model.TreeItem) (map[int]string, error) {
	var ids []int
	for _, it := range items {
		if it.NodeGroup == "page" {
			ids = append(ids, it.ID)
		}
	}
	if len(ids) == 0 {
		return map[int]string{}, nil
	}
	rows, err := h.Store.Configuration(ctx)
	if err != nil {
		return nil, err
	}
	home := settings.New(rows).IDs().Homepage
	uris, err := h.Store.PublicURIs(ctx, ids)
	if err != nil {
		return nil, err
	}
	links := make(map[int]string, len(ids))
	for _, id := range ids {
		switch uri, ok := uris[id]; {
		case id == home:
			links[id] = "/"
		case ok:
			links[id] = uri
		default:
			links[id] = "/page/" + strconv.Itoa(id)
		}
	}
	return links, nil
}
