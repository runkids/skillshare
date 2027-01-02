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

it('never repeats what a note with a credential is called, nor what the server says about it', () => {
  // The title is text of the note, so it may be the value itself.
  const list = [{ path: 'ops.md', title: 'TITLE-VALUE', version: 'v' }];
  for (const { code } of supportedLocales) {
    const t = (key: string, params?: TranslationParams, fallback?: string) =>
      translate(code, key, params, fallback);
    for (const path of ['ops.md', '[hidden]']) {
      const finding: MemoryFinding = {
        code: 'sensitive_note',
        path,
        paths: [path],
        detail: 'server text',
      };
      const { title, problem, reason } = findingText(finding, list, t);
      const notice = path === 'ops.md' ? findingNotice(finding, 1, path, list, t) : '';
      const all = [title, problem, reason, notice].join('\n');
      expect(all).not.toMatch(/TITLE-VALUE|server text|memory\.|\[hidden\]|\{/);
      expect(title.includes('ops.md')).toBe(path === 'ops.md');
    }
  }
});

it('names the line of an old replacement mark in every language', () => {
  const finding: MemoryFinding = {
    code: 'legacy_replacement',
    path: 'new.md',
    paths: ['new.md'],
    detail: 'server text',
    start: 3,
    end: 3,
  };
  for (const { code } of supportedLocales) {
    const text = findingText(finding, notes, (key, params, fallback) =>
      translate(code, key, params, fallback),
    );
    expect(text.title).toContain('New way');
    expect(text.problem).toContain('3');
    // The second part says what to do, so it is not headed as a reason.
    expect(text.reasonTitle).toBeTruthy();
    expect(text.reason).toContain('superseded_by');
    expect(text.title + text.problem + text.reason).not.toMatch(/server text|memory\.fix/);
  }
});

it('names the suspicious line in every language, and never as the server words it', () => {
  const finding: MemoryFinding = {
    code: 'suspicious_note',
    path: 'new.md',
    paths: ['new.md'],
    detail: 'server text',
    reason: 'prompt-injection',
    start: 7,
    end: 7,
  };
  for (const { code } of supportedLocales) {
    const t = (key: string, params?: TranslationParams, fallback?: string) =>
      translate(code, key, params, fallback);
    const { title, problem, reason, reasonTitle } = findingText(finding, notes, t);
    expect(title).toContain('New way');
    expect(problem).toContain('7');
    expect(reasonTitle).toBeTruthy();
    const all = [title, problem, reason, findingNotice(finding, 1, 'new.md', notes, t)].join('\n');
    expect(all).not.toMatch(/server text|memory\.fix|\{/);
  }
});

it('labels the button beside a note that is only reported, in every language', () => {
  for (const { code } of supportedLocales)
    for (const kind of ['legacy_replacement', 'sensitive_note', 'suspicious_note'])
      expect(translate(code, `memory.fix.button.${kind}`)).not.toMatch(/^memory\./);
});
