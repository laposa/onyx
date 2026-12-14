package views

import (
	"strconv"
	"strings"
	"time"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	onyx "github.com/laposa/onyx/app-go"
)

// Site is the HTML document wrapper (legacy templates/node/site/default.html)
// without components (menus, analytics, deeplink tags), which are out of
// scope for phase 1. Adjust stylesheet/script paths to the project.
func Site(c *onyx.Ctx, page *onyx.NodeView, body g.Node) g.Node {
	siteTitle := c.Conf("global", "title")
	bodyClass := strings.ReplaceAll(page.NodeController, "_", "-") + " " +
		page.CSSClass + " node-id-" + strconv.Itoa(page.ID)

	return Doctype(
		HTML(Lang("en"),
			Head(
				Meta(Charset("UTF-8")),
				Meta(Name("viewport"), Content("width=device-width")),
				TitleEl(g.Text(strings.TrimSpace(page.BrowserTitle+" "+c.Conf("global", "html_title_suffix")))),
				Meta(Name("description"), Content(page.Description)),
				Meta(Name("author"), Content(c.Conf("global", "author_content"))),
				Link(Rel("icon"), Type("image/png"), Href("/favicon-32x32.png")),
				Link(Rel("stylesheet"), Href("/css/screen.css"), g.Attr("media", "screen")),
				StyleEl(g.Raw(c.Conf("global", "css"))),
				g.Raw(c.Conf("global", "extra_head")),
			),
			Body(classes(bodyClass), Data("node-id", strconv.Itoa(page.ID)),
				g.Raw(c.Conf("global", "extra_body_top")),
				Header(Class("site"),
					Div(Class("wrapper"),
						Div(ID("logo"),
							A(Href("/"), Title(siteTitle), Span(g.Text(siteTitle))),
						),
					),
				),
				Main(Class("site"),
					Div(ID("content"), Class("wrapper"), body),
				),
				Footer(Class("site"),
					Div(Class("wrapper"),
						P(ID("copyright"), g.Textf("© %d %s", time.Now().Year(), siteTitle)),
					),
				),
				g.Raw(c.Conf("global", "extra_body_bottom")),
			),
		),
	)
}
