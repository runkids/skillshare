import { describe, expect, it } from 'vitest';
import type { SyncMatrixEntry, Target } from '../../api/client';
import {
  joinList,
  isValidPattern,
  liveEntry,
  mergeablePrefix,
  patternMatches,
  previewChange,
  previewReason,
  rowAction,
  searchEntries,
  suggestRules,
  targetHealth,
  targetSkipHints,
  targetWarning,
  togglePatterns,
} from './targetView';

const target = (over: Partial<Target>): Target => ({
  name: 'claude',
  path: '~/.claude/skills',
  mode: 'merge',
  targetNaming: 'flat',
  status: 'merged',
  linkedCount: 0,
  localCount: 0,
  include: [],
  exclude: [],
  expectedSkillCount: 0,
  missingSkillCount: 0,
  skillsEnabled: true,
  ...over,
});
const row = (
  skill: string,
  status: SyncMatrixEntry['status'],
  kind?: 'agent',
): SyncMatrixEntry => ({ skill, target: 'claude', status, reason: '', kind });

describe('targetHealth', () => {
  it('reports a replacement even when the physical count matches', () => {
    const changed = target({ linkedCount: 1, expectedSkillCount: 1, missingSkillCount: 1 });
    expect(targetHealth(changed)).toEqual({ state: 'pending', pending: 1 });
  });

  it('counts skills and agents the next sync would add', () => {
    expect(
      targetHealth(
        target({
          linkedCount: 45,
          expectedSkillCount: 48,
          missingSkillCount: 3,
          agentLinkedCount: 1,
          agentExpectedCount: 2,
        }),
      ),
    ).toEqual({ state: 'pending', pending: 4 });
  });

  it('reports a folder that has not been created yet separately from a problem', () => {
    expect([
      targetHealth(target({ status: 'not exist' })).state,
      targetHealth(target({ status: 'conflict' })).state,
    ]).toEqual(['missing', 'problem']);
  });

  it('reads "has files" as a problem in no mode: nothing linked yet for merge, files to move for symlink', () => {
    const states = [{}, { expectedSkillCount: 2, missingSkillCount: 2 }, { mode: 'symlink' }].map(
      (over) => targetHealth(target({ status: 'has files', ...over })).state,
    );
    expect(states).toEqual(['synced', 'pending', 'migrate']);
  });

  it('ignores the skills folder of a target with skills off, counting only its agents', () => {
    expect(
      targetHealth(
        target({
          skillsEnabled: false,
          status: 'not exist',
          expectedSkillCount: 9,
          missingSkillCount: 9,
          agentExpectedCount: 1,
        }),
      ),
    ).toEqual({ state: 'pending', pending: 1 });
  });
});

describe('previewReason', () => {
  const t = ((key: string, vars?: object) =>
    vars ? `${key} ${JSON.stringify(vars)}` : key) as never;
  it('credits a synced row to the include filter only when one is set', () => {
    expect([true, false].map((f) => previewReason(t, row('a', 'synced'), f))).toEqual([
      'targetDetail.reason.included',
      'targetDetail.reason.noFilter',
    ]);
  });
  it('explains an incompatible OpenCode agent separately from an ambiguous skill', () => {
    const entry = { ...row('a.md', 'skipped', 'agent'), reasonCode: 'sync_matrix.opencode_tools' };
    expect(previewReason(t, entry, false)).toBe('sync.skipped.openCodeTools');
  });
  it('says a skill skipped by the target naming rules is not synced, not that its variant is ambiguous', () => {
    const entry = { ...row('frontend__dev', 'skipped'), reasonCode: 'sync_matrix.naming' };
    expect(previewReason(t, entry, false)).toBe('sync.skipped.naming');
  });
  it('names the exclude pattern that skipped a row', () => {
    expect(previewReason(t, { ...row('a', 'excluded'), reason: 'old-*' }, true)).toBe(
      'targetDetail.reason.excluded {"pattern":"old-*"}',
    );
  });
});

describe('searchEntries', () => {
  it('matches part of a name in any case, and an agent by its name without the extension', () => {
    const rows = [
      row('frontend/React-Doctor', 'synced'),
      row('react.md', 'synced', 'agent'),
      row('archify', 'excluded'),
    ];
    expect(searchEntries(rows, ' react ').map((e) => e.skill)).toEqual([
      'frontend/React-Doctor',
      'react.md',
    ]);
    expect(searchEntries(rows, '.md')).toEqual([]);
  });
});

