package settings

import (
	"testing"

	"github.com/laposa/onyx/app-go/internal/model"
)

func rows() []model.ConfigRow {
	return []model.ConfigRow{
		{NodeID: 0, Object: "global", Property: "title", Value: "Example"},
		{NodeID: 0, Object: "global", Property: "html_title_suffix", Value: "- Example"},
		{NodeID: 5, Object: "global", Property: "html_title_suffix", Value: ""},
		{NodeID: 1, Object: "global", Property: "css", Value: "section", ApplyToChildren: true},
		{NodeID: 1, Object: "global", Property: "extra_head", Value: "not inherited"},
		{NodeID: 2, Object: "global", Property: "css", Value: "nearer", ApplyToChildren: true},
	}
}

func TestGlobalDefaults(t *testing.T) {
	g := New(rows()).Global()
	if g.Get("global", "title") != "Example" {
		t.Errorf("title = %q", g.Get("global", "title"))
	}
	if g.Get("global", "display_title") != "1" {
		t.Errorf("display_title default = %q, want 1", g.Get("global", "display_title"))
	}
	if g.Get("global", "locale") != "en_GB.UTF-8" {
		t.Errorf("locale default = %q", g.Get("global", "locale"))
	}
}

func TestForNode(t *testing.T) {
	s := New(rows())

	// Own rows apply even when empty, overriding global.
	home := s.ForNode([]int{5, 1, 0})
	if v, ok := home["global"]["html_title_suffix"]; !ok || v != "" {
		t.Errorf("homepage suffix = %q (set %v), want empty override", v, ok)
	}

	// Inherited rows need apply_to_children; nearer ancestors win.
	c := s.ForNode([]int{10, 2, 1, 0})
	if got := c.Get("global", "css"); got != "nearer" {
		t.Errorf("css = %q, want nearer", got)
	}
	if got := c.Get("global", "extra_head"); got != "" {
		t.Errorf("extra_head = %q, want default (not inherited)", got)
	}
	if got := c.Get("global", "html_title_suffix"); got != "- Example" {
		t.Errorf("suffix = %q, want global", got)
	}
}

func TestIDs(t *testing.T) {
	ids := New(nil).IDs()
	if ids != (IDMap{Root: 0, Homepage: 5, NotFound: 14, Bin: 94}) {
		t.Errorf("defaults = %+v", ids)
	}
	ids = New([]model.ConfigRow{
		{Object: "common_node", Property: "id_map-homepage", Value: "7"},
		{Object: "common_node", Property: "id_map-404", Value: "8"},
		{Object: "common_uri_mapping", Property: "404_id", Value: "9"},
		{Object: "common_node", Property: "id_map-bin", Value: "not a number"},
	}).IDs()
	if ids.Homepage != 7 || ids.NotFound != 9 || ids.Bin != 94 {
		t.Errorf("overrides = %+v", ids)
	}
}
