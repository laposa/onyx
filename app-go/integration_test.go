package onyx

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	g "maragu.dev/gomponents"

	"github.com/laposa/onyx/app-go/internal/testdb"
)

// newTestServer starts the app against a fixture schema with renderers that
// mirror the default templates closely enough to assert on.
func newTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	p := testdb.Setup(t)
	app, err := New(Config{
		DBHost: p.Host, DBPort: p.Port, DBName: p.Name, DBUser: p.User,
		DBPassword: p.Password, DBSSLMode: p.SSLMode, DBSchema: p.Schema,
		SessionSecret: strings.Repeat("s", 32),
		ProjectDir:    t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)

	app.Site(func(c *Ctx, page *NodeView, body g.Node) g.Node {
		return g.Group{g.Raw("<title>"), g.Textf("%s %s", page.BrowserTitle, c.Conf("global", "html_title_suffix")), g.Raw("</title>"), body}
	})
	app.Node("page", "default", func(c *Ctx, n *NodeView) g.Node {
		return g.Group{g.If(n.ShowTitle(), g.Textf("[h1 %s]", n.PageTitle)), n.Container(0)}
	})
	app.Node("layout", "2columns", func(c *Ctx, n *NodeView) g.Node {
		return g.Group{g.Text("[col1]"), n.Container(1), g.Text("[col2]"), n.Container(2)}
	})
	app.Node("content", "default", func(c *Ctx, n *NodeView) g.Node { return g.Raw(n.Content) })
	app.Node("content", "rte", func(c *Ctx, n *NodeView) g.Node {
		comp, err := n.Component()
		if err != nil {
			t.Errorf("node %d component: %v", n.ID, err)
		}
		return g.Group{g.Raw(n.Content), g.If(comp["text"] != nil, g.Textf("[component %v]", comp["text"]))}
	})

	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	return srv, p.User + "\x00" + p.Password
}

func newClient(t *testing.T) *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
}

