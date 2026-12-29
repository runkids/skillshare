import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api } from '../../api/client';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import { AddExtraDialog, AddTargetRow } from './AddExtraDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return { ...actual, api: { ...actual.api, createExtra: vi.fn() } };
});

const renderDialog = (file: string) =>
  render(
    <I18nProvider>
      <ToastProvider>
        <MemoryRouter>
          <AddExtraDialog
            initial={{ file, target: '~/.config/goose' }}
            extensions={[]}
            known={[]}
            sharedDir="/home/me/extras"
            folders={[]}
            onClose={() => {}}
            onCreated={() => {}}
          />
        </MemoryRouter>
      </ToastProvider>
    </I18nProvider>,
  );

const sentTargets = () => vi.mocked(api.createExtra).mock.calls[0][0].targets;

describe('Add extra dialog', () => {
  beforeEach(() => {
    vi.mocked(api.createExtra).mockReset().mockResolvedValue({ success: true });
  });

  it.each([
    { file: '.goosehints', as: '', mode: 'copy' },
    { file: 'AGENTS.md', as: '.goosehints', mode: 'copy' },
    { file: '.goosehints', as: '', mode: 'merge' },
  ])('sends $mode for $file with alias "$as"', async ({ file, as, mode }) => {
    renderDialog(file);
    const user = userEvent.setup();

    if (as) {
      const [, asInput] = screen.getAllByRole('textbox', { name: 'File name' });
      await user.type(asInput, as);
    }
    if (mode === 'merge') {
      // jsdom lacks scrollIntoView, used by the dropdown on focus.
      HTMLElement.prototype.scrollIntoView = vi.fn();
      await user.click(screen.getAllByRole('combobox')[1]);
      await user.click(screen.getByRole('option', { name: /^merge/ }));
    }
    expect(screen.getAllByRole('combobox')[1]).toHaveTextContent(mode);
    await user.click(screen.getByRole('button', { name: 'Create' }));

    expect(sentTargets()).toEqual([{ path: '~/.config/goose', mode, ...(as && { as }) }]);
  });

  it('copies .goosehints again after a folder mode is dropped with the kind', async () => {
    HTMLElement.prototype.scrollIntoView = vi.fn();
    renderDialog('.goosehints');
    const user = userEvent.setup();

    await user.click(screen.getByRole('radio', { name: 'Folder' }));
    const mode = screen.getAllByRole('combobox').find((c) => c.textContent?.includes('merge'));
    await user.click(mode!);
    await user.click(screen.getByRole('option', { name: /^symlink/ }));
    await user.click(screen.getByRole('radio', { name: 'Single file' }));
    await user.click(screen.getByRole('button', { name: 'Create' }));

    expect(sentTargets()).toEqual([{ path: '~/.config/goose', mode: 'copy' }]);
  });

  it('merges a folder even after .goosehints was typed as a single file', async () => {
    renderDialog('.goosehints');
    const user = userEvent.setup();

    await user.click(screen.getByRole('radio', { name: 'Folder' }));
    await user.click(screen.getByRole('button', { name: 'Create' }));

    expect(sentTargets()).toEqual([{ path: '~/.config/goose', mode: 'merge', flatten: false }]);
  });
});

describe('Add target row', () => {
  it('copies .goosehints until a mode is picked', async () => {
    const onAdd = vi.fn().mockResolvedValue(true);
    render(
      <I18nProvider>
        <AddTargetRow
          file=".goosehints"
          extensions={[]}
          known={[]}
          onAdd={onAdd}
          onCancel={() => {}}
        />
      </I18nProvider>,
    );
    const user = userEvent.setup();

    await user.type(screen.getByRole('textbox', { name: 'Folder' }), '~/.config/goose');
    await user.click(screen.getByRole('button', { name: 'Add target' }));

    expect(onAdd).toHaveBeenCalledWith(expect.objectContaining({ mode: 'copy' }));
  });
});
