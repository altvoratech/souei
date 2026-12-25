# Roadmap: Go packages

[← Souei](../README.md)

**Planned.** The first step is to show Go packages and their dependencies in the **Pacotes** (Packages) tab and in the `inspect`, `deps` and `impact` queries.

1. **Record a baseline before changing the scanner.** Compare scans of the same content in separate outputs. Keep the names of the JS/TS packages, their files, links and query results, in addition to the totals.
2. **Discover Go packages.** Combine the nearest `go.mod`, the directory relative to the module and the `package` declaration. For example, `package auth` in `internal/auth/` of the module `example.org/app` gets the path `example.org/app/internal/auth`. Distinguish executables, libraries and tests, including external tests (`auth_test`).
3. **Integrate the results.** Use the local imports already resolved to link packages. Identify the language in the record and in the inspector, allow filtering by Go or JS/TS, and handle packages that share a folder. The graph finalization in `internal/scan/scan.go` currently assumes that every package has a `package.json`; this step must accept Go packages.
4. **Validate before publishing.** Cover nested modules, mixed projects, the `.agents/` and `.claude/` exclusions, old maps and immutable snapshots. Check `trace`, `deps` and `impact` per file and confirm that the links and composition of JS/TS packages stay the same.

| Reference project | Expected result for the content analyzed on 2026-12-16 |
|---|---|
| Souei | Recognize 1 Go package at the root: `souei` (`main`) |
| Ciel Agent | Preserve 40 JS/TS packages |
| Oh My Pi | Preserve 17 JS/TS packages |
| Editorial Manager | Preserve 3 JS/TS packages |

A later step may use `go/types` to resolve calls between functions in files of the same package. Sharing a package does not, by itself, prove a call. Support for Python and Rust packages is left for separate steps.
