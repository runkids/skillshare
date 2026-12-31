import { useState } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError, api } from '../../api/client';
import type {
  InstructionsMode,
  InstructionsPreview,
  SharedInstructionsFile,
  SharedInstructionsTarget,
} from '../../api/client';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import SharedInstructions from './SharedInstructions';

vi.mock('../CodeEditor', () => ({
  default: ({
    value,
    onChange,
    ariaLabel,
  }: {
    value: string;
    onChange: (v: string) => void;
    ariaLabel: string;
  }) => (
    <textarea aria-label={ariaLabel} value={value} onChange={(e) => onChange(e.target.value)} />
  ),
}));
vi.mock('../../api/client', async (load) => {
  const actual = await load<typeof import('../../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      listSharedInstructions: vi.fn(),
      listExtras: vi.fn().mockResolvedValue({ extras: [] }),
      getSharedInstructionsContent: vi.fn(async (name: string) => ({
        name,
        path: `/h/extras/${name}/AGENTS.md`,
        exists: true,
        content: `# ${name}\n`,
      })),
      createSharedInstructions: vi.fn().mockResolvedValue({ success: true, path: '' }),
      assignSharedInstructions: vi.fn(),
      previewSharedAssign: vi.fn(),
      applySharedAssign: vi.fn().mockResolvedValue({ success: true, errors: [] }),
      restoreSharedInstructions: vi.fn(),
      getLocationRestorePreview: vi.fn(),
      removeInstructionLocation: vi.fn(),
      resolveSharedInstructions: vi.fn().mockResolvedValue({ success: true }),
      previewSharedInstructionsMode: vi.fn(),
      setSharedInstructionsMode: vi.fn().mockResolvedValue({ success: true }),
    },
  };
});

const shared = (name: string): SharedInstructionsFile => ({
  name,
  file: 'AGENTS.md',
  path: `/h/extras/${name}/AGENTS.md`,
  exists: true,
  size: 1,
  chars: 1,
  targets: 0,
});

function Page({ creating: initial }: { creating: boolean }) {
  const [creating, setCreating] = useState(initial);
  return <SharedInstructions creating={creating} setCreating={setCreating} />;
}

let client: QueryClient;
const renderAt = (url: string, creating = false) => {
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(
    [
      {
        path: '*',
        element: (
          <QueryClientProvider client={client}>
            <I18nProvider>
              <ToastProvider>
                <Page creating={creating} />
              </ToastProvider>
            </I18nProvider>
          </QueryClientProvider>
        ),
      },
    ],
    { initialEntries: [url] },
  );
  render(<RouterProvider router={router} />);
  return router;
};

describe('Other locations', () => {
  it('collects an edited location by its path', async () => {
    vi.mocked(api.listSharedInstructions).mockResolvedValue({
      files: [
        {
          ...shared('personal'),
          locations: [
            { path: '/h/notes', file: '/h/notes/AGENTS.md', mode: 'symlink', status: 'modified' },
          ],
        },
      ],
      targets: [],
      file_links: true,
    });
    renderAt('/extras?tab=instructions&file=personal');

    await userEvent.click(await screen.findByRole('button', { name: /notes/ }));
    await userEvent.click(await screen.findByRole('button', { name: 'Collect into personal' }));
    await userEvent.click(
      within(await screen.findByRole('dialog', { name: /personal/ })).getByRole('button', {
        name: 'Collect into personal',
      }),
    );

    await waitFor(() =>
      expect(api.resolveSharedInstructions).toHaveBeenCalledWith(
        'personal',
        { path: '/h/notes' },
        'collect',
      ),
    );
  });
});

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

const preview = (
  token: string,
  mode: InstructionsMode,
  names = ['gemini'],
): InstructionsPreview => ({
  token,
  changes: names.map((name) => ({
    target: name,
    path: `/h/${name}/AGENTS.md`,
    before: '# Mine\n',
    after: `# ${mode}\n`,
    mode,
  })),
});

const serve = (...targets: SharedInstructionsTarget[]) =>
  vi.mocked(api.listSharedInstructions).mockResolvedValue({
    files: [shared('personal')],
    targets,
    file_links: true,
  });

