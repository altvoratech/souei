# Usage guide

[← Souei](../README.md) · [Interface guide](interfaces.md)

- [Install and run](#install-and-run)
- [Update](#update)
- [Commands](#commands) and [options](#options)
- [Keep the map current](#keep-the-map-current)
- [What a scan generates](#what-a-scan-generates)
- [History of scans](#history-of-scans) and [of commits](#compare-commits-from-before-the-first-scan)
- [Teach coding agents to use it](#teach-coding-agents-to-use-it)
- [Local packages](#what-counts-as-a-local-package) and [tracing](#trace-a-dependency)
- [Coverage and limits](#coverage-and-limits)

## Install and run

Choose one. The commands are the same; only the way to call them changes.

| | In one project | In the whole computer |
|---|---|---|
| Install | `npm install --save-dev @altvoratech/souei` | `npm install -g @altvoratech/souei` |
| Run | `npx --no-install souei scan .` | `souei scan .` |
| Version | Fixed by the lockfile, the same for the whole team | The one you installed |

**The rest of this guide writes only `souei`.** If you installed it in the project, put `npx --no-install` before it, or create scripts in `package.json`, where the short name works:

```json
{
  "scripts": {
    "map": "souei scan .",
    "map:impact": "souei impact --refresh --all"
  }
}
```

```sh
npm run map
npm run map:impact -- src/auth.ts
```

- **Do not run `npx souei` without `--no-install`.** If Souei is not in the project, npx looks for a package named `souei`, which is not this one. This one is `@altvoratech/souei`.
- With both installations, scripts and `npx` use the version of the project, and `souei` in the terminal uses the global one.
- `npm ci --omit=dev` leaves Souei out of production.
- Do not install with `--omit=optional`. The binary for your system comes as an optional dependency.

## Update

```sh
souei update                     # Installed globally
npx --no-install souei update    # Installed in the project
```

It updates the package and everything that an older version left behind:

| What | What `souei update` does |
|---|---|
| The package | Installs the latest version with the npm, pnpm, Yarn or Bun of the project. It changes `package.json` and the lockfile |
| Reports and history in `project-map/out/` | Moves them to `souei/out/`, with the new names. The history continues |
| The saved map | Maps the project again, without recording a scan |
| Your files that use the former names, such as `.prettierignore` or a script | **Lists each line and changes nothing.** You decide |
| The skill for agents | A link follows the package. A copy from another version is listed, with the command to update it |

**On 0.1.1 or older?** Those versions do not have this command. Run this once, at the root of the project:

```sh
npx @altvoratech/souei@latest update
```

For a global installation, run `npm install -g @altvoratech/souei@latest`, and then `souei update` in each project. `npm update` is not enough: it does not leave the 0.1 series.

- This is the only command that uses the network. `souei update --no-install` skips the package and updates only the reports, offline.
- If the package cannot be updated, the reports stay as they were.
- With two lockfiles from different package managers, Souei does not guess. It stops and says so.
- If you forget to run it, nothing is lost: the first command you run converts the reports and the history.

## Commands

Start with `souei scan .`. The other commands answer from what it saved.

| Command | What it answers |
|---|---|
| `souei scan .` | Maps the project: dependencies and interface, in one pass |
| `souei impact <file>` | Who is affected if I change this? |
| `souei deps <file>` | What does this depend on? |
| `souei trace <from> <to>` | How does one file reach the other? |
| `souei inspect <file>` | Exports, imports and consumers of a file, in JSON |
| `souei orphans` | Which files have no detected use? They are [candidates to review](#coverage-and-limits), not dead code |
| `souei history` | Which scans have I made? |
| `souei diff` | What changed since the last different scan? |
| `souei diff 3 8` | What changed between two records of `souei history`? |
| `souei update` | [Updates Souei](#update) and what older versions saved |
| `souei validate` | Is the saved map consistent, and the page up to date? |
| `souei export` | Rebuilds the page from the saved map |
| `souei ui read <component\|file>` | What structure and data did the scan find in JSX, HTML or a supported JSON file? |
| `souei ui read guide.html --format markdown --out guide.md` | Saves the article and extracted data in reading order, without executing scripts |
| `souei ui ...` | [Queries about routes, components, styles and assets](interfaces.md) |

`impact`, `deps` and `inspect` also accept the folder or the name of a [local package](#what-counts-as-a-local-package). `souei help <command>` shows the details of each one, with examples.

## Options

**Options come before the target**, and paths are relative to the root of the project:

```sh
souei impact --all src/auth.ts
```

| Option | Commands | Effect |
|---|---|---|
| `--all` | `impact`, `deps` | Also follows indirect links |
| `--refresh` | All queries | Updates the map before answering |
| `--root DIR` | All | Uses another project |
| `--out DIR` | All | Saves to, or reads from, another folder. In `export`, the HTML file |
| `--input FILE` | Queries, `validate`, `export` | Uses a given `souei.json` |
| `--stdout` | `export` | Prints the page instead of saving it |
| `--note "text"` | `scan` | Names the record, such as `--note "before the cleanup"` |
| `--commits N` | `scan` | Also maps the last 1 to 10 commits |
| `--no-history` | `scan` | Does not record the scan |
| `--all` | `scan` | Also writes validation, indexes and static previews of the interface |
| `--no-install` | `update` | Updates only the reports, without the network |
| `--git` | `diff` | Compares the last two imported commits |

## Keep the map current

Queries answer from the **last scan**. If you changed the code since then, use one of these:

- `souei scan .` maps the project again and **records the scan** in the history.
- `--refresh`, as in `souei impact --refresh src/auth.ts`, updates the map and answers, **without recording** anything. Use it as often as you like. Only `diff --refresh` and `history --refresh` record, because they compare the current state.

Scanning again is fast, because only the files that changed are parsed.

## What a scan generates

`scan` analyzes the whole project and saves to `souei/out/` at the root of the nearest Git repository, even when run from a subfolder. Queries find the map by the same rule. Without Git, the root is the given directory.

| File | Contents | Can I delete it? |
|---|---|---|
| `souei.html` | The page: dependencies, interface and history. It works offline | Yes. `souei export` rebuilds it |
| `souei.json`, `ui/` | The current map, for the queries, scripts and agents | Yes. The next scan rebuilds it |
| `souei.db` | The history of scans | **No**, or you lose the history |
| `cache.db` | What the last scan read, to make the next one faster | Yes |

A `.gitignore` inside the folder keeps all of this out of Git, unless you wrote your own there. Formatters and linters may need `souei/` in their own ignore files.

To analyze a project without writing to it, or to map a single subfolder, use `--out`. The scan then analyzes exactly the given directory, and the queries need the same `--out`:

```sh
souei scan --out /tmp/app-map ~/projects/app
souei inspect --out /tmp/app-map src/main.ts
```

Use one output folder per project, and `--no-history` for a one-off scan, which does not use the cache either.

**Coming from 0.1.1 or older?** Any command moves `project-map/out/` to `souei/out/`, renames the reports and converts `history.json` into `souei.db`. If `souei/out/` already exists, the former folder is left as it is. See [Update](#update) for the rest.

During the scan, an animation shows the progress when the terminal is interactive. `NO_COLOR=1` turns the colors off.

## What counts as a local package?

Today, the **Packages** tab and the CLI counter show JS/TS packages with a `name` in `package.json`. If the root declares `workspaces`, the patterns defined there select the folders. A folder alone does not make a package.

**In a Go-only project, `packages: 0` is expected in this version.** The scanner reads `go.mod` to resolve local imports between files, but does not list Go packages in that tab yet. See the [roadmap](roadmap.md).

`inspect`, `deps` and `impact` accept the name of a local package, its folder or the path of a file relative to the mapped root. `--all` follows transitive links. Package results distinguish declared dependencies (`runtime`, `dev`, `peer`, `optional`), observed imports (`import`, `script`, `test`) and build paths. Textual references from scripts, infrastructure and workflows appear separately.

## Trace a dependency

`trace` shows a shortest path between **two files**, from the consumer to what it uses:

```sh
souei trace src/app.ts src/db.ts
```

In the **Trace** tab, type part of each path, select a suggestion and click **Trace path**. Each step opens the inspector. You can also pick the endpoints from the inspector or start from the list of reads and build links.

The result is static: it includes types and build alternatives, without claiming that the application follows that path at run time. `inspect` details the special relations in `buildEdges`: `read` (file read), `entry` (build entry) and `generated` (inferred generator, with the artifact name in `output`). These dependencies take part in `deps`, `impact`, `orphans` and the mind map.

## Teach coding agents to use it

Souei comes with an [agent skill](https://agentskills.io/): a short guide that teaches Claude Code, Codex, Gemini CLI and others when to use each query and how to read the answers. The agent loads it on its own when a task calls for it.

| Your case | Command |
|---|---|
| Souei is installed in the project | `npx library-skills --skill souei --yes` |
| The same, and the team uses Claude Code | `npx library-skills --skill souei --claude --yes` |
| Souei is installed globally, or you only want the skill | `npx skills add altvoratech/souei` |
| pnpm 12.11 or newer | It offers the skill during the installation. Accept it with `pnpm approve` |

Run them at the root of the project. Without `--yes`, `library-skills` asks which folders to use.

The first two link `.agents/skills/souei`, and `.claude/skills/souei` with `--claude`, to the package in `node_modules`, so the skill always matches the installed version. `npx skills` copies the one from GitHub; run `npx skills update` after updating Souei.

## History of scans

**The history is about your code, not about conversations with an agent.** Each `souei scan` leaves a record with a number, the date, the commit, your `--note` and a fingerprint of the content:

```sh
souei scan --note "before the cleanup" .
# Change the project.
souei scan .
souei history      # The records and their numbers
souei diff         # What changed between the last two
souei diff 1 2     # Between any two
```

The records are in `souei.db`, a SQLite file. The **structural hash** covers paths, roles, lines, exports, internal links and signals. The **SHA-256 content fingerprint** covers the sorted relative paths, the entry type (file or link) and the bytes of each mapped file, including binary and large files. For links, it uses the target written in the link. Date, root folder and Git are not part of the fingerprint.

Run `scan` before and after a change. If the scans show **A → B → A**, the third one gets a new number and points out the return to A. This works with manual edits, `git restore`, `checkout` and also without Git. A new commit with identical content records the change of commit. Repeating the same scan does not duplicate the record.

`souei.db` keeps the maps of the last 50 distinct scans and of up to 10 imported commits, with the files, routes, components and CSS tokens of each one. A file or component that did not change is stored once and shared by every version. When a map expires, what no other version uses is deleted. The log keeps identifiers, hashes, dates and notes even after that. Old records without a content hash remain available for structural comparison.

The **History / Diff** tab compares the last 10 scans and the imported commits. `souei diff A B` compares any two records that still have their maps. The interface is recorded since version 0.2.0.

Choose A and B on the timeline. The chart **Where the project changed** groups files by package of the current map or, outside packages, by the first folder. Search and filters affect the chart. Click a bar to limit the list to that area; click it again to undo. The project's file and line totals remain global.

Saved local snapshots are immutable. A change in the detected structure or in the analyzer version, or a new `--note`, creates another record, even with the same content and commit. `--commits N` analyzes again the commits saved by an earlier version of the analyzer. Comparisons with old historical maps may show differences in detection.

The log depends on `souei.db` being preserved. It does not save source code, restore files or detect states that were never scanned.

## Compare commits from before the first scan

```sh
souei scan --commits 5 .
souei diff --git
xdg-open souei/out/souei.html
```

`--commits N` selects 1 to 10 local commits starting at `HEAD`, following the first parent in merges. The analyzer reads the files directly from Git, without a checkout. The local scan includes uncommitted edits. In **History / Diff**, choose the base (A) and the target (B) among the imported commits and the local scans. Two commits may have the same structure.

Commits are stored in `souei.db`, separate from scans and notes. A normal `scan` keeps the imported selection. Repeat `--commits N` to update it: the scanner reuses the maps made by the same version of the analyzer. The first import can take as long as several scans.

`diff --git` compares the two latest commits of the saved selection. `diff` compares the last two distinct local scans or, if there is only one scan, uses as its base the latest imported commit with different content or structure.

In analyzed UTF-8 text, **content: only LF/CRLF** means the bytes match after converting CRLF to LF. This can happen in a clean checkout with Git line-ending rules. The original hashes and the change count still use the exact bytes.

## Coverage and limits

- **Git:** tracked files and new files that are not ignored. Without Git, it walks the directory, excluding build output and caches. It skips `.git/`, `.agents/`, `.claude/`, `node_modules/`, `.venv/`, `__pycache__/`, `.turbo/`, `.next/`, `.nuxt/`, `.output/`, `.astro/` and `.wrangler/` at any level, `.env*`, `sessions/` at the root, `souei/out/`, the former `project-map/out/` and the map's `--out` folder. The same rule applies to imported commits. Binary files and files over 4 MiB are listed without content analysis.
- **TS/JS:** imports, re-exports, `require` and literal `import()`. `package.json` workspaces, `exports`, `imports`, `paths` aliases in the nearest `tsconfig.json` or `jsconfig.json`, also when they are in a file next to it listed in `references`, such as `tsconfig.app.json`, and TypeScript sources in place of `.js`. Conditional variants and type imports are included together. It does not simulate the bundler or resolve `tsconfig` inheritance, and aliases written only in the configuration of Vite or webpack are not read.
- **JS/TS resources:** recognizes direct reads such as `Bun.file(...).text()`, `fs.readFile[Sync]`, literal lists with `.map()`, and `Bun.build({entrypoints: [...]})`. It resolves `path.join` and `path.resolve` from `import.meta.dir`, `import.meta.dirname` and `__dirname`, including through a simple `const`. If a missing relative import matches the output of a single file that uses `Bun.write` or `fs.writeFile[Sync]`, it links the consumer to the likely generator, including a default directory with `??`. Ambiguous writers stay unresolved. Run-time values, function aliases and paths relative to the working directory may go unnoticed.
- **Vue:** imports in every `<script>` of a `.vue` file, and the `src` of `<script>` and `<style>`.
- **Nuxt:** a folder with `nuxt.config` gets the aliases `~`, `@`, `~~`, `@@`, `#shared` and `#server`, unless its `tsconfig.json` defines them. A tag such as `<MediaCard>` is linked to `components/MediaCard.vue`, and `trace` marks it as `auto-imported component`: the link comes from the file name. Layouts, plugins, middleware and the routes of `server/` count as entries. Functions of `utils/` and `composables/` used without an import are **not** linked, so those files can appear in `orphans` while in use. The content of `nuxt.config` is not read: a custom `srcDir`, component folders and layers are left out.
- **HTML:** local scripts, stylesheets and the imports of inline modules. A path from the root is looked for in the folder of the page and in `public/`. A file that is not in the project is not reported as unresolved. The [interface map](interfaces.md#html-files) reads the content.
- **JSON interfaces:** the [interface map](interfaces.md#interfaces-defined-in-json) recognizes json-render specs and Tiptap documents with block records. A standalone JSON file can be read by path even if no route renders it. Other JSON files are not treated as interfaces.
- **Other languages:** Astro frontmatter and scripts. MDX imports on a single line outside code fences. Python local modules, relative imports and `src/` layout. Go local imports through `go.mod` and simple `go:embed` patterns. Everything else is only listed.
- **No internal dependents** is a hint, not permission to delete. `orphans` shows candidates among JS/TS modules, components and Python. Implicit entries, computed paths and framework conventions may go unnoticed. The **Partial parse** filter points to files where the parser recovered only part of the structure.

To check the tool itself: `go test ./...` and `go vet ./...`.
