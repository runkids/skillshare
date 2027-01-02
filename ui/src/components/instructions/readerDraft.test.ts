import { describe, expect, it } from 'vitest';
import type { SharedInstructionsFile, SharedInstructionsTarget } from '../../api/client';
import type { PickRow } from './readerDraft';
import {
  fileParts,
  joins,
  leaves,
  pickOrder,
  pickRows,
  rowChange,
  rowMode,
  toggleAll,
  toggleRow,
  wayModes,
} from './readerDraft';

const file: SharedInstructionsFile = {
  name: 'general',
  file: 'AGENTS.md',
  path: '/h/extras/general/AGENTS.md',
  exists: true,
  size: 1,
  chars: 1,
  targets: 0,
  locations: [{ path: '~/notes', file: '/h/notes/AGENTS.md', mode: 'copy', status: 'synced' }],
};
const target = (
  name: string,
  over: Partial<SharedInstructionsTarget> = {},
): SharedInstructionsTarget => ({
  name,
  path: `/h/${name}/AGENTS.md`,
  import: false,
  exists: true,
  assigned: [],
  ...over,
});
const uses = (name: string, mode = 'symlink', status = 'synced') => ({ name, mode, status });
const row = (tg: SharedInstructionsTarget): PickRow =>
  pickRows([tg], { ...file, locations: [] })[0];
const folder = () => pickRows([], file)[0];
/** The change a ticked or unticked row makes, with the mode it gets by itself. */
const flip = (r: PickRow, own = true) => {
  const draft = toggleRow(r, {});
  return rowChange(r, 'general', draft, rowMode(r, draft, true, own));
};

describe('the order of the list', () => {
  it('starts with who does not read it, then a problem, and ends with the folders', () => {
    const rows = pickRows(
      [
        target('amp', { assigned: [uses('general')] }),
        target('pi', { assigned: [uses('general', 'copy', 'drift')] }),
        target('codex'),
        target('warp', { same_as: 'amp' }),
      ],
      file,
    );
    expect(pickOrder(rows)).toEqual(['codex', 'pi', 'amp', '~/notes']);
  });
});

describe('ticking', () => {
  const reads = row(target('amp', { assigned: [uses('general')] }));

  it('twice is no change', () => {
    expect(toggleRow(reads, toggleRow(reads, {}))).toEqual({});
  });

  it('a row that was unticked forgets the mode picked before', () => {
    expect(toggleRow(reads, { amp: { mode: 'copy' } })).toEqual({ amp: { on: false } });
  });

  it('all of them leaves the folders alone', () => {
    const rows = pickRows([target('codex'), target('amp', { assigned: [uses('general')] })], file);
    expect(toggleAll(rows, {}, false)).toEqual({ amp: { on: false } });
    expect(toggleAll(rows, { amp: { on: false } }, true)).toEqual({ codex: { on: true } });
  });
});

describe('what a row writes', () => {
  it.each([
    ['keeps what a file already holds', target('codex'), true, ['general'], 'prepend'],
    ['links a file that holds nothing', target('codex'), false, ['general'], 'symlink'],
    [
      'links where there is no file',
      target('codex', { exists: false }),
      true,
      ['general'],
      'symlink',
    ],
    [
      'imports where the tool follows it',
      target('claude', { import: true }),
      true,
      ['general'],
      'import',
    ],
    [
      'copies for a tool that ignores links',
      target('goose', { path: '/h/goose/.goosehints' }),
      false,
      ['general'],
      'copy',
    ],
    [
      'joins another shared file that is a part of the file',
      target('codex', { assigned: [uses('team', 'append')] }),
      true,
      ['team', 'general'],
      'prepend',
    ],
    [
      'takes the place of a linked one',
      target('codex', { assigned: [uses('team')] }),
      true,
      ['general'],
      'symlink',
    ],
  ])('%s', (_, tg, own, extras, mode) => {
    expect(flip(row(tg), own)).toEqual({ kind: 'assign', target: tg.name, extras, mode });
  });

  it('keeps the other shared files when this one goes', () => {
    const tg = target('claude', {
      import: true,
      assigned: [uses('team', 'import'), uses('general', 'import')],
    });
    expect(flip(row(tg))).toEqual({ kind: 'assign', target: 'claude', extras: ['team'] });
  });

  it('restores without a preview where a folder is in the way', () => {
    const tg = target('codex', {
      assigned: [{ ...uses('general', 'symlink', 'not synced'), reason: 'directory' }],
    });
    expect(flip(row(tg))).toEqual({ kind: 'restore', target: 'codex' });
  });

  it('takes a folder off, or changes its mode, by its path', () => {
    expect(flip(folder())).toEqual({ kind: 'remove', path: '~/notes' });
    expect(rowChange(folder(), 'general', {}, 'symlink')).toEqual({
      kind: 'mode',
      on: { path: '~/notes' },
      mode: 'symlink',
    });
  });

  it('nothing for a file saved with merge, which is a link', () => {
    const r = row(target('codex', { assigned: [uses('general', 'merge')] }));
    expect(rowChange(r, 'general', {}, rowMode(r, {}, true, true))).toBeNull();
  });
});

