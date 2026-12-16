package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestTraceBuild(t *testing.T) {
	root := fixture(t, map[string]string{
		"package.json":              `{"workspaces":["packages/*"]}`,
		"packages/app/package.json": `{"name":"app"}`,
		"packages/ui/package.json":  `{"name":"ui"}`,
		"packages/app/export.ts":    `import meta from "./viewer.generated.json"; import "./absent"`,
		"packages/ui/scripts/build.ts": `
			const ui = path.join(import.meta.dir, "..");
			const app = path.resolve(ui, "../app");
			async function generate(options) {
				const out = path.join(options.outDir ?? app, "viewer.generated.json");
				await Bun.build({entrypoints: [path.join(ui, "main.ts")]});
				const inputs = ["page.html", "theme.css", "body.js"].map(file =>
					Bun.file(path.join(app, file)).text());
				await Bun.write(out, inputs);
			}`,
		"packages/app/page.html": "", "packages/app/theme.css": "", "packages/app/body.js": "",
		"packages/ui/main.ts":   `import "./long"; import "./short"`,
		"packages/ui/long.ts":   `import "./main"; import "./extra"`,
		"packages/ui/extra.ts":  `import "./detail"`,
		"packages/ui/short.ts":  `import "./detail"`,
		"packages/ui/detail.ts": "",
	})
	p, err := scan(root, filepath.Join(root, "out"), nil)
	if err != nil {
		t.Fatal(err)
	}
	start, build, end := "packages/app/export.ts", "packages/ui/scripts/build.ts", "packages/ui/detail.ts"
	if got := p.trace(start, end); !slices.Equal(got, []string{start, build, "packages/ui/main.ts", "packages/ui/short.ts", end}) {
		t.Fatalf("trace %v, exporter %+v, script %+v", got, p.Files[start], p.Files[build])
	}
	if p.trace(end, start) != nil || !slices.Equal(p.trace(start, start), []string{start}) {
		t.Fatal("trace must respect direction and identity")
	}
	if !slices.Equal(p.Files[start].Unresolved, []string{"./absent"}) || p.Files[start].Build[0].Output != "packages/app/viewer.generated.json" {
		t.Fatalf("export: %+v", p.Files[start])
	}
	if !slices.Equal(p.Workspaces["packages/app"].Deps["packages/ui"], []string{"build"}) {
		t.Fatal("generator is not a runtime import")
	}
	for _, asset := range []string{"packages/app/page.html", "packages/app/theme.css", "packages/app/body.js", "packages/ui/main.ts"} {
		if p.Files[asset].Orphan || !slices.Contains(p.Files[asset].UsedBy, build) {
			t.Errorf("missing build consumer: %+v", p.Files[asset])
		}
	}
}

func TestStaticPathsOnly(t *testing.T) {
	root := fixture(t, map[string]string{
		"scripts/run.ts": `
			const root = path.resolve(__dirname, "..");
			const files = ["one.txt", "two.txt"];
			files.map((file) => Bun.file(path.join(root, file)).text());
			fs.readFileSync(path.join(import.meta.dirname, "../three.txt"));
			function shadow(root) { fs.readFile(path.join(root, "skip.js")) }
			function dynamic() { const root = fromEnv(); fs.readFile(path.join(root, "skip.js")) }
			// Bun.file(path.join(root, "skip.js")).text()
			Bun.file(path.join(root, "skip.js")).writer();
			Bun.file(path.join(root, unknown)).text();
			Bun.file(path.resolve(root, "/skip.js")).text();
			Bun.write(path.join(root, "shared.json"), "one");`,
		"other.ts": `fs.writeFileSync(path.join(__dirname, "shared.json"), "two")`,
		"app.ts":   `import shared from "./shared.json"`,
		"one.txt":  "", "two.txt": "", "three.txt": "", "skip.js": "",
	})
	p, err := scan(root, filepath.Join(root, "out"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Files["scripts/run.ts"].Imports; !slices.Equal(got, []string{"one.txt", "three.txt", "two.txt"}) {
		t.Fatal(got)
	}
	if !p.Files["skip.js"].Orphan || !slices.Equal(p.Files["app.ts"].Unresolved, []string{"./shared.json"}) {
		t.Fatal("dynamic paths and ambiguous generators should not add edges")
	}
}

func TestReanalysisKeepsVisit(t *testing.T) {
	h := history{}
	h.recordScan(snapshot{stamp: stamp{ContentHash: "same", Hash: "old", Note: "initial"}})
	h.recordScan(snapshot{stamp: stamp{ContentHash: "same", Hash: "new"}})
	if len(h.Journal) != 1 || len(h.Snapshots) != 1 || h.Journal[0].Hash != "new" || h.Snapshots[0].Note != "initial" || h.Status != "reanalyzed" {
		t.Fatalf("unexpected history %+v", h)
	}
}
