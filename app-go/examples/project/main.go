// Command project is a reference onyx-go project. A real project copies
// default-templates/ into its own views/ package instead of importing it.
package main

import (
	"log"

	onyx "github.com/laposa/onyx/app-go"
	views "github.com/laposa/onyx/app-go/default-templates"
)

func main() {
	app, err := onyx.New(onyx.ConfigFromEnv())
	if err != nil {
		log.Fatal(err)
	}

	app.Static("/css/", "public_html/css")
	app.Static("/js/", "public_html/js")
	app.Static("/images/", "public_html/images")
	// /var/files/ → var/files is served by default.

	views.Register(app)
	// Project-specific renderers go here and override the defaults, e.g.:
	// app.Node("content", "hero", views.Hero)

	log.Fatal(app.Run())
}