func get(t *testing.T, c *http.Client, u string) (int, string, http.Header) {
	t.Helper()
	resp, err := c.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

func login(t *testing.T, c *http.Client, base, user, pass string) int {
	t.Helper()
	req, _ := http.NewRequest("POST", base+"/backoffice/login", strings.NewReader(url.Values{"username": {user}, "password": {pass}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", base)
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestFrontend(t *testing.T) {
	srv, _ := newTestServer(t)
	c := newClient(t)

	status, body, _ := get(t, c, srv.URL+"/")
	if status != 200 {
		t.Fatalf("/ status %d", status)
	}
	for _, want := range []string{"<title>Home - Test</title>", "[h1 Home]", "HERO-CONTENT", "[col1]<p>LEFT-COLUMN</p>", "[component hello]", "[col2]<p>RIGHT-COLUMN</p>"} {
		if !strings.Contains(body, want) {
			t.Errorf("/ missing %q in %s", want, body)
		}
	}
	if strings.Index(body, "HERO-CONTENT") > strings.Index(body, "LEFT-COLUMN") {
		t.Error("children not in priority order")
	}
	for _, unwanted := range []string{"UNPUBLISHED-CONTENT", "MEMBERS-CONTENT"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("/ should not contain %s", unwanted)
		}
	}

	status, body, _ = get(t, c, srv.URL+"/about/")
	if status != 200 || !strings.Contains(body, "<title>About | About</title>") || !strings.Contains(body, "ABOUT-CONTENT") {
		t.Errorf("/about: %d %s", status, body)
	}
	if strings.Contains(body, "Sub page") {
		t.Error("/about must not render its sub-pages")
	}

	cases := []struct {
		path, location string
		status         int
	}{
		{"/about/sub", "", 200},
		{"/page/6", "", 200},
		{"/home", "", 200},
		{"/6", "/about", 301},
		{"/5", "/", 301},
		{"/old-about", "/about", 301},
		{"/ABOUT", "/about", 301},
		{"/draft", "", 404},
		{"/binned", "", 404},
		{"/members", "", 403},
		{"/nope", "", 404},
		{"/page/1", "", 404}, // containers are not pages
	}
	for _, tc := range cases {
		status, body, h := get(t, c, srv.URL+tc.path)
		if status != tc.status || h.Get("Location") != tc.location {
			t.Errorf("%s: %d %q, want %d %q", tc.path, status, h.Get("Location"), tc.status, tc.location)
		}
		if tc.status == 404 && !strings.Contains(body, "<title>404 - Test</title>") {
			t.Errorf("%s: expected the 404 page, got %s", tc.path, body)
		}
	}

	req, _ := http.NewRequest("POST", srv.URL+"/about", nil)
	if resp, err := c.Do(req); err != nil || resp.StatusCode != 405 {
		t.Errorf("POST /about: %v %v", resp.StatusCode, err)
	}
}

func TestBackoffice(t *testing.T) {
	srv, superuser := newTestServer(t)
	c := newClient(t)

	if status, _, h := get(t, c, srv.URL+"/backoffice/content"); status != 303 || h.Get("Location") != "/backoffice/login" {
		t.Fatalf("anonymous content: %d %s", status, h.Get("Location"))
	}
	if status, _, _ := get(t, c, srv.URL+"/backoffice/login"); status != 200 {
		t.Fatalf("login form: %d", status)
	}
	if got := login(t, c, srv.URL, testdb.EditorEmail, "wrong"); got != 401 {
		t.Errorf("wrong password: %d", got)
	}
	if got := login(t, c, srv.URL, testdb.ShopperEmail, testdb.ShopperPass); got != 401 {
		t.Errorf("non-BO customer: %d", got)
	}
	if got := login(t, c, srv.URL, testdb.EditorEmail, testdb.EditorPassword); got != 303 {
		t.Fatalf("editor login: %d", got)
	}

	status, body, _ := get(t, c, srv.URL+"/backoffice/content")
	if status != 200 {
		t.Fatalf("content: %d", status)
	}
	for _, want := range []string{"Root", "Primary navigation", "Special", "Bin", `hx-get="/backoffice/content/children/1"`, "Ed Itor"} {
		if !strings.Contains(body, want) {
			t.Errorf("content missing %q", want)
		}
	}

	status, body, _ = get(t, c, srv.URL+"/backoffice/content/children/1")
	if status != 200 {
		t.Fatalf("children: %d", status)
	}
	for _, want := range []string{"Home", `href="/"`, "About", `href="/about"`, "Draft", "unpublished"} {
		if !strings.Contains(body, want) {
			t.Errorf("children missing %q", want)
		}
	}
	if strings.Index(body, "Home") > strings.Index(body, "About") {
		t.Error("children not ordered by priority")
	}

	// Back office users can preview unpublished pages.
	if status, _, _ := get(t, c, srv.URL+"/draft"); status != 200 {
		t.Errorf("BO preview of draft: %d", status)
	}

	// Cross-site POST is rejected.
	req, _ := http.NewRequest("POST", srv.URL+"/backoffice/logout", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	if resp, err := c.Do(req); err != nil || resp.StatusCode != 403 {
		t.Errorf("cross-site logout: %v %v", resp.StatusCode, err)
	}

	req, _ = http.NewRequest("POST", srv.URL+"/backoffice/logout", nil)
	req.Header.Set("Origin", srv.URL)
	if resp, err := c.Do(req); err != nil || resp.StatusCode != 303 {
		t.Fatalf("logout: %v %v", resp.StatusCode, err)
	}
	if status, _, _ := get(t, c, srv.URL+"/backoffice/content"); status != 303 {
		t.Errorf("after logout: %d", status)
	}

	// HTMX requests get HX-Redirect instead of a redirect.
	req, _ = http.NewRequest("GET", srv.URL+"/backoffice/content/children/1", nil)
	req.Header.Set("HX-Request", "true")
	resp, err := c.Do(req)
	if err != nil || resp.StatusCode != 401 || resp.Header.Get("HX-Redirect") != "/backoffice/login" {
		t.Errorf("htmx unauthenticated: %v %v", resp.StatusCode, err)
	}

	// Superuser: the database role's own credentials.
	user, pass, _ := strings.Cut(superuser, "\x00")
	if pass != "" {
		if got := login(t, newClient(t), srv.URL, user, pass); got != 303 {
			t.Errorf("superuser login: %d", got)
		}
	}
	if got := login(t, newClient(t), srv.URL, user, pass+"x"); got != 401 {
		t.Errorf("superuser wrong password: %d", got)
	}
}
