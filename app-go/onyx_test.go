package onyx

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	"github.com/laposa/onyx/app-go/internal/settings"
)

func renderString(t *testing.T, n g.Node) string {
	t.Helper()
	var b strings.Builder
	if err := n.Render(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestRendererLookup(t *testing.T) {
	a := &App{renderers: map[string]NodeRenderer{}}
	named := func(name string) NodeRenderer {
		return func(*Ctx, *NodeView) g.Node { return Span(g.Text(name)) }
	}
	a.Node("content", "rte", named("rte"))
	a.Node("content", "default", named("content-default"))

	c := &Ctx{app: a, conf: settings.Conf{}}
	cases := map[[2]string]string{
		{"content", "rte"}:     "rte",
		{"content", "hero"}:    "content-default",
		{"variable", "custom"}: "Missing renderer for variable/custom",
	}
	for k, want := range cases {
		n := &Node{ID: 1, NodeGroup: k[0], NodeController: k[1], Title: "T"}
		got := renderString(t, a.renderNode(c, n, 0))
		if !strings.Contains(got, want) {
			t.Errorf("%v rendered %q, want it to contain %q", k, got, want)
		}
	}
}

func TestShowTitle(t *testing.T) {
	yes, no := true, false
	c := &Ctx{conf: settings.Conf{"global": {"display_title": "1"}}}
	cases := []struct {
		group string
		v     *bool
		want  bool
	}{
		{"page", nil, true}, // falls back to global.display_title
		{"page", &no, false},
		{"content", nil, false},
		{"content", &yes, true},
	}
	for _, tc := range cases {
		n := &NodeView{Node: &Node{NodeGroup: tc.group, DisplayTitle: tc.v}, c: c}
		if got := n.ShowTitle(); got != tc.want {
			t.Errorf("%s %v: ShowTitle = %v", tc.group, tc.v, got)
		}
	}
}

func TestNormalizePath(t *testing.T) {
	for in, want := range map[string]string{"": "/", "/": "/", "//": "/", "/about/": "/about", "/a/b": "/a/b"} {
		if got := normalizePath(in); got != want {
			t.Errorf("normalizePath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConfigValidation(t *testing.T) {
	valid := Config{DBHost: "h", DBName: "n", DBUser: "u", SessionSecret: strings.Repeat("x", 32)}
	c, err := valid.withDefaults()
	if err != nil {
		t.Fatalf("valid config: %v", err)
	}
	if c.AuthType != "postgresql" || c.Listen != ":8080" || c.SessionCookie != "OnyxGoSID" {
		t.Errorf("defaults not applied: %+v", c)
	}
	bad := []func(*Config){
		func(c *Config) { c.DBHost = "" },
		func(c *Config) { c.SessionSecret = "short" },
		func(c *Config) { c.SessionCookie = "OnyxSID" },
		func(c *Config) { c.AuthType = "imap" },
		func(c *Config) { c.AuthType = "flat" },
	}
	for i, mutate := range bad {
		c := valid
		mutate(&c)
		if _, err := c.withDefaults(); err == nil {
			t.Errorf("case %d: expected an error", i)
		}
	}
}

func TestStaticFS(t *testing.T) {
	s := staticFS{fstest.MapFS{
		"css/main.css": {Data: []byte("x")},
		".env":         {Data: []byte("SECRET")},
		"css/.hidden":  {Data: []byte("x")},
		"css/sub/a.js": {Data: []byte("x")},
	}}
	if _, err := fs.ReadFile(s, "css/main.css"); err != nil {
		t.Errorf("regular file: %v", err)
	}
	for _, name := range []string{".env", "css/.hidden", "css", "."} {
		if f, err := s.Open(name); err == nil {
			f.Close()
			t.Errorf("%s should not be served", name)
		}
	}
}
