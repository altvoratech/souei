#!/usr/bin/env node
"use strict";
// Runs the native binary that npm installed for this system.
const { spawnSync } = require("node:child_process");

const target = `${process.platform}-${process.arch}`;
let binary;
try {
  binary = require.resolve(`@altvoratech/souei-${target}/bin/souei${process.platform === "win32" ? ".exe" : ""}`);
} catch {
  console.error(
    `souei: nenhum binário instalado para ${target}.\n` +
      "Reinstale sem --omit=optional. Se o sistema não for suportado, compile com Go: https://github.com/altvoratech/souei#build-from-source",
  );
  process.exit(1);
}
const result = spawnSync(binary, process.argv.slice(2), { stdio: "inherit" });
if (result.error) {
  console.error(`souei: ${result.error.message}`);
  process.exit(1);
}
if (result.signal) process.kill(process.pid, result.signal);
process.exit(result.status ?? 1);
