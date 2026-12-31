import { describe, expect, it } from 'vitest';
import type { HookBinding, HookEntry } from '../../api/hooks';
import type { HookCatalog } from './hookCatalog';
import {
  attachScript,
  blankDraft,
  filesMissing,
  firstMissing,
  readAnswer,
  removeScript,
  renameScript,
  toDraft,
  toEntry,
  type Draft,
  type DraftContext,
} from './hookDraft';

const events = (names: string, unit: 'seconds' | 'milliseconds' = 'seconds') => ({
  timeoutUnit: unit,
  events: names.split(' ').map((name) => ({ name, description: '', matcher: true })),
});
const same = 'SessionStart UserPromptSubmit PreToolUse PostToolUse Stop PreCompact SessionEnd';
const catalog: HookCatalog = {
  claude: events(`${same} Notification PostToolUseFailure`),
  codex: events(`${same} Interrupt`),
  gemini: events(
    'SessionStart BeforeAgent BeforeTool AfterTool AfterAgent PreCompress SessionEnd',
    'milliseconds',
  ),
  copilot: events(
    'sessionStart userPromptSubmitted preToolUse postToolUse agentStop preCompact sessionEnd',
  ),
  cursor: events(
    'sessionStart beforeSubmitPrompt preToolUse postToolUse stop preCompact sessionEnd beforeShellExecution',
  ),
  droid: events(same),
  qwen: events(same),
  muse: events(same),
  antigravity: events('SessionStart PreToolUse PostToolUse Stop PreInvocation'),
};
const ctx: DraftContext = { catalog, accounts: { 'codex-2': 'codex', 'claude-work': 'claude' } };

const json = (text: string) => JSON.parse(text) as HookEntry;
const group = (command: string, matcher?: string, extra?: object) => [
  { ...(matcher && { matcher }), hooks: [{ type: 'command', command, ...extra }] },
];
const bind = (events: Record<string, unknown>, rest?: HookBinding): HookBinding => ({
  events,
  ...rest,
});

