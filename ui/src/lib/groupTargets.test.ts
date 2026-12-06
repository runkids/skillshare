import { describe, expect, it } from 'vitest';
import type { Skill, SyncMatrixEntry } from '../api/client';
import { groupTargets, limitedSkills } from './groupTargets';

const skill = (flatName: string): Skill => ({
  name: flatName,
  kind: 'skill',
  flatName,
  relPath: flatName,
  sourcePath: '',
  isInRepo: false,
});
const row = (
  skill: string,
  target: string,
  status: SyncMatrixEntry['status'],
  reason = '',
): SyncMatrixEntry => ({ skill, target, status, reason });

describe('groupTargets', () => {
  const items = [skill('a'), skill('b')];

  it('counts what each target gets, in name order whatever their state', () => {
    const rows = groupTargets(items, [
      row('a', 'claude', 'synced'),
      row('b', 'claude', 'synced'),
      row('a', 'universal', 'synced'),
      row('b', 'universal', 'excluded', 'b'),
      row('a', 'cursor', 'excluded', 'a'),
      row('b', 'cursor', 'not_included'),
      row('a', 'amp', 'synced'),
      row('b', 'amp', 'synced'),
      row('other', 'amp', 'excluded', 'other'),
    ]);

    expect(rows).toEqual([
      { target: 'amp', on: 2, total: 2, open: 2 },
      { target: 'claude', on: 2, total: 2, open: 2 },
      { target: 'cursor', on: 0, total: 2, open: 2 },
      { target: 'universal', on: 1, total: 2, open: 2 },
    ]);
  });

  it('counts a symlink-mode target as on and locked, and leaves out skills-off and project targets', () => {
    const symlink = {
      ...row('a', 'linked', 'na', 'symlink mode — filters not applicable'),
      reasonCode: 'sync_matrix.symlink_filters_not_applicable',
    };
    const rows = groupTargets(items, [
      row('a', 'off', 'na', 'skills off for this target'),
      symlink,
      { ...symlink, skill: 'b' },
      row('a', 'app@claude', 'synced'),
      row('a', 'claude', 'synced'),
      { ...row('a', 'codex', 'excluded', 'a'), kind: 'agent' },
    ]);

    expect(rows).toEqual([
      { target: 'claude', on: 1, total: 1, open: 1 },
      { target: 'linked', on: 2, total: 2, open: 2, locked: 'symlink' },
    ]);
  });

  // Like the switch on a skill's page: only its own targets field can send it there. The count still
  // says how many get it, as the row logos do; `open` is what a switch can change.
  it('locks a target every skill keeps out with its targets field, and counts a partly limited one in full', () => {
    const rows = groupTargets(items, [
      row('a', 'claude', 'skill_target_mismatch', 'cursor'),
      row('b', 'claude', 'skill_target_mismatch', 'cursor'),
      row('a', 'cursor', 'synced'),
      row('b', 'cursor', 'skill_target_mismatch', 'amp'),
    ]);

    expect(rows).toEqual([
      { target: 'claude', on: 0, total: 2, open: 0, locked: 'targets' },
      { target: 'cursor', on: 1, total: 2, open: 1 },
    ]);
  });
});

describe('limitedSkills', () => {
  // Removing the limit rewrites the skill: only a limit the panel shows is offered.
  it('leaves out a skill whose targets field misses only a project target', () => {
    const items = [skill('a'), skill('b')];
    const project = 'app@claude';
    expect(
      limitedSkills(items, [
        row('a', 'claude', 'skill_target_mismatch', 'cursor'),
        row('b', 'claude', 'synced'),
        row('b', project, 'skill_target_mismatch', 'claude'),
      ]).map((s) => s.flatName),
    ).toEqual(['a']);
  });

  // A plugin's SKILL.md is the plugin's: the server refuses to rewrite it.
  it('leaves out a plugin skill', () => {
    expect(
      limitedSkills(
        [{ ...skill('a'), bundle: 'aws-core' }],
        [row('a', 'claude', 'skill_target_mismatch', 'cursor')],
      ),
    ).toEqual([]);
  });
});
