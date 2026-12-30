# Architecture

[← Souei](../README.md)

Go reads the project and produces the data; TypeScript draws the pages. Each directory in `internal` is a Go package with one responsibility. Dependencies only go from top to bottom.

| Folder | Responsibility |
|---|---|
| `cmd/souei` | Entry point |
| `internal/cli` | Reads the commands and connects the packages |
| `internal/scan` | Inventory, import analysis and commit reading |
| `internal/project` | Map model, dependency queries and validation |
| `internal/history` | Versions, their storage and comparison |
| `internal/cache` | What the last scan read from each file |
| `internal/database` | Opening and compaction of SQLite files |
| `internal/web` | Built pages and the insertion of the data |
| `internal/ui/extract` | Reads JSX, HTML, json-render and Tiptap, resolves component references and builds routes |
| `internal/ui/graph` | Interface map model |
| `internal/ui/css`, `tailwind` | Reading of CSS and classes |
| `internal/ui/store` | Index and parts in JSON |
| `internal/ui/query`, `contract`, `preview`, `capture`, `page` | Queries, contracts, previews, Chromium and page data |
| `internal/files`, `set`, `diag`, `progress` | Support |
| `web` | Source of the pages, in TypeScript |
| `npm` | npm packages |
| `skills/souei` | Skill for coding agents, included in the npm package |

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
  F --> E
  G --> H[Offline HTML]
  C --> I[JSON]
  F --> J[ui/store] --> I
  E --> K[(souei.db)]
```

- One pass gives both maps. `scan`, `project` and `history` do not import the interface: `ui/extract` joins the analysis as a visitor (`scan.Visitor`), and the history receives a summary (`project.Interface`).
- The pass has two steps. Reading (`facts.go`) depends only on the path and content of one file, runs in parallel and goes to `cache.db`. Resolving connects the files and always runs again, because a new file can change what an import means. The key of the cache includes the binary, so changing a parser needs no version number.
- In `souei.db`, a version is a tree of objects identified by their content, as in Git. Files, components and folders that did not change are shared between versions.
- The pages in `internal/web` receive only JSON, in place of `{{MAP_DATA}}`. They fetch nothing from the network.
- `souei update` has two parts. The npm launcher (`npm/souei/bin/update.js`) updates the package with the package manager of the user, and is the only code that uses the network. Then the new binary converts the saved reports (`internal/cli/update.go`). The binary cannot do the first part, because Windows does not replace a running program.
- Tree-sitter is compiled in C into the binary. That is why the build requires `CGO_ENABLED=1`.

## Interface sources

`scan` passes the JSX and HTML syntax trees to the interface visitor while they are alive. For HTML, the dependency map follows local resources and imports of inline modules. The interface map keeps the original resource order, infers components from the markup and associates literal script data with components by DOM references. It never evaluates the scripts.

The JSON visitor checks for json-render specs or Tiptap documents with block records. Resolution links each JSX use to its own data, not to the shared renderer definition. The saved graph preserves expressions alongside initial values. The history hashes component data and resources, while UI contracts compare selected structural and declarative requirements.

## Pages

| Folder | Page |
|---|---|
| `web/src/map` | `souei.html`: tree, packages, `mindmap/`, `history/` and the interface |
| `web/src/interface` | The interface tab, and the page of `ui export` and of the comparison |
| `web/src/shared` | DOM functions used by both |

`web/build.mjs` bundles each page into a single HTML file in `internal/web`, which Go embeds in the binary. These files are committed so that `go build` and `go install` do not depend on Node. CI rejects an HTML file that differs from what the source generates.

`web/vite-test` is a separate React example, not part of the offline reports. With Go and CGO available, run `npm ci`, `npm run scan` and `npm run dev` in that directory. The scan uses the CLI from this checkout to map the bundled `web/html-test` example. React reads the map, not the original HTML. **Use trusted input only:** the example can replay scripts, event handlers and external resources in a browser. It does not generate React source or convert JavaScript into declarative actions.

The types in `web/src/*/types.ts` describe the JSON that Go delivers. The `TestWebSamples` test writes real samples to `web/test/samples`, and the TypeScript checker compares them with those types. Changing one side without the other breaks the test.

```sh
cd web
npm ci
npm run build   # generates internal/web/*.html
npm run check   # types, tests and up-to-date pages
```

## Reports folder

`internal/files/reports.go` holds the names of the folder (`souei/out/`) and of the reports. Versions up to 0.1.1 used `project-map`; the first command that runs moves what they saved. `history.json` is converted by `internal/history/store.go` and only then removed.

## Distribution

`npm/souei` contains only a JavaScript launcher. The binaries live in packages per system and architecture, declared in `optionalDependencies`, and npm installs only the one that fits the machine. `npm/pack.mjs` builds the packages and the license notices. CI builds and installs every target, on Linux and Windows, before publishing.