/** Shapes taken from the demo home, the other hooks tests and `internal/hooks/*_test.go`. */
const fixtures: Record<string, HookEntry> = {
  'format-on-edit': {
    description: 'Format',
    bindings: {
      claude: bind(
        { PostToolUse: group('sh {files}/format.sh', 'Edit|Write', { timeout: 30 }) },
        { files: { 'format.sh': 'x\n' } },
      ),
      codex: bind({ Stop: group('make fmt') }),
    },
  },
  'guard-push': {
    bindings: { claude: bind({ PreToolUse: group('guard-push', 'Bash') }) },
  },
  'log-prompt': {
    bindings: {
      codex: bind({ UserPromptSubmit: group('log-prompt') }),
      gemini: bind({ BeforeAgent: group('log-prompt') }),
    },
  },
  'no-wip': {
    bindings: { git: { commands: { 'no-wip': { command: 'check-wip', events: ['pre-commit'] } } } },
  },
  'lint-api': { bindings: { claude: bind({ PostToolUse: group('make lint', 'Edit|Write') }) } },
  'pi code': { bindings: { pi: { code: 'export default function () {}\n' } } },
  'opencode code': { bindings: { opencode: { code: 'export const Demo = async () => ({})\n' } } },
  'git parallel with files': {
    bindings: {
      git: {
        commands: {
          'tool.check': {
            command: '{files}/check.sh',
            events: ['pre-push', 'pre-commit'],
            parallel: false,
          },
        },
        files: { 'check.sh': '#!/bin/sh\n' },
        filesFrom: { 'check.sh': 'scripts/check.sh' },
      },
    },
  },
  'matcher spelled the other way': {
    enabled: false,
    bindings: { claude: bind({ PostToolUse: group('fmt', 'Write|Edit') }) },
  },
  'matcher by name': {
    bindings: {
      claude: bind({ PreToolUse: group('echo guard', 'mcp__github__.*', { timeout: 5 }) }),
    },
  },
  'extra handler fields': {
    bindings: {
      claude: bind({ Stop: group('notify', undefined, { statusMessage: 'Working', async: true }) }),
    },
  },
  'factory spelling': { bindings: { factory: bind({ Stop: group('a') }) } },
  'account key': { bindings: { 'codex-2': bind({ Stop: group('a') }) } },
  'gemini milliseconds': {
    bindings: { gemini: bind({ BeforeTool: group('a', 'run_shell_command', { timeout: 5000 }) }) },
  },
  'cursor flat matcher': {
    bindings: { cursor: bind({ preToolUse: [{ command: 'a', matcher: 'Shell' }] }) },
  },
  'copilot bash': {
    bindings: {
      copilot: bind({ preToolUse: [{ type: 'command', bash: 'echo copilot', timeoutSec: 10 }] }),
    },
  },
  'antigravity flat stop': {
    bindings: { antigravity: bind({ Stop: [{ command: 'echo stop' }] }) },
  },
  'echo of the token with files': {
    bindings: { claude: bind({ Stop: group('echo {files}') }, { files: { 'a.sh': 'a' } }) },
  },
  'codex shell': {
    bindings: { codex: bind({ PreToolUse: group('echo codex', 'shell', { timeout: 5 }) }) },
  },
  'qwen Shell': { bindings: { qwen: bind({ PreToolUse: group('echo qwen', 'Shell') }) } },
  // Shapes the form has no way to show in full.
  'unknown key on the entry': {
    later: 1,
    bindings: { claude: bind({ Stop: group('a') }) },
  } as HookEntry,
  'unknown key on the binding': {
    bindings: { claude: bind({ Stop: group('a') }, { later: 1 } as HookBinding) },
  },
  'unknown key on the group': {
    bindings: {
      claude: bind({ Stop: [{ later: 1, hooks: [{ type: 'command', command: 'a' }] }] }),
    },
  },
  'unknown key on the command': {
    bindings: { claude: bind({ Stop: group('a', undefined, { later: 1 }) }) },
  },
  'cursor shell event with files': {
    bindings: {
      cursor: bind(
        { beforeShellExecution: [{ command: './guard.sh' }] },
        { files: { 'guard.sh': '#!/bin/sh\n' } },
      ),
    },
  },
  'antigravity group and flat': {
    bindings: {
      antigravity: bind({
        PreToolUse: group('echo agy', 'run_command', { timeout: 10 }),
        Stop: [{ command: 'echo stop' }],
      }),
    },
  },
  'echo of the token without files': json(
    '{"bindings":{"claude":{"events":{"Stop":[{"hooks":[{"type":"command","command":"echo {files}"}]}]}}}}',
  ),
  'kiro space': json('{"bindings":{"kiro space":{"events":{}}}}'),
  'empty bindings': json('{"bindings":{},"runtime":"node"}'),
  'empty code Agent': json('{"bindings":{"amp":{}}}'),
  'empty moment': json('{"bindings":{"claude":{"events":{"Stop":[]}}}}'),
  'no hooks in group': json(
    '{"bindings":{"claude":{"events":{"PreToolUse":[{"matcher":"Bash"}]}}}}',
  ),
  'command code': json('{"bindings":{"claude":{"code":"x"}}}'),
  'unknown event': json(
    '{"bindings":{"claude":{"events":{"Stopp":[{"hooks":[{"type":"command","command":"a"}]}]}}}}',
  ),
  'other event': json(
    '{"bindings":{"cursor":{"events":{"beforeShellExecution":[{"command":"a"}]}}}}',
  ),
  'two groups': {
    bindings: { claude: bind({ Stop: [...group('a'), ...group('a')] }) },
  },
  'two handlers': {
    bindings: {
      claude: bind({
        Stop: [
          {
            hooks: [
              { type: 'command', command: 'a' },
              { type: 'command', command: 'b' },
            ],
          },
        ],
      }),
    },
  },
  'prompt handler': {
    bindings: { copilot: bind({ preToolUse: [{ type: 'prompt', prompt: 'x' }] }) },
  },
  'no command': { bindings: { copilot: bind({ preToolUse: [{ type: 'command' }] }) } },
  'conditional handler': {
    bindings: { claude: bind({ PreToolUse: group('a', 'Bash', { if: 'Bash(git *)' }) }) },
  },
  'both shells': {
    bindings: { copilot: bind({ preToolUse: [{ bash: 'a', powershell: 'b' }] }) },
  },
  'matcher on a reply': { bindings: { claude: bind({ Stop: group('a', 'system') }) } },
  'commands differ': {
    bindings: { claude: bind({ Stop: group('a') }), codex: bind({ Stop: group('b') }) },
  },
  'files differ': {
    bindings: {
      claude: bind({ Stop: group('a') }, { files: { 'a.sh': '1' } }),
      codex: bind({ Stop: group('a') }, { files: { 'a.sh': '2' } }),
    },
  },
  'tools differ': {
    bindings: {
      claude: bind({ PreToolUse: group('a', 'Bash') }),
      codex: bind({ PreToolUse: group('a', 'apply_patch') }),
    },
  },
  'negative timeout': {
    bindings: { claude: bind({ Stop: group('a', undefined, { timeout: -1 }) }) },
  },
  'droid twice': {
    bindings: { droid: bind({ Stop: group('a') }), factory: bind({ Stop: group('a') }) },
  },
  'code file': { bindings: { pi: { codeFile: 'pi.ts', code: 'x' } } },
  'code package': { bindings: { opencode: { package: { 'index.ts': 'x' } } } },
  'mixed kinds': {
    bindings: { claude: bind({ Stop: group('a') }), pi: { code: 'x' } },
  },
  'two code Agents': { bindings: { pi: { code: 'x' }, omp: { code: 'x' } } },
  'two git commands': {
    bindings: {
      git: {
        commands: {
          a: { command: 'a', events: ['pre-commit'] },
          b: { command: 'b', events: ['pre-commit'] },
        },
      },
    },
  },
  'other git event': {
    bindings: { git: { commands: { a: { command: 'a', events: ['post-commit'] } } } },
  },
};

