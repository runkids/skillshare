import { expect, it } from 'vitest';
import type { MemoryFinding } from '../../api/memory';
import { supportedLocales, translate, type TranslationParams } from '../../i18n';
import { findingNotice, findingText } from './findingText';

const notes = [{ path: 'new.md', title: 'New way', version: 'v' }];
const en = (key: string, params?: TranslationParams, fallback?: string) =>
  translate('en', key, params, fallback);
const replacement = (reason: string): MemoryFinding => ({
  code: 'replacement',
  path: 'new.md',
  paths: ['new.md', 'old.md'],
  detail: 'server text',
  reason,
});

it('never offers to archive a file that has to stay', () => {
  const kept = [{ ...notes[0], kept: true }];
  for (const more of [
    { code: 'review_due' as const },
    { code: 'metadata' as const, reason: 'archive_inactive' },
    { code: 'source_missing' as const, reason: 'heading_missing', target: 'README.md#Build' },
    { code: 'replacement' as const, reason: 'replacement_deprecated' },
  ]) {
    const finding = { ...replacement(''), ...more };
    expect(findingText(finding, notes, en).reason).toMatch(
      /archive (it|the note|this note|outdated)/,
    );
    const { reason } = findingText(finding, kept, en);
    expect(reason).not.toMatch(/archive (it|the note|this note|outdated)|server text|memory\./);
  }
});

it('asks to finish a draft replacement, not to correct a link that is right', () => {
  const { reason } = findingText(replacement('replacement_skipped'), notes, en);
  expect(reason).toMatch(/Set the new note to status: stable/);
  expect(reason).not.toMatch(/Correct superseded_by/);
});

it('tells a chain that ends at a retired note apart, and does not ask to bring it back', () => {
  const finding = replacement('replacement_deprecated');
  const { title, problem, reason } = findingText(finding, notes, en);
  expect(title).toBe('No note about this is current any more: New way');
  expect(problem).toMatch(/deprecated too and names no newer note/);
  expect(reason).toMatch(/point superseded_by in this note to it/);
  expect(reason).toMatch(/archive this note/);
  expect(findingNotice(finding, 1, 'new.md', notes, en)).toBe(problem);
  const kept = findingText(finding, [{ ...notes[0], kept: true }], en).reason;
  expect(kept).toMatch(/cannot be archived/);
  expect(kept).not.toMatch(/archive this/);
  for (const { code } of supportedLocales) {
    const text = findingText(finding, notes, (key, params, fallback) =>
      translate(code, key, params, fallback),
    );
    expect(`${text.problem}${text.reason}`).not.toMatch(/stable|server text/);
  }
});
