#!/usr/bin/env node

const { spawnSync } = require("node:child_process");
const { existsSync } = require("node:fs");
const { join } = require("node:path");

const platform = { darwin: "darwin", linux: "linux", win32: "windows" }[process.platform];
const arch = { x64: "amd64", arm64: "arm64" }[process.arch];

if (!platform || !arch) {
  console.error("TusaKit supports Windows, macOS, and Linux on x64 and ARM64.");
  process.exit(1);
}

const binary = join(
  __dirname,
  "..",
  "native",
  platform + "-" + arch,
  process.platform === "win32" ? "tusakit.exe" : "tusakit",
);
if (!existsSync(binary)) {
  console.error("The TusaKit package is missing its native executable for this platform.");
  process.exit(1);
}

const result = spawnSync(binary, process.argv.slice(2), { stdio: "inherit" });
if (result.error) {
  console.error("Could not start TusaKit: " + result.error.message);
}
if (result.signal) {
  process.kill(process.pid, result.signal);
}
process.exitCode = result.status ?? 1;
