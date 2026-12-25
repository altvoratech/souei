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
  <a href="docs/interfaces.md">React interfaces</a> ·
  <a href="docs/architecture.md">Architecture</a> ·
  <a href="docs/roadmap.md">Roadmap</a> ·
  <a href="CHANGELOG.md">Changelog</a>
</p>

**Souei** reads the code of a project and connects its files, packages and components. The result is a page you open in the browser and JSON that scripts and agents can query. It does not run the code it analyzes, use the network or call models.

> [!NOTE]
> The command-line help and the generated pages are in Portuguese for now.

## What it does

- **Dependencies:** shows who uses a file, what a change affects and the path between two files.
- **React and Next.js interfaces:** opens each route into components, elements, text, styles and assets.
- **History:** compares scans and commits and shows where the project changed.
- **Terminal queries:** answers in text or JSON, with a size limit to fit in an agent's context.

It reads imports from JavaScript, TypeScript, Astro, MDX, Python and Go. Other files are listed in the inventory.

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
  <br><sub><code>souei ui scan .</code> on a sample store</sub>
</p>

## Installation

As a development dependency of your project:

```sh
npm install --save-dev @altvoratech/souei
```

npm downloads only the binary for your system: Linux, macOS or Windows, on x64 or arm64. Run it with `npx souei` or from a `package.json` script.

To try it without installing, use `npx @altvoratech/souei scan .`.

### Build from source

You need Go 1.24 or newer and a C compiler.

```sh
git clone https://github.com/altvoratech/souei.git
cd souei
go test ./...
go build -o "$HOME/.local/bin/souei" ./cmd/souei
```

## Getting started

From any folder of the project:

```sh
souei scan .
souei ui scan .
```

The reports go to `project-map/out/`, at the root of the repository:

| File | Contents |
|---|---|
| `project-map.html` | Packages, tree, mind map, tracing and history |
| `project-map-ui.html` | Routes, components, blocks, styles and assets |
| `project-map.json`, `ui/` | The same data for scripts and agents |

The first `scan` creates the rules that make Git ignore this folder.

## Most used commands

| Question | Command |
|---|---|
| What is affected if I change this file? | `souei impact --all src/auth.ts` |
| What does it depend on? | `souei deps src/auth.ts` |
| How are two files connected? | `souei trace src/app.ts src/db.ts` |
| What changed since the last scan? | `souei diff` |
| And between the latest commits? | `souei scan --commits 5 .` and `souei diff --git` |
| Where is this button? | `souei ui search "save"` |
| What is inside this component? | `souei ui read ProductGrid` |

`souei help <command>` shows the options with examples. The [usage guide](docs/usage.md) explains each report, along with the [coverage and limits](docs/usage.md#coverage-and-limits) of the analysis.

## License

[MIT](LICENSE)
