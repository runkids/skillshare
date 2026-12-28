import { expect, it } from 'vitest';
import type { MemoryGuidanceTarget } from '../../api/memory';
import {
  affectedTargets,
  guidanceChange,
  guidanceFiles,
  guidanceRequest,
  guidanceRows,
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

it('shares a row between many files in one state, but not between files with a problem', () => {
  const targets: MemoryGuidanceTarget[] = [
    ...Array.from({ length: 6 }, (_, i) => ({
      name: `own${i}`,
      state: 'unconfigured' as const,
      file: `/${i}/AGENTS.md`,
    })),
    { name: 'a', state: 'broken', detail: 'not_synced', file: '/s/one/AGENTS.md' },
    { name: 'b', state: 'broken', detail: 'not_synced', file: '/s/two/AGENTS.md' },
    { name: 'c', state: 'broken', detail: 'modified', file: '/s/three/AGENTS.md' },
    { name: 'd', state: 'broken', detail: 'modified', file: '/s/four/AGENTS.md' },
  ];
  expect(
    guidanceRows(guidanceFiles(targets)).map((row) => [row.targets.length, row.files]),
  ).toEqual([
    [6, 6],
    [1, 1],
    [1, 1],
    [1, 1],
    [1, 1],
  ]);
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
