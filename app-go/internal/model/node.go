// Package model holds the data types shared between the database layer and
// the public onyx package.
package model

import (
	"encoding/json"
	"time"

	"github.com/laposa/onyx/app-go/internal/phpserialize"
)

// Node is a row of common_node. Nullable text columns are read as "".
type Node struct {
	ID              int
	Title           string
	NodeGroup       string // page, layout, content, container, site, variable
	NodeController  string // e.g. default, rte, 2columns
	Parent          *int   // nil only for the root node
	ParentContainer int
	Priority        int

	Strapline    string
	Content      string // trusted CMS HTML
	Description  string
	Keywords     string
	PageTitle    string // falls back to Title
	BrowserTitle string // falls back to PageTitle
	Head         string
	URITitle     string
	CSSClass     string
	LayoutStyle  string

	Publish       bool
	DisplayInMenu bool
	DisplayTitle  *bool // nil when NULL in the database
	RequireLogin  bool
	LinkToNodeID  int

	Created  time.Time
	Modified time.Time

	RawComponent string // PHP-serialized
	RawOtherData string // PHP-serialized
	CustomFields json.RawMessage
}

// ApplyTitleFallbacks fills PageTitle and BrowserTitle as the PHP version does.
func (n *Node) ApplyTitleFallbacks() {
	if n.PageTitle == "" {
		n.PageTitle = n.Title
	}
	if n.BrowserTitle == "" {
		n.BrowserTitle = n.PageTitle
	}
}

// Component decodes the PHP-serialized component column.
func (n *Node) Component() (map[string]any, error) {
	return phpserialize.UnmarshalMap(n.RawComponent)
}

// OtherData decodes the PHP-serialized other_data column.
func (n *Node) OtherData() (map[string]any, error) {
	return phpserialize.UnmarshalMap(n.RawOtherData)
}

// TreeItem is a node as listed in the back office node explorer.
type TreeItem struct {
	ID             int
	Title          string
	NodeGroup      string
	NodeController string
	Publish        bool
	ChildCount     int
}

// ConfigRow is a row of common_configuration.
type ConfigRow struct {
	NodeID          int
	Object          string
	Property        string
	Value           string
	ApplyToChildren bool
}

// Customer is the subset of client_customer needed for back office login.
type Customer struct {
	ID        int
	Email     string
	Username  string
	FirstName string
	LastName  string
	Password  string // MD5 hex, as stored by the PHP version
	Status    int
}