const read = (name: string) => {
  const entry = fixtures[name];
  const draft = toDraft(ctx, name, entry);
  if (!draft) throw new Error(`${name} has no draft`);
  return { entry, draft };
};

/** Paths that differ between two entries. */
function changedPaths(a: unknown, b: unknown, at = ''): string[] {
  if (JSON.stringify(a) === JSON.stringify(b)) return [];
  if (!a || !b || typeof a !== 'object' || typeof b !== 'object') return [at];
  const left = a as Record<string, unknown>;
  const right = b as Record<string, unknown>;
  return [...new Set([...Object.keys(left), ...Object.keys(right)])].flatMap((k) =>
    changedPaths(left[k], right[k], at ? `${at}.${k}` : k),
  );
}
const edit = (name: string, patch: (d: Draft) => Partial<Draft>) => {
  const { entry, draft } = read(name);
  const next = toEntry(ctx, { ...draft, ...patch(draft) }, { entry, draft });
  return { next, paths: changedPaths(entry, next) };
};

describe('hook draft', () => {
  it.each(Object.entries(fixtures))('gives %s back untouched or not at all', (name, entry) => {
    const before = structuredClone(entry);
    const draft = toDraft(ctx, name, entry);
    if (draft) expect(toEntry(ctx, draft, { entry, draft })).toEqual(before);
    expect(entry).toEqual(before);
  });

  it.each([
    'guard-push',
    'log-prompt',
    'no-wip',
    'lint-api',
    'pi code',
    'git parallel with files',
    'matcher spelled the other way',
    'matcher by name',
    'extra handler fields',
    'factory spelling',
    'account key',
    'gemini milliseconds',
    'cursor flat matcher',
    'copilot bash',
    'antigravity flat stop',
  ])('can edit %s', (name) => {
    expect(toDraft(ctx, name, fixtures[name])).not.toBeNull();
  });

  it.each([
    'format-on-edit',
    'echo of the token without files',
    'cursor shell event with files',
    'antigravity group and flat',
    'kiro space',
    'empty bindings',
    'empty code Agent',
    'empty moment',
    'no hooks in group',
    'command code',
    'unknown event',
    'other event',
    'two groups',
    'two handlers',
    'prompt handler',
    'no command',
    'conditional handler',
    'both shells',
    'matcher on a reply',
    'commands differ',
    'files differ',
    'tools differ',
    'negative timeout',
    'droid twice',
    'code file',
    'code package',
    'mixed kinds',
    'two code Agents',
    'two git commands',
    'other git event',
  ])('leaves %s to the full editor', (name) => {
    expect(toDraft(ctx, name, fixtures[name])).toBeNull();
  });

  const draftable = Object.keys(fixtures).filter((name) => toDraft(ctx, name, fixtures[name]));

  it.each(draftable)('changes only the note of %s', (name) => {
    expect(edit(name, () => ({ note: 'n' })).paths).toEqual(['description']);
  });

  it.each(draftable)('changes only the command of %s', (name) => {
    const { paths } = edit(name, (d) => ({ command: `${d.command} b` }));
    expect(paths.length).toBeGreaterThan(0);
    expect(paths.filter((p) => !/\.(command|bash|code)$/.test(p))).toEqual([]);
  });

  it.each(draftable.filter((name) => read(name).draft.kind === 'talk'))(
    'changes only the time limit of %s',
    (name) => {
      const { paths } = edit(name, () => ({ timeout: '9' }));
      expect(paths.length).toBeGreaterThan(0);
      expect(paths.filter((p) => !/\.(timeout|timeoutSec)$/.test(p))).toEqual([]);
    },
  );

  it('writes the command where the entry had it', () => {
    expect(edit('factory spelling', () => ({ command: 'b' })).paths).toEqual([
      'bindings.factory.events.Stop.0.hooks.0.command',
    ]);
    expect(edit('git parallel with files', () => ({ command: 'b' })).paths).toEqual([
      'bindings.git.commands.tool.check.command',
    ]);
  });

  it('changes only the time limit, in the unit of the Agent', () => {
    const { next, paths } = edit('gemini milliseconds', () => ({ timeout: '7' }));
    expect(paths).toEqual(['bindings.gemini.events.BeforeTool.0.hooks.0.timeout']);
    expect(next.bindings.gemini.events).toEqual({
      BeforeTool: group('a', 'run_shell_command', { timeout: 7000 }),
    });
    expect(edit('copilot bash', () => ({ timeout: '3' })).paths).toEqual([
      'bindings.copilot.events.preToolUse.0.timeoutSec',
    ]);
  });

  it('writes the matcher of a flat Agent on its own command', () => {
    const { next } = edit('cursor flat matcher', () => ({ tools: ['read'] }));
    expect(next.bindings.cursor.events).toEqual({
      preToolUse: [{ command: 'a', matcher: 'Read' }],
    });
  });

  it('keeps the other moments when one is added', () => {
    const { next } = edit('extra handler fields', (d) => ({
      at: { claude: [...d.at.claude, 'start'] },
    }));
    expect(next.bindings.claude.events).toEqual({
      ...fixtures['extra handler fields'].bindings.claude.events,
      SessionStart: group('notify', undefined, { statusMessage: 'Working', async: true }),
    });
  });

  it('gives a newly ticked Agent the scripts and leaves the others alone', () => {
    const { next } = edit('echo of the token with files', (d) => ({
      at: { ...d.at, codex: ['stop'] },
    }));
    expect(next.bindings.claude).toBe(fixtures['echo of the token with files'].bindings.claude);
    expect(next.bindings.codex).toEqual({
      events: { Stop: group('echo {files}') },
      files: { 'a.sh': 'a' },
    });
  });

  it('keeps where a script was read from until its text changes', () => {
    const changed = edit('git parallel with files', (d) => ({
      files: d.files.map((f) => ({ ...f, content: 'new' })),
    }));
    expect(changed.next.bindings.git.filesFrom).toBeUndefined();
    const added = edit('git parallel with files', (d) => ({
      files: [...d.files, { id: 'b', name: 'b.sh', content: 'b' }],
    }));
    expect(added.next.bindings.git.filesFrom).toEqual({ 'check.sh': 'scripts/check.sh' });
  });
});

