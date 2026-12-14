package views

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	onyx "github.com/laposa/onyx/app-go"
)

func layoutTitle(n *onyx.NodeView) g.Node {
	return g.If(n.ShowTitle(), H2(Class("layout-title"), Span(g.Text(n.Title))))
}

// LayoutDefault ports templates/node/layout/default.html.
func LayoutDefault(c *onyx.Ctx, n *onyx.NodeView) g.Node {
	return g.Group{
		layoutTitle(n),
		containers(n, 0, 4),
		g.Raw(n.Content),
	}
}

// columnLayout ports templates/node/layout/{1column,2columns,3columns}.html.
// Columns use containers 1..len(columnClasses).
func columnLayout(n *onyx.NodeView, layoutClass string, columnClasses ...string) g.Node {
	var body g.Node
	if len(columnClasses) == 0 {
		body = n.Container(1)
	} else {
		var cols g.Group
		for i, cls := range columnClasses {
			cols = append(cols, Div(Class(cls), n.Container(i+1)))
		}
		body = cols
	}
	return Section(nodeID(n), classes("layout", layoutClass, n.LayoutStyle, n.CSSClass),
		Div(Class("wrapper"),
			layoutTitle(n),
			Div(Class("layout-body"), body),
		),
	)
}

func LayoutOneColumn(c *onyx.Ctx, n *onyx.NodeView) g.Node {
	return columnLayout(n, "one-column-layout")
}

func LayoutTwoColumns(c *onyx.Ctx, n *onyx.NodeView) g.Node {
	return columnLayout(n, "two-column-layout",
		"layout-column-one of-two", "layout-column-two of-two")
}

func LayoutThreeColumns(c *onyx.Ctx, n *onyx.NodeView) g.Node {
	return columnLayout(n, "three-column-layout",
		"layout-column-one of-three", "layout-column-two of-three", "layout-column-three of-three")
}
