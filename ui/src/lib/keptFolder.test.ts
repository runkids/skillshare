import { expect, it } from 'vitest';
import type { useT } from '../i18n';
import { keptFolderReason } from './keptFolder';

const t = ((key: string, params?: { name?: string }) =>
  params?.name ? `${key}(${params.name})` : key) as ReturnType<typeof useT>;

it.each([
  ['it contains pack/mine, which it was not installed with', 'update.kept.added(pack/mine)'],
  [
    'cannot replace "pack": contains installed skill "pack/x"; use skillshare move to move it outside "pack"',
    'update.kept.added(pack/x)',
  ],
  ['its source no longer has pack/a, pack/b', 'update.kept.lost(pack/a, pack/b)'],
  ['its source is now one skill, which leaves out pack/a', 'update.kept.oneSkill(pack/a)'],
  ['pack/a was taken out of it', 'update.kept.takenOut(pack/a)'],
  ['pack/a, pack/b were taken out of it', 'update.kept.takenOut(pack/a, pack/b)'],
  [
    'its source no longer has pack/a; pack/b was taken out of it',
    'update.kept.lost(pack/a) update.kept.takenOut(pack/b)',
  ],
  ['its source has no skills', 'update.kept.empty'],
  ['its install record does not list its files', 'update.kept.noFiles'],
])('translates %s', (message, want) => {
  expect(keptFolderReason(message, t)).toBe(want);
});

it('shows a reason that needs other steps as the server wrote it', () => {
  const tracked =
    'cannot replace "pack": contains installed skill "pack/r", a tracked repo; push or copy your changes in it, uninstall it, and install it again outside "pack"';
  expect(keptFolderReason(tracked, t)).toBe(tracked);
});
