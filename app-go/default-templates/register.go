// Package views contains starter Gomponents renderers ported from the legacy
// Onyx core templates (templates/node/*). Copy this folder into a project
// (e.g. as views/) and adapt it; onyx-go itself does not import it.
package views

import onyx "github.com/laposa/onyx/app-go"

// Register registers all default renderers. Call it before registering
// project-specific renderers so the project ones override these.
func Register(app *onyx.App) {
	app.Site(Site)

	app.Node("page", "default", PageDefault)

	app.Node("layout", "default", LayoutDefault)
	app.Node("layout", "1column", LayoutOneColumn)
	app.Node("layout", "2columns", LayoutTwoColumns)
	app.Node("layout", "3columns", LayoutThreeColumns)

	app.Node("content", "default", ContentDefault)
	app.Node("content", "rte", ContentRTE)
	app.Node("content", "html", ContentHTML)
}
