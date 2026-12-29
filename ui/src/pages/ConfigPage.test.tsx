import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError } from '../api/client';
import type { Overview } from '../api/client';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
import { queryKeys } from '../lib/queryKeys';
import ConfigPage from './ConfigPage';

vi.mock('../context/AppContext', () => ({ useAppContext: () => ({ isProjectMode: false }) }));
// CodeMirror does not edit under jsdom; a textarea stands in for the editor, and a stub view records
// where the page puts the cursor.
const view = {
  text: '',
  state: {
    doc: {
      get length() {
        return view.text.length;
      },
      toString: () => view.text,
    },
  },
  dispatch: vi.fn(),
  focus: vi.fn(),
};
vi.mock('@uiw/react-codemirror', () => ({
  default: ({
    value,
    onChange,
    onCreateEditor,
    readOnly,
  }: {
    value: string;
    onChange: (v: string) => void;
    readOnly?: boolean;
    onCreateEditor?: (v: unknown) => void;
  }) => {
    view.text = value;
    onCreateEditor?.(view);
    return (
      <textarea
        aria-label="editor"
        value={value}
        readOnly={readOnly}
        onChange={(e) => onChange(e.target.value)}
      />
    );
  },
}));
vi.mock('../api/client', async (load) => {
  const actual = await load<typeof import('../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      getOverview: vi.fn(),
      getConfig: vi.fn(),
      putConfig: vi.fn(),
      getSkillignore: vi.fn(),
      putSkillignore: vi.fn(),
      getAgentignore: vi.fn(),
      putAgentignore: vi.fn(),
    },
  };
});

function renderPage(query: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const router = createMemoryRouter(
    [
      {
        path: '/config',
        element: (
          <QueryClientProvider client={client}>
            <I18nProvider>
              <ToastProvider>
                <ConfigPage />
              </ToastProvider>
            </I18nProvider>
          </QueryClientProvider>
        ),
      },
      { path: '/sync', element: <div>Sync page</div> },
    ],
    { initialEntries: ['/sync', `/config?${query}`] },
  );
  render(<RouterProvider router={router} />);
  return { client, router };
}

