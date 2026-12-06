import { describe, expect, it } from 'vitest';
import type { DuplicateSet } from '../api/types/resources';
import { copiesToDisable, keptCopy, setKey, sideBySide } from './duplicates';

const tdd: DuplicateSet = {
  repo: 'github.com/mattpocock/skills',
  repoUrl: 'https://github.com/mattpocock/skills.git',
  subdir: 'skills/tdd',
  differ: false,
  copies: [
    {
      relPath: 'matt-pocock/tdd',
      flatName: 'matt-pocock__tdd',
      folder: 'matt-pocock',
      installedAt: '2026-09-14T00:00:00Z',
    },
    { relPath: 'tdd', flatName: 'tdd', installedAt: '2026-11-02T00:00:00Z' },
  ],
};

describe('keptCopy', () => {
  it.each([
    ['folder', 'matt-pocock/tdd'],
    ['top', 'tdd'],
    ['newest', 'tdd'],
  ] as const)('%s keeps %s', (rule, relPath) => {
    expect(keptCopy(tdd, rule).relPath).toBe(relPath);
  });
});

describe('copiesToDisable', () => {
  it('disables every copy but the picked one', () => {
    expect(copiesToDisable([tdd], { [setKey(tdd)]: 'tdd' })).toEqual(['matt-pocock__tdd']);
  });

  it('keeps the first copy when the picked copy is gone from the set', () => {
    expect(copiesToDisable([tdd], { [setKey(tdd)]: 'other/tdd' })).toEqual(['tdd']);
  });

  it('keeps the first copy of a set nobody picked', () => {
    expect(copiesToDisable([tdd], {})).toEqual(['tdd']);
  });
});

describe('sideBySide', () => {
  it('pairs a changed run and pads the shorter side', () => {
    const { rows, changes } = sideBySide([
      { t: 'eq', a: '# TDD', b: '# TDD' },
      { t: 'del', a: 'old' },
      { t: 'ins', b: 'new' },
      { t: 'ins', b: 'more' },
    ]);
    expect(changes).toBe(1);
    expect(rows.map((r) => [r.left?.n ?? null, r.right?.n ?? null])).toEqual([
      [1, 1],
      [2, 2],
      [null, 3],
    ]);
  });
});
