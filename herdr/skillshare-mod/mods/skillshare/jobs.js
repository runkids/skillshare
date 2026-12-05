// Runs skillshare on a machine: short reads as one exec, longer work as a detached job that is
// polled until it writes its exit code. No Herdr imports: main.js passes Herdr's exec and file
// reads in, and the tests pass real sh and fs.
import { START, START_SCRIPT, ALIVE, SWEEP, JOB_MINUTES, lastLine } from "./model.js";

// withShell(program) turns program(command, args, on), which rejects when the command can't
// start, into shell(args, on), which runs `sh args` on machine `on`. Windows has no sh on PATH,
// but Git for Windows' default install puts git there: `git --exec-path` prints
// <root>/<mingw64|ucrt64>/libexec/git-core, and <root>/bin/sh.exe sets up the MSYS PATH itself
// (usr/bin/sh.exe would find Windows' own find.exe). The shell that started is kept per machine;
// a failure is not, because the machine may only be unreachable for now.
export function withShell(program) {
  const shells = new Map();
  const gitShell = async (on) => {
    const git = await program("git", ["--exec-path"], on).catch(() => null);
    const m = /^([A-Za-z]:\/.*)\/[^/]+\/libexec\/git-core\/?$/.exec(git?.code === 0 ? git.stdout.trim().replace(/\\/g, "/") : "");
    return m ? `${m[1]}/bin/sh.exe` : null;
  };
  return async (args, on = null) => {
    const known = shells.get(on);
    if (known) return program(known, args, on);
    const run = async (sh) => { const r = await program(sh, args, on); shells.set(on, sh); return r; };
    return run("sh").catch(async (e) => {
      const sh = await gitShell(on);
      if (!sh) throw e;
      return run(sh);
    });
  };
}

// The most calls the runner has in flight on another machine. Herdr runs at most 16 execs at
// once on a machine and refuses the next ("`herdr.exec`: 16 execs are running already"); the 16
// are the machine's, shared with every mod and with Herdr's own spaces list, which keeps up to 12
// git runs going (6 places, two runs each). A load reads 16 resources at once, so without a cap
// it alone passes the limit. A call holds its slot only while Herdr runs it, not while a job runs.
export const AT_ONCE = 4;

// perMachine(n)(on, call) runs call() once fewer than n calls run on machine `on`, in the order
// the calls came, and settles as call() does.
function perMachine(n) {
  const machines = new Map();
  return (on, call) => new Promise((resolve, reject) => {
    if (!machines.has(on)) machines.set(on, { running: 0, waiting: [] });
    const m = machines.get(on);
    const next = () => { m.running--; const go = m.waiting.shift(); if (go) go(); };
    const go = () => {
      m.running++;
      const p = new Promise((r) => r(call()));
      p.then(resolve, reject);
      p.then(next, next);
    };
    if (m.running < n) go(); else m.waiting.push(go);
  });
}

// createRunner({ exec, readText }):
//   exec(script, args, on) runs `sh -c script` on machine `on` (null: this computer) and resolves
//     to { code, stdout, stderr }; it must not reject. Herdr stops an exec after 30 s.
//   readText(path, on) resolves to the file's text, or null when it can't be read.
// Every exec and read on another machine waits its turn for one of that machine's AT_ONCE slots.
// This computer's calls don't wait: the panel loads here without meeting the limit, and a cap
// would make that load slower.
// The returned runner:
//   sh(script, args, on): one exec of a script of ours.
//   run(args, { on, cwd }): one exec of `skillshare args` in cwd (home when null). Short reads only.
//   job(args, { on, cwd, script, sleep }): `skillshare args`, or with `script` a script of ours
//     given args, run detached. Resolves when it ends to { code, stdout, stderr }; a job that
//     dies without an exit code, or runs past JOB_MINUTES, resolves with code 1 and the reason.
//     `sleep(ms)` waits between polls (a Herdr view passes cx.sleep).
// The first job on each machine also removes job folders that a closed panel never collected.
export function createRunner({ exec, readText, pollMs = 500, aliveEvery = 10, budgetMs = JOB_MINUTES * 60 * 1000 }) {
  const swept = new Set(), slot = perMachine(AT_ONCE);
  const read = (path, on) => (on ? slot(on, () => readText(path, on)) : Promise.resolve().then(() => readText(path, on))).catch(() => null);
  const sh = (script, args = [], on = null) => (on ? slot(on, () => exec(script, args, on)) : exec(script, args, on));
  const run = (args, { on = null, cwd = null } = {}) =>
    sh('cd "$1" 2>/dev/null || cd; shift; exec skillshare "$@"', [cwd ?? "", ...args], on);

  async function job(args, { on = null, cwd = null, script = null, sleep }) {
    if (!swept.has(on ?? "")) { swept.add(on ?? ""); sh(SWEEP, [], on); }
    const s = script ? await sh(START_SCRIPT, [cwd ?? "", script, ...args], on) : await sh(START, [cwd ?? "", ...args], on);
    const d = s.stdout.trim();
    if (s.code !== 0 || !d) return { code: s.code || 1, stdout: "", stderr: s.stderr || "Could not start skillshare" };
    const done = async (result) => { sh('rm -rf "$1"', [d], on); return result; };
    const polls = Math.ceil(budgetMs / pollMs);
    for (let i = 1; i <= polls; i++) {
      await sleep(pollMs);
      const code = await read(`${d}/code`, on);
      if (code !== null && code.trim() !== "") {
        const [stdout, stderr] = await Promise.all([read(`${d}/out`, on), read(`${d}/err`, on)]);
        return done({ code: Number(code.trim()), stdout: stdout ?? "", stderr: stderr ?? "" });
      }
      // A job that was killed never writes its code, so check now and then that it still runs.
      if (i % aliveEvery === 0 && (await sh(ALIVE, [d], on)).code === 1) {
        const err = await read(`${d}/err`, on);
        return done({ code: 1, stdout: "", stderr: lastLine(err) || "skillshare stopped before it finished" });
      }
    }
    return { code: 1, stdout: "", stderr: `skillshare took longer than ${JOB_MINUTES} minutes` };
  }

  return { sh, run, job };
}
