#!/usr/bin/env node
import fs from "node:fs";
import path from "node:path";
import { runScenario } from "./adapters/mock.mjs";

const root = path.resolve(process.cwd(), "evals");
const scenarioDir = path.join(root, "scenarios");
const args = process.argv.slice(2);
const listOnly = args.includes("--list");
const mock = args.includes("--mock") || args.length === 0;

function scenarios() {
  if (!fs.existsSync(scenarioDir)) return [];
  return fs.readdirSync(scenarioDir)
    .filter((name) => name.endsWith(".json"))
    .sort()
    .map((name) => {
      const file = path.join(scenarioDir, name);
      return { file, value: JSON.parse(fs.readFileSync(file, "utf8")) };
    });
}

if (listOnly) {
  for (const scenario of scenarios()) {
    console.log(scenario.value.id);
  }
  process.exit(0);
}

if (!mock) {
  console.error("No model adapter configured. Use --mock; real adapters are intentionally not prepared yet.");
  process.exit(2);
}

const results = [];
for (const scenario of scenarios()) {
  const result = await runScenario(scenario.value);
  results.push(result);
  console.log(`mock ${scenario.value.id}`);
}
fs.mkdirSync(path.join(root, "runs"), { recursive: true });
const output = path.join(root, "runs", "mock.json");
fs.writeFileSync(output, JSON.stringify({ mode: "mock", results }, null, 2) + "\n");
console.log(`wrote ${output}`);
