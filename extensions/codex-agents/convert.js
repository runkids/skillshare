#!/usr/bin/env node
const { block, convert } = require("./md-toml");

// Claude-specific model aliases and IDs cannot be resolved by Codex; omitting
// `model` lets Codex fall back to the session's default model.
const CLAUDE_MODELS = new Set(["inherit", "opus", "sonnet", "haiku", "fable"]);

function resolveModel(raw) {
  const model = (raw || "").trim();
  if (!model) return undefined;
  const lower = model.toLowerCase();
  if (CLAUDE_MODELS.has(lower) || lower.startsWith("claude-")) {
    return undefined;
  }
  return model;
}

convert(({ body, frontmatter, stem }) => {
  const name = (frontmatter.name || stem).trim();
  const description = (frontmatter.description || "").trim();
  const developerInstructions = body.trim();

  if (!name) {
    throw new Error(
      "codex-agents: missing required field 'name' (Codex custom agents require name)"
    );
  }
  if (!description) {
    throw new Error(
      "codex-agents: missing required frontmatter 'description' (Codex custom agents require description)"
    );
  }
  if (!developerInstructions) {
    throw new Error(
      "codex-agents: missing required markdown body (Codex custom agents require developer_instructions)"
    );
  }

  return {
    name,
    description,
    model: resolveModel(frontmatter.model),
    developer_instructions: block(developerInstructions),
  };
});
