---
name: souei
description: Use Souei to trace dependencies before editing files, inspect React, Next.js, Vue and Nuxt components, extract HTML text and data as Markdown, read json-render specs and Tiptap blocks, and find what changed between two scans, even without a commit. Maps imports in JavaScript, TypeScript, Vue, Astro, MDX, HTML, Python and Go. Not for plain text search or running project code.
---

# Souei

Souei maps a project once and answers from the saved map. It reads the code without running it, works offline and changes nothing outside its own `souei/out/` folder. The exception is `souei update`, which downloads a newer version and changes `package.json` and the lockfile: run it only if the user asks. Then show the lines it lists, and offer to fix them.

## Run it

Use the version of the project if it has one, and the global one otherwise:

```sh
npx --no-install souei --version   # Installed in the project
souei --version                    # Installed globally
```

Never run `npx souei` without `--no-install`: the package is `@altvoratech/souei`, and that would download another one. If neither command works, ask before installing it with `npm install --save-dev @altvoratech/souei`.

Commands work from any folder of the project. **Options come before the target, and paths are relative to the root of the repository.**

## Keep the map current

Queries read the last scan. Run `souei scan .` when you start. After editing files, add `--refresh` to the next `inspect`, `deps`, `impact`, `trace`, `orphans` or `ui` query, which updates the map first. Without it, the answer describes the code as it was.

## Choose the query

| Question | Command |
|---|---|
| What can break if I change this file? | `souei impact --all src/auth.ts` |
| Who imports it directly? | `souei impact src/auth.ts` |
| What does it use? | `souei deps src/auth.ts` |
| How does A reach B? | `souei trace src/app.ts src/db.ts` |
| Exports, imports and consumers, as JSON | `souei inspect src/auth.ts` |
| Which files look unused? | `souei orphans` |
| What changed between the last two scans? | `souei diff` |

`impact`, `deps` and `inspect` also accept the folder or the name of a local package.

For React, Next.js, Vue, Nuxt, HTML and declarative JSON:

| Question | Command |
|---|---|
| Where is this text, tag, class or component? | `souei ui search "sign in"` |
| What does this component render, and who uses it? | `souei ui read Header` |
| What is the structure and the source of this component? | `souei ui context Header` |
| Which routes exist? | `souei ui routes` |
| Which CSS tokens exist? | `souei ui tokens` |
| What does this HTML page say, as Markdown? | `souei ui read page.html --format markdown --out page.md` |
| What does one inferred HTML component contain? | `souei ui read 'page.html#LabStructure'` |
| Which controls, bindings or document blocks are in a JSON file? | `souei ui read path/to/file.json` |

`ui search` takes `--limit`, `ui search` and `ui read` take `--max-bytes`, and `ui context` takes `--budget`, to fit the answer in your context. Prefer them to opening `souei/out/ui/` or `souei.json`, which can be large. For anything else, run `souei help <command>` or `souei help ui`.

## Before you change shared code

1. `souei impact --all <file>` and note the consumers.
2. Make the change.
3. `souei impact --refresh --all <file>` and compare. A consumer that disappeared may have a broken import: check `importsUnresolved` in `souei inspect <consumer>`.
4. Run the tests and the type checker of the project. Souei does not replace them.

## See what changed

`souei diff` compares the last two scans. It needs no commit and works without Git, so scan before you start and compare when you finish:

```sh
souei scan --note "before the task" .
# Change the project.
souei diff --refresh       # Scans again, then lists files, routes, components and CSS tokens
souei history              # Number, date and commit of each record
souei diff 3 4             # Any two records
souei scan --commits 10 .  # A new clone has no history: rebuild up to 10 commits
```

- Say which two records you compared. The previous scan may be days old.
- Count files and components separately. A file can hold several components, and only the lines marked `[component]` are components that changed.
- Souei tells what changed in the structure, not in the lines. Read those with `git diff`, and do not answer from commit messages alone.
- The history stays on this machine and keeps the maps of the last 10 scans. It does not restore code.

## Read the answers with care

- **`orphans` lists candidates, not dead code.** Files that a framework loads by name, such as `layout.tsx`, `loading.tsx`, `error.tsx`, `robots.ts` and `sitemap.ts` in Next.js, have no imports pointing to them. Look for scripts, configuration and dynamic imports before deleting anything.
- **Nuxt: functions of `utils/` and `composables/` used without an import are not linked.** Search for the name of the function before you call such a file unused, and do not trust `impact` alone for it. Components are linked by their file name, and `trace` marks them as `auto-imported component`.
- **`ui routes` lists HTML pages and the routes of Next.js and Nuxt.** Routes declared in code, with React Router or `vue-router`, are not read. Search the code for them.
- **Go files are linked by the package they import.** Files of the same package that call each other are not linked, so an empty `impact` does not mean unused. Search for the name of the function.
- **`souei diff` marks a component only when its markup changes.** A change in a variable, a hook or a list of variants outside the JSX or the template, such as `buttonVariants`, marks the file and not the component. Read the `git diff` of each changed file before you say that a component stayed the same.
- **Compare scans with scans, and commits with commits.** On Windows, the folder may have CRLF where Git has LF, and components then appear as changed between a scan and a commit with the same code.
- **The first `souei diff` after updating Souei can list files that did not change**, because the new version detects more. Confirm with `git diff`.
- **Type imports count as dependencies.** A cycle made only of `import type` does not exist at run time.
- **Imports built at run time are not in the map.**
- **The interface map can miss a component** passed through a prop such as `fallback`, `actions` or `render`, re-exported by another file, or returned by a helper function. Confirm with `souei impact` before you call it unused.
- HTML components are inferred from landmarks, tables and containers with an ID and heading. A page has a route such as `/page.html`; a fragment does not. `Data` may include literal script data. `Resources` may contain source code. Neither proves that a control exists at run time.
- `souei diff` compares saved scans. `souei ui diff` checks selected layout and declarative requirements. A passing UI contract does not establish pixel equality or working event handlers.
- For local json-render specs and Tiptap documents with linked block records, use `souei ui read path/to/file.json` and `souei ui validate`. The preview shows initial values, not the effect of executing an action. A document inferred from a loader's imports may not match the live database.
- `UNRESOLVED` in `souei ui validate` marks what static analysis cannot know, such as a condition that depends on data. It is not an error.
- `missing:` in `souei ui assets` can be a file that exists in another folder or comes from a package. Look for it before you report it.

`souei/out/souei.html` shows the same data to a person. Suggest it when a picture helps, and do not read it yourself.
