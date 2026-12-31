<p align="center">
  <img src="docs/souei.svg" alt="Souei" width="100%">
</p>

<p align="center">
  <strong>Scouts the terrain and comes back with the report</strong><br>
  Maps the dependencies and the interface of a project into offline HTML pages.
</p>

<p align="center"><strong>English</strong> · <a href="README.pt-BR.md">Português</a></p>

<p align="center">
  <a href="#installation">Installation</a> ·
  <a href="docs/usage.md">Usage guide</a> ·
  <a href="docs/interfaces.md">Interface guide</a> ·
  <a href="docs/architecture.md">Architecture</a> ·
  <a href="docs/roadmap.md">Roadmap</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>

**Souei** reads the code of a project and connects its files, packages and components. The result is a page you open in the browser and JSON that scripts and agents can query. It does not run the code it analyzes, use the network or call models.

## What it does

- **Dependencies:** shows who uses a file, what a change affects and the path between two files.
- **React, Next.js, Vue and Nuxt interfaces:** opens each route into components, elements, text, styles and assets.
- **HTML pages:** infers components and extracts text and data as JSON or Markdown without running scripts.
- **Interfaces defined in JSON:** maps json-render controls, initial state and actions, and links Tiptap blocks to their records.
- **History:** compares scans and commits and shows where the project changed.
- **Terminal queries:** answers in text or JSON, with a size limit to fit in an agent's context.

It reads imports from JavaScript, TypeScript, Vue, Astro, MDX, HTML, Python and Go. Other files are listed in the inventory.

## What it looks like

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/map-dark.png">
    <img src="docs/images/map-light.png" alt="Mind map of Souei's own directories" width="100%">
  </picture>
  <br><sub><code>souei scan .</code> on Souei itself</sub>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/interface-dark.png">
    <img src="docs/images/interface-light.png" alt="Structure of a Next.js route, with the ProductGrid component in the inspector" width="100%">
  </picture>
  <br><sub><code>souei scan .</code> on a sample store in Next.js</sub>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/interface-nuxt-dark.png">
    <img src="docs/images/interface-nuxt-light.png" alt="Structure of a Nuxt route, with the page inside its layout and the ProductGrid component in the inspector" width="100%">
  </picture>
  <br><sub>The same store in Nuxt</sub>
</p>

## Installation

| | In one project | In the whole computer |
|---|---|---|
| Install | `npm install --save-dev @altvoratech/souei` | `npm install -g @altvoratech/souei` |
| Run | `npx --no-install souei scan .` | `souei scan .` |

npm downloads only the binary for your system: Linux or Windows, on x64 or arm64. On macOS, [build from source](#build-from-source). To try it without installing, use `npx @altvoratech/souei scan .`.

> [!IMPORTANT]
> The package is `@altvoratech/souei`. Without `--no-install`, `npx souei` may look for another package with the short name.

In a project, a script in `package.json` is the easiest way to call it:

```json
{ "scripts": { "map": "souei scan ." } }
```

See [more about running it in a project](docs/usage.md#install-and-run).

### Update

```sh
npx --no-install souei update    # Or just souei update, if it is global
```

It updates the package, moves the reports of older versions, keeps the history and points to your files that still use former names. This is the only command that uses the network.

Version 0.1.1 and older do not have it. From those, run `npx @altvoratech/souei@latest update` once. See [what it updates](docs/usage.md#update).

### Build from source

You need Go 1.26 or newer and a C compiler.

```sh
git clone https://github.com/altvoratech/souei.git
cd souei
go test ./...
go build -o "$HOME/.local/bin/" ./cmd/souei
```

## Getting started

From any folder of the project:

```sh
souei scan .
```

The examples write only `souei`. If you installed it in the project, use `npx --no-install souei`.

The reports go to `souei/out/`, at the root of the repository:

| File | Contents |
|---|---|
| `souei.html` | Packages, tree, mind map, interface, tracing and history |
| `souei.json`, `ui/` | The same data for scripts and agents |
| `souei.db` | History of the scans, in SQLite. Keep it |
| `cache.db` | Makes the next scan faster. You can delete it |

The first `scan` creates the rules that make Git ignore this folder.

### Coding agents

Souei comes with a skill that teaches agents when to use each query. With Souei installed in the project:

```sh
npx library-skills --skill souei --yes
```

Add `--claude` for Claude Code. See the [other ways to install it](docs/usage.md#teach-coding-agents-to-use-it).

## Most used commands

| Question | Command |
|---|---|
| What is affected if I change this file? | `souei impact --all src/auth.ts` |
| What does it depend on? | `souei deps src/auth.ts` |
| How are two files connected? | `souei trace src/app.ts src/db.ts` |
| Which scans have I made? | `souei history` |
| What changed since the last different scan? | `souei diff` |
| And between the latest commits? | `souei scan --commits 5 .` and `souei diff --git` |
| Where is this button? | `souei ui search "save"` |
| What is inside this component? | `souei ui read ProductGrid` |

Options come before the target. Changed the code? Add `--refresh`, as in `souei impact --refresh src/auth.ts`, or scan again.

See [all commands and options](docs/usage.md#commands), or run `souei help <command>`. The [usage guide](docs/usage.md) also explains the [history](docs/usage.md#history-of-scans) and the [limits of the analysis](docs/usage.md#coverage-and-limits).

## License

[MIT](LICENSE)
