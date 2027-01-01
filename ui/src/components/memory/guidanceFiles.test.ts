import { expect, it } from 'vitest';
import type { MemoryGuidanceTarget } from '../../api/memory';
import {
  affectedTargets,
  alsoRead,
  guidanceChange,
  guidanceFiles,
  guidanceRequest,
  guidanceSummary,
  settledWay,
} from './guidanceFiles';

const shared: MemoryGuidanceTarget[] = [
  { name: 'claude', state: 'configured', mode: 'passive', file: '/s/AGENTS.md' },
  { name: 'codex', state: 'configured', mode: 'passive', file: '/s/AGENTS.md' },
  { name: 'gemini', state: 'unconfigured', file: '/g/GEMINI.md' },
];

it('changes every target of a file together, and leaves the files nobody picked alone', () => {
  const [agents, gemini] = guidanceFiles(shared);
  const changes = [
    guidanceChange(agents, 'active', true, false),
    guidanceChange(gemini, 'active', false, false),
  ];
  expect(guidanceRequest(changes)).toEqual({
    targets: ['claude', 'codex'],
    modes: { claude: 'active', codex: 'active' },
    remove: [],
  });
});

it('removes rather than changes a file that is both picked and removed', () => {
  const [agents] = guidanceFiles(shared);
  expect(guidanceRequest([guidanceChange(agents, 'active', true, true)])).toEqual({
    targets: [],
    modes: {},
    remove: ['claude', 'codex'],
  });
});

it('keeps how a connected file saves until another way is chosen', () => {
  const [agents] = guidanceFiles(shared);
  const old = { ...agents, state: 'outdated' as const, mode: 'active' as const };
  expect(guidanceChange(old, null, true, false)).toMatchObject({ step: 'update', way: 'active' });
  expect(guidanceChange(old, 'passive', true, false)).toMatchObject({ step: 'mode' });
  expect(guidanceChange(agents, null, true, false).step).toBeNull();
});

it('shares a row between files in one state, but not between files with a problem', () => {
  const targets: MemoryGuidanceTarget[] = [
    { name: 'own1', state: 'unconfigured', file: '/1/AGENTS.md' },
    { name: 'own2', state: 'unconfigured', file: '/2/AGENTS.md' },
    { name: 'old1', state: 'outdated', mode: 'active', file: '/3/AGENTS.md' },
    { name: 'old2', state: 'outdated', mode: 'passive', file: '/4/AGENTS.md' },
    { name: 'a', state: 'broken', detail: 'not_synced', file: '/s/one/AGENTS.md' },
    { name: 'b', state: 'broken', detail: 'modified', file: '/s/two/AGENTS.md' },
  ];
  expect(guidanceSummary(targets).open.map((row) => row.targets)).toEqual([
    ['a'],
    ['b'],
    ['old1', 'old2'],
    ['own1', 'own2'],
  ]);
});

it('groups the targets that are set up by how they save', () => {
  const targets: MemoryGuidanceTarget[] = [
    { name: 'claude', state: 'configured', mode: 'active', file: '/1/CLAUDE.md' },
    { name: 'codex', state: 'configured', mode: 'passive', file: '/2/AGENTS.md' },
    { name: 'pi', state: 'configured', mode: 'active', file: '/3/AGENTS.md' },
  ];
  expect(guidanceSummary(targets).configured.map((row) => [row.mode, row.targets])).toEqual([
    ['active', ['claude', 'pi']],
    ['passive', ['codex']],
  ]);
});

it('counts older guidance as read, and a file nobody connected as no problem', () => {
  expect(
    guidanceSummary([
      ...shared,
      { name: 'zed', state: 'outdated', mode: 'active', file: '/z/AGENTS.md' },
      { name: 'pi', state: 'broken', detail: 'not_synced', file: '/p/AGENTS.md' },
    ]),
  ).toMatchObject({ reading: ['claude', 'codex', 'zed'], total: 5, attention: 2 });
});

it('leaves out a tool that is not a target until it has guidance', () => {
  const rider_path = '~/.agents/skills';
  const summary = guidanceSummary([
    ...shared.slice(0, 2),
    { name: 'zed', rider_path, state: 'unconfigured', file: '/z/AGENTS.md' },
    { name: 'amp', rider_path, state: 'broken', detail: 'unsupported', file: '/a/AGENTS.md' },
    { name: 'grok', rider_path, state: 'outdated', mode: 'passive', file: '/k/AGENTS.md' },
  ]);
  expect(summary).toMatchObject({ reading: ['claude', 'codex', 'grok'], total: 3 });
  expect(summary.open.map((row) => row.targets)).toEqual([['grok']]);
});

it('treats a file as a target’s as soon as one target reads it', () => {
  const [file] = guidanceFiles([
    { name: 'zed', rider_path: '~/.agents/skills', state: 'unconfigured', file: '/s/AGENTS.md' },
    { name: 'codex', state: 'unconfigured', file: '/s/AGENTS.md' },
  ]);
  expect(file.riderPath).toBeUndefined();
});

it('counts a target that reads a changed file another way among the affected ones, once', () => {
  const [, gemini] = guidanceFiles(shared);
  const warnings = [
    { code: 'also_read_by', path: '/g/GEMINI.md', targets: ['claude', 'gemini'] },
    { code: 'also_read_by', path: '/other.md', targets: ['codex'] },
  ];
  expect(affectedTargets([guidanceChange(gemini, null, true, false)], warnings)).toEqual([
    'gemini',
    'claude',
  ]);
});

const mixed: MemoryGuidanceTarget = {
  name: 'pi',
  state: 'broken',
  detail: 'mixed_modes',
  file: '/p/AGENTS.md',
  blocks: [
    { file: '/p/AGENTS.md', mode: 'active' },
    { file: '/s/AGENTS.md', mode: 'passive' },
  ],
};

it('settles a target told two things on what the most targets are told', () => {
  const files = guidanceFiles([mixed, ...shared]);
  expect(settledWay(files[0], files)).toBe('passive');
});

it('counts the readers of a shared file only when settling changes that file', () => {
  const [pi] = guidanceFiles([mixed]);
  const warnings = [{ code: 'also_read_by', path: '/s/AGENTS.md', targets: ['claude', 'codex'] }];
  expect(alsoRead(guidanceChange(pi, 'active', true, false), warnings)).toEqual([
    'claude',
    'codex',
  ]);
  expect(alsoRead(guidanceChange(pi, 'passive', true, false), warnings)).toEqual([]);
});
