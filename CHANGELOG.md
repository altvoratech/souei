# Souei changelog

Changes that affect people who use Souei. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Changed

- The skill for coding agents explains how to see what changed without a commit, how to rebuild the history in a new clone and how to read one component with `ui context`. It also lists limits that led to wrong answers: routes declared in code, Go files of the same package, changes outside the markup of a component, and line endings on Windows. Run `npx skills update` if you copied the skill from GitHub.

## [0.3.0] - 2026-12-31

### Added

- **Vue and Nuxt.** `scan` reads `.vue` files: imports in `<script>`, the aliases of Nuxt, and the components that Nuxt imports by itself. `trace` marks those as `auto-imported component`, because the link comes from the file name.
- **Vue in the Interface tab.** Components, `v-if` and `v-else`, `v-for`, slots with names, `class`, `style` and the CSS of `<style>` are read from templates, and work in `ui search`, `ui read`, contracts and previews.
- **Routes of Nuxt.** Each page in `pages/` appears inside `app.vue`, its layout and the pages around it. `definePageMeta({ layout })` is followed when it is written as text.
- `scan` maps [HTML pages and fragments](docs/interfaces.md#html-files). It infers components, records styles and script resources, and extracts literal data without running JavaScript. Search and inspect that data in the **Interface** tab or with `ui search` and `ui read`.
- `ui read <component|file> --format markdown --out page.md` saves text in reading order, including data extracted from HTML scripts. Content passed to a component goes to its `{children}` or `<slot>`.
- `deps`, `impact` and `trace` follow local scripts, stylesheets and inline module imports in HTML. A Vite entry referenced by `index.html` is no longer reported as an orphan.
- `scan` maps [json-render specs and Tiptap documents](docs/interfaces.md#interfaces-defined-in-json) with linked block records. `ui read` shows source lines, bindings and actions. `ui validate` reports missing elements, state paths and block records. Regenerate UI contracts to compare their structure, layout and declarative actions.
- **Theme button.** The pages follow the theme of the system, as before, or keep the light or dark one that you pick.

### Changed

- The history keeps the maps of the last 10 scans, instead of 50. The first scan that records a change after the update deletes the older maps; the log still lists every scan. The button **First scan × Current** is now **Oldest scan × Current**, which is what it compared.
- `.vue` files are now components instead of assets, so they can appear in `orphans`. `.nuxt/` and `.output/` are skipped.
- Images embedded as `data:` are no longer listed as external assets.
- The first scan after the update lists Vue, HTML and JSON interfaces as added in **History / Diff**, even if the files did not change, because earlier versions did not read them. The next scans show only what changed.
- `scan --commits` maps previously imported commits again, so Vue, HTML and JSON interfaces are compared on equal terms.

### Fixed

- Aliases of `jsconfig.json`, and of files that `tsconfig.json` lists in `references`, such as the `tsconfig.app.json` of Vite templates, are now resolved.
- Each scan now opens `package.json`, `tsconfig.json` and `go.mod` once. It used to read them twice.
- In the dark theme, scroll bars and form fields are dark too, and the faint text of both themes is easier to read.
- On Windows, the command in the README to build from source creates `souei.exe`. Without the extension, the system opened it as a text file.
- A React component imported through a `#` path, such as `#ui/card`, is now linked in the interface.
- `ui diff` now catches layout changes inside local components used in a region. Regenerate saved contracts with `ui contract` to check those components too.
- Moving a CSS token to another line no longer makes `ui diff` or `ui check` report it as missing, including with older contracts.

## [0.2.0] - 2026-12-26

### Breaking Changes

- One `scan` now maps the dependencies **and** the interface, and `ui scan` is the same command. Both are in `souei.html`, and `project-map-ui.html` no longer exists. `souei ui export` still writes the interface to a page of its own.
- The reports are now in `souei/out/`, instead of `project-map/out/`, and are called `souei.html` and `souei.json`. The first command you run moves the former folder, and the history continues. If a script, `.prettierignore` or linter mentions `project-map/`, update it. With `--out`, the names of the reports change in the same way.
- The history moved from `history.json` to `souei.db`, a SQLite file. The first command you run converts it. Files and components that did not change are stored once, and only the last 50 scans keep their full map.
- Building from source requires Go 1.26.
- npm no longer has binaries for macOS. Version 0.1.1 is the last one with them: keep it, or build from source.

### Added

- **`souei update`** updates the package, with the npm, pnpm, Yarn or Bun of the project, and what older versions saved. It lists the lines of your files that use former names, without changing them. It is the only command that uses the network, and `--no-install` skips that part. From 0.1.1, run `npx @altvoratech/souei@latest update`. See [what it updates](docs/usage.md#update).
- **Interface in the main page.** Routes, components, blocks, styles, assets and diagnostics are in the **Interface** tab, with the same search and inspector. A component leads to its file, and a file to its components and routes.
- **History of the interface.** The History / Diff tab and `souei diff` show the routes, components and CSS tokens that were added, removed or changed.
- `souei diff A B` compares any two records of `souei history` that still have their maps.
- **Skill for coding agents.** The npm package includes a guide that teaches agents when to use each query and how to read the answers. See [how to install it](docs/usage.md#teach-coding-agents-to-use-it).
- `scan --all` adds validation, indexes and static previews, as `ui scan --all` did.

### Changed

- Scans are much faster. Files are read in parallel, and the next scan or `--refresh` only parses what changed, with the help of `cache.db`. In a project with 12,000 files, mapping dependencies and interface went from 43 s to 5 s, and to 1 s when repeated.
- `--refresh` in a query updates the maps without adding a record to the history, so frequent queries do not push your scans out of it. `scan`, `diff --refresh` and `history --refresh` record as before.
- The [usage guide](docs/usage.md) starts with how to run Souei in a project or globally, every command and option, and what each generated file is for. The help says that `history` lists your scans.
- The page is smaller in projects with a long history, because the current version is no longer repeated in it.

### Fixed

- `ui scan` also creates the `.gitignore` that keeps the reports out of Git.
- `history` and `diff` say to run `souei scan` when there is no saved map.
- `impact --all` and `deps --all` of a package say `indirect`, not `indireta`.
- When two aliases of `tsconfig.json` fit an import equally well, every scan chooses the same one.

## [0.1.1] - 2026-12-25

### Changed

- Souei is now in English: the help, the messages, the HTML pages, the documentation and the npm packages. The README is also available [in Portuguese](README.pt-BR.md).
- The text output of the queries changed with the language. If a script reads it, check the new words, such as `Used by:` in `ui read` and `else` in the structure. Commands, options and JSON field names stay the same.
- In the JSON, the values of `signals` are in English, such as `partial parse` and `entry point`. Saved maps and histories are converted when read, without showing up as a change in the project. Run `souei ui scan .` again to update the interface map.
- Dates and numbers in the pages follow the language of the browser.

## [0.1.0] - 2026-12-24

First numbered version. Project Map is now called **Souei**.

### Breaking Changes

- The `project-map` command is now `souei`. The `project-map/out/` folder and the report names stay the same.
- `scan` and `ui scan` always analyze the whole project and save at the root of the Git repository, even when run from a subfolder. Before, they created a `project-map/out/` there. With `--out`, the analysis is still limited to the given directory.
- The interface map has a new format. Run `souei ui scan .` to generate it. It replaces `ui/manifest.json` with `ui/index.json`, one JSON per file in `ui/components/` and `ui/styles.json`.
- `ui components` and `indexes --components` list only lines and dependencies. The full tree is in `ui read` and `ui inspect`.

### Added

- **Map of React and Next.js interfaces.** `souei ui scan .` generates a page with routes, components, blocks, styles, assets and diagnostics. The page expands components in place, fits each route into its layouts and has search, filters and an inspector.
- `ui search` and `ui read` find and open components in the terminal, with a byte limit on the output.
- `ui contract` and `ui check` verify that an interface keeps the agreed structure. With `--visual`, `ui check` compares the rendering of both versions in Chromium.
- `export` rebuilds the HTML from the saved map, without a new analysis.
- `if (...) return` and `switch` appear as conditions in the structure; what comes after the return is marked as the alternative.
- npm package `@altvoratech/souei`, with binaries for Linux, macOS and Windows.
- `souei --version` and the MIT license.

### Changed

- The HTML pages are smaller: the map page goes from 121 KB to 64 KB, not counting the project data.
- Queries, `--target` and `--reference` find the map at the project root from any subfolder.
- CSS is read by a dedicated parser, which preserves the order of the rules and the `@media`, `@supports` and `@layer` blocks, with nesting and Tailwind directives.

### Fixed

- The interface preview applied conditional CSS rules as if they were always active.
- `ui` with a nonexistent command said the target was not found. It now says the command does not exist.

---

The entries below date from when the project was called Project Map. There were no numbered versions, and commands appear with the name they had at the time.

## 2026-12-17

### Changed

- `project-map.json` holds only the current map, without repeating the history or writing empty lists. `inspect` still shows the full JSON.
- `history.json` stores the latest version in full and the earlier ones as differences. Old histories are converted on the next `scan`.
- Scans and imported commits also ignore `.venv/`, `__pycache__/`, `.turbo/`, `.next/`, `.astro/` and `.wrangler/`.
- Any folder given in `--out` inside the project receives a `.gitignore`.

### Fixed

- Scan numbers no longer repeat after old maps expire.

## 2026-12-16

First standalone version. The project was born in Editorial Manager and gained its Go engine during the analysis of Ciel Agent.

### Added

- `scan` generates JSON and offline HTML from the Git inventory, or from the directory when there is no repository.
- Reading of imports in TypeScript, JavaScript, Python, Go, Astro and MDX, with workspaces, `tsconfig.json` aliases, `exports`, conditional `imports` and literal dynamic imports.
- File reads and build entries in JS/TS appear in the map as links.
- `inspect`, `deps`, `impact` and `orphans` query the last map. `--all` follows indirect links.
- `trace` and the **Trace** tab show a shortest path between two files.
- Page with packages, tree, mind map of directories and connections, search, filters and an inspector.
- `scan --commits N` reads 1 to 10 commits without a checkout. `diff --git` compares the latest two.
- `history` and the **History / Diff** tab record each analyzed state, with notes, and point out when the project returns to an earlier state.
- The diff separates line-ending changes (LF/CRLF) from content changes.
- Help in Portuguese for each command and progress in the terminal. `NO_COLOR=1` turns colors off.

[Unreleased]: https://github.com/altvoratech/souei/compare/v0.3.0...main
[0.3.0]: https://github.com/altvoratech/souei/tree/v0.3.0
[0.2.0]: https://github.com/altvoratech/souei/tree/v0.2.0
[0.1.1]: https://github.com/altvoratech/souei/tree/v0.1.1
[0.1.0]: https://github.com/altvoratech/souei/tree/v0.1.0
