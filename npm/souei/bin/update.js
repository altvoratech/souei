"use strict";
// Updates the installed package with the package manager of the user, then lets the new
// version convert the saved files. This is the only part of Souei that uses the network.
// It lives outside the binary, which Windows cannot replace while it runs.
const { spawnSync } = require("node:child_process");
const { existsSync, readFileSync, realpathSync } = require("node:fs");
const { basename, dirname, join, resolve, sep } = require("node:path");

const NAME = "@altvoratech/souei";
const LATEST = `${NAME}@latest`;
const LOCKFILES = {
  "package-lock.json": "npm", "npm-shrinkwrap.json": "npm", "pnpm-lock.yaml": "pnpm",
  "yarn.lock": "yarn", "bun.lock": "bun", "bun.lockb": "bun",
};
// How each manager adds a package, and its flags per section of package.json.
const ADD = {
  npm: { verb: "install", devDependencies: "--save-dev", dependencies: "--save-prod", optionalDependencies: "--save-optional", exact: "--save-exact" },
  pnpm: { verb: "add", devDependencies: "--save-dev", dependencies: "--save-prod", optionalDependencies: "--save-optional", exact: "--save-exact" },
  yarn: { verb: "add", devDependencies: "--dev", optionalDependencies: "--optional", exact: "--exact" },
  bun: { verb: "add", devDependencies: "--dev", optionalDependencies: "--optional", exact: "--exact" },
};
// Windows has short and long names for the same folder. The native call gives one of them.
const real = realpathSync.native;
const here = real(dirname(__dirname));
// pnpm links its installations to a store, and only the path of the call tells them apart.
const paths = [here, process.argv[1] ?? ""].map((p) => p.split(sep).join("/"));
const under = (pattern) => paths.some((p) => pattern.test(p));

class Stop extends Error {}

module.exports = function update(args) {
  try {
    return run(args);
  } catch (e) {
    if (!(e instanceof Stop)) throw e;
    console.error(`souei: ${e.message}`);
    return 1;
  }
};

function run(args) {
  // npx runs the latest version, which may have left behind a system that an older one supports.
  const system = `${process.platform}-${process.arch}`;
  if (!(`${NAME}-${system}` in (json(join(here, "package.json")).optionalDependencies ?? {}))) throw new Stop(`the latest version has no npm binary for ${system}, so nothing was changed. Keep the version you have, or build it with Go: https://github.com/altvoratech/souei#build-from-source`);
  const start = resolve(target(args));
  const rest = ["update", ...args, "--no-install"];
  const project = declaring(start);
  if (project && (project.installed === here || temporary())) {
    updateProject(project);
    const dir = installed(project.dir);
    if (dir) return call(process.execPath, [join(dir, "bin", "souei.js"), ...rest], process.cwd());
    return call("yarn", ["run", "souei", ...rest], project.dir, true);
  }
  if (temporary()) {
    console.log("Souei is not installed here, so there is no package to update.");
    return call(process.execPath, [join(here, "bin", "souei.js"), ...rest], process.cwd());
  }
  updateGlobal();
  const status = call("souei", rest, process.cwd(), true);
  if (project) console.log(`This project has its own Souei${project.version ? ` ${project.version}` : ""}. Update it with: npx --no-install souei update`);
  return status;
}

// target reads the same --root and directory as the binary.
function target(args) {
  let dir = ".";
  for (let i = 0; i < args.length; i++) {
    const [, name, value] = /^--?(root|out)(?:=(.*))?$/.exec(args[i]) ?? [];
    if (name) {
      const given = value ?? args[++i] ?? "";
      if (name === "root") dir = given;
    } else if (!args[i].startsWith("-")) dir = args[i];
  }
  return dir;
}

// declaring finds the nearest package.json that asks for Souei.
function declaring(start) {
  for (const dir of parents(start)) {
    const manifest = json(join(dir, "package.json"));
    for (const section of ["devDependencies", "dependencies", "optionalDependencies"]) {
      const range = manifest?.[section]?.[NAME];
      if (!range) continue;
      // Yarn PnP has no folder, but only runs the Souei of the project.
      const at = installed(dir) ?? (process.versions.pnp ? here : undefined);
      return { dir, manifest, section, range, installed: at, version: at && json(join(at, "package.json"))?.version };
    }
  }
}

function installed(start) {
  for (const dir of parents(start)) {
    const at = join(dir, "node_modules", NAME);
    if (existsSync(join(at, "package.json"))) return real(at);
  }
}

function updateProject({ dir, manifest, section, range, version }) {
  if (!/^[\d^~<>=*xv]|^latest$/.test(range)) throw new Stop(`${join(dir, "package.json")} asks for ${NAME} as "${range}", which does not come from the npm registry. Change it there, then run: souei update --no-install`);
  const to = latest(dir);
  if (version && !older(version, to)) return console.log(`Souei ${version} is the latest version.`);
  const { manager, lock } = managerOf(dir);
  const add = ADD[manager];
  const flags = [add[section], /^[=v]?\d[^\s]*$/.test(range) && !/[x*]/.test(range) && add.exact, ...rootFlags(manager, lock, dir, manifest)].filter(Boolean);
  console.log(`Souei ${version ? `${version} → ` : ""}${to}, with ${manager} in ${dir}`);
  if (call(manager, [add.verb, ...flags, LATEST], dir, true) !== 0) throw new Stop(`${manager} could not update ${NAME}. Your reports were not changed.`);
  const now = installed(dir);
  const got = now && json(join(now, "package.json")).version;
  if (got && got !== to) console.log(`${manager} installed ${got}. A rule of the project may hold back ${to}.`);
}

