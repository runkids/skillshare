import { describe, expect, it } from 'vitest';
import { ApiError } from '../../api/client';
import { translate, type TranslationParams } from '../../i18n';
import { conflictMarks, gitErrorText, gitWarningText, parseStatusLine } from './gitView';

describe('parseStatusLine', () => {
  it('reads untracked, modified, deleted and renamed lines', () => {
    expect(
      [
        ' M pdf/SKILL.md',
        'M pdf/SKILL.md',
        '?? notes/SKILL.md',
        '?? 　會議記錄/SKILL.md',
        '?? café\u2028notes.md',
        ' D old/SKILL.md',
        'R  a.md -> b.md',
      ].map(parseStatusLine),
    ).toEqual([
      { path: 'pdf/SKILL.md', change: 'Changed' },
      { path: 'pdf/SKILL.md', change: 'Changed' },
      { path: 'notes/SKILL.md', change: 'New' },
      { path: '　會議記錄/SKILL.md', change: 'New' },
      { path: 'café\u2028notes.md', change: 'New' },
      { path: 'old/SKILL.md', change: 'Deleted' },
      { path: 'b.md', change: 'Renamed' },
    ]);
  });
});

describe('conflictMarks', () => {
  it('marks the lines only one version has', () => {
    expect(conflictMarks('a\nversion: 1\nb\nc\n', 'a\nversion: 2\nb\nhooks\nc\n')).toEqual({
      local: [2],
      remote: [2, 4],
    });
  });

  it('skips marking when the differing lines are too many to compare', () => {
    expect(conflictMarks('a\n'.repeat(1001), 'b\n'.repeat(1001))).toBeUndefined();
  });
});

it('keeps distinct diagnostics and reports repeated ignored paths only once', () => {
  const ignored = 'Git ignores these skill files, so they stay local: "tool/cli.js"';
  const input = ['source link', ignored, 'push failed', 'Warning: ' + ignored].join('\n');
  expect(gitWarningText('push failed\nWarning: ' + ignored, () => 'duplicate', ignored)).toBe(
    'push failed',
  );
  expect(gitWarningText(input, (_, vars) => String(vars?.paths))).toBe(
    'source link\n"tool/cli.js"\npush failed',
  );
});

it('names the files a refused share is about and never shows the server text', () => {
  const t = (key: string, params?: TranslationParams, fallback?: string) =>
    translate('en', key, params, fallback);
  const refused = (paths?: unknown) =>
    gitErrorText(
      new ApiError(400, 'server text', { code: 'memory_secret_git', params: { paths } }),
      t,
    ).split('\n');
  const next = t('gitSync.secret.next');
  expect(refused(['memory/a.md', '[hidden]', '[hidden]'])).toEqual([
    t('gitSync.secret.stopped'),
    '• memory/a.md',
    '• 2 files whose names are not shown',
    next,
  ]);
  expect(refused(['[hidden]'])[1]).toBe('• 1 file whose name is not shown');
  // An empty or missing list still makes a full sentence.
  expect(refused([])).toEqual([t('gitSync.secret.unnamed'), next]);
  expect(refused()).toEqual([t('gitSync.secret.unnamed'), next]);
  expect(gitErrorText(new Error('other'), t)).toBe('other');
});
