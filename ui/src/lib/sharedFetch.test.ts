import { describe, expect, it } from 'vitest';
import { groupBySharedFetch, sharedFetchKey, sharesOneFetch } from './sharedFetch';

const repo = 'https://github.com/heygen-com/hyperframes.git';
const skill = (repoUrl?: string, branch?: string) => ({ kind: 'skill' as const, repoUrl, branch });

describe('sharedFetchKey', () => {
  it('matches skills from the same repository and branch', () => {
    expect(sharedFetchKey({ isRepo: false, items: [skill(repo)] })).toBe(
      sharedFetchKey({ isRepo: false, items: [skill(repo)] }),
    );
  });

  it('tells branches of one repository apart', () => {
    expect(sharedFetchKey({ isRepo: false, items: [skill(repo, 'dev')] })).not.toBe(
      sharedFetchKey({ isRepo: false, items: [skill(repo)] }),
    );
  });

  it.each([
    ['a tracked repo', { isRepo: true, items: [skill(repo)] }],
    ['an agent', { isRepo: false, items: [{ kind: 'agent' as const, repoUrl: repo }] }],
    ['a skill with no repository', { isRepo: false, items: [skill()] }],
  ])('leaves %s on its own', (_, unit) => {
    expect(sharedFetchKey(unit)).toBeUndefined();
  });
});

const keys: Record<string, string | undefined> = { a: 'hf', b: undefined, c: 'hf', d: 'x', e: 'x' };
const keyOf = (name: string) => keys[name];

describe('groupBySharedFetch', () => {
  it('puts names sharing a download in one run, where the first of them was', () => {
    expect(groupBySharedFetch(['a', 'b', 'd', 'c', 'e'], keyOf)).toEqual([
      ['a', 'c'],
      ['b'],
      ['d', 'e'],
    ]);
  });
});

describe('sharesOneFetch', () => {
  it('holds for several names under one download', () => {
    expect(sharesOneFetch(['hf', 'hf'])).toBe(true);
  });

  it.each([
    ['one name', ['hf']],
    ['names under different downloads', ['hf', 'x']],
    ['names with no download of their own', [undefined, undefined]],
  ])('does not hold for %s', (_, keys) => {
    expect(sharesOneFetch(keys)).toBe(false);
  });
});
