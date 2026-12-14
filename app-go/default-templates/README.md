# Default templates

Starter Gomponents renderers ported from the legacy Onyx core templates
(`onyx_legacy/templates/node/*`). They keep the legacy markup and CSS classes, so existing
project stylesheets keep working.

These templates are **not imported by onyx-go**. Copy the folder into a project (e.g. as
`views/`), adjust the package import paths if needed, and then treat it as project code.

| Renderer | Legacy template |
|---|---|
| `Site` | `node/site/default.html` (without menu/analytics components) |
| `PageDefault` | `node/page/default.html` |
| `LayoutDefault`, `LayoutOneColumn`, `LayoutTwoColumns`, `LayoutThreeColumns` | `node/layout/{default,1column,2columns,3columns}.html` |
| `ContentDefault`, `ContentRTE`, `ContentHTML` | `node/content/{default,rte,html}.html` |

Call `views.Register(app)` first, then register the project's own renderers, which override
the defaults for the same `node_group`/`node_controller`. Any controller without a renderer
falls back to `group/default`, and then to a visible onyx-go placeholder.
