# Usage guide

[← Souei](../README.md) · [React interfaces](interfaces.md)

Run `souei --help` for the quick guide. Each command has its own examples: `souei help scan` and `souei scan --help` show the same help.

From any folder of the project you want to analyze:

```sh
souei scan .
xdg-open souei/out/souei.html
```

`scan` always analyzes the whole project and saves to `souei/out/` at the root of the nearest Git repository, even when run from a subfolder or given one as the target. Queries find the map by the same rule. Without Git, the root is the given directory. The `xdg-open` command above assumes you are at the root.

During the scan, the animation shows the current step, the file counter, the elapsed time and the project. Use `NO_COLOR=1 souei scan .` to turn colors off. The animation only appears when `stderr` is an interactive terminal.

Queries use the **last scan**. Run `scan` again after changing the project, or add `--refresh` to a query to update the maps without recording a scan in the history. Examples from Ciel Agent:

```sh
souei scan --note "before the cleanup" .
souei inspect packages/client/src/session-html.ts
souei impact packages/posts
souei impact --all @opencode/client
souei deps packages/cli
souei trace packages/client/src/session-html.ts packages/client/src/session-html/viewer.html
souei orphans
souei history
souei diff
souei diff 3 8
```

## What counts as a local package?

Today, the **Packages** tab and the CLI counter show JS/TS packages with a `name` in `package.json`. If the root declares `workspaces`, the patterns defined there select the folders. A folder alone does not make a package.

**In a Go-only project, `packages: 0` is expected in this version.** The scanner reads `go.mod` to resolve local imports between files, but does not list Go packages in that tab yet. See the [roadmap](roadmap.md).

`inspect`, `deps` and `impact` accept the name of a local package, its folder or the path of a file relative to the mapped root. `--all` follows transitive links. Package results distinguish declared dependencies (`runtime`, `dev`, `peer`, `optional`), observed imports (`import`, `script`, `test`) and build paths. Textual references from scripts, infrastructure and workflows appear separately.

## Trace a dependency

`trace` shows a shortest path between **two files**, in the consumer → dependency direction. For example, in Oh My Pi:

```sh
souei trace packages/coding-agent/src/export/html/index.ts packages/stats/src/client/traces/TraceView.tsx
```

The path goes through the generator of `viewer.generated.json`, the build entry and the shared interface components. In the **Trace** tab, type part of each path, select a suggestion and click **Trace path**. Each step opens the inspector. You can also pick the endpoints from the inspector or start from the list of reads and build links.

The result is static: it includes types and build alternatives, without claiming that the application follows that path at run time. `inspect` details the special relations in `buildEdges`: `read` (file read), `entry` (build entry) and `generated` (inferred generator, with the artifact name in `output`). These dependencies take part in `deps`, `impact`, `orphans` and the mind map.

To analyze another project without writing to it, or to map a single subfolder, use `--out`: the scan analyzes exactly the given directory. In the core queries, pass the same `--out` folder:

```sh
souei scan --out /tmp/app-map ~/projects/app
souei inspect --out /tmp/app-map backend/src/editorial_backend/posts/service.py
```

By default, `<root>/souei/out/` receives `souei.html`, with the dependencies, the interface and the history; `souei.json` and `ui/`, with the data for the queries; `souei.db`, with the history; and `cache.db`, which makes the next scan faster. The command creates a `.gitignore` that keeps the reports out of Git in any output folder inside `<root>` (the default or `--out`), unless one already exists there. `souei.json` holds only the current map.

Versions up to 0.1.1 saved to `project-map/out/`. The first `scan` or `--refresh` moves that folder to `souei/out/`, renames the reports and converts `history.json` into `souei.db`, so the history continues. If `souei/out/` already exists, the former folder is left as it is.

`cache.db` keeps what the last scan read from each file, so the next one only parses what changed. You can delete it at any time. A new version of Souei does not use the cache of another one.

Use `--no-history` for a one-off query. It does not use the cache either. Keep one output folder per project.

## Teach coding agents to use it

Souei comes with an [agent skill](https://agentskills.io/): a short guide that tells Claude Code, Codex, Gemini CLI and others when to use each query and how to read the answers.

With Souei installed in the project, link the skill that came with it. It then follows the installed version:

```sh
npx library-skills --skill souei            # .agents/skills
npx library-skills --skill souei --claude   # .claude/skills too
```

pnpm 12.11 or newer offers it during the installation. To install only the skill, from GitHub:

```sh
npx skills add altvoratech/souei
```

## Scan log

`souei history` lists the scans recorded in `souei.db`, a SQLite file. The **structural hash** covers paths, roles, lines, exports, internal links and signals. The **SHA-256 content fingerprint** covers the sorted relative paths, the entry type (file or link) and the bytes of each mapped file, including binary and large files. For links, it uses the target written in the link. Date, root folder and Git are not part of the fingerprint.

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

- **Git:** tracked files and new files that are not ignored. Without Git, it walks the directory, excluding build output and caches. It skips `.git/`, `.agents/`, `.claude/`, `node_modules/`, `.venv/`, `__pycache__/`, `.turbo/`, `.next/`, `.astro/` and `.wrangler/` at any level, `.env*`, `sessions/` at the root, `souei/out/`, the former `project-map/out/` and the map's `--out` folder. The same rule applies to imported commits. Binary files and files over 4 MiB are listed without content analysis.
- **TS/JS:** imports, re-exports, `require` and literal `import()`. `package.json` workspaces, `exports`, `imports`, `paths` aliases in the nearest `tsconfig.json`, and TypeScript sources in place of `.js`. Conditional variants and type imports are included together. It does not simulate the bundler or resolve `tsconfig` inheritance.
- **JS/TS resources:** recognizes direct reads such as `Bun.file(...).text()`, `fs.readFile[Sync]`, literal lists with `.map()`, and `Bun.build({entrypoints: [...]})`. It resolves `path.join` and `path.resolve` from `import.meta.dir`, `import.meta.dirname` and `__dirname`, including through a simple `const`. If a missing relative import matches the output of a single file that uses `Bun.write` or `fs.writeFile[Sync]`, it links the consumer to the likely generator, including a default directory with `??`. Ambiguous writers stay unresolved. Run-time values, function aliases and paths relative to the working directory may go unnoticed.
- **Other languages:** Astro frontmatter and scripts. MDX imports on a single line outside code fences. Python local modules, relative imports and `src/` layout. Go local imports through `go.mod` and simple `go:embed` patterns. Everything else is only listed.
- **No internal dependents** is a hint, not permission to delete. `orphans` shows candidates among JS/TS modules, components and Python. Implicit entries, computed paths and framework conventions may go unnoticed. The **Partial parse** filter points to files where the parser recovered only part of the structure.

To check the tool itself: `go test ./...` and `go vet ./...`.
