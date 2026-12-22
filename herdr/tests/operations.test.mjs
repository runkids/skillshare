import { test } from "node:test";
import assert from "node:assert/strict";
import { operate } from "../skillshare/mods/skillshare/operations.js";
import { CONFLICTS, PREVIEW, RESOLVE, ABORT, METADATA_STAGES, METADATA_WRITE } from "../skillshare/mods/skillshare/model.js";

// A fake machine. `jobs` maps skillshare args (joined by spaces) to results, or to a list of
// results for repeated runs; `scripts` does the same for our scripts, keyed by the script.
// `calls` records what ran, in order.
function machine({ jobs = {}, scripts = {} } = {}) {
  const calls = [];
  const ok = { code: 0, stdout: "", stderr: "" };
  const take = (table, key) => {
    const v = table[key];
    return { ...ok, ...(Array.isArray(v) ? v.shift() : v) };
  };
  const io = {
    job: async (args) => { calls.push(args.join(" ")); return take(jobs, args.join(" ")); },
    run: async (args) => { calls.push(args.join(" ")); return take(jobs, args.join(" ")); },
    sh: async (script, args) => { calls.push(script); return take(scripts, script); },
    step: () => {},
  };
  return { io, calls };
}
const CONFLICT = { code: 1, stderr: "Pull stopped: both changed the same files" };
const UNMERGED = 'cd "$1" && git -c core.quotePath=false diff --name-only --diff-filter=U';

test("an update the audit blocks names the skill", async () => {
  const { io } = machine({ jobs: { "update figlens --json -g": { code: 1, stdout: JSON.stringify({ items: [{ name: "figlens", status: "security_blocked" }] }) } } });
  const r = await operate({ op: "update", updates: [{ kind: "skills", scope: "global", name: "figlens", label: "figlens" }] }, io);
  assert.deepEqual(r, { kind: "error", text: "Audit blocked figlens. Ask an agent to audit it before updating." });
});

test("an update that fails as a whole says why", async () => {
  const { io } = machine({ jobs: { "update figlens --json -g": { code: 1, stdout: JSON.stringify({ error: "no valid skills to update" }) } } });
  const r = await operate({ op: "update", updates: [{ kind: "skills", scope: "global", name: "figlens", label: "figlens" }] }, io);
  assert.deepEqual(r, { kind: "error", text: "no valid skills to update" });
});

test("an uninstall that fails says why", async () => {
  const error = "1 agent(s) failed to uninstall: tutor: permission denied";
  const { io } = machine({ jobs: { "uninstall agents tutor --json -g": { code: 1, stdout: JSON.stringify({ removed: [], failed: ["tutor"], error }) } } });
  const r = await operate({ op: "uninstall", item: { kind: "agents", scope: "global", rel: "tutor", label: "tutor" } }, io);
  assert.deepEqual(r, { kind: "error", text: error });
});

test("a project uninstall asks for JSON", async () => {
  const { io, calls } = machine({ jobs: { "uninstall a -p --force --json": { stdout: JSON.stringify({ removed: ["a"], failed: [] }) } } });
  const r = await operate({ op: "uninstall", project: "/p", item: { kind: "skills", scope: "project", rel: "a", label: "a" } }, io);
  assert.deepEqual([r.kind, calls], ["done", ["uninstall a -p --force --json"]]);
});

test("a failed sync of one scope leaves the next unsynced", async () => {
  const { io, calls } = machine({ jobs: { "sync --all --json -p": { code: 1, stderr: "hook conflict" } } });
  await operate({ op: "sync", scopes: ["project", "global"], project: "/p" }, io);
  assert.deepEqual(calls, ["sync --all --json -p"]);
});

test("a pull both sides changed undoes the merge and asks about each file", async () => {
  const { io, calls } = machine({
    jobs: { pull: CONFLICT },
    scripts: { [CONFLICTS]: { stdout: "skills/a/SKILL.md\n" }, [PREVIEW]: { stdout: "@@local skills/a/SKILL.md\nmine\n@@remote skills/a/SKILL.md\ntheirs\n" } },
  });
  const r = await operate({ op: "pull", repo: "/src" }, io);
  assert.deepEqual([r.kind, r.conflict.files, r.conflict.push, calls.includes(ABORT)], ["warn", ["skills/a/SKILL.md"], false, true]);
});