describe('Turning a target on or off', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    // jsdom has none, and the mode picker calls it on its focused option.
    HTMLElement.prototype.scrollIntoView = vi.fn();
  });

  const openAdd = async () =>
    userEvent.click(await screen.findByRole('button', { name: 'Add targets' }));
  const addButton = (name: string) =>
    screen.findByRole('button', { name: new RegExp(`^Let ${name} read personal`) });
  const add = async (name: string) => {
    await openAdd();
    await userEvent.click(await addButton(name));
  };
  /** Opens a label and gives what is in it. */
  const openLabel = async (name: string) => {
    await userEvent.click(await screen.findByRole('button', { name: new RegExp(`^${name}`) }));
    return within(await screen.findByRole('dialog', { name }));
  };
  /** The dialog in front; the list to add from can stay open behind it. */
  const modal = () =>
    waitFor(() => {
      const el = document.querySelector<HTMLElement>('[role="dialog"][aria-modal="true"]');
      expect(el).not.toBeNull();
      return within(el!);
    });

  it('writes nothing before the confirm, then sends the token of the preview on screen', async () => {
    let second!: (p: InstructionsPreview) => void;
    vi.mocked(api.previewSharedAssign).mockImplementation((_t, _e, mode) =>
      mode === 'symlink'
        ? new Promise((resolve) => (second = resolve))
        : Promise.resolve(preview('keep-token', 'prepend')),
    );
    serve(target('gemini'));
    renderAt('/extras?tab=instructions');
    await add('gemini');
    const dialog = await modal();
    const connect = dialog.getByRole('button', { name: 'Connect' });
    await waitFor(() => expect(connect).toBeEnabled());

    // The preview of the other choice is still on its way: the one on screen is not for it.
    await userEvent.click(dialog.getByRole('radio', { name: /Use the shared one/ }));
    await userEvent.click(connect);
    expect(api.applySharedAssign).not.toHaveBeenCalled();
    expect(api.assignSharedInstructions).not.toHaveBeenCalled();

    second(preview('replace-token', 'symlink'));
    await waitFor(() => expect(connect).toBeEnabled());
    await userEvent.click(connect);
    await waitFor(() =>
      expect(api.applySharedAssign).toHaveBeenCalledWith(
        ['gemini'],
        ['personal'],
        'symlink',
        'replace-token',
      ),
    );
  });

  it('replaces a Goose file with a copy, since it ignores a link outside its folder', async () => {
    vi.mocked(api.previewSharedAssign).mockImplementation((_t, _e, mode) =>
      Promise.resolve(preview(`${mode}-token`, mode!, ['goose'])),
    );
    serve(target('goose', { path: '/h/.config/goose/.goosehints' }));
    renderAt('/extras?tab=instructions');
    await add('goose');
    const dialog = await modal();
    await userEvent.click(dialog.getByRole('radio', { name: /Use the shared one/ }));
    const connect = dialog.getByRole('button', { name: 'Connect' });
    await waitFor(() => expect(connect).toBeEnabled());
    await userEvent.click(connect);
    await waitFor(() =>
      expect(api.applySharedAssign).toHaveBeenCalledWith(
        ['goose'],
        ['personal'],
        'copy',
        'copy-token',
      ),
    );
  });

  it('adds a second file as a block when the target keeps its own content', async () => {
    vi.mocked(api.assignSharedInstructions).mockResolvedValue({ success: true, errors: [] });
    serve(target('gemini', { assigned: [{ name: 'team', mode: 'prepend', status: 'synced' }] }));
    renderAt('/extras?tab=instructions');
    await add('gemini');
    await waitFor(() =>
      expect(api.assignSharedInstructions).toHaveBeenCalledWith(['gemini'], ['team', 'personal']),
    );
  });

  it('keeps what a target already has when several are connected at once, and skips one it cannot', async () => {
    vi.mocked(api.assignSharedInstructions).mockResolvedValue({ success: true, errors: [] });
    vi.mocked(api.previewSharedAssign).mockImplementation(([name]) =>
      name === 'cursor'
        ? Promise.reject(new Error('RULES.md is not UTF-8'))
        : Promise.resolve({ changes: [], token: 'reviewed' }),
    );
    serve(target('cursor'), target('gemini'), target('codex', { exists: false }));
    renderAt('/extras?tab=instructions');
    await openAdd();
    await userEvent.click(await screen.findByRole('button', { name: 'Add all' }));
    const dialog = await modal();
    await userEvent.click(dialog.getByRole('button', { name: 'Add all' }));
    expect(await screen.findByText(/RULES\.md is not UTF-8/)).toBeInTheDocument();
    expect(vi.mocked(api.applySharedAssign).mock.calls).toEqual([
      [['gemini'], ['personal'], 'prepend', 'reviewed'],
    ]);
    expect(vi.mocked(api.assignSharedInstructions).mock.calls).toEqual([[['codex'], ['personal']]]);
  });

  it('changes how a target gets the file only after its preview is confirmed', async () => {
    vi.mocked(api.previewSharedInstructionsMode).mockResolvedValue(
      preview('mode-token', 'symlink'),
    );
    serve(
      target('gemini', { assigned: [{ name: 'personal', mode: 'prepend', status: 'synced' }] }),
    );
    renderAt('/extras?tab=instructions');
    const label = await openLabel('gemini');
    await userEvent.click(label.getByRole('combobox', { name: 'How gemini gets personal' }));
    await userEvent.click(await screen.findByRole('option', { name: /symlink/ }));
    const dialog = await modal();
    expect(await dialog.findByText('# Mine')).toBeInTheDocument();
    expect(api.setSharedInstructionsMode).not.toHaveBeenCalled();

    await userEvent.click(dialog.getByRole('button', { name: 'Use symlink' }));
    await waitFor(() =>
      expect(api.setSharedInstructionsMode).toHaveBeenCalledWith(
        'personal',
        { target: 'gemini' },
        'symlink',
        'mode-token',
      ),
    );
  });

  it('restores only this file, after the confirm, with the token of the preview', async () => {
    vi.mocked(api.previewSharedAssign).mockResolvedValue(
      preview('off-token', 'import', ['claude']),
    );
    serve(
      target('claude', {
        import: true,
        assigned: [
          { name: 'team', mode: 'import', status: 'synced' },
          { name: 'personal', mode: 'import', status: 'synced' },
        ],
      }),
    );
    renderAt('/extras?tab=instructions&file=personal');
    const label = await openLabel('claude');
    await userEvent.click(label.getByRole('button', { name: 'Stop reading this' }));
    const restore = (await modal()).getByRole('button', {
      name: 'Restore',
    });
    await waitFor(() => expect(restore).toBeEnabled());
    expect(api.applySharedAssign).not.toHaveBeenCalled();
    expect(api.restoreSharedInstructions).not.toHaveBeenCalled();

    await userEvent.click(restore);
    await waitFor(() =>
      expect(api.applySharedAssign).toHaveBeenCalledWith(
        ['claude'],
        ['team'],
        undefined,
        'off-token',
      ),
    );
  });

  it('after a stale refusal previews again and needs another press', async () => {
    vi.mocked(api.previewSharedAssign).mockResolvedValue(preview('old-token', 'prepend'));
    vi.mocked(api.applySharedAssign).mockRejectedValueOnce(
      new ApiError(409, 'stale', { code: 'instructions_preview_stale' }),
    );
    serve(target('gemini'));
    renderAt('/extras?tab=instructions');
    await add('gemini');
    const connect = (await modal()).getByRole('button', {
      name: 'Connect',
    });
    await waitFor(() => expect(connect).toBeEnabled());
    vi.mocked(api.previewSharedAssign).mockResolvedValue(preview('new-token', 'prepend'));
    await userEvent.click(connect);
    await screen.findByRole('alert');
    expect(api.applySharedAssign).toHaveBeenCalledTimes(1);
    await waitFor(() => expect(connect).toBeEnabled());
    await userEvent.click(connect);
    await waitFor(() =>
      expect(api.applySharedAssign).toHaveBeenLastCalledWith(
        ['gemini'],
        ['personal'],
        'prepend',
        'new-token',
      ),
    );
  });

  describe('coming from the page of a target', () => {
    const on = [{ name: 'personal', mode: 'copy', status: 'synced' } as const];
    const all = () => [
      target('universal', { assigned: on }),
      target('warp', { same_as: 'universal' }),
      target('gemini'),
    ];

    it('opens the label it is part of', async () => {
      serve(...all());
      renderAt('/extras?tab=instructions&target=warp');
      expect(await screen.findByRole('dialog', { name: 'universal, warp' })).toBeInTheDocument();
    });

    it('searches for it only the first time the list opens', async () => {
      serve(...all());
      renderAt('/extras?tab=instructions&target=gemini');
      expect(await screen.findByRole('searchbox')).toHaveValue('gemini');
      await userEvent.keyboard('{Escape}');
      // Gone for good, not only on its way out.
      await waitFor(() => expect(document.querySelector('[type="search"]')).toBeNull());
      await openAdd();
      expect(await screen.findByRole('searchbox')).toHaveValue('');
    });

    it('finds it in the list to add from when it does not read the file', async () => {
      serve(...all());
      renderAt('/extras?tab=instructions&target=gemini');
      expect(await addButton('gemini')).toBeInTheDocument();
    });
  });

  it('keeps the list open and ticks off a target that was added', async () => {
    vi.mocked(api.assignSharedInstructions).mockResolvedValue({ success: true, errors: [] });
    vi.mocked(api.previewSharedAssign).mockResolvedValue({ changes: [], token: 'none' });
    serve(target('codex'), target('gemini'));
    renderAt('/extras?tab=instructions');
    await openAdd();
    serve(
      target('codex', { assigned: [{ name: 'personal', mode: 'copy', status: 'synced' }] }),
      target('gemini'),
    );
    await userEvent.click(await addButton('codex'));
    await waitFor(async () => expect(await addButton('codex')).toHaveAttribute('aria-disabled'));
    expect(await addButton('gemini')).not.toHaveAttribute('aria-disabled');
  });

  it('finds a target that reads the file already and opens its label', async () => {
    serve(
      target('codex', { assigned: [{ name: 'personal', mode: 'copy', status: 'synced' }] }),
      target('gemini'),
    );
    renderAt('/extras?tab=instructions');
    await openAdd();
    const list = within(await screen.findByRole('dialog', { name: 'Add targets' }));
    expect(list.queryByRole('button', { name: 'codex' })).toBeNull();
    await userEvent.type(list.getByRole('searchbox'), 'cod');
    await userEvent.click(list.getByRole('button', { name: 'codex' }));
    expect(await screen.findByRole('dialog', { name: 'codex' })).toBeInTheDocument();
  });

  it('links every name on a shared label to its own page', async () => {
    serve(
      target('universal', { assigned: [{ name: 'personal', mode: 'copy', status: 'synced' }] }),
      target('warp', { same_as: 'universal' }),
    );
    renderAt('/extras?tab=instructions&target=warp');
    const label = within(await screen.findByRole('dialog', { name: 'universal, warp' }));
    expect(label.getByRole('link', { name: 'warp' })).toHaveAttribute(
      'href',
      '/targets/warp?tab=instructions',
    );
  });

  it('moves the focus on when the label that had it goes', async () => {
    vi.mocked(api.removeInstructionLocation).mockResolvedValue({ success: true });
    vi.mocked(api.getLocationRestorePreview).mockResolvedValue({
      kind: 'delete',
      path: '/h/notes/AGENTS.md',
      content: '',
      current: '',
      drift: false,
    });
    const at = (locations: SharedInstructionsFile['locations']) =>
      vi.mocked(api.listSharedInstructions).mockResolvedValue({
        files: [{ ...shared('personal'), locations }],
        targets: [target('gemini')],
        file_links: true,
      });
    at([{ path: '/h/notes', file: '/h/notes/AGENTS.md', mode: 'symlink', status: 'synced' }]);
    renderAt('/extras?tab=instructions');
    await userEvent.click(
      (await openLabel('/h/notes')).getByRole('button', { name: 'Stop reading this' }),
    );
    const dialog = await modal();
    at([]);
    await userEvent.click(await dialog.findByRole('button', { name: /restore/i }));
    await waitFor(() => expect(screen.getByRole('button', { name: 'Add targets' })).toHaveFocus());
    expect(api.removeInstructionLocation).toHaveBeenCalledWith('personal', '/h/notes');
  });

  it('still finds a target when all of them read the file', async () => {
    const reads = [{ name: 'personal', mode: 'symlink' as const, status: 'synced' }];
    serve(target('gemini', { assigned: reads }), target('amp', { assigned: reads }));
    renderAt('/extras?tab=instructions');
    await userEvent.click(await screen.findByRole('button', { name: 'Add targets' }));
    const list = within(await screen.findByRole('dialog', { name: 'Add targets' }));
    await userEvent.type(list.getByRole('searchbox'), 'gem');
    await userEvent.click(list.getByRole('button', { name: 'gemini' }));
    expect(await screen.findByRole('dialog', { name: 'gemini' })).toBeInTheDocument();
  });

  it('leaves the focus alone while a dialog is still open', async () => {
    const at = (...targets: SharedInstructionsTarget[]) =>
      vi.mocked(api.listSharedInstructions).mockResolvedValue({
        files: [shared('personal')],
        targets,
        file_links: true,
      });
    const reads = [{ name: 'personal', mode: 'symlink' as const, status: 'synced' }];
    at(target('gemini', { assigned: reads }), target('amp', { assigned: reads }));
    vi.mocked(api.previewSharedAssign).mockResolvedValue({ changes: [], token: 't' } as never);
    renderAt('/extras?tab=instructions');
    await userEvent.click(await screen.findByRole('button', { name: 'More actions' }));
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Restore all' }));
    await modal();
    (document.activeElement as HTMLElement).blur();
    at(target('gemini'), target('amp', { assigned: reads }));
    await client.refetchQueries({ queryKey: ['instructions'] });
    await waitFor(() => expect(screen.queryByRole('button', { name: /^gemini/ })).toBeNull());
    await new Promise((done) => setTimeout(done, 400));
    expect(document.body).toHaveFocus();
  });

  it('says in the list why a target was refused', async () => {
    vi.mocked(api.assignSharedInstructions).mockRejectedValue(
      new ApiError(409, 'held', {
        code: 'instructions_target_held',
        params: { target: 'gemini', name: 'team' },
      }),
    );
    serve(target('gemini', { linked_shared: 'team' }));
    renderAt('/extras?tab=instructions');
    await add('gemini');
    expect(await screen.findByRole('alert')).toHaveTextContent(/team/);
  });

  it('opens the list again when a refusal arrives after it was closed', async () => {
    let refuse = () => {};
    vi.mocked(api.assignSharedInstructions).mockReturnValue(
      new Promise((_, reject) => {
        refuse = () =>
          reject(
            new ApiError(409, 'held', {
              code: 'instructions_target_held',
              params: { target: 'gemini', name: 'team' },
            }),
          );
      }),
    );
    serve(target('gemini', { linked_shared: 'team' }));
    renderAt('/extras?tab=instructions');
    await add('gemini');
    await userEvent.keyboard('{Escape}');
    await waitFor(() => expect(screen.queryByRole('searchbox')).toBeNull());
    refuse();
    expect(await screen.findByRole('alert')).toHaveTextContent(/team/);
  });

  it('syncs every file that fell behind, but not one with a folder in the way', async () => {
    const copy = (status: string, reason?: 'directory') => ({
      assigned: [{ name: 'personal', mode: 'copy', status, reason } as const],
    });
    serve(
      target('codex', copy('drift')),
      target('gemini', copy('not synced', 'directory')),
      target('zed', copy('not synced')),
    );
    renderAt('/extras?tab=instructions');
    expect(await screen.findByText('2 of these need a sync')).toBeInTheDocument();
  });

  it('closes only the dialog in front on Escape', async () => {
    vi.mocked(api.previewSharedAssign).mockResolvedValue(preview('token', 'prepend'));
    serve(target('gemini'));
    renderAt('/extras?tab=instructions');
    await add('gemini');
    await modal();
    await userEvent.keyboard('{Escape}');
    await waitFor(() => expect(document.querySelector('[aria-modal="true"]')).toBeNull());
    expect(await addButton('gemini')).toBeInTheDocument();
    await userEvent.keyboard('{Escape}');
    await waitFor(() => expect(screen.queryByRole('searchbox')).toBeNull());
  });

  it('stops a restore of several targets when a later one no longer matches its preview', async () => {
    let later = false;
    vi.mocked(api.previewSharedAssign).mockImplementation((targets) =>
      Promise.resolve({
        ...preview('token', 'import', targets),
        changes: preview('token', 'import', targets).changes.map((c) => ({
          ...c,
          before: later && targets[0] === 'codex' ? '# Edited since\n' : c.before,
        })),
      }),
    );
    const on = { name: 'personal', mode: 'import', status: 'synced' } as const;
    serve(
      target('claude', { import: true, assigned: [on] }),
      target('codex', { import: true, assigned: [{ ...on, name: 'team' }, on] }),
    );
    renderAt('/extras?tab=instructions&file=personal');
    await userEvent.click(await screen.findByRole('button', { name: 'More actions' }));
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Restore all' }));
    const restore = (await modal()).getByRole('button', {
      name: 'Restore',
    });
    await waitFor(() => expect(restore).toBeEnabled());
    later = true;
    await userEvent.click(restore);
    await screen.findByRole('alert');
    expect(api.applySharedAssign).toHaveBeenCalledTimes(1);
    expect(api.applySharedAssign).toHaveBeenCalledWith(['claude'], [], undefined, 'token');
  });
});

it('keeps the edit that is open when the list cannot be read again', async () => {
  serve(target('gemini'));
  renderAt('/extras?tab=instructions');
  const edit = await screen.findByRole('button', { name: 'Edit' });
  await waitFor(() => expect(edit).toBeEnabled());
  await userEvent.click(edit);
  await userEvent.type(
    await screen.findByRole('textbox', { name: 'personal · AGENTS.md' }),
    'My draft',
  );

  vi.mocked(api.listSharedInstructions).mockRejectedValue(new Error('offline'));
  await client.invalidateQueries();
  expect(await screen.findByText('offline')).toBeInTheDocument();
  expect(screen.getByRole('textbox', { name: 'personal · AGENTS.md' })).toHaveValue(
    '# personal\nMy draft',
  );
});
