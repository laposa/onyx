package views

import (
	"strconv"
	"strings"

	g "maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"

	onyx "github.com/laposa/onyx/app-go"
)

// classes joins non-empty class names, collapsing whitespace.
func classes(names ...string) g.Node {
	return Class(strings.Join(strings.Fields(strings.Join(names, " ")), " "))
}

// nodeID renders id="node-id-{id}" as used by the legacy templates.
func nodeID(n *onyx.NodeView) g.Node {
	return ID("node-id-" + strconv.Itoa(n.ID))
}

// containers renders containers from..to (inclusive) one after another.
func containers(n *onyx.NodeView, from, to int) g.Node {
	var out g.Group
	for i := from; i <= to; i++ {
		out = append(out, n.Container(i))
	}
	return out
}
