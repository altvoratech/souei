// Builds the npm packages: one per system with its binary, and the main package that
// picks one of them. Usage: node npm/pack.mjs <binaries> <destination> [--all]
// <binaries> holds a folder per target, such as linux-x64/souei. --all, used by releases,
// fails when a system is missing.
import { execFileSync } from "node:child_process";
import { chmodSync, copyFileSync, cpSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const TARGETS = ["linux-x64", "linux-arm64", "darwin-x64", "darwin-arm64", "win32-x64", "win32-arm64"];
const root = dirname(dirname(fileURLToPath(import.meta.url)));
const [binaries, destination] = process.argv.slice(2, 4).map((p) => resolve(p));
const complete = process.argv[4] === "--all";
if (!binaries || !destination) {
  console.error("usage: node npm/pack.mjs <binaries> <destination> [--all]");
  process.exit(2);
}
const main = JSON.parse(readFileSync(join(root, "npm/souei/package.json"), "utf8"));
const { version, license, homepage, bugs, repository, engines, publishConfig } = main;

const found = TARGETS.filter((t) => existsSync(join(binaries, t)));
if (complete && found.length !== TARGETS.length) {
  console.error(`missing binaries: ${TARGETS.filter((t) => !found.includes(t)).join(", ")}`);
  process.exit(1);
}
if (!found.length) {
  console.error(`no binaries in ${binaries}`);
  process.exit(1);
}

const stage = join(destination, "stage");
rmSync(destination, { recursive: true, force: true });
const notices = thirdParty();
for (const target of found) {
  const [os, cpu] = target.split("-");
  const file = os === "win32" ? "souei.exe" : "souei";
  const dir = join(stage, target);
  mkdirSync(join(dir, "bin"), { recursive: true });
  copyFileSync(join(binaries, target, file), join(dir, "bin", file));
  chmodSync(join(dir, "bin", file), 0o755); // Artifact downloads drop the executable bit.
  writeFileSync(join(dir, "THIRD_PARTY_NOTICES"), notices);
  writeFileSync(join(dir, "README.md"), `# ${main.name}-${target}\n\n[Souei](${homepage}) binary for ${target}. Install \`${main.name}\` instead.\n`);
  finish(dir, {
    name: `${main.name}-${target}`, version, description: `Souei binary for ${target}.`,
    license, homepage, bugs, repository, os: [os], cpu: [cpu], files: ["bin", "THIRD_PARTY_NOTICES"], publishConfig,
    // Yarn PnP runs packages from archives, where a binary cannot execute.
    preferUnplugged: true,
  });
}
const dir = join(stage, "souei");
cpSync(join(root, "npm/souei"), dir, { recursive: true });
// pnpm and the skills CLI read skills/, and library-skills reads .agents/skills/.
for (const folder of ["skills", ".agents/skills"]) cpSync(join(root, "skills/souei"), join(dir, folder, "souei"), { recursive: true });
// Relative links only work inside the repository.
const readme = readFileSync(join(root, "README.md"), "utf8")
  .replace(/((?:src|srcset)=")(docs\/)/g, `$1https://raw.githubusercontent.com/altvoratech/souei/main/$2`)
  .replace(/(href="|\]\()(docs\/|README\.pt-BR\.md|CHANGELOG\.md|LICENSE)/g, `$1${homepage.replace(/#.*/, "")}/blob/main/$2`);
writeFileSync(join(dir, "README.md"), readme);
finish(dir, { ...main, engines, optionalDependencies: Object.fromEntries(found.map((t) => [`${main.name}-${t}`, version])) });
rmSync(stage, { recursive: true });
for (const name of readdirSync(destination)) console.log(join(destination, name));

function finish(dir, manifest) {
  copyFileSync(join(root, "LICENSE"), join(dir, "LICENSE"));
  writeFileSync(join(dir, "package.json"), JSON.stringify(manifest, null, 2) + "\n");
  execFileSync("npm", ["pack", "--silent", "--pack-destination", destination], { cwd: dir, stdio: ["ignore", "ignore", "inherit"], shell: process.platform === "win32" });
}

// The binary contains these modules, whose licenses ask for the notice to go along.
function thirdParty() {
  const go = (...args) => execFileSync("go", args, { cwd: root, encoding: "utf8" }).trim();
  const text = (dir) => {
    const file = readdirSync(dir).find((f) => /^(licen[sc]e|copying)/i.test(f));
    if (!file) throw new Error(`license not found in ${dir}`);
    return readFileSync(join(dir, file), "utf8").trim();
  };
  const modules = new Set(go("list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}{{end}}", "./cmd/souei").split("\n").filter(Boolean));
  const parts = [...modules].sort().map((line) => {
    const [path, v, dir] = line.split("\t");
    return `${path} ${v}\n\n${text(dir)}`;
  });
  parts.unshift(`Go ${go("env", "GOVERSION")}\n\n${text(go("env", "GOROOT"))}`);
  return parts.join(`\n\n${"-".repeat(72)}\n\n`) + "\n";
}
