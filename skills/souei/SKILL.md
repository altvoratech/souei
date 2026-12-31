---
name: souei
description: Shows how the code of a project connects, with the Souei CLI. Use before changing, moving, renaming or deleting a file that others may import; to find who depends on a file, what it depends on or the path between two files; to see what a React, Next.js, Vue or Nuxt route or component renders, where a component is used, or which CSS tokens exist; and to review what changed in the structure of a project. Works with JavaScript, TypeScript, Vue, Astro, MDX, Python and Go. Not for plain text search or for running, testing or type-checking code.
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
| What changed since the last different scan? | `souei diff` |

`impact`, `deps` and `inspect` also accept the folder or the name of a local package.

For React, Next.js, Vue and Nuxt:

| Question | Command |
|---|---|
| Where is this text, tag, class or component? | `souei ui search "sign in"` |
| What does this component render, and who uses it? | `souei ui read Header` |
| Which routes exist? | `souei ui routes` |
| Which CSS tokens exist? | `souei ui tokens` |

`ui search` takes `--limit`, and `ui search` and `ui read` take `--max-bytes` to fit the answer in your context. Prefer them to opening `souei/out/ui/` or `souei.json`, which can be large. For anything else, run `souei help <command>` or `souei help ui`.

## Before you change shared code

1. `souei impact --all <file>` and note the consumers.
2. Make the change.
3. `souei impact --refresh --all <file>` and compare. A consumer that disappeared may have a broken import: check `importsUnresolved` in `souei inspect <consumer>`.
4. Run the tests and the type checker of the project. Souei does not replace them.

## Read the answers with care

- **`orphans` lists candidates, not dead code.** Files that a framework loads by name, such as `layout.tsx`, `loading.tsx`, `error.tsx`, `robots.ts` and `sitemap.ts` in Next.js, have no imports pointing to them. Look for scripts, configuration and dynamic imports before deleting anything.
- **Nuxt: functions of `utils/` and `composables/` used without an import are not linked.** Search for the name of the function before you call such a file unused, and do not trust `impact` alone for it. Components are linked by their file name, and `trace` marks them as `auto-imported component`. Routes of `vue-router` are not read.
- **Type imports count as dependencies.** A cycle made only of `import type` does not exist at run time.
- **Imports built at run time are not in the map.**
- **The interface map can miss a component** passed through a prop such as `fallback`, `actions` or `render`, re-exported by another file, or returned by a helper function. Confirm with `souei impact` before you call it unused.
- `UNRESOLVED` in `souei ui validate` marks what static analysis cannot know, such as a condition that depends on data. It is not an error.

`souei/out/souei.html` shows the same data to a person. Suggest it when a picture helps, and do not read it yourself.
