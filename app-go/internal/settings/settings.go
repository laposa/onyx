// Package settings resolves common_configuration rows the way the PHP
// common_configuration::getConfiguration() does.
package settings

import (
	"strconv"

	"github.com/laposa/onyx/app-go/internal/model"
)

// Conf is configuration as object → property → value.
type Conf map[string]map[string]string

// Get returns a value, or "" when it is not set.
func (c Conf) Get(object, property string) string {
	return c[object][property]
}

func (c Conf) set(object, property, value string) {
	if c[object] == nil {
		c[object] = map[string]string{}
	}
	c[object][property] = value
}

func (c Conf) has(object, property string) bool {
	_, ok := c[object][property]
	return ok
}

// Settings is a snapshot of all configuration rows.
type Settings struct {
	byNode map[int][]model.ConfigRow
}

// New indexes configuration rows by node.
func New(rows []model.ConfigRow) *Settings {
	s := &Settings{byNode: map[int][]model.ConfigRow{}}
	for _, r := range rows {
		s.byNode[r.NodeID] = append(s.byNode[r.NodeID], r)
	}
	return s
}

// coreDefaults mirrors getDefaultCoreValues() for the values onyx-go uses.
var coreDefaults = map[string]string{
	"title":                        "White Label",
	"html_title_suffix":            "White Label",
	"locale":                       "en_GB.UTF-8",
	"author_content":               "White Label, http://example.com/",
	"css":                          "",
	"extra_head":                   "",
	"extra_body_top":               "",
	"extra_body_bottom":            "",
	"display_content_side":         "0",
	"display_content_foot":         "0",
	"display_secondary_navigation": "0",
	"display_title":                "1",
}

// Global returns the site-wide configuration (node_id 0) with core defaults.
func (s *Settings) Global() Conf {
	c := Conf{}
	for _, r := range s.byNode[0] {
		c.set(r.Object, r.Property, r.Value)
	}
	for k, v := range coreDefaults {
		if !c.has("global", k) {
			c.set("global", k, v)
		}
	}
	return c
}

// ForNode returns global configuration overlaid with the configuration of a
// node and its ancestors. path is the node followed by its ancestors, nearest
// first (as returned by db.Path). The node's own rows always apply; ancestor
// rows apply only when apply_to_children is set, and nearer ancestors win.
func (s *Settings) ForNode(path []int) Conf {
	c := s.Global()
	if len(path) == 0 || path[0] == 0 {
		return c
	}
	local := Conf{}
	for _, r := range s.byNode[path[0]] {
		local.set(r.Object, r.Property, r.Value)
	}
	for _, id := range path[1:] {
		for _, r := range s.byNode[id] {
			if r.ApplyToChildren && !local.has(r.Object, r.Property) {
				local.set(r.Object, r.Property, r.Value)
			}
		}
	}
	for obj, props := range local {
		for k, v := range props {
			c.set(obj, k, v)
		}
	}
	return c
}

// IDMap holds the special node ids Onyx relies on (common_node id_map-*).
type IDMap struct {
	Root     int
	Homepage int
	NotFound int
	Bin      int
}

// IDs resolves id_map-* values with the PHP defaults. common_uri_mapping
// homepage_id/404_id/bin_id take precedence, as in common_uri_mapping.
func (s *Settings) IDs() IDMap {
	g := s.Global()
	pick := func(fallback int, keys ...[2]string) int {
		for _, k := range keys {
			if v, err := strconv.Atoi(g.Get(k[0], k[1])); err == nil {
				return v
			}
		}
		return fallback
	}
	return IDMap{
		Root:     pick(0, [2]string{"common_node", "id_map-root"}),
		Homepage: pick(5, [2]string{"common_uri_mapping", "homepage_id"}, [2]string{"common_node", "id_map-homepage"}),
		NotFound: pick(14, [2]string{"common_uri_mapping", "404_id"}, [2]string{"common_node", "id_map-404"}),
		Bin:      pick(94, [2]string{"common_uri_mapping", "bin_id"}, [2]string{"common_node", "id_map-bin"}),
	}
}
