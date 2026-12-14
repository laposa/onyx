package views

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	onyx "github.com/laposa/onyx/app-go"
)

func contentTitle(n *onyx.NodeView) g.Node {
	return g.If(n.ShowTitle(), H3(Class("content-title"), Span(g.Text(n.Title))))
}

// ContentDefault ports templates/node/content/default.html.
func ContentDefault(c *onyx.Ctx, n *onyx.NodeView) g.Node {
	return g.Group{
		contentTitle(n),
		containers(n, 0, 4),
		g.Raw(n.Content),
	}
}

// contentBlock ports templates/node/content/{rte,html}.html.
// Content is trusted HTML from the CMS and is output raw.
func contentBlock(n *onyx.NodeView, kind string) g.Node {
	return Div(nodeID(n), classes("content", kind, n.CSSClass),
		Div(Class("wrapper"),
			contentTitle(n),
			Div(Class("content-body"), g.Raw(n.Content)),
		),
	)
}

func ContentRTE(c *onyx.Ctx, n *onyx.NodeView) g.Node  { return contentBlock(n, "rte") }
func ContentHTML(c *onyx.Ctx, n *onyx.NodeView) g.Node { return contentBlock(n, "html") }
