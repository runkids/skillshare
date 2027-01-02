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
import en from '../../i18n/locales/en.json';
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
      previewSharedAssign: vi.fn(),
      applySharedAssign: vi.fn().mockResolvedValue({ success: true, errors: [] }),
      restoreSharedInstructions: vi.fn(),
      getSharedRestorePreview: vi.fn(),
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
    vi.mocked(api.getLocationRestorePreview).mockResolvedValue({
      kind: 'content',
      path: '',
      content: '',
      current: '# personal\nEdited by hand\n',
      drift: false,
    });
    renderAt('/extras?tab=instructions&file=personal');

    await userEvent.click(await screen.findByRole('button', { name: 'Keep the edit' }));
    // What the shared file gains is on screen before it is written.
    expect(await screen.findByText(/^\+ Edited by hand/)).toBeInTheDocument();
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

describe('Choosing who reads a file', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.getSharedRestorePreview).mockResolvedValue({
      kind: 'content',
      path: '',
      content: '',
      current: '',
      drift: false,
    });
  });

  const reads = (mode: InstructionsMode, name = 'personal') => ({ name, mode, status: 'synced' });
  const open = async () =>
    userEvent.click(await screen.findByRole('button', { name: 'Choose targets' }));
  const row = async (name: string) => within(await screen.findByRole('group', { name }));
  const tick = async (name: string) =>
    userEvent.click((await row(name)).getByRole('checkbox', { name: new RegExp(`^${name}`) }));
  const openFile = async (name: string) =>
    userEvent.click((await row(name)).getByRole('button', { name: `More settings for ${name}` }));
  /** Lets the shared file take the place of what a ticked target's file holds. */
  const replace = async (name: string) => {
    await userEvent.click((await row(name)).getByRole('button', { name: `Show ${name}'s file` }));
    await userEvent.click(await screen.findByRole('radio', { name: 'Only personal' }));
  };
  const apply = async () => {
    const button = screen.getByRole('button', { name: 'Apply' });
    await waitFor(() => expect(button).toBeEnabled());
    await userEvent.click(button);
  };

  it('writes nothing before Apply, then sends the token of the preview on screen', async () => {
    let second!: (p: InstructionsPreview) => void;
    vi.mocked(api.previewSharedAssign).mockImplementation((_t, _e, mode) =>
      mode === 'symlink'
        ? new Promise((resolve) => (second = resolve))
        : Promise.resolve(preview('keep-token', 'prepend')),
    );
    serve(target('codex', { import: true }), target('gemini'));
    renderAt('/extras?tab=instructions');
    await open();
    await tick('codex');
    await tick('gemini');
    await waitFor(() => expect(screen.getByRole('button', { name: 'Apply' })).toBeEnabled());

    // The preview of the other choice is still on its way: the one that came is not for it.
    await replace('gemini');
    await userEvent.click(screen.getByRole('button', { name: 'Apply' }));
    expect(api.applySharedAssign).not.toHaveBeenCalled();

    // Applying the second asks for its preview once more.
    const shown = second;
    vi.mocked(api.previewSharedAssign).mockResolvedValue(preview('replace-token', 'symlink'));
    shown(preview('replace-token', 'symlink'));
    await apply();
    await waitFor(() =>
      expect(vi.mocked(api.applySharedAssign).mock.calls).toEqual([
        [['codex'], ['personal'], 'import', 'keep-token'],
        [['gemini'], ['personal'], 'symlink', 'replace-token'],
      ]),
    );
  });

  it('says a file is backed up first once its own content is not kept', async () => {
    vi.mocked(api.previewSharedAssign).mockImplementation((_t, _e, mode) =>
      Promise.resolve(preview(`${mode}-token`, mode!)),
    );
    serve(target('gemini'));
    renderAt('/extras?tab=instructions');
    await open();
    await tick('gemini');
    const line = en['instructions.who.backup'];
    expect(screen.queryByText(line)).not.toBeInTheDocument();
    await replace('gemini');
    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(await screen.findByText(line)).toBeInTheDocument();
  });

  it('draws how the targets get to the file from the line about them', async () => {
    serve(target('gemini', { assigned: [reads('symlink')] }));
    renderAt('/extras?tab=instructions');
    await userEvent.click(await screen.findByRole('button', { name: 'Reading path' }));
    expect(await screen.findByRole('dialog', { name: 'Reading path' })).toBeInTheDocument();
  });

  it('says where a file is that only a folder has, not that nothing uses it', async () => {
    vi.mocked(api.listSharedInstructions).mockResolvedValue({
      files: [
        {
          ...shared('personal'),
          locations: [
            { path: '/h/notes', file: '/h/notes/AGENTS.md', mode: 'symlink', status: 'linked' },
          ],
        },
      ],
      targets: [target('gemini')],
      file_links: true,
    });
    renderAt('/extras?tab=instructions');
    expect(await screen.findByText(/Placed in .*notes/)).toBeInTheDocument();
  });

  it('replaces a Goose file with a copy, since it ignores a link outside its folder', async () => {
    vi.mocked(api.previewSharedAssign).mockImplementation((_t, _e, mode) =>
      Promise.resolve(preview(`${mode}-token`, mode!, ['goose'])),
    );
    serve(target('goose', { path: '/h/.config/goose/.goosehints' }));
    renderAt('/extras?tab=instructions');
    await open();
    await tick('goose');
    await replace('goose');
    await apply();
    await waitFor(() =>
      expect(api.applySharedAssign).toHaveBeenCalledWith(
        ['goose'],
        ['personal'],
        'copy',
        'copy-token',
      ),
    );
  });

  it('adds a second file beside the one a target reads already', async () => {
    vi.mocked(api.previewSharedAssign).mockResolvedValue(preview('both', 'prepend'));
    serve(target('gemini', { assigned: [reads('prepend', 'team')] }));
    renderAt('/extras?tab=instructions');
    await open();
    await tick('gemini');
    await apply();
    await waitFor(() =>
      expect(api.applySharedAssign).toHaveBeenCalledWith(
        ['gemini'],
        ['team', 'personal'],
        'prepend',
        'both',
      ),
    );
  });

  it('keeps what each target has when all are ticked, and says in its row why one was refused', async () => {
    vi.mocked(api.previewSharedAssign).mockImplementation(([name], _e, mode) =>
      name === 'cursor'
        ? Promise.reject(new Error('RULES.md is not UTF-8'))
        : Promise.resolve(preview('reviewed', mode!, [name])),
    );
    serve(target('cursor'), target('gemini'), target('codex', { exists: false }));
    renderAt('/extras?tab=instructions');
    await open();
    await userEvent.click(await screen.findByRole('checkbox', { name: 'All' }));
    await apply();
    await waitFor(() => expect(api.applySharedAssign).toHaveBeenCalledTimes(2));
    expect(vi.mocked(api.applySharedAssign).mock.calls).toEqual(
      expect.arrayContaining([
        [['gemini'], ['personal'], 'prepend', 'reviewed'],
        [['codex'], ['personal'], 'symlink', 'reviewed'],
      ]),
    );
    expect(await (await row('cursor')).findByRole('alert')).toHaveTextContent('not UTF-8');
  });

  it('ticks only the targets the search shows', async () => {
    vi.mocked(api.previewSharedAssign).mockImplementation(([name], _e, mode) =>
      Promise.resolve(preview('found', mode!, [name])),
    );
    serve(target('cursor'), target('gemini'));
    renderAt('/extras?tab=instructions');
    await open();
    await userEvent.type(await screen.findByRole('searchbox'), 'gem');
    await userEvent.click(screen.getByRole('checkbox', { name: 'All' }));
    await apply();
    await waitFor(() =>
      expect(vi.mocked(api.applySharedAssign).mock.calls).toEqual([
        [['gemini'], ['personal'], 'prepend', 'found'],
      ]),
    );
  });

  it('goes to a refused row once, not again with every tick', async () => {
    const scroll = vi.fn();
    Element.prototype.scrollIntoView = scroll;
    vi.mocked(api.previewSharedAssign).mockImplementation(([name], _e, mode) =>
      name === 'cursor'
        ? Promise.reject(new Error('not UTF-8'))
        : Promise.resolve(preview('ok', mode!, [name])),
    );
    serve(target('cursor'), target('gemini'), target('codex'));
    renderAt('/extras?tab=instructions');
    await open();
    await tick('cursor');
    await tick('gemini');
    await apply();
    await waitFor(() => expect(scroll).toHaveBeenCalledTimes(1));
    await tick('codex');
    expect(scroll).toHaveBeenCalledTimes(1);
  });

  it('on Escape clears the search or leaves a file first, and keeps the ticks', async () => {
    vi.mocked(api.previewSharedAssign).mockResolvedValue(preview('kept', 'prepend'));
    serve(target('gemini'), target('codex', { assigned: [reads('symlink')] }));
    renderAt('/extras?tab=instructions');
    await open();
    await tick('gemini');
    await userEvent.type(screen.getByRole('searchbox'), 'codex');
    await userEvent.keyboard('{Escape}');
    expect(screen.getByRole('searchbox')).toHaveValue('');
    await openFile('codex');
    await screen.findByRole('button', { name: 'Back' });
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByRole('button', { name: 'Back' })).not.toBeInTheDocument();
    expect((await row('gemini')).getByRole('checkbox', { name: /^gemini/ })).toBeChecked();
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('leaves a file first on Escape after a click on its text too', async () => {
    vi.mocked(api.getSharedRestorePreview).mockResolvedValue({
      kind: 'content' as const,
      path: '',
      content: '',
      current: '# Edited\n',
      drift: false,
    });
    serve(target('codex', { assigned: [{ ...reads('symlink'), status: 'modified' }] }));
    renderAt('/extras?tab=instructions');
    await open();
    await openFile('codex');
    await userEvent.click(within(await screen.findByRole('article')).getByText(/Edited/));
    await userEvent.keyboard('{Escape}');
    expect(screen.queryByRole('button', { name: 'Back' })).not.toBeInTheDocument();
    expect(screen.getByRole('dialog')).toBeInTheDocument();
  });

  it('shows the edit as it is now, not as it was when the file was opened', async () => {
    vi.mocked(api.getSharedRestorePreview).mockResolvedValue({
      kind: 'content' as const,
      path: '',
      content: '',
      current: '# personal\nFirst edit\n',
      drift: false,
    });
    serve(target('codex', { assigned: [{ ...reads('symlink'), status: 'modified' }] }));
    renderAt('/extras?tab=instructions');
    client.setDefaultOptions({ queries: { retry: false, staleTime: 120_000 } });
    await open();
    await openFile('codex');
    await within(await screen.findByRole('article')).findByText(/First edit/);
    vi.mocked(api.getSharedRestorePreview).mockResolvedValue({
      kind: 'content' as const,
      path: '',
      content: '',
      current: '# personal\nSecond edit\n',
      drift: false,
    });
    await userEvent.click(screen.getAllByRole('button', { name: 'Keep the edit' }).at(-1)!);
    expect(await screen.findByText(/^\+ Second edit/)).toBeInTheDocument();
  });

  it('shows that only the line end at the end of the file differs', async () => {
    vi.mocked(api.getSharedRestorePreview).mockResolvedValue({
      kind: 'content' as const,
      path: '',
      content: '',
      current: '# personal',
      drift: false,
    });
    serve(target('codex', { assigned: [{ ...reads('symlink'), status: 'modified' }] }));
    renderAt('/extras?tab=instructions');
    await userEvent.click(await screen.findByRole('button', { name: 'Keep the edit' }));
    expect(await screen.findByText(/No newline at end of file/)).toBeInTheDocument();
  });

  it('does not show what another shared file left as this one', async () => {
    vi.mocked(api.getSharedRestorePreview).mockResolvedValue({
      kind: 'content' as const,
      path: '',
      content: '',
      current:
        '<!-- skillshare:extra src="/h/extras/team/AGENTS.md" sha256=0123456789abcdef -->\nTeam rule\n<!-- /skillshare:extra -->\n',
      drift: false,
    });
    serve(
      target('codex', {
        assigned: [{ ...reads('prepend'), status: 'drift' }, reads('prepend', 'team')],
      }),
    );
    renderAt('/extras?tab=instructions');
    await open();
    await openFile('codex');
    const file = within(await screen.findByRole('article'));
    expect(file.getByRole('heading', { name: 'team' })).toBeInTheDocument();
    expect(file.queryByText(/copy of personal/i)).not.toBeInTheDocument();
  });

  it('does not pass off what another link leads to as the shared file', async () => {
    vi.mocked(api.getSharedRestorePreview).mockResolvedValue({
      kind: 'content',
      path: '',
      content: '',
      current: '# Elsewhere\n',
      drift: false,
    });
    serve(target('gemini', { assigned: [{ ...reads('symlink'), status: 'drift' }] }));
    renderAt('/extras?tab=instructions');
    await open();
    await openFile('gemini');
    const file = within(await screen.findByRole('article'));
    expect(file.getByText(/Elsewhere/)).toBeInTheDocument();
    expect(file.queryByText(/personal/)).not.toBeInTheDocument();
  });

  it('draws no content where a folder is in the way of the file', async () => {
    serve(
      target('gemini', {
        assigned: [{ ...reads('symlink'), status: 'drift', reason: 'directory' }],
      }),
    );
    renderAt('/extras?tab=instructions');
    await open();
    await openFile('gemini');
    expect(
      within(await screen.findByRole('article')).queryByText(/personal/),
    ).not.toBeInTheDocument();
  });

  it('changes how a target gets the file only after Apply, with the token of its preview', async () => {
    vi.mocked(api.previewSharedInstructionsMode).mockResolvedValue(preview('mode-token', 'append'));
    serve(target('gemini', { assigned: [reads('prepend')] }));
    renderAt('/extras?tab=instructions');
    await open();
    await openFile('gemini');
    await userEvent.click(await screen.findByRole('radio', { name: 'At the end' }));
    expect(api.setSharedInstructionsMode).not.toHaveBeenCalled();
    await apply();
    await waitFor(() =>
      expect(api.setSharedInstructionsMode).toHaveBeenCalledWith(
        'personal',
        { target: 'gemini' },
        'append',
        'mode-token',
      ),
    );
  });

  it('takes only this file away from a target that reads two', async () => {
    vi.mocked(api.previewSharedAssign).mockResolvedValue(
      preview('off-token', 'import', ['claude']),
    );
    serve(target('claude', { import: true, assigned: [reads('import', 'team'), reads('import')] }));
    renderAt('/extras?tab=instructions&file=personal');
    await open();
    await tick('claude');
    await apply();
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
    await open();
    await tick('gemini');
    await waitFor(() => expect(screen.getByRole('button', { name: 'Apply' })).toBeEnabled());
    vi.mocked(api.previewSharedAssign).mockResolvedValue(preview('new-token', 'prepend'));
    await apply();
    await screen.findByRole('alert');
    expect(api.applySharedAssign).toHaveBeenCalledTimes(1);
    await apply();
    await waitFor(() =>
      expect(api.applySharedAssign).toHaveBeenLastCalledWith(
        ['gemini'],
        ['personal'],
        'prepend',
        'new-token',
      ),
    );
  });

  it('does not write a later target that no longer matches its preview', async () => {
    let later = false;
    vi.mocked(api.previewSharedAssign).mockImplementation((targets) => {
      const p = preview('token', 'import', targets);
      if (later && targets[0] === 'codex') p.changes[0].before = '# Edited since\n';
      return Promise.resolve(p);
    });
    serve(
      target('claude', { import: true, assigned: [reads('import')] }),
      target('codex', { import: true, assigned: [reads('import', 'team'), reads('import')] }),
    );
    renderAt('/extras?tab=instructions&file=personal');
    await open();
    await userEvent.click(await screen.findByRole('checkbox', { name: 'All' }));
    await waitFor(() => expect(screen.getByRole('button', { name: 'Apply' })).toBeEnabled());
    later = true;
    await apply();
    expect(await (await row('codex')).findByRole('alert')).toBeInTheDocument();
    expect(vi.mocked(api.applySharedAssign).mock.calls).toEqual([
      [['claude'], [], undefined, 'token'],
    ]);
  });

  it('does not take a folder off when its file changed since the preview', async () => {
    const file = (current: string) => ({
      kind: 'delete' as const,
      path: '/h/notes/AGENTS.md',
      content: '',
      current,
      drift: false,
    });
    vi.mocked(api.getLocationRestorePreview).mockResolvedValue(file('# Old\n'));
    vi.mocked(api.listSharedInstructions).mockResolvedValue({
      files: [
        {
          ...shared('personal'),
          locations: [
            { path: '/h/notes', file: '/h/notes/AGENTS.md', mode: 'copy', status: 'synced' },
          ],
        },
      ],
      targets: [target('gemini')],
      file_links: true,
    });
    renderAt('/extras?tab=instructions');
    await open();
    await tick('/h/notes');
    await waitFor(() => expect(screen.getByRole('button', { name: 'Apply' })).toBeEnabled());
    vi.mocked(api.getLocationRestorePreview).mockResolvedValue(file('# Edited since\n'));
    await apply();
    expect(await (await row('/h/notes')).findByRole('alert')).toBeInTheDocument();
    expect(api.removeInstructionLocation).not.toHaveBeenCalled();
  });

  it('syncs what fell behind, but not a file with a folder in the way', async () => {
    const copy = (status: string, reason?: 'directory') => ({
      assigned: [{ name: 'personal', mode: 'copy', status, reason } as const],
    });
    serve(
      target('codex', copy('drift')),
      target('gemini', copy('not synced', 'directory')),
      target('zed', copy('not synced')),
    );
    renderAt('/extras?tab=instructions');
    expect(await screen.findByText('Needs a sync: codex, zed')).toBeInTheDocument();
  });

  describe('coming from the page of a target', () => {
    const all = () => [
      target('universal', { assigned: [reads('copy')] }),
      target('warp', { same_as: 'universal' }),
      target('gemini'),
    ];

    it('opens the file it reads', async () => {
      serve(...all());
      renderAt('/extras?tab=instructions&target=warp');
      expect(
        await screen.findByRole('dialog', { name: 'What universal, warp reads' }),
      ).toBeInTheDocument();
    });

    it('looks for it in the list when it does not read the file, only the first time', async () => {
      serve(...all());
      renderAt('/extras?tab=instructions&target=gemini');
      expect(await screen.findByRole('searchbox')).toHaveValue('gemini');
      await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
      await waitFor(() => expect(screen.queryByRole('searchbox')).toBeNull());
      await open();
      expect(await screen.findByRole('searchbox')).toHaveValue('');
    });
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

describe('A tool that is not a target', () => {
  const target = (name: string, more: Partial<SharedInstructionsTarget> = {}) => ({
    name,
    path: `/h/${name}/AGENTS.md`,
    import: false,
    exists: false,
    assigned: [],
    ...more,
  });
  beforeEach(() => {
    vi.mocked(api.listSharedInstructions).mockResolvedValue({
      files: [shared('personal')],
      targets: [
        target('codex'),
        target('zed', { rider_of: 'universal', rider_path: '~/.agents/skills' }),
      ],
      file_links: true,
    });
  });

  it('is not ticked for a new file', async () => {
    renderAt('/?tab=instructions', true);
    expect(await screen.findByRole('checkbox', { name: 'codex' })).toBeChecked();
    expect(screen.getByRole('checkbox', { name: 'zed' })).not.toBeChecked();
  });

  it('is left out of All', async () => {
    vi.mocked(api.previewSharedAssign).mockResolvedValue({ changes: [], token: 't' });
    const user = userEvent.setup();
    renderAt('/?tab=instructions&file=personal');
    await user.click(await screen.findByRole('button', { name: en['instructions.who.open'] }));
    await user.click(screen.getByRole('checkbox', { name: en['instructions.who.all'] }));
    expect(screen.getByRole('checkbox', { name: /codex/i })).toBeChecked();
    expect(screen.getByRole('checkbox', { name: /zed/i })).not.toBeChecked();
  });
});
