import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api } from '../../api/client';
import { I18nProvider } from '../../i18n';
import AddLocationDialog from './AddLocationDialog';

vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return { ...actual, api: { ...actual.api, addInstructionLocation: vi.fn() } };
});

const renderDialog = (fileLinks = true, onAdded = vi.fn(), project = false) => {
  render(
    <I18nProvider>
      <AddLocationDialog
        name="personal"
        file="AGENTS.md"
        fileLinks={fileLinks}
        project={project}
        onClose={() => {}}
        onAdded={onAdded}
      />
    </I18nProvider>,
  );
  return onAdded;
};

describe('Add location dialog', () => {
  beforeEach(() => {
    vi.mocked(api.addInstructionLocation).mockReset();
  });

  it('sends the folder, file name and mode', async () => {
    vi.mocked(api.addInstructionLocation).mockResolvedValue({ success: true });
    const onAdded = renderDialog();
    const user = userEvent.setup();

    await user.type(screen.getByRole('textbox', { name: 'Folder' }), '~/work/notes');
    await user.type(screen.getByRole('textbox', { name: 'File name' }), 'instructions.md');
    await user.click(screen.getByRole('button', { name: 'Add and sync' }));

    expect(api.addInstructionLocation).toHaveBeenCalledWith('personal', {
      path: '~/work/notes',
      as: 'instructions.md',
      mode: 'symlink',
    });
    expect(onAdded).toHaveBeenCalledWith('~/work/notes/instructions.md', undefined);
  });

  it('takes a folder relative to the project root in a project', async () => {
    vi.mocked(api.addInstructionLocation).mockResolvedValue({ success: true });
    const onAdded = renderDialog(true, vi.fn(), true);
    const user = userEvent.setup();

    expect(
      screen.getByText('Relative to the project root (. for the root); created if missing.'),
    ).toBeInTheDocument();
    await user.type(screen.getByRole('textbox', { name: 'Folder' }), 'docs/ai');
    await user.type(screen.getByRole('textbox', { name: 'File name' }), 'instructions.md');
    await user.click(screen.getByRole('button', { name: 'Add and sync' }));

    expect(api.addInstructionLocation).toHaveBeenCalledWith('personal', {
      path: 'docs/ai',
      as: 'instructions.md',
      mode: 'symlink',
    });
    expect(onAdded).toHaveBeenCalledWith('./docs/ai/instructions.md', undefined);
  });

  it.each(['copy', 'symlink'])('sends %s for .goosehints', async (mode) => {
    vi.mocked(api.addInstructionLocation).mockResolvedValue({ success: true });
    renderDialog();
    const user = userEvent.setup();

    await user.type(screen.getByRole('textbox', { name: 'Folder' }), '~/.config/goose');
    if (mode === 'symlink') {
      await user.click(screen.getByRole('radio', { name: /^symlink/ }));
    }
    await user.type(screen.getByRole('textbox', { name: 'File name' }), '.goosehints');
    if (mode === 'copy') {
      expect(screen.getByRole('radio', { name: /^copyRecommended/ })).toBeChecked();
    }
    await user.click(screen.getByRole('button', { name: 'Add and sync' }));

    expect(api.addInstructionLocation).toHaveBeenCalledWith('personal', {
      path: '~/.config/goose',
      as: '.goosehints',
      mode,
    });
  });

  it('writes the content where the picked picture shows it', async () => {
    vi.mocked(api.addInstructionLocation).mockResolvedValue({ success: true });
    renderDialog();
    const user = userEvent.setup();

    await user.type(screen.getByRole('textbox', { name: 'Folder' }), '~/work/notes');
    await user.click(screen.getByRole('radio', { name: 'At the end' }));
    await user.click(screen.getByRole('button', { name: 'Add and sync' }));

    expect(api.addInstructionLocation).toHaveBeenCalledWith(
      'personal',
      expect.objectContaining({ mode: 'append' }),
    );
  });

  it('says that a file already there is backed up when it is replaced', async () => {
    renderDialog();
    const line = 'A file already there is backed up first';

    expect(screen.getByText(line)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('radio', { name: 'On top' }));
    expect(screen.queryByText(line)).not.toBeInTheDocument();
  });

  it('recommends @import on top only for the file Claude Code reads', async () => {
    renderDialog();
    const user = userEvent.setup();

    await user.click(screen.getByRole('radio', { name: 'On top' }));
    expect(screen.getByRole('radio', { name: /^prepend/ })).toBeChecked();
    await user.type(screen.getByRole('textbox', { name: 'File name' }), 'CLAUDE.md');
    expect(screen.getByRole('radio', { name: /^import/ })).toBeChecked();
  });

  it('offers only a copy of the whole file without file links, and says why', () => {
    renderDialog(false);

    expect(screen.queryByRole('radio', { name: /^symlink/ })).not.toBeInTheDocument();
    expect(screen.getByText(/Without Windows Developer Mode/)).toBeInTheDocument();
  });

  it('goes back to copy for .goosehints when another place was tried first', async () => {
    vi.mocked(api.addInstructionLocation).mockResolvedValue({ success: true });
    renderDialog();
    const user = userEvent.setup();

    await user.type(screen.getByRole('textbox', { name: 'Folder' }), '~/.config/goose');
    await user.type(screen.getByRole('textbox', { name: 'File name' }), '.goosehints');
    await user.click(screen.getByRole('radio', { name: 'On top' }));
    await user.click(screen.getByRole('radio', { name: /^import/ }));
    await user.click(screen.getByRole('radio', { name: 'Only personal' }));
    await user.click(screen.getByRole('button', { name: 'Add and sync' }));

    expect(api.addInstructionLocation).toHaveBeenCalledWith(
      'personal',
      expect.objectContaining({ mode: 'copy' }),
    );
  });
});
