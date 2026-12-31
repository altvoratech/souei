# Interfaces: React, Next.js, Vue and Nuxt

[← Souei](../README.md)

The `ui` queries read the last saved map. To update it, run `souei scan` or use `--refresh`. `souei ui scan` is the same command: one scan maps the dependencies and the interface. It identifies the components of JSX, TSX and `.vue` files, their instances, props and conditions, and the routes of the Next.js App Router and of Nuxt. Regions and composition are inferences, not measurements. Each CSS rule keeps its position and the conditions around it, such as `@media` and `@supports`. The original classes stay in the props; the extractor covers a subset of Tailwind and CSS, without simulating the cascade. Dynamic expressions, indirect components and data-dependent layouts may stay unresolved.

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
- Templates in Pug, which give the warning `unsupported template`, and components written as render functions.
- `<style>` in SCSS, Sass or Less.
- Components registered with `app.component()`. They appear as external, as do the ones of packages, such as `<UButton>`.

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

The reconstructed preview is an approximation: it does not run React or Vue, assumes the true branch of unknown conditions (and the false one for an early return) and resolves part of the CSS. Rules in `@media` only apply when the condition is the minimum width of a default Tailwind breakpoint. `--portable` embeds supported local assets without downloading external fonts. To include captures, use `--include-snapshots --snapshots DIR --views 390x844`. Indexes go to `ui/indexes/` and previews to `ui/previews/`. Validation flags outdated default HTML files without rebuilding them.

The v1 contract checks the requirements of the reference, including classes, layers and global tokens. Text and image URLs may change. The static comparison is sensitive to changes in structure and classes even when the visual result is equivalent. A PASS does not prove visual equivalence.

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
