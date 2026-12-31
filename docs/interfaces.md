# Interfaces in React, Vue, HTML and JSON

[← Souei](../README.md)

One `souei scan .` maps both dependencies and interfaces. `souei ui scan .` uses the same scan. The `ui` queries read the saved interface map; run another scan or use `--refresh` after editing the source.

| Source | Start with | What you can inspect |
|---|---|---|
| React or Next.js | `souei ui read HomeContent` | JSX/TSX, component instances, props, conditions and App Router routes |
| [Vue or Nuxt](#vue-and-nuxt) | `souei ui read MediaCard` | `.vue` templates, slots, conditions, and the pages and layouts of Nuxt |
| [HTML](#html-files) | `souei ui read guide.html` | Inferred components, attributes, text and data from scripts |
| [json-render or Tiptap](#interfaces-defined-in-json) | `souei ui read app/example/spec.json` | Ordered elements, initial state, actions or linked document blocks |

A file path selects a source file; a route starts with `/`. Use the exact key from `ui search` to distinguish components with the same name. Regions and composition are inferences, not measurements. Souei keeps CSS rule positions, conditions such as `@media` and `@supports`, and original classes. It understands a subset of CSS and Tailwind, not the full cascade. Dynamic expressions, indirect components and data-dependent layouts may stay unresolved.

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

## Vue and Nuxt

A `.vue` file is one component, with the name of the file. `v-if`, `v-else-if` and `v-else` appear as conditions, `v-for` as a loop, and what is passed to a component goes to the `<slot>` it names. Attributes keep their names, except `class`, which is saved as `className`, as in React. Bindings keep the expression in braces: `:to="path"` is `to={path}`.

In Nuxt, each page in `pages/` is a route, inside `app.vue`, its layout and the pages around it. The layout comes from `definePageMeta({ layout })` when it is written as text. If it is decided at run time, the route is shown without it and the diagnostics say so.

These are not read:

- Routes of `vue-router`, and pages or layouts changed by `nuxt.config`.
- The same route in two applications of one repository. The first one keeps it, and the diagnostics name the page left out. Its components are still in the map.
- Templates in Pug, which give the warning `unsupported template`, and components written as render functions.
- `<style>` in SCSS, Sass or Less.
- Components registered with `app.component()`. They appear as external, as do the ones of packages, such as `<UButton>`.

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

- **Structure** shows the tree, and **Blocks** a sketch of the boxes. Search looks in names, text, classes, files and data from scripts.
- **Theme**, next to the title, follows the system or keeps the light or dark theme that you pick, for every map opened in that browser.
- **Diagnostics** separates problems from the limits of static analysis.
- An `if (...) return` or a `switch` appears as a condition, and what comes after the return as "else".

The reconstructed preview is an approximation: it does not run React or Vue, assumes the true branch of unknown conditions (and the false one for an early return) and resolves part of the CSS. Rules in `@media` only apply when the condition is the minimum width of a default Tailwind breakpoint. `--portable` embeds supported local assets without downloading external fonts. To include captures, use `--include-snapshots --snapshots DIR --views 390x844`. Indexes go to `ui/indexes/` and previews to `ui/previews/`. Validation flags outdated default HTML files without rebuilding them.

`ui diff` checks the reference's inferred regions, including the local components it can resolve inside them. A shared component's layout is checked once. Without a region to check, the command returns an error rather than `PASS`. Text and image URLs may change. A `PASS` does not prove visual equivalence.

`ui check` checks only the requirements saved by `ui contract`. Older v1 contracts still work; regenerate them to include the contents of local components. Both comparisons identify a global token by file, conditions, selector and property, not by line number. `ui tokens` still shows where each rule is declared.

## HTML files

`scan` also reads `.html` and `.htm` files, such as a page exported by a design tool or generated by a model. They use the same JSON, queries and page as React components:

```sh
souei scan .
souei ui routes
souei ui read guide.html
souei ui read 'guide.html#LabStructure'
souei ui read guide.html --format markdown --out guide.md
```

- **Components are inferred**, because HTML has none. `header`, `nav`, `main`, `aside`, `section`, `article`, `footer`, `form`, `dialog`, `details` and `table` become components, and so does any element with both an `id` and a heading inside. Other elements, such as a card without an `id`, stay in the component around them.
- The name comes from the `id` (`lab-structure` becomes `LabStructure`), from a class that the page styles or from the tag. A number tells repeated names apart.
- A whole page becomes a route such as `/guide.html`. The `Page` root keeps the title and the attributes of `<html>` in its props. A fragment has a `Template` root and can contain inferred components, but does not create a route.
- `class` appears as `className`, as in React. The rules in `<style>` are in `ui/styles.json`, with their lines.
- Text keeps the spaces next to inline elements, and `pre` keeps its lines.
- `Resources` on the root lists scripts and linked stylesheets in document order. `Head` marks entries found in `<head>`. Inline scripts include their source; external resources keep their addresses and are not downloaded. Event attributes such as `onclick` stay in props. Review these fields before sharing a map.

### Data from scripts

A generated page often keeps the text of its tabs, steps and tables in a script, and draws it later. Souei reads the objects and arrays declared at the top of a script, and `<script type="application/json">` with an `id`. It does not run anything. Each value goes to the `Data` field of the innermost component that contains the elements used by the same code, or to `Page` if there are none:

```json
{ "Tag": "LabStructure", "Kind": "component", "Data": { "structureData": { "feature": { "items": [] } } } }
```

Within extracted data, a value that only exists at run time can appear as `{"$expression": "its source"}`. Objects containing functions and text computed by event handlers are not turned into `Data`. The association between data and a component is inferred from references to element IDs.

For example, if a script creates a button for each item in an array, the array may be searchable even though the buttons are absent from the static tree. `scan` and the reconstructed preview do not run the script or translate it into React state.

Use `souei diff` to find changed files and components between scans. `ui diff` checks structural requirements, not the effects of JavaScript or every CSS declaration. A changed click handler or grid ratio can pass the contract. Compare [browser captures](#compare-renderings) for layout and exercise the controls in a trusted browser for behavior.

### Markdown

`ui read --format markdown` expands components in reading order and writes `Data` in fenced JSON blocks. It also works for JSX and Vue, but cannot supply text that depends on runtime props. Use the default `text` format for the tree, bindings and source positions. `--out` writes the full result in either format; `--max-bytes` limits terminal output only.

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
