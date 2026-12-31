import { describe, expect, it } from 'vitest';
import type { Project, Skill, SyncMatrixEntry } from '../api/client';
import { groupProjects, groupTargets, limitedSkills } from './groupTargets';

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

describe('groupProjects', () => {
  const project = (name: string, more: Partial<Project> = {}): Project => ({
    root: `~/code/${name}`,
    path: `/code/${name}`,
    name,
    targets: ['claude', 'codex'],
    skills: { mode: '', include: [], exclude: [] },
    agents: null,
    groups: [],
    missing: false,
    hasOwnConfig: false,
    ...more,
  });
  const items = [skill('a'), skill('b')];
  const at = (root: string) => ({ root: `~/code/${root}`, name: root });

  it('counts a skill once per project, at whichever of its tools it goes to', () => {
    const rows = groupProjects(
      items,
      [
        row('a', 'web@claude', 'synced'),
        row('a', 'web@codex', 'synced'),
        row('b', 'web@claude', 'skill_target_mismatch', 'codex'),
        row('b', 'web@codex', 'synced'),
        row('a', 'api@claude', 'synced'),
        row('b', 'api@claude', 'excluded', 'b'),
        row('a', 'docs@claude', 'synced'),
        row('b', 'docs@claude', 'skill_target_mismatch', 'amp'),
        row('a', 'web', 'excluded', 'a'),
      ],
      [project('web'), project('api'), project('docs')],
    );

    expect(rows).toEqual([
      { ...at('api'), on: 1, total: 2, open: 2 },
      { ...at('docs'), on: 1, total: 2, open: 1 },
      { ...at('web'), on: 2, total: 2, open: 2 },
    ]);
  });

  it('lists a project no switch can change as locked', () => {
    const symlink = {
      ...row('a', 'linked@claude', 'na', 'symlink mode'),
      reasonCode: 'sync_matrix.symlink_filters_not_applicable',
    };
    const rows = groupProjects(
      items,
      [
        symlink,
        { ...symlink, skill: 'b' },
        row('a', 'off@claude', 'na', 'skills off for this target'),
        row('b', 'off@claude', 'na', 'skills off for this target'),
        row('a', 'disabled@claude', 'na', 'skills off for this target'),
        row('b', 'disabled@claude', 'na', 'skills off for this target'),
        row('a', 'limited@claude', 'skill_target_mismatch', 'amp'),
        row('b', 'limited@claude', 'skill_target_mismatch', 'amp'),
      ],
      [
        project('linked'),
        project('off', { skills: null }),
        // `enabled: false` in the config: the settings are there, but off.
        project('disabled'),
        project('no-tools'),
        project('limited'),
        project('gone', { missing: true }),
      ],
    );

    expect(rows).toEqual([
      { ...at('disabled'), on: 0, total: 2, open: 0, locked: 'off' },
      { ...at('gone'), on: 0, total: 2, open: 0, locked: 'missing' },
      { ...at('limited'), on: 0, total: 2, open: 0, locked: 'targets' },
      { ...at('linked'), on: 2, total: 2, open: 2, locked: 'symlink' },
      { ...at('off'), on: 0, total: 2, open: 0, locked: 'off' },
    ]);
  });

  it('lists none for disabled skills alone and does not count them', () => {
    const disabled = { ...skill('b'), disabled: true };
    const matrix = [row('a', 'web@claude', 'synced')];

    expect(groupProjects([disabled], matrix, [project('web')])).toEqual([]);
    expect(groupProjects([skill('a'), disabled], matrix, [project('web')])).toEqual([
      { ...at('web'), on: 1, total: 1, open: 1 },
    ]);
  });
});

describe('limitedSkills', () => {
  // Removing the limit rewrites the skill: only a limit the panel shows is offered.
  it('counts a project only when the targets field closes every tool of it', () => {
    const items = [skill('a'), skill('b'), skill('c')];
    expect(
      limitedSkills(items, [
        row('a', 'claude', 'skill_target_mismatch', 'cursor'),
        row('b', 'app@claude', 'synced'),
        row('b', 'app@codex', 'skill_target_mismatch', 'claude'),
        row('b', 'web@claude', 'synced'),
        row('c', 'app@claude', 'skill_target_mismatch', 'amp'),
        row('c', 'app@codex', 'skill_target_mismatch', 'amp'),
      ]).map((s) => s.flatName),
    ).toEqual(['a', 'c']);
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
