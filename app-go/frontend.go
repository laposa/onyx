package onyx

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/laposa/onyx/app-go/internal/db"
	"github.com/laposa/onyx/app-go/internal/settings"
)

var pagePathRe = regexp.MustCompile(`^/page/([0-9]+)$`)

// normalizePath strips trailing slashes except for "/".
func normalizePath(p string) string {
	if p == "" {
		return "/"
	}
	if p != "/" {
		p = strings.TrimRight(p, "/")
		if p == "" {
			p = "/"
		}
	}
	return p
}

// resolution is the outcome of resolving a URL path.
type resolution struct {
	nodeID   int
	redirect string // permanent redirect target, if set
	notFound bool
}

// resolve mirrors Onyx_Controller_Uri_Mapping: /1234 redirects to the page's
// URL, /page/1234 renders node 1234, mapped URIs render their node, 301
// mappings redirect, "/" is the homepage, and a case-insensitive match
// redirects to the canonical URI.
func (a *App) resolve(ctx context.Context, path string, ids settings.IDMap) (resolution, error) {
	path = normalizePath(path)

	if id, err := strconv.Atoi(strings.Trim(path, "/")); err == nil && path != "/" {
		url, err := a.pageURL(ctx, id, ids)
		return resolution{redirect: url}, err
	}
	if m := pagePathRe.FindStringSubmatch(path); m != nil {
		id, _ := strconv.Atoi(m[1])
		return resolution{nodeID: id}, nil
	}

	m, err := a.db.LookupURI(ctx, path)
	switch {
	case err == nil && m.Type == "301":
		url, err := a.pageURL(ctx, m.NodeID, ids)
		return resolution{redirect: url}, err
	case err == nil:
		return resolution{nodeID: m.NodeID}, nil
	case !errors.Is(err, db.ErrNotFound):
		return resolution{}, err
	}

	if path == "/" {
		return resolution{nodeID: ids.Homepage}, nil
	}

	id, err := a.db.LookupURIFold(ctx, path)
	switch {
	case err == nil:
		url, err := a.pageURL(ctx, id, ids)
		return resolution{redirect: url}, err
	case !errors.Is(err, db.ErrNotFound):
		return resolution{}, err
	}
	return resolution{notFound: true}, nil
}

// pageURL returns the canonical front-end URL of a page.
func (a *App) pageURL(ctx context.Context, id int, ids settings.IDMap) (string, error) {
	if id == ids.Homepage {
		return "/", nil
	}
	uris, err := a.db.PublicURIs(ctx, []int{id})
	if err != nil {
		return "", err
	}
	if uri, ok := uris[id]; ok {
		return uri, nil
	}
	return "/page/" + strconv.Itoa(id), nil
}

func (a *App) serveFrontend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	defer func() {
		if p := recover(); p != nil {
			a.log.Error("onyx: panic while rendering", "path", r.URL.Path, "panic", p)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
	}()

	ctx := r.Context()
	rows, err := a.db.Configuration(ctx)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	set := settings.New(rows)
	ids := set.IDs()

	res, err := a.resolve(ctx, r.URL.Path, ids)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if res.redirect != "" {
		target := res.redirect
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
		return
	}
	if res.notFound {
		a.serveNotFound(w, r, set, ids)
		return
	}

	page, path, err := a.loadViewablePage(ctx, res.nodeID, ids, a.sessions.User(r) != nil)
	switch {
	case errors.Is(err, errNotViewable):
		a.serveNotFound(w, r, set, ids)
		return
	case errors.Is(err, errLoginRequired):
		http.Error(w, "Login required", http.StatusForbidden)
		return
	case err != nil:
		a.serverError(w, r, err)
		return
	}

	status := http.StatusOK
	if page.ID == ids.NotFound {
		status = http.StatusNotFound
	}
	a.renderPage(w, r, page, set.ForNode(path), status)
}

var (
	errNotViewable   = errors.New("page not viewable")
	errLoginRequired = errors.New("login required")
)

// loadViewablePage loads a page and applies Onyx's visibility rules
// (node::canViewPage): back office users see everything; others only
// published pages that are not in the bin.
func (a *App) loadViewablePage(ctx context.Context, id int, ids settings.IDMap, boUser bool) (*Node, []int, error) {
	page, err := a.db.Node(ctx, id)
	if errors.Is(err, db.ErrNotFound) {
		return nil, nil, errNotViewable
	}
	if err != nil {
		return nil, nil, err
	}
	if page.NodeGroup != "page" {
		return nil, nil, errNotViewable
	}
	path, err := a.db.Path(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if !boUser {
		if !page.Publish || slices.Contains(path, ids.Bin) {
			return nil, nil, errNotViewable
		}
		if page.RequireLogin {
			// Front-end customer login is not part of phase 1.
			return nil, nil, errLoginRequired
		}
	}
	return page, path, nil
}

func (a *App) serveNotFound(w http.ResponseWriter, r *http.Request, set *settings.Settings, ids settings.IDMap) {
	page, path, err := a.loadViewablePage(r.Context(), ids.NotFound, ids, false)
	if err != nil {
		if !errors.Is(err, errNotViewable) && !errors.Is(err, errLoginRequired) {
			a.log.Error("onyx: loading 404 page", "err", err)
		}
		http.NotFound(w, r)
		return
	}
	a.renderPage(w, r, page, set.ForNode(path), http.StatusNotFound)
}

func (a *App) renderPage(w http.ResponseWriter, r *http.Request, page *Node, conf settings.Conf, status int) {
	c := &Ctx{Request: r, app: a, conf: conf}
	view := &NodeView{Node: page, c: c}
	c.Page = view

	body := a.lookup(page.NodeGroup, page.NodeController)(c, view)
	site := a.site
	if site == nil {
		site = defaultSite
	}
	doc := site(c, view, body)

	// Render into a buffer so a data error never produces half a page.
	var buf bytes.Buffer
	if err := doc.Render(&buf); err != nil {
		a.serverError(w, r, err)
		return
	}
	if c.err != nil {
		a.serverError(w, r, c.err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func (a *App) serverError(w http.ResponseWriter, r *http.Request, err error) {
	a.log.Error("onyx: request failed", "path", r.URL.Path, "err", err)
	http.Error(w, "Internal server error", http.StatusInternalServerError)
}
