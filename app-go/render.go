package onyx

import (
	"context"
	"fmt"
	"net/http"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	"github.com/laposa/onyx/app-go/internal/model"
	"github.com/laposa/onyx/app-go/internal/settings"
)

// Node is a row of common_node. See the field docs in the model package.
type Node = model.Node

// NodeRenderer renders one node (page, layout, content, …).
type NodeRenderer func(c *Ctx, n *NodeView) g.Node

// SiteRenderer renders the HTML document around a rendered page.
type SiteRenderer func(c *Ctx, page *NodeView, body g.Node) g.Node

// maxDepth stops runaway recursion in malformed node trees.
const maxDepth = 20

// Ctx is the per-request rendering context.
type Ctx struct {
	// Request is the HTTP request being served.
	Request *http.Request
	// Page is the page node being rendered.
	Page *NodeView

	app  *App
	conf settings.Conf
	err  error
}

// Context returns the request context.
func (c *Ctx) Context() context.Context { return c.Request.Context() }

// Conf returns a common_configuration value for the current page: global
// values overlaid with the page's own and inherited (apply_to_children) ones.
func (c *Ctx) Conf(object, property string) string { return c.conf.Get(object, property) }

func (c *Ctx) fail(err error) {
	if c.err == nil {
		c.err = err
	}
}

// NodeView is a node prepared for rendering.
type NodeView struct {
	*Node

	c        *Ctx
	depth    int
	children []*Node
	loaded   bool
}

// ShowTitle reports whether the node's title should be displayed
// (display_title = 1). For pages a NULL value falls back to the
// global.display_title configuration, as in the PHP version.
func (n *NodeView) ShowTitle() bool {
	if n.DisplayTitle != nil {
		return *n.DisplayTitle
	}
	return n.NodeGroup == "page" && n.c.Conf("global", "display_title") == "1"
}

// Children returns the node's visible layout, content and variable children
// in priority order. Sub-pages are not included.
func (n *NodeView) Children() []*Node {
	if !n.loaded {
		n.loaded = true
		kids, err := n.c.app.db.ContentChildren(n.c.Context(), n.ID, true)
		if err != nil {
			n.c.fail(fmt.Errorf("loading children of node %d: %w", n.ID, err))
			return nil
		}
		n.children = kids
	}
	return n.children
}

// Container renders the visible children placed in container i
// (common_node.parent_container), in priority order. It never returns nil.
func (n *NodeView) Container(i int) g.Node {
	if n.depth >= maxDepth {
		n.c.fail(fmt.Errorf("node %d: maximum nesting depth %d reached", n.ID, maxDepth))
		return g.Group{}
	}
	var out g.Group
	for _, child := range n.Children() {
		if child.ParentContainer == i {
			out = append(out, n.c.app.renderNode(n.c, child, n.depth+1))
		}
	}
	return out
}

func rendererKey(group, controller string) string { return group + "/" + controller }

// Node registers a renderer for a node_group/node_controller pair. Register
// all renderers before calling Run or Handler.
func (a *App) Node(group, controller string, r NodeRenderer) {
	a.renderers[rendererKey(group, controller)] = r
}

// Site registers the renderer for the HTML document wrapper.
func (a *App) Site(r SiteRenderer) { a.site = r }

// lookup finds the renderer for group/controller, falling back to
// group/default and then to the built-in placeholder.
func (a *App) lookup(group, controller string) NodeRenderer {
	if r, ok := a.renderers[rendererKey(group, controller)]; ok {
		return r
	}
	if r, ok := a.renderers[rendererKey(group, "default")]; ok {
		return r
	}
	return missingRenderer
}

func (a *App) renderNode(c *Ctx, node *Node, depth int) g.Node {
	v := &NodeView{Node: node, c: c, depth: depth}
	return a.lookup(node.NodeGroup, node.NodeController)(c, v)
}

// missingRenderer makes nodes without a renderer visible without breaking
// the page.
func missingRenderer(c *Ctx, n *NodeView) g.Node {
	return Div(Class("onyx-missing-renderer"), Data("node-id", fmt.Sprint(n.ID)),
		g.Textf("Missing renderer for %s/%s (node %d: %s)", n.NodeGroup, n.NodeController, n.ID, n.Title),
	)
}

// defaultSite is used when the project registers no site renderer.
func defaultSite(c *Ctx, page *NodeView, body g.Node) g.Node {
	return Doctype(HTML(
		Head(Meta(Charset("utf-8")), TitleEl(g.Text(page.BrowserTitle))),
		Body(body),
	))
}
