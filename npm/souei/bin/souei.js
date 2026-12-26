#!/usr/bin/env node
"use strict";
// Runs the native binary that npm installed for this system.
const { spawnSync } = require("node:child_process");

const args = process.argv.slice(2);
if (args[0] === "update" && !args.some((a) => ["--no-install", "-no-install", "--help", "-h"].includes(a))) process.exit(require("./update.js")(args.slice(1)));

const target = `${process.platform}-${process.arch}`;
let binary;
try {
  binary = require.resolve(`@altvoratech/souei-${target}/bin/souei${process.platform === "win32" ? ".exe" : ""}`);
} catch {
  console.error(
    `souei: no binary installed for ${target}.\n` +
      "Reinstall without --omit=optional. If the system is not supported, build it with Go: https://github.com/altvoratech/souei#build-from-source",
  );
  process.exit(1);
}
const result = spawnSync(binary, args, { stdio: "inherit" });
if (result.error) {
  console.error(`souei: ${result.error.message}`);
  process.exit(1);
}
if (result.signal) process.kill(process.pid, result.signal);
process.exit(result.status ?? 1);