describe('togglePatterns', () => {
  it('round-trips a row that only syncs because of its own include', () => {
    const on = togglePatterns(row('scratch', 'not_included'), ['core-*'], []);
    expect(on).toEqual({ include: ['core-*', 'scratch'], exclude: [] });
    expect(togglePatterns(row('scratch', 'synced'), on!.include, on!.exclude)).toEqual({
      include: ['core-*'],
      exclude: [],
    });
  });

  it('excludes an agent by its name without the extension', () => {
    expect(togglePatterns(row('ux-critic.md', 'synced', 'agent'), [], [])).toEqual({
      include: [],
      exclude: ['ux-critic'],
    });
  });

  it('cannot re-include a row a wildcard excludes', () => {
    expect(togglePatterns(row('core-deprecated', 'excluded'), [], ['*-deprecated'])).toBeNull();
  });
});

describe('patternMatches', () => {
  it('matches * within a name, as the server does', () => {
    expect(patternMatches('*-experimental', 'search-experimental')).toBe(true);
  });

  it('does not let * cross a slash', () => {
    expect(patternMatches('team*', 'team/ui')).toBe(false);
  });

  it('matches ? as exactly one character', () => {
    expect(['ab', 'abc'].map((n) => patternMatches('a?', n))).toEqual([true, false]);
  });

  it('matches a character class and its negation', () => {
    expect(
      ['api', 'cli'].map((n) => [patternMatches('[a-b]*', n), patternMatches('[^a]*', n)]),
    ).toEqual([
      [true, false],
      [false, true],
    ]);
  });

  it('takes dots and other regex characters literally', () => {
    expect(patternMatches('a.b', 'axb')).toBe(false);
  });

  it('matches nothing for a malformed pattern', () => {
    expect(patternMatches('[abc', '[abc')).toBe(false);
  });

  it('matches nothing for a class whose range is out of order, as Go does', () => {
    expect(patternMatches('[z-a]', 'm')).toBe(false);
  });
});

describe('rowAction', () => {
  it('offers to exclude a synced row by name', () => {
    expect(rowAction(row('api', 'synced'), [], [])).toEqual({
      action: 'exclude',
      next: { include: [], exclude: ['api'] },
    });
  });

  it('offers to include a row no include matches', () => {
    expect(rowAction(row('api', 'not_included'), ['web-*'], [])?.action).toBe('include');
  });

  it('offers to drop an exclude that names the row', () => {
    expect(rowAction(row('api', 'excluded'), [], ['api'])?.action).toBe('unexclude');
  });

  it('offers nothing for a row a wildcard excludes', () => {
    expect(rowAction(row('api-x', 'excluded'), [], ['api-*'])).toBeNull();
  });
});

describe('previewChange', () => {
  it('counts the rows a rule change skipped and synced', () => {
    expect(
      previewChange(
        [row('a', 'synced'), row('b', 'excluded'), row('c', 'synced')],
        [row('a', 'excluded'), row('b', 'synced'), row('c', 'synced')],
      ),
    ).toEqual({ changed: ['a', 'b'], synced: 1, skipped: 1 });
  });

  it('ignores rows only one preview has', () => {
    expect(previewChange([], [row('a', 'synced')]).changed).toEqual([]);
  });
});

describe('joinList', () => {
  it('spaces the Chinese conjunction so it does not run into Latin names', () => {
    expect([
      joinList(['MCP', 'GEMINI.md'], 'zh-TW'),
      joinList(['MCP', '指令檔'], 'zh-TW'),
      joinList(['MCP', 'GEMINI.md'], 'en'),
    ]).toEqual(['MCP 與 GEMINI.md', 'MCP 與指令檔', 'MCP and GEMINI.md']);
  });
});

