// Bundles each page into one HTML file, which Go embeds. The result is committed, so
// that building Souei needs only Go. With --check, fails when it is out of date.
import { build, transform } from "esbuild";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const PAGES = { map: "viewer.html", interface: "interface.html" };
const check = process.argv.includes("--check");
const target = "es2024";
const root = import.meta.dirname;

let stale = false;
for (const [name, output] of Object.entries(PAGES)) {
  const read = (file) => readFileSync(join(root, "src", name, file), "utf8");
  const { outputFiles } = await build({
    entryPoints: [`src/${name}/main.ts`],
    absWorkingDir: root,
    bundle: true,
    minify: true,
    format: "iife",
    charset: "utf8",
    target,
    write: false,
  });
  const style = await transform(read("style.css"), { loader: "css", minify: true, charset: "utf8" });
  const html = read("index.html")
    .replace(/^(<!doctype html>)\n/i, "$1\n<!-- Gerado por web/build.mjs. Edite web/src. -->\n")
    .replace("{{STYLE}}", () => style.code.trim())
    .replace("{{SCRIPT}}", () => outputFiles[0].text.trim());
  if (html.split("{{MAP_DATA}}").length !== 2) throw new Error(`${name}: {{MAP_DATA}} precisa aparecer uma vez`);

  const file = join(root, "../internal/web", output);
  if (!check) {
    writeFileSync(file, html);
  } else if (readFileSync(file, "utf8") !== html) {
    console.error(`internal/web/${output} está desatualizado. Rode: npm run build --prefix web`);
    stale = true;
  }
}
if (stale) process.exit(1);