describe('ConfigPage', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.getOverview).mockResolvedValue({} as Overview);
    vi.mocked(api.getConfig).mockResolvedValue({
      config: {},
      raw: 'source: ~/skills\n',
      revision: 'loaded',
    });
    vi.mocked(api.getSkillignore).mockResolvedValue({
      exists: true,
      path: '',
      raw: 'draft-*\n',
      revision: 'loaded',
    });
    vi.mocked(api.getAgentignore).mockResolvedValue({
      exists: true,
      path: '',
      raw: 'old-*\n',
      revision: 'loaded',
    });
  });

  it('guards an edited ignore file on reload and navigation to another settings tab', async () => {
    const user = userEvent.setup();
    const { router } = renderPage('tab=skillignore');
    const editor = await screen.findByDisplayValue('draft-*');
    fireEvent.change(editor, { target: { value: 'edited' } });
    const reload = new Event('beforeunload', { cancelable: true });
    window.dispatchEvent(reload);
    expect(reload.defaultPrevented).toBe(true);
    await act(async () => {
      await router.navigate('/sync');
    });
    await user.click(await screen.findByRole('button', { name: 'Cancel' }));
    expect(editor).toHaveValue('edited');
    await act(async () => {
      await router.navigate('/config?tab=agentignore');
    });
    await user.click(await screen.findByRole('button', { name: 'Discard' }));
    expect(await screen.findByDisplayValue('old-*')).toBeVisible();
    await act(async () => {
      await router.navigate('/config?tab=skillignore');
    });
    expect(await screen.findByDisplayValue('draft-*')).toBeVisible();
  });

  it('reverts the open ignore file, not config.yaml', async () => {
    const user = userEvent.setup();
    renderPage('tab=skillignore');

    const editor = await screen.findByDisplayValue('draft-*');
    fireEvent.change(editor, { target: { value: 'draft-*\ntmp-*\n' } });
    await user.click(screen.getAllByRole('button', { name: 'Revert' })[0]);
    await user.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: 'Revert' }),
    );

    expect((screen.getByLabelText('editor') as HTMLTextAreaElement).value).toBe('draft-*\n');
  });

  it('keeps the text when config.yaml changed underneath, until Reload', async () => {
    const user = userEvent.setup();
    vi.mocked(api.putConfig).mockRejectedValue(
      new ApiError(409, 'config changed', { code: 'config_changed' }),
    );
    const { client } = renderPage('tab=config');

    const editor = await screen.findByDisplayValue('source: ~/skills');
    fireEvent.change(editor, { target: { value: 'source: ~/mine\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    const dialog = await screen.findByRole('dialog');

    expect(api.putConfig).toHaveBeenCalledWith('source: ~/mine\n', 'loaded');
    expect((editor as HTMLTextAreaElement).value).toBe('source: ~/mine\n');
    expect(screen.getByRole('button', { name: 'Save', hidden: true })).toBeEnabled();

    // The overview never answers, so a Reload that waited for it would keep the dialog up.
    vi.mocked(api.getOverview)
      .mockClear()
      .mockReturnValue(new Promise(() => {}));
    let finishReread = () => {};
    vi.mocked(api.getConfig).mockReturnValue(
      new Promise((resolve) => {
        finishReread = () =>
          resolve({ config: {}, raw: 'source: ~/theirs\n', revision: 'current' });
      }),
    );
    await user.click(within(dialog).getByRole('button', { name: 'Reload' }));

    // Up until the file arrives, so nothing can be typed that it would then replace.
    expect(dialog).toBeInTheDocument();
    // Nor can it be dismissed meanwhile, and a second Reload must not close it early.
    await user.click(within(dialog).getByRole('button', { name: 'Reload' }));
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));
    await user.keyboard('{Escape}');
    expect(dialog).toBeInTheDocument();
    // What else reads config.yaml is refreshed, as after a save.
    expect(api.getOverview).toHaveBeenCalled();

    finishReread();
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect((editor as HTMLTextAreaElement).value).toBe('source: ~/theirs\n');

    // A background re-read holds the dialog only while it runs: Cancel and Escape work after it.
    for (const dismiss of [
      () => user.click(screen.getByRole('button', { name: 'Cancel' })),
      () => user.keyboard('{Escape}'),
    ]) {
      fireEvent.change(editor, { target: { value: 'source: ~/mine\n' } });
      await user.click(screen.getByRole('button', { name: 'Save' }));
      await screen.findByRole('dialog');
      vi.mocked(api.getConfig).mockReturnValue(
        new Promise((resolve) => {
          finishReread = () =>
            resolve({ config: {}, raw: 'source: ~/theirs\n', revision: 'current' });
        }),
      );
      act(() => void client.refetchQueries({ queryKey: queryKeys.config }));
      const cancel = screen.getByRole('button', { name: 'Cancel' });
      await waitFor(() => expect(cancel).toBeDisabled());
      finishReread();
      await waitFor(() => expect(cancel).toBeEnabled());
      await dismiss();
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    }
  });

  it.each([
    ['skillignore', 'draft-*', 'putSkillignore'],
    ['agentignore', 'old-*', 'putAgentignore'],
  ] as const)('keeps the text when .%s changed underneath', async (tab, loaded, put) => {
    const user = userEvent.setup();
    vi.mocked(api[put]).mockRejectedValue(new ApiError(409, 'changed', { code: 'config_changed' }));
    renderPage(`tab=${tab}`);

    const editor = await screen.findByDisplayValue(loaded);
    fireEvent.change(editor, { target: { value: 'mine\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));

    expect(await screen.findByRole('dialog')).toHaveTextContent(`.${tab}`);
    expect(api[put]).toHaveBeenCalledWith('mine\n', 'loaded');
    expect((editor as HTMLTextAreaElement).value).toBe('mine\n');
  });

  it('reloads the file whose save was refused, not the tab open by then', async () => {
    const user = userEvent.setup();
    let refuse = () => {};
    vi.mocked(api.putSkillignore).mockReturnValue(
      new Promise((_, reject) => {
        refuse = () => reject(new ApiError(409, 'changed', { code: 'config_changed' }));
      }),
    );
    renderPage('tab=skillignore');

    fireEvent.change(await screen.findByDisplayValue('draft-*'), { target: { value: 'mine\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await user.click(screen.getByRole('button', { name: 'config.yaml' }));
    await user.click(
      within(await screen.findByRole('dialog')).getByRole('button', { name: 'Discard' }),
    );
    const editor = await screen.findByDisplayValue('source: ~/skills');
    fireEvent.change(editor, { target: { value: 'source: ~/mine\n' } });
    refuse();

    const dialog = await screen.findByRole('dialog');
    expect(dialog).toHaveTextContent('.skillignore');
    await user.click(within(dialog).getByRole('button', { name: 'Reload' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    expect((screen.getByLabelText('editor') as HTMLTextAreaElement).value).toBe('source: ~/mine\n');
  });

  it('finishes a save on the re-read config, without waiting for other views', async () => {
    const user = userEvent.setup();
    let finishWrite = () => {};
    vi.mocked(api.putConfig).mockReturnValue(
      new Promise((resolve) => {
        finishWrite = () => resolve({ success: true, warnings: [] });
      }),
    );
    renderPage('tab=config');

    const editor = await screen.findByDisplayValue('source: ~/skills');
    // The overview never answers, so a save that waited for it would never finish.
    vi.mocked(api.getOverview).mockReturnValue(new Promise(() => {}));
    let finishReread = () => {};
    vi.mocked(api.getConfig).mockReturnValue(
      new Promise((resolve) => {
        // Another writer changes the file between the save and the re-read.
        finishReread = () => resolve({ config: {}, raw: 'source: ~/theirs\n', revision: 'theirs' });
      }),
    );
    fireEvent.change(editor, { target: { value: 'source: ~/mine\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    // No typing during the write, nor during the re-read that replaces the editor's text.
    await user.type(editor, 'x');
    finishWrite();
    await user.type(editor, 'x');
    expect((editor as HTMLTextAreaElement).value).toBe('source: ~/mine\n');

    finishReread();
    await screen.findByRole('button', { name: 'Save' });
    await user.type(editor, 'mode: copy');
    expect((editor as HTMLTextAreaElement).value).toBe('source: ~/theirs\nmode: copy');
    await user.click(screen.getByRole('button', { name: 'Save' }));

    expect(api.putConfig).toHaveBeenLastCalledWith(expect.any(String), 'theirs');

    // Text the formatter turns back into the loaded file: the re-read brings the same data, which
    // leaves the editor alone, so the save itself must show the formatted text.
    await screen.findByRole('button', { name: 'Save' });
    fireEvent.change(editor, { target: { value: 'source:    ~/theirs\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect((editor as HTMLTextAreaElement).value).toBe('source: ~/theirs\n'));
  });
});
