import { useState } from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import type { SyncMatrixEntry } from '../../api/client';
import { I18nProvider } from '../../i18n';
import FilterDialog from './FilterDialog';

const entries: SyncMatrixEntry[] = ['eslint-config', 'team-a', 'team-b'].map((skill) => ({
  skill,
  target: 'claude',
  status: 'synced',
  reason: '',
}));

const feedback = { lit: '', setLit: () => {}, changed: new Set<string>(), result: null };

/** Renders the dialog over a draft held like the page holds it, and reports the draft it closed with. */
function renderDialog(start: { include: string[]; exclude: string[] }) {
  const closed: { include: string[]; exclude: string[] }[] = [];
  function Page() {
    const [draft, setDraft] = useState(start);
    const [open, setOpen] = useState(true);
    return open ? (
      <FilterDialog
        kind="skill"
        {...draft}
        onChange={setDraft}
        entries={entries}
        symlink={false}
        feedback={feedback}
        onClose={() => setOpen(false)}
      />
    ) : (
      <output>{(closed.push(draft), JSON.stringify(draft))}</output>
    );
  }
  render(
    <MemoryRouter>
      <I18nProvider>
        <Page />
      </I18nProvider>
    </MemoryRouter>,
  );
  return closed;
}

const exclude = () => screen.getByRole('combobox', { name: 'Exclude' });

describe('FilterDialog', () => {
  it('adds what was typed on Enter, not a suggestion', async () => {
    const closed = renderDialog({ include: [], exclude: [] });
    await userEvent.type(exclude(), 'lint{Enter}');
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(closed.at(-1)?.exclude).toEqual(['lint']);
  });

  it('keeps a rule still in the field when Done is clicked', async () => {
    const closed = renderDialog({ include: [], exclude: [] });
    await userEvent.type(exclude(), 'team-*');
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(closed.at(-1)?.exclude).toEqual(['team-*']);
  });

  it('refuses a pattern the server cannot read', async () => {
    const closed = renderDialog({ include: [], exclude: [] });
    await userEvent.type(exclude(), 'team-[[{Enter}');
    await userEvent.click(screen.getByRole('button', { name: 'Done' }));
    expect(closed.at(-1)?.exclude).toEqual([]);
  });

  it('puts back the rules it opened with on Cancel', async () => {
    const closed = renderDialog({ include: [], exclude: ['team-a'] });
    await userEvent.click(screen.getByRole('switch', { name: 'Sync team-b' }));
    await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(closed.at(-1)?.exclude).toEqual(['team-a']);
  });
});