it('excludes an ambiguous physical candidate without changing other filters', () => {
  expect(togglePatterns(row('_repo__skills__codex__fix', 'skipped'), ['*fix'], ['old'])).toEqual({
    include: ['*fix'],
    exclude: ['old', '_repo__skills__codex__fix'],
  });
});
it('keeps diagnostic paths while localizing selection and naming warnings separately', () => {
  expect(
    targetWarning(
      'Target "codex": skipped ambiguous codex variant _repo/skills/codex/fix; use include/exclude or a target override to select one',
    ),
  ).toEqual({ key: 'sync.skipped.ambiguousVariant', path: '_repo/skills/codex/fix' });
  expect(
    targetWarning("Target 'codex': skipped broken because SKILL.md name could not be read: error"),
  ).toEqual({ key: 'sync.skipped.hintNaming', path: 'broken' });
  expect(
    targetWarning(
      "Target 'codex': skipped bar because its name and its full path name bar are both taken",
    ),
  ).toEqual({ key: 'sync.skipped.hintSharedName', path: 'bar' });
});

describe('targetSkipHints', () => {
  it('keeps ambiguity separate from naming', () => {
    expect(
      targetSkipHints(
        target({
          skippedSkillCount: 3,
          namingSkippedSkillCount: 1,
          selectionSkippedSkillCount: 2,
        }),
      ),
    ).toEqual(['sync.skipped.hintNaming', 'sync.skipped.hintSelection']);
    expect(
      targetSkipHints(
        target({ targetNaming: 'standard', skippedSkillCount: 2, selectionSkippedSkillCount: 2 }),
      ),
    ).toEqual(['sync.skipped.hintSelection']);
    expect(
      targetSkipHints(target({ skippedSkillCount: 1, sharedNameSkippedSkillCount: 1 })),
    ).toEqual(['sync.skipped.hintSharedName']);
  });
});

describe('mergeablePrefix', () => {
  const names = [
    'audit-demo-clean',
    'security__audit-demo-ci-release',
    'security__audit-demo-debug-exfil',
    'security__audit-demo-external-link',
    'skillshare',
  ];

  it('finds the longest start three or more exact rules share', () => {
    expect(mergeablePrefix(names.slice(0, 4), names)).toEqual({
      prefix: 'security__audit-demo-',
      count: 3,
      next: ['audit-demo-clean', 'security__audit-demo-*'],
    });
  });

  it('offers nothing when the pattern would also catch a row no rule names', () => {
    expect(mergeablePrefix(names.slice(1, 3).concat('security__audit-demo-old'), names)).toBeNull();
  });

  it('offers nothing when fewer than three share a start', () => {
    expect(mergeablePrefix(['team-a', 'team-b', 'other-c'], ['team-a', 'team-b'])).toBeNull();
  });

  it('leaves wildcard rules out', () => {
    expect(mergeablePrefix(['team-*', 'team-a', 'team-b'], ['team-a', 'team-b'])).toBeNull();
  });
});

describe('liveEntry', () => {
  it('excludes a row by the first exclude rule it matches', () => {
    expect(liveEntry(row('team-a', 'synced'), [], ['other', 'team-*'])).toMatchObject({
      status: 'excluded',
      reason: 'team-*',
    });
  });

  it('checks include before exclude', () => {
    expect(liveEntry(row('team-a', 'synced'), ['other'], ['team-a']).status).toBe('not_included');
  });

  it('syncs a row once its rule is gone', () => {
    expect(liveEntry(row('team-a', 'excluded'), [], []).status).toBe('synced');
  });

  it('keeps a row that declares its own targets', () => {
    expect(liveEntry(row('team-a', 'skill_target_mismatch'), [], []).status).toBe(
      'skill_target_mismatch',
    );
  });
});

describe('isValidPattern', () => {
  it('accepts names and wildcards', () => {
    expect(['team-a', 'team-*', 'a?c', '[ab]*'].every(isValidPattern)).toBe(true);
  });

  it('rejects an unclosed class or a trailing escape', () => {
    expect(['team-[', 'a\\'].some(isValidPattern)).toBe(false);
  });
});

describe('suggestRules', () => {
  const names = ['eslint-config', 'team-a', 'team-b'];

  it('offers a pattern for a start two or more names share, then the names', () => {
    expect(suggestRules('team', names, []).map((s) => s.value)).toEqual([
      'team*',
      'team-a',
      'team-b',
    ]);
  });

  it('leaves out rules already there', () => {
    expect(suggestRules('team', names, ['team*', 'team-a']).map((s) => s.value)).toEqual([
      'team-b',
    ]);
  });
});
