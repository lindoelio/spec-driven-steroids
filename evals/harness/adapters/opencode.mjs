// Real adapter: runs one scenario with the OpenCode CLI and the requested
// model. The CLI is the same host the skills ship to, so this exercises the
// prompts and tools, not a simulated transcript.
import { spawnSync } from "node:child_process";

export function runScenario(scenario, options) {
  const args = [
    "run",
    "--model", options.model,
    "--format", "json",
    "--auto"
  ];
  if (options.sessionID) {
    args.push("--session", options.sessionID);
  } else {
    args.push("--archived", "--title", `eval ${scenario.id}`);
  }
  args.push(options.prompt);
  const started = Date.now();
  const result = spawnSync("opencode", args, {
    cwd: options.workdir,
    encoding: "utf8",
    timeout: options.timeoutMs ?? 900000,
    env: { ...process.env }
  });
  const events = [];
  for (const line of (result.stdout || "").split("\n")) {
    const trimmed = line.trim();
    if (!trimmed.startsWith("{")) continue;
    try { events.push(JSON.parse(trimmed)); } catch { /* ignore partial lines */ }
  }
  const text = events
    .filter((event) => event.type === "text" && event.part?.text)
    .map((event) => event.part.text)
    .join("\n");
  const tools = events
    .filter((event) => event.type === "tool")
    .map((event) => event.part?.tool ?? event.part?.name ?? "tool");
  let tokens = 0;
  let cost = 0;
  for (const event of events) {
    if (event.type !== "step_finish") continue;
    const usage = event.part?.tokens ?? {};
    tokens += (usage.input ?? 0) + (usage.output ?? 0);
    cost += event.part?.cost ?? 0;
  }
  const sessionID = events.find((event) => event.sessionID)?.sessionID ?? options.sessionID ?? "";
  return {
    sessionID,
    exitCode: result.status,
    signal: result.signal,
    stderr: (result.stderr || "").slice(-4000),
    text,
    tools,
    tokens,
    cost,
    wallTimeMs: Date.now() - started,
    events
  };
}