function updateGlobal() {
  const from = json(join(here, "package.json")).version;
  const manager = globalManager();
  const to = latest(process.cwd());
  if (!older(from, to)) return console.log(`Souei ${from} is the latest version.`);
  console.log(`Souei ${from} → ${to}, with ${manager}, for the whole computer`);
  const args = manager === "yarn" ? ["global", "add", LATEST] : [ADD[manager].verb, "-g", LATEST];
  if (call(manager, args, process.cwd(), true) !== 0) throw new Stop(`${manager} could not update ${NAME}. Your reports were not changed.`);
}

function globalManager() {
  if (under(/\/\.bun\/install\/global\//)) return "bun";
  if (under(/\/pnpm\/(.*\/)?global\/|\/global\/v?\d+\/(.*\/)?node_modules\//)) return "pnpm";
  if (under(/\/yarn\/(Data\/)?global\//i)) return "yarn";
  const root = read("npm", ["root", "-g"], process.cwd()).stdout?.trim();
  if (root && existsSync(join(root, NAME)) && real(join(root, NAME)) === here) return "npm";
  throw new Stop(`could not tell how ${here} was installed. Update it the way you installed it, then run: souei update --no-install`);
}

// temporary says whether npx, pnpm dlx or bunx downloaded this copy for one run.
function temporary() {
  return under(/\/(_npx|dlx(-[^/]*)?|\.?bunx-[^/]*)\//);
}

function managerOf(start) {
  for (const dir of parents(start)) {
    const found = Object.keys(LOCKFILES).filter((name) => existsSync(join(dir, name)));
    const named = /^(npm|pnpm|yarn|bun)@/.exec(json(join(dir, "package.json"))?.packageManager ?? "")?.[1];
    const managers = [...new Set(found.map((name) => LOCKFILES[name]))];
    if (named) return { manager: named, lock: join(dir, found.find((name) => LOCKFILES[name] === named) ?? "") };
    if (managers.length > 1) throw new Stop(`${dir} has ${found.join(" and ")}. Update ${NAME} with the package manager you use, then run: souei update --no-install`);
    if (managers.length) return { manager: managers[0], lock: join(dir, found[0]) };
    if (existsSync(join(dir, ".git"))) break;
  }
  return { manager: "npm", lock: "" };
}

// pnpm and Yarn 1 refuse to add to the root of a workspace without being told.
function rootFlags(manager, lock, dir, manifest) {
  if (manager === "pnpm" && existsSync(join(dir, "pnpm-workspace.yaml"))) return ["--workspace-root"];
  if (manager === "yarn" && manifest.workspaces && basename(lock) === "yarn.lock" && readFileSync(lock, "utf8").includes("yarn lockfile v1")) return ["--ignore-workspace-root-check"];
  return [];
}

function latest(cwd) {
  const r = read("npm", ["view", LATEST, "version"], cwd);
  const version = r.stdout?.trim();
  if (r.status === 0 && /^\d+\.\d+\.\d+/.test(version)) return version;
  const reason = r.error?.message ?? r.stderr?.trim();
  throw new Stop(`could not ask npm for the latest version.${reason ? `\n${reason}` : ""}\nTo update only the saved reports, without the network, run: souei update --no-install`);
}

function older(a, b) {
  const parts = (v) => v.split(/[-+]/)[0].split(".").map(Number);
  const [x, y] = [parts(a), parts(b)];
  const i = x.findIndex((n, k) => n !== y[k]);
  return i < 0 ? a.includes("-") && !b.includes("-") : x[i] < y[i];
}

function* parents(dir) {
  for (;;) {
    yield dir;
    const up = dirname(dir);
    if (up === dir) return;
    dir = up;
  }
}

function json(name) {
  try {
    return JSON.parse(readFileSync(name, "utf8").replace(/^\uFEFF/, ""));
  } catch (e) {
    if (e.code === "ENOENT" || e.code === "ENOTDIR") return undefined;
    throw new Stop(`could not read ${name}: ${e.message}`);
  }
}

function read(command, args, cwd) {
  return spawn(command, args, { cwd, encoding: "utf8" }, true);
}

function call(command, args, cwd, script) {
  const r = spawn(command, args, { cwd, stdio: "inherit" }, script);
  if (r.error) throw new Stop(`could not run ${command}: ${r.error.message}`);
  return r.status ?? 1;
}

// On Windows, package managers are .cmd scripts, which only run through the shell.
function spawn(command, args, options, script) {
  if (!script || process.platform !== "win32") return spawnSync(command, args, options);
  const quote = (s) => (/^[\w@+=:,./\\~-]+$/.test(s) ? s : `"${s.replace(/"/g, '""').replace(/\\+$/, "$&$&")}"`);
  return spawnSync([command, ...args.map(quote)].join(" "), { ...options, shell: true });
}
