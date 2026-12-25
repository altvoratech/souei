# Architecture

[← Souei](../README.md)

Go reads the project and produces the data; TypeScript draws the pages. Each directory in `internal` is a Go package with one responsibility. Dependencies only go from top to bottom.

| Folder | Responsibility |
|---|---|
| `cmd/souei` | Entry point |
| `internal/cli` | Reads the commands and connects the packages |
| `internal/scan` | Inventory, import analysis and commit reading |
| `internal/project` | Map model, dependency queries and validation |
| `internal/history` | Versions, deltas and comparison |
| `internal/web` | Built pages and the insertion of the data |
| `internal/ui/extract` | Reads JSX, routes and styles during the analysis |
| `internal/ui/graph` | Interface map model |
| `internal/ui/css`, `tailwind` | Reading of CSS and classes |
| `internal/ui/store` | Index and parts in JSON |
| `internal/ui/query`, `contract`, `preview`, `capture`, `page` | Queries, contracts, previews, Chromium and page data |
| `internal/files`, `set`, `diag`, `progress` | Support |
| `web` | Source of the pages, in TypeScript |
| `npm` | npm packages |

## Data flow

```mermaid
flowchart LR
  A[Files or commits] --> B[scan]
  B --> C[project]
  B --> D[ui/extract]
  C --> E[history]
  D --> F[ui/graph]
  C & E --> G[web]
  F --> G
  G --> H[Offline HTML]
  C --> I[JSON]
  F --> J[ui/store] --> I
```

- `scan`, `project` and `history` know nothing about the interface. `ui/extract` joins the analysis as a visitor (`scan.Visitor`), so each file is read only once.
- The pages in `internal/web` receive only JSON, in place of `{{MAP_DATA}}`. They fetch nothing from the network.
- Tree-sitter is compiled in C into the binary. That is why the build requires `CGO_ENABLED=1`.

## Pages

| Folder | Page |
|---|---|
| `web/src/map` | `project-map.html`: tree, packages, `mindmap/` and `history/` |
| `web/src/interface` | `project-map-ui.html`: structure, blocks, styles, assets and comparison |
| `web/src/shared` | DOM functions used by both |

`web/build.mjs` bundles each page into a single HTML file in `internal/web`, which Go embeds in the binary. These files are committed so that `go build` and `go install` do not depend on Node. CI rejects an HTML file that differs from what the source generates.

The types in `web/src/*/types.ts` describe the JSON that Go delivers. The `TestWebSamples` test writes real samples to `web/test/samples`, and the TypeScript checker compares them with those types. Changing one side without the other breaks the test.

```sh
cd web
npm ci
npm run build   # generates internal/web/*.html
npm run check   # types, tests and up-to-date pages
```

## Names that stay the same

The `project-map/out/` folder and the reports (`project-map.json`, `project-map.html`, `project-map-ui.html`) keep the project's former name. Changing them would break existing maps, histories and scripts.

## Distribution

`npm/souei` contains only a JavaScript launcher. The binaries live in packages per system and architecture, declared in `optionalDependencies`, and npm installs only the one that fits the machine. `npm/pack.mjs` builds the packages and the license notices. CI builds and installs all six targets before publishing.
