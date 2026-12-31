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

    await userEvent.click(await screen.findByRole('button', { name: 'Collect into personal' }));
    await userEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Collect into personal' }),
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

  /** A file that is read already keeps its targets under one line. */
  const openDetails = async () =>
    userEvent.click(await screen.findByRole('button', { name: /Details/ }));
  const press = async (name: string) =>
    userEvent.click(await screen.findByRole('switch', { name: `${name} uses personal` }));

  it('writes nothing before the confirm, then sends the token of the preview on screen', async () => {
    let second!: (p: InstructionsPreview) => void;
    vi.mocked(api.previewSharedAssign).mockImplementation((_t, _e, mode) =>
      mode === 'symlink'
        ? new Promise((resolve) => (second = resolve))
        : Promise.resolve(preview('keep-token', 'prepend')),
    );
    serve(target('gemini'));
    renderAt('/extras?tab=instructions');
    await press('gemini');
    const dialog = within(await screen.findByRole('dialog'));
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
    await press('goose');
    const dialog = within(await screen.findByRole('dialog'));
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
    await press('gemini');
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
    await userEvent.click(await screen.findByRole('button', { name: 'Connect all' }));
    const dialog = within(await screen.findByRole('dialog'));
    await userEvent.click(dialog.getByRole('button', { name: 'Connect all' }));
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
    await openDetails();
    await userEvent.click(
      await screen.findByRole('combobox', { name: 'How gemini gets personal' }),
    );
    await userEvent.click(await screen.findByRole('option', { name: /symlink/ }));
    const dialog = within(await screen.findByRole('dialog'));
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
    await openDetails();
    await press('claude');
    const restore = within(await screen.findByRole('dialog')).getByRole('button', {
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
    await press('gemini');
    const connect = within(await screen.findByRole('dialog')).getByRole('button', {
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

  it('opens on the row of the target whose page led here', async () => {
    serve(
      target('claude', {
        import: true,
        assigned: [{ name: 'personal', mode: 'import', status: 'synced' }],
      }),
      target('gemini'),
    );
    renderAt('/extras?tab=instructions&target=gemini');
    expect(await screen.findByRole('switch', { name: 'gemini uses personal' })).toBeInTheDocument();
  });

  it('keeps only the picks that stay on screen when the details close', async () => {
    const on = (status: string) => [{ name: 'personal', mode: 'copy', status } as const];
    serve(target('gemini', { assigned: on('drift') }), target('codex', { assigned: on('synced') }));
    renderAt('/extras?tab=instructions&file=personal');
    await openDetails();
    await userEvent.click(await screen.findByRole('checkbox', { name: /gemini/ }));
    await userEvent.click(screen.getByRole('checkbox', { name: /codex/ }));
    await screen.findByRole('toolbar', { name: /2/ });
    await userEvent.click(screen.getByRole('button', { name: /Hide/ }));
    expect(await screen.findByRole('toolbar', { name: /1/ })).toBeInTheDocument();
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
    await openDetails();
    await userEvent.click(await screen.findByRole('button', { name: 'Restore all' }));
    const restore = within(await screen.findByRole('dialog')).getByRole('button', {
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
