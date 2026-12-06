#!/usr/bin/env node
/**
 * Reports the size of the canonical prompt tree. Advisory only: the budgets
 * are a design target, not a hard failure, until the eval harness measures
 * quality.
 */
import fs from "node:fs";
import path from "node:path";

const root = path.resolve(process.cwd(), "internal/assets/canonical");
const rows = [];

function walk(dir) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) walk(full);
    else if (entry.name.endsWith(".md")) {
      const text = fs.readFileSync(full, "utf8");
      rows.push({ file: path.relative(root, full), lines: text.split("\n").length, bytes: Buffer.byteLength(text) });
    }
  }
}

walk(root);
rows.sort((a, b) => b.lines - a.lines);
for (const row of rows) {
  console.log(String(row.lines).padStart(5) + " lines  " + String(row.bytes).padStart(7) + " B  " + row.file);
}
