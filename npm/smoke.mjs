// Installs the packed npm packages in a new project and maps it from a subfolder.
// Usage: node npm/smoke.mjs <packages> <target>
import { execFileSync, spawnSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const [packages, target] = [resolve(process.argv[2]), process.argv[3]];
const { version } = JSON.parse(readFileSync(new URL("souei/package.json", import.meta.url), "utf8"));
const app = mkdtempSync(join(tmpdir(), "souei-"));
const deep = join(app, "src", "components");
mkdirSync(deep, { recursive: true });
writeFileSync(join(app, "package.json"), '{"name":"app","private":true}');
writeFileSync(join(app, ".gitignore"), "node_modules\n");
writeFileSync(join(deep, "card.tsx"), 'export function Card({ children }) { return <section className="card">{children}</section> }\n');
mkdirSync(join(app, "src", "app"));
writeFileSync(join(app, "src", "app", "page.tsx"), 'import { Card } from "../components/card";\nexport default function Page() { return <Card>Hello</Card> }\n');
execFileSync("git", ["init", "-q"], { cwd: app });

const shell = process.platform === "win32";
const file = (name) => join(packages, `altvoratech-${name}-${version}.tgz`);
execFileSync("npm", ["install", "--save-dev", "--no-audit", "--no-fund", file(`souei-${target}`), file("souei")], { cwd: app, stdio: "inherit", shell });

const command = join(app, "node_modules", ".bin", shell ? "souei.cmd" : "souei");
const souei = (...args) => spawnSync(command, args, { cwd: deep, encoding: "utf8", shell });
const check = (ok, what, r) => {
  if (ok) return console.log("✓", what);
  console.error("✗", what, "\n", r?.stdout, r?.stderr, r?.error ?? "");
  process.exit(1);
};
const skill = join(app, "node_modules", "@altvoratech", "souei");
check(["skills", ".agents/skills"].every((d) => existsSync(join(skill, d, "souei", "SKILL.md"))), "skill for agents");
let r = souei("--version");
check(r.stdout.trim() === `souei ${version}`, "version", r);
r = souei("scan", ".");
check(r.status === 0, "scan", r);
const out = join(app, "souei", "out");
const map = JSON.parse(readFileSync(join(out, "souei.json"), "utf8"));
check(map.files["src/app/page.tsx"]?.importsInternal?.[0] === "src/components/card.tsx", "import resolved with Git paths", { stdout: JSON.stringify(map.files) });
check(existsSync(join(out, "ui", "index.json")) && readFileSync(join(out, "souei.html"), "utf8").includes("card.tsx#Card"), "both maps in one scan", r);
r = souei("history");
check(r.status === 0 && r.stdout.startsWith("#1  scan"), "history in SQLite", r);
check(!existsSync(join(deep, "souei")), "nothing saved in the subfolder");
r = souei("ui", "read", "Card");
check(r.stdout.includes("Used by: src/app/page.tsx#Page"), "query of the saved map", r);
r = souei("nonexistent");
check(r.status === 1 && r.stderr.includes("unknown command"), "error code passed on", r);
r = spawnSync("git", ["status", "--porcelain"], { cwd: app, encoding: "utf8" });
check(!r.stdout.includes("souei"), "reports ignored by Git", r);
