// Package views holds an example of a project-specific renderer. Copy hero.go
// into your project's views folder, next to the starter templates.
package views

import (
	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	onyx "github.com/laposa/onyx/app-go"
)

// Hero shows how to port a PHP template. It replaces
// templates/node/content/hero.html:
//
//	<!-- BEGIN: content -->
//	<div class="hero {NODE.css_class}">
//	    <h2>{NODE.title|htmlspecialchars}</h2>
//	    {NODE.content}
//	</div>
//	<!-- END: content -->
func Hero(c *onyx.Ctx, n *onyx.NodeView) g.Node {
	return Div(Class("hero "+n.CSSClass),
		H2(g.Text(n.Title)),
		g.Raw(n.Content),
	)
}