it('tells which shared file goes and which ones stay', () => {
  const linked = row(target('codex', { assigned: [uses('team')] }));
  const part = row(target('codex', { assigned: [uses('team', 'prepend')] }));
  expect([leaves(linked, 'general'), joins(linked, 'general')]).toEqual(['team', []]);
  // A link made by hand is no assignment, and goes just the same.
  const byHand = row(target('codex', { linked_shared: 'team' }));
  expect(leaves(byHand, 'general')).toBe('team');
  expect([leaves(part, 'general'), joins(part, 'general')]).toEqual([undefined, ['team']]);
});

it.each([
  ['a mode', { assigned: [uses('team', 'copy')] }],
  ['a link made by hand', { linked_shared: 'team' }],
])('moves a target that follows @import too when %s gives it all of another file', (_, over) => {
  const claude = row(target('claude', { import: true, ...over }));
  expect(flip(claude)).toEqual({
    kind: 'assign',
    target: 'claude',
    extras: ['general'],
    mode: 'symlink',
  });
  expect([leaves(claude, 'general'), joins(claude, 'general')]).toEqual(['team', []]);
});

describe('the modes to pick from', () => {
  it.each([
    ['a link first', target('pi'), true, ['symlink', 'copy']],
    ['only a copy without file links', target('pi'), false, ['copy']],
    ['only a copy for Goose', target('goose', { path: '/h/.goosehints' }), true, ['copy']],
    [
      'the link Goose has now, last',
      target('goose', { path: '/h/.goosehints', assigned: [uses('general')] }),
      true,
      ['copy', 'symlink'],
    ],
    [
      'none next to another shared file',
      target('pi', { assigned: [uses('team', 'prepend')] }),
      true,
      [],
    ],
  ])('offers %s in place of the file', (_, tg, links, modes) => {
    expect(wayModes(row(tg), 'general', links).only).toEqual(modes);
  });

  it('offers import where the tool follows it, and for a folder, whose tool is not known', () => {
    expect(wayModes(row(target('claude', { import: true })), 'general', true).top).toEqual([
      'import',
      'prepend',
    ]);
    expect(wayModes(row(target('pi')), 'general', true).top).toEqual(['prepend']);
    expect(wayModes(folder(), 'general', true).top).toEqual(['prepend', 'import']);
  });
});

describe('whose content is where in a file', () => {
  const block = (name: string, text: string) =>
    `<!-- skillshare:extra src="/h/extras/${name}/AGENTS.md" sha256=0123456789abcdef -->\n${text}\n<!-- /skillshare:extra -->\n`;

  it('follows the order of the file', () => {
    expect(fileParts(`# Mine\n\n${block('general', '# Shared')}`, { general: '# Shared' })).toEqual(
      [{ text: '# Mine' }, { shared: 'general', text: '# Shared' }],
    );
  });

  it('shows what an import line stands for', () => {
    const content =
      '<!-- skillshare:instructions:begin -->\n@/h/extras/general/AGENTS.md\n<!-- skillshare:instructions:end -->\n\n# Mine\n';
    expect(fileParts(content, { general: '# Shared\n' })).toEqual([
      { shared: 'general', text: '# Shared' },
      { text: '# Mine' },
    ]);
  });

  it('names a shared file kept in a folder of another name', () => {
    const src = '/h/dots/agents/AGENTS.md';
    const texts = { notes: '# Shared' };
    const written = block('general', '# Shared').replace('/h/extras/general/AGENTS.md', src);
    const line = `<!-- skillshare:instructions:begin -->\n@${src}\n<!-- skillshare:instructions:end -->\n`;
    expect(fileParts(written, texts, { notes: src })).toEqual([
      { shared: 'notes', text: '# Shared' },
    ]);
    expect(fileParts(line, texts, { notes: src })).toEqual([{ shared: 'notes', text: '# Shared' }]);
  });
});
