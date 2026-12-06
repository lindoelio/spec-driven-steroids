// Mock adapter: returns a deterministic transcript without calling a model.
export async function runScenario(scenario) {
  return {
    id: scenario.id,
    transcript: [
      { role: "user", content: scenario.request },
      { role: "assistant", content: "Mock adapter: no model was called." }
    ],
    files: [],
    commands: []
  };
}