test("a pull where only skill records conflict merges them and syncs", async () => {
  const stages = '@@stage 1\n{"entries":{}}\n@@stage 2\n{"entries":{"a":{"source":"x"}}}\n@@stage 3\n{"entries":{"b":{"source":"y"}}}\n';
  const { io, calls } = machine({
    jobs: { pull: CONFLICT },
    scripts: { [CONFLICTS]: { stdout: ".metadata.json\n" }, [UNMERGED]: { stdout: ".metadata.json\n" }, [METADATA_STAGES]: { stdout: stages } },
  });
  const r = await operate({ op: "pull", repo: "/src" }, io);
  assert.deepEqual([r.kind, calls.filter((c) => c === METADATA_WRITE || c === RESOLVE || c.startsWith("sync"))], ["done", [METADATA_WRITE, RESOLVE, "sync --all --json -g"]]);
});

test("resolving after the remote moved asks again instead of guessing", async () => {
  const { io, calls } = machine({
    scripts: { [CONFLICTS]: { stdout: "skills/a/SKILL.md\nskills/b/SKILL.md\n" }, [PREVIEW]: { stdout: "" } },
  });
  const r = await operate({ op: "resolve", repo: "/src", push: true, choices: { "skills/a/SKILL.md": "local" } }, io);
  assert.deepEqual([r.kind, r.conflict?.files, calls.includes(RESOLVE)], ["warn", ["skills/a/SKILL.md", "skills/b/SKILL.md"], false]);
});

test("a panel update that fails says why", async () => {
  const { io, calls } = machine({ jobs: { "v0.31.0 0.30.3": { code: 1, stderr: "Release v0.31.0 has no panel update" } } });
  const r = await operate({ op: "panel", on: null, from: "0.30.3", to: "v0.31.0" }, io);
  assert.deepEqual([r, calls], [{ kind: "error", text: "Release v0.31.0 has no panel update" }, ["v0.31.0 0.30.3"]]);
});

const listed = (...rows) => ({ stdout: JSON.stringify(rows) });

test("disabling a skill says the next sync removes it", async () => {
  const { io, calls } = machine({ jobs: { "list --all --json -g": listed({ name: "archify", kind: "skill", relPath: "archify", disabled: true }) } });
  const r = await operate({ op: "toggle", action: "disable", item: { kind: "skills", scope: "global", path: "archify", label: "archify", disabled: false } }, io);
  assert.deepEqual([r, calls], [{ kind: "done", text: "Disabled archify. The next sync removes it from your targets." }, ["disable archify -g", "list --all --json -g"]]);
});

test("a toggle another pattern blocks says which file decides", async () => {
  const why = "could not enable drafts/idea: still disabled: another rule in .skillignore or .skillignore.local matches it — remove that rule to enable it";
  const { io, calls } = machine({ jobs: { "enable drafts/idea -g": { code: 1, stdout: `\n✗ ${why}\n` } } });
  const r = await operate({ op: "toggle", action: "enable", item: { kind: "skills", scope: "global", path: "drafts/idea", label: "idea", disabled: true } }, io);
  assert.deepEqual([r, calls], [{ kind: "error", text: why }, ["enable drafts/idea -g"]]);
});

test("with an older skillshare, a skill another pattern keeps disabled is not reported as enabled", async () => {
  const { io } = machine({ jobs: { "list --all --json -g": listed({ name: "idea", kind: "skill", relPath: "drafts/idea", disabled: true }) } });
  const r = await operate({ op: "toggle", action: "enable", item: { kind: "skills", scope: "global", path: "drafts/idea", label: "idea", disabled: true } }, io);
  assert.deepEqual(r, { kind: "error", text: "idea is still disabled: another pattern in .skillignore or .skillignore.local decides it. Edit that file." });
});

test("with an older skillshare, an agent another pattern keeps enabled is not reported as disabled", async () => {
  const { io } = machine({ jobs: { "list --all --json -p": listed({ name: "tutor.md", kind: "agent", relPath: "tutor.md" }) } });
  const r = await operate({ op: "toggle", action: "disable", project: "/w", item: { kind: "agents", scope: "project", path: "tutor.md", label: "tutor", disabled: false } }, io);
  assert.deepEqual(r, { kind: "error", text: "tutor is still enabled: another pattern in .agentignore or .agentignore.local decides it. Edit that file." });
});
