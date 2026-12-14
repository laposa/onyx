package bo

import (
	"strconv"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	"github.com/laposa/onyx/app-go/internal/auth"
	"github.com/laposa/onyx/app-go/internal/model"
)

const (
	htmxJS   = Prefix + "/assets/htmx-2.0.11.min.js"
	alpineJS = Prefix + "/assets/alpine-3.17.6.min.js"
	boCSS    = Prefix + "/assets/bo-1.css"
)

func layout(title string, user *auth.User, body ...g.Node) g.Node {
	return Doctype(
		HTML(Lang("en"),
			Head(
				Meta(Charset("utf-8")),
				Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
				Meta(Name("robots"), Content("noindex, nofollow")),
				TitleEl(g.Text(title+" · Onyx")),
				Link(Rel("stylesheet"), Href(boCSS)),
				Script(Src(htmxJS)),
				Script(Defer(), Src(alpineJS)),
			),
			Body(
				Header(Class("bo-header"),
					A(Class("bo-brand"), Href(Prefix+"/content"), g.Text("Onyx")),
					g.If(user != nil, g.Group{
						Nav(Class("bo-nav"),
							A(Href(Prefix+"/content"), Class("active"), g.Text("Content")),
						),
						Div(Class("bo-user"),
							Span(g.Text(displayName(user))),
							Form(Method("post"), Action(Prefix+"/logout"),
								Button(Type("submit"), Class("link"), g.Text("Log out")),
							),
						),
					}),
				),
				Main(Class("bo-main"), g.Group(body)),
			),
		),
	)
}

func displayName(u *auth.User) string {
	if u == nil {
		return ""
	}
	switch {
	case u.Name != "":
		return u.Name
	case u.Email != "" && !u.Superuser:
		return u.Email
	default:
		return u.Username
	}
}

func loginPage(username, errMsg string) g.Node {
	return layout("Log in", nil,
		Div(Class("login"),
			H1(g.Text("Log in to back office")),
			g.If(errMsg != "", P(Class("error"), Role("alert"), g.Text(errMsg))),
			Form(Method("post"), Action(Prefix+"/login"),
				Label(For("username"), g.Text("Email or username")),
				Input(Type("text"), ID("username"), Name("username"), Value(username),
					AutoComplete("username"), Required(), AutoFocus()),
				Label(For("password"), g.Text("Password")),
				Input(Type("password"), ID("password"), Name("password"),
					AutoComplete("current-password"), Required()),
				Button(Type("submit"), g.Text("Log in")),
			),
		),
	)
}

func contentPage(user *auth.User, treeNode g.Node) g.Node {
	return layout("Content", user,
		Section(Class("explorer"),
			H1(g.Text("Content")),
			treeNode,
		),
	)
}

// tree renders the roots expanded, with their children preloaded.
func tree(roots []model.TreeItem, children map[int][]model.TreeItem, links map[int]string) g.Node {
	return Ul(Class("tree"), Role("tree"), treeItems(roots, children, links))
}

// treeItems renders list items. Items whose children are in preloaded are
// rendered expanded; others load their children on first expand.
func treeItems(items []model.TreeItem, preloaded map[int][]model.TreeItem, links map[int]string) g.Node {
	return g.Map(items, func(it model.TreeItem) g.Node {
		kids, loaded := preloaded[it.ID]
		return treeItem(it, kids, loaded, links)
	})
}

func treeItem(it model.TreeItem, kids []model.TreeItem, loaded bool, links map[int]string) g.Node {
	id := strconv.Itoa(it.ID)
	hasChildren := it.ChildCount > 0

	var toggle g.Node
	if hasChildren {
		attrs := g.Group{
			Type("button"), Class("toggle"),
			g.Attr("@click", "open = !open"),
			g.Attr(":aria-expanded", "open"),
			g.Attr("aria-label", "Toggle children of "+it.Title),
		}
		if !loaded {
			attrs = append(attrs,
				g.Attr("hx-get", Prefix+"/content/children/"+id),
				g.Attr("hx-trigger", "click once"),
				g.Attr("hx-target", "next ul"),
				g.Attr("hx-swap", "innerHTML"),
			)
		}
		toggle = Button(attrs)
	} else {
		toggle = Span(Class("toggle-spacer"))
	}

	open := "false"
	if loaded && hasChildren {
		open = "true"
	}

	return Li(Role("treeitem"), Data("node-id", id), g.Attr("x-data", "{ open: "+open+" }"),
		Div(rowClass(!it.Publish),
			toggle,
			Span(Class("badge group-"+it.NodeGroup), g.Text(it.NodeGroup)),
			Span(Class("title"), g.Text(titleOr(it))),
			Span(Class("meta"), g.Textf("%s · #%d", it.NodeController, it.ID)),
			g.If(!it.Publish, Span(Class("status"), g.Text("unpublished"))),
			g.If(links[it.ID] != "",
				A(Class("view"), Href(links[it.ID]), Target("_blank"), Rel("noopener"), g.Text("view")),
			),
		),
		g.If(hasChildren,
			Ul(Class("tree"), Role("group"), g.Attr("x-show", "open"), g.If(!loaded, g.Attr("x-cloak")),
				g.If(loaded, treeItems(kids, nil, links)),
			),
		),
	)
}

// rowClass renders the class attribute of a tree row.
func rowClass(unpublished bool) g.Node {
	if unpublished {
		return Class("row unpublished")
	}
	return Class("row")
}

func titleOr(it model.TreeItem) string {
	if it.Title == "" {
		return "(untitled)"
	}
	return it.Title
}
