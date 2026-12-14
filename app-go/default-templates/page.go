package views

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	onyx "github.com/laposa/onyx/app-go"
)

// PageDefault ports templates/node/page/default.html.
func PageDefault(c *onyx.Ctx, n *onyx.NodeView) g.Node {
	return Div(classes("page default", n.CSSClass),
		g.If(n.ShowTitle(),
			Header(Class("page"),
				Div(Class("wrapper"),
					H1(Class("page-title"), g.Text(n.PageTitle)),
				),
			),
		),
		n.Container(0),
	)
}
