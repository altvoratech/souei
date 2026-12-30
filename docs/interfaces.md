# React and Next.js interfaces

[← Souei](../README.md)

The `ui` queries read the last saved map. To update it, run `souei scan` or use `--refresh`. `souei ui scan` is the same command: one scan maps the dependencies and the interface. Tree-sitter identifies JSX/TSX, instances, props, conditions and App Router routes. Regions and composition are inferences, not measurements. Each CSS rule keeps its position and the conditions around it, such as `@media` and `@supports`. The original classes stay in the props; the extractor covers a subset of Tailwind and CSS, without simulating the cascade. Dynamic expressions, indirect components and data-dependent layouts may stay unresolved.

```sh
souei scan .
souei ui routes
souei ui search "save button"
souei ui read HomeContent
souei ui tree /
souei ui inspect / --region hero
souei ui styles / --region hero
souei ui assets /
souei ui context / --region hero --format markdown --budget 16000
souei ui contract / --region hero --out home.ui.json
souei ui check --contract home.ui.json --target .
souei ui diff --reference ../original --target . --route /
```

## Interfaces defined in JSON

`scan` also reads local json-render files with `root` and `elements`. A JSX `spec={view}` that refers to a JSON import links that instance to its own tree. Reading a spec by file works even without a route:

```sh
souei ui read app/example/spec.json
souei ui search "/showMessage"
souei ui validate
souei ui preview / --mode reconstructed --out home.html
```

- `ui read` shows element IDs, ordered children, source lines, initial values, expressions (`$expr.*`), visibility (`$visible`, `$shown`) and events (`$on`). The preview resolves scalar `$state`, `$bindState`, `$template`, `eq` and `$cond` from the initial state. It approximates common controls and stacks; it never runs `setState`, a custom renderer or project code.
- For Tiptap documents with `content.type: "doc"` and `blocks`, each `jsonRenderBlock` looks up `attrs.blockId` in the records. Document order controls placement, not record order. The preview shows the record title and body, not a custom block renderer. A single document imported by a loader whose result is passed to a Tiptap editor is an **inference**: a database may supply different data. Ambiguous loader imports stay unresolved.
- `ui validate` reports broken references, cycles and unsupported expressions. `ui diff` and saved contracts compare ordered IDs, layout properties, bindings, visibility, actions and block references inside regions. A plain label change appears in the map and history but does not break a layout contract. Use a browser to test the effect of a click.

## Generated files

- `scan` generates the page, the maps and the history. `export` rebuilds the page from the saved maps, without analyzing the project again.
- The interface map is in `souei/out/ui/`: `index.json` (routes, assets and, per file, the components with their lines and dependencies), `components/<file>.json` (the tree of each source file) and `styles.json`. To find something, read the index and open only the part you need, or use `ui search` and `ui read`. The index stores the hash of each part: if they do not come from the same scan, the query asks for a new scan. `scan --all .` adds indexes, a validation report and static previews, without a browser.
- Use `--input file.json` to query without analyzing the source again. For `ui diff` and `ui check`, the projects need a saved scan. For custom outputs, pass the path of `ui/index.json`.
- `--root DIR` locates code and assets. Maps in the old format (`ui/manifest.json`) need a new scan, which removes that file. The context budget is in characters (0 disables it). Review the data before sharing it.

```sh
souei ui indexes --routes --components
souei ui tokens
souei ui assets / --region hero
souei ui validate --strict
souei ui validate --format html
souei ui export --route / --region hero --portable --include-source --out hero.html
souei ui export --stdout > interface.html
souei ui preview / --mode wireframe
souei ui preview / --mode reconstructed --embed-assets
souei ui export --reference ../original --target . --route /
```

The **Interface** tab of `souei.html` opens each route with its components expanded in place, inside the layouts. The inspector leads from a component to its file and from a file to its components. `ui export` writes the interface, or part of it, to a page of its own.

- **Structure** shows the tree, and **Blocks** a sketch of the boxes. Search looks in names, text, classes and files.
- **Diagnostics** separates problems from the limits of static analysis.
- An `if (...) return` or a `switch` appears as a condition, and what comes after the return as "else".

The reconstructed preview is an approximation: it does not run React, assumes the true branch of unknown conditions (and the false one for an early return) and resolves part of the CSS. Rules in `@media` only apply when the condition is the minimum width of a default Tailwind breakpoint. `--portable` embeds supported local assets without downloading external fonts. To include captures, use `--include-snapshots --snapshots DIR --views 390x844`. Indexes go to `ui/indexes/` and previews to `ui/previews/`. Validation flags outdated default HTML files without rebuilding them.

`ui diff` checks the reference's inferred regions, including the local components it can resolve inside them. A shared component's layout is checked once. Without a region to check, the command returns an error rather than `PASS`. Text and image URLs may change. A `PASS` does not prove visual equivalence.

`ui check` checks only the requirements saved by `ui contract`. Older v1 contracts still work; regenerate them to include the contents of local components. Both comparisons identify a global token by file, conditions, selector and property, not by line number. `ui tokens` still shows where each rule is declared.

## Compare renderings

`ui capture` and `ui verify` need Chrome or Chromium. Capture runs the page but does not start the application. Verification serves the preview from a temporary local server with page scripts blocked. Use trusted applications that are already running, in the same state, with stable data and fonts.

```sh
souei ui capture --url http://localhost:3000 --route / --views 390x844,1366x768 --out reference
souei ui capture --url http://localhost:3001 --route / --views 390x844,1366x768 --out target
souei ui check --visual --reference reference --target target --views 390x844,1366x768
souei ui export --visual --reference reference --target target --views 390x844,1366x768
souei ui preview / --mode captured --snapshots reference --views 390x844 --out real.html
souei ui verify --reference reference --preview souei/out/ui/previews/home.html --views 390x844
```

Each resolution produces a PNG and a JSON file with the image, boxes and computed styles. The comparison is strict: a single different pixel fails it. Without `--views`, the profiles are 390x844, 768x1024, 1366x768, 1440x900 and 1920x1080. If there are differences, the CLI returns a non-zero code. To include the browser tests: `UI_BROWSER=1 go test ./...`.
