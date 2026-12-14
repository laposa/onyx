// Command project is a reference onyx-go project, meant to be copied. See
// README_GO.md.
package main

import (
	"log"

	onyx "github.com/laposa/onyx/app-go"
	// In your project, import your own copy instead: "mysite/views"
	views "github.com/laposa/onyx/app-go/default-templates"
)

func main() {
	app, err := onyx.New(onyx.ConfigFromEnv())
	if err != nil {
		log.Fatal(err)
	}

	// Public folders, relative to ONYX_PROJECT_DIR. Add a line for every other
	// folder in public_html that the site uses, e.g. fonts.
	app.Static("/css/", "public_html/css")
	app.Static("/js/", "public_html/js")
	app.Static("/images/", "public_html/images")
	// /var/files/ → var/files is served by default.

	views.Register(app)
	// Project-specific renderers go here and override the defaults, e.g.:
	// app.Node("content", "hero", views.Hero)

	log.Fatal(app.Run())
}
