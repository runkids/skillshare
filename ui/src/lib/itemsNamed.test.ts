import { expect, it } from 'vitest';
import type { Skill } from '../api/types/resources';
import { itemsNamed } from './itemsNamed';

const item = (relPath: string) =>
  ({
    name: relPath.split('/').pop()!,
    flatName: relPath.replaceAll('/', '__'),
    relPath,
  }) as Skill;

it('gives a result to the item at its path, not to one that shares the last part of it', () => {
  const nested = item('team/pack');
  const folder = item('pack');
  expect(itemsNamed([nested, folder], 'pack')).toEqual([folder]);
  expect(itemsNamed([nested, folder], 'team/pack')).toEqual([nested]);
  expect(itemsNamed([nested], 'pack')).toEqual([nested]);
  expect(itemsNamed([nested], 'team__pack')).toEqual([nested]);
});
