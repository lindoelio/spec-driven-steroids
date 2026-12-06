#!/usr/bin/env node
/**
 * Checks that a rendered distribution tree carries the same prompt identity
 * as the package that produced it. This is the local sync/checksum gate for
 * Move 10; it does not push or publish anything.
 */
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";

const root = process.cwd();
const binary = path.join(root, "dist", process.platform === "win32" ? "sds.exe" : "sds");
if (!fs.existsSync(binary)) {
  console.error("Build the binary first: node scripts/build-go.mjs");
  process.exit(1);
}

const out = fs.mkdtempSync(path.join(os.tmpdir(), "sds-dist-check-"));
try {
  const raw = execFileSync(binary, ["package", "--out", out, "--category", "Developer Tools", "--icon", "icon.png", "--json"], { encoding: "utf8" });
  const result = JSON.parse(raw);
  const checksumFile = path.join(out, "prompts.sha256");
  const recorded = fs.readFileSync(checksumFile, "utf8").trim();
  const want = result.promptChecksum + "  " + result.promptVersion;
  if (recorded !== want) {
    console.error("distribution checksum mismatch: " + recorded + " != " + want);
    process.exit(1);
  }
  console.log("distribution prompt identity OK: " + result.promptVersion + " " + result.promptChecksum);
} finally {
  fs.rmSync(out, { recursive: true, force: true });
}