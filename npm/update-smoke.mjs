// Updates an older Souei through a local registry, in the ways people install it.
// Usage: node npm/update-smoke.mjs <packages> <target> [npm,pnpm,yarn,bun]
import { execFile, execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { copyFileSync, cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, renameSync, rmdirSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { basename, delimiter, join, resolve } from "node:path";

const [packages, target, managers = "npm"] = [resolve(process.argv[2]), process.argv[3], process.argv[4]];
const { version } = JSON.parse(readFileSync(new URL("souei/package.json", import.meta.url), "utf8"));
const OLD = "0.0.1";
const NAME = "@altvoratech/souei";
const windows = process.platform === "win32";
const work = realpathSync(mkdtempSync(join(tmpdir(), "souei-update-")));

// The older version is the same package under another number.
const tarballs = {};
for (const name of ["souei", `souei-${target}`]) {
  const current = `altvoratech-${name}-${version}.tgz`;
  copyFileSync(join(packages, current), join(work, current));
  const dir = join(work, `old-${name}`);
  mkdirSync(dir);
  copyFileSync(join(work, current), join(dir, "package.tgz"));
  execFileSync("tar", ["-xzf", "package.tgz"], { cwd: dir });
  const file = join(dir, "package", "package.json");
  const manifest = JSON.parse(readFileSync(file, "utf8"));
  const older = { ...manifest, version: OLD };
  if (older.optionalDependencies) older.optionalDependencies = { [`${NAME}-${target}`]: OLD };
  writeFileSync(file, JSON.stringify(older));
  execFileSync("npm", ["pack", "--silent"], { cwd: join(dir, "package"), shell: windows, stdio: "ignore" });
  const packed = `altvoratech-${name}-${OLD}.tgz`;
  copyFileSync(join(dir, "package", packed), join(work, packed));
  if (manifest.optionalDependencies) manifest.optionalDependencies = { [`${NAME}-${target}`]: version };
  tarballs[`@altvoratech/${name}`] = { [OLD]: [older, packed], [version]: [manifest, current] };
}
const server = createServer((request, response) => {
  const path = decodeURIComponent(new URL(request.url, "http://x").pathname).slice(1);
  if (path.endsWith(".tgz")) return response.end(readFileSync(join(work, basename(path))));
  const versions = tarballs[path];
  if (!versions) return response.writeHead(404).end("{}");
  const packument = { name: path, "dist-tags": { latest: version }, versions: {}, time: { created: "2020-01-01T00:00:00.000Z", modified: "2020-01-01T00:00:00.000Z" } };
  for (const [v, [manifest, file]] of Object.entries(versions)) {
    const bytes = readFileSync(join(work, file));
    packument.time[v] = "2020-01-01T00:00:00.000Z";
    packument.versions[v] = { ...manifest, dist: { tarball: `${registry}${file}`, integrity: `sha512-${createHash("sha512").update(bytes).digest("base64")}`, shasum: createHash("sha1").update(bytes).digest("hex") } };
  }
  response.setHeader("content-type", "application/json").end(JSON.stringify(packument));
});
await new Promise((done) => server.listen(0, "127.0.0.1", done));
const registry = `http://127.0.0.1:${server.address().port}/`;
const prefix = join(work, "global");
mkdirSync(prefix);
const bin = windows ? prefix : join(prefix, "bin");
const env = {
  ...process.env, npm_config_registry: registry, YARN_REGISTRY: registry, npm_config_prefix: prefix,
  npm_config_cache: join(work, "cache"), npm_config_audit: "false", npm_config_fund: "false", npm_config_update_notifier: "false",
  YARN_CACHE_FOLDER: join(work, "yarn"), BUN_INSTALL_CACHE_DIR: join(work, "bun"),
  PATH: `${bin}${delimiter}${process.env.PATH}`,
};
if (windows) env.Path = env.PATH;

// The registry answers from this process, so nothing here may block it.
const run = (cwd, command, args, extra) => new Promise((done) => {
  // The shell of Windows needs quotes around paths with spaces, such as the ones used here.
  const [file, list] = windows ? [[command, ...args].map((a) => (a.includes(" ") ? `"${a}"` : a)).join(" "), []] : [command, args];
  execFile(file, list, { cwd, env: { ...env, ...extra }, encoding: "utf8", shell: windows }, (error, stdout, stderr) => done({ status: error ? error.code : 0, stdout, stderr }));
});
const check = (ok, what, r) => {
  if (ok) return console.log("✓", what);
  console.error("✗", what, "\n", r?.status, r?.stdout, r?.stderr);
  process.exit(1);
};
const json = (name) => JSON.parse(readFileSync(name, "utf8"));
const installed = (app) => json(join(app, "node_modules", NAME, "package.json")).version;
const local = join("node_modules", ".bin", windows ? "souei.cmd" : "souei");

let count = 0;
async function project(range = `^${OLD}`, section = "devDependencies") {
  const app = join(work, `app ${++count}`);
  mkdirSync(join(app, "src"), { recursive: true });
  writeFileSync(join(app, "package.json"), JSON.stringify({ name: "app", private: true, [section]: { [NAME]: range } }));
  writeFileSync(join(app, ".npmrc"), `registry=${registry}\n`);
  writeFileSync(join(app, ".gitignore"), "node_modules\n");
  writeFileSync(join(app, ".prettierignore"), "project-map/\n");
  writeFileSync(join(app, "src", "b.ts"), "export const b = 1;\n");
  await run(app, "git", ["init", "-q"]);
  return app;
}
// The reports as versions up to 0.1.1 left them.
async function former(app) {
  const r = await run(app, local, ["scan", "."]);
  check(r.status === 0, "scan of the older version", r);
  mkdirSync(join(app, "project-map"));
  renameSync(join(app, "souei", "out"), join(app, "project-map", "out"));
  rmdirSync(join(app, "souei"));
  renameSync(join(app, "project-map", "out", "souei.json"), join(app, "project-map", "out", "project-map.json"));
}

for (const manager of managers.split(",")) {
  const app = await project();
  let r = await run(app, manager, ["install"]);
  check(r.status === 0 && installed(app) === OLD, `${manager}: older version installed`, r);
  await former(app);
  r = await run(join(app, "src"), join(app, local), ["update"]);
  check(r.status === 0 && installed(app) === version, `${manager}: package updated from a subfolder`, r);
  check(r.stdout.includes(`Souei ${OLD} → ${version}, with ${manager}`), `${manager}: says what changes`, r);
  check(json(join(app, "package.json")).devDependencies[NAME] === `^${version}`, `${manager}: still a development dependency`, { stdout: readFileSync(join(app, "package.json"), "utf8") });
  check(existsSync(join(app, "souei", "out", "souei.html")) && !existsSync(join(app, "project-map")), `${manager}: reports moved`, r);
  check(r.stdout.includes(".prettierignore:1  project-map/"), `${manager}: points to the former names`, r);
  const before = readFileSync(join(app, "package.json"), "utf8");
  r = await run(app, join(app, local), ["update"]);
  check(r.status === 0 && r.stdout.includes("is the latest version") && readFileSync(join(app, "package.json"), "utf8") === before, `${manager}: nothing to do the second time`, r);
}

let app = await project(OLD, "dependencies");
await run(app, "npm", ["install"]);
let r = await run(app, join(app, local), ["update"]);
check(r.status === 0 && json(join(app, "package.json")).dependencies[NAME] === version, "keeps the section and the exact version", r);

app = await project();
await run(app, "npm", ["install"]);
r = await run(app, "npx", ["--yes", `${NAME}@latest`, "update"]);
check(r.status === 0 && installed(app) === version, "npx updates a project from a version without the command", r);

app = await project();
await run(app, "npm", ["install"]);
writeFileSync(join(app, "yarn.lock"), "");
r = await run(app, join(app, local), ["update"]);
check(r.status === 1 && r.stderr.includes("package-lock.json and yarn.lock") && installed(app) === OLD, "does not guess between two package managers", r);
rmSync(join(app, "yarn.lock"));
await former(app);
writeFileSync(join(app, ".npmrc"), "registry=http://127.0.0.1:1/\nfetch-retries=0\n");
const offline = { npm_config_registry: "http://127.0.0.1:1/", npm_config_fetch_retries: "0" };
r = await run(app, join(app, local), ["update"], offline);
check(r.status === 1 && r.stderr.includes("--no-install") && existsSync(join(app, "project-map")), "without the network, changes nothing and says what to do", r);
r = await run(app, join(app, local), ["update", "--no-install"], offline);
check(r.status === 0 && existsSync(join(app, "souei", "out", "souei.html")) && installed(app) === OLD, "--no-install updates only the reports", r);

app = await project();
await run(app, "npm", ["install"]);
await former(app);
r = await run(work, join(app, local), ["update", "--root", app]);
check(r.status === 0 && installed(app) === version && existsSync(join(app, "souei", "out", "souei.html")), "updates the project given in --root", r);

const elsewhere = join(work, "elsewhere.cjs");
writeFileSync(elsewhere, 'Object.defineProperty(process, "platform", { value: "darwin" });');
app = await project();
await run(app, "npm", ["install"]);
await former(app);
r = await run(app, process.execPath, ["--require", elsewhere, join(app, "node_modules", NAME, "bin", "souei.js"), "update"]);
check(r.status === 1 && r.stderr.includes("no npm binary for darwin") && installed(app) === OLD && existsSync(join(app, "project-map")), "a system without a binary keeps the version it has", r);

r = await run(work, "npm", ["install", "-g", `${NAME}@${OLD}`]);
check(r.status === 0, "older version installed globally", r);
const globalDir = join(prefix, windows ? "" : "lib", "node_modules", NAME, "package.json");
app = await project();
await run(app, "npm", ["install"]);
r = await run(app, "souei", ["update"]);
check(r.status === 0 && json(globalDir).version === version, "global installation updated", r);
check(installed(app) === OLD && r.stdout.includes("This project has its own Souei"), "and the one of the project left alone, with a warning", r);
server.close();