describe('scripts', () => {
  it('fills an empty command and follows a rename', () => {
    const attached = { ...blankDraft(), ...attachScript(blankDraft()) };
    expect(attached.command).toBe('sh {files}/check.sh');
    const { id } = attached.files[0];
    expect(renameScript(attached, id, 'a.sh').command).toBe('sh {files}/a.sh');
    expect(removeScript(attached, id).command).toBe('');
  });

  it('leaves a command that was typed alone', () => {
    const typed = { ...blankDraft(), command: 'make' };
    const attached = { ...typed, ...attachScript(typed) };
    const { id } = attached.files[0];
    expect(renameScript(attached, id, 'a.sh').command).toBe('make');
    expect(removeScript(attached, id).command).toBe('make');
  });

  it('stops a save that names scripts the hook does not have', () => {
    const d = { ...blankDraft(), command: 'sh {files}/a.sh', at: { claude: ['stop'] } };
    expect(filesMissing(d)).toBe(true);
    expect(firstMissing(ctx, d, [])).toBe('files');
  });
});

describe('AI answer', () => {
  const answer = (value: object) => `Here.\n\`\`\`json\n${JSON.stringify(value)}\n\`\`\``;

  it('keeps a script inside the hook and drops what it cannot offer', () => {
    const got = readAnswer(
      ctx,
      answer({
        name: 'Run Tests',
        command: 'sh {files}/t.sh',
        when: ['post', 'never'],
        files: [{ name: '../../t.sh', content: 'x' }],
      }),
      ['claude'],
    );
    expect(got).toMatchObject({
      name: 'run-tests',
      when: ['post'],
      files: [{ name: 't.sh', content: 'x' }],
    });
  });

  it('takes a code file for a code Agent, which has no moments to pick', () => {
    expect(readAnswer(ctx, answer({ name: 'a', code: 'export default 1' }), ['pi'])).toMatchObject({
      command: 'export default 1',
      when: [],
    });
    const d = {
      ...blankDraft(),
      kind: 'code' as const,
      name: 'a',
      command: 'x',
      at: { pi: ['plugin'] },
    };
    expect(firstMissing(ctx, d, [])).toBeUndefined();
  });

  it('finds the JSON after a block in another language', () => {
    const reply = `First run:\n\`\`\`bash\necho '{ "x" }'\n\`\`\`\nThen:\n${answer({ name: 'a', command: 'ls' })}`;
    expect(readAnswer(ctx, reply, ['claude'])).toMatchObject({ command: 'ls' });
  });

  it('says why an answer cannot be used', () => {
    expect(readAnswer(ctx, 'Write me a hook.', ['claude'])).toBe('prompt');
    expect(readAnswer(ctx, 'no idea', ['claude'])).toBe('json');
    expect(readAnswer(ctx, answer({ name: 'a' }), ['claude'])).toBe('noCommand');
    expect(readAnswer(ctx, answer({ name: 'a' }), ['pi'])).toBe('noCode');
  });
});
