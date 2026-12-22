import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError } from '../api/client';
import type { Overview } from '../api/client';
import { ToastProvider } from '../components/Toast';
import { I18nProvider } from '../i18n';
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
      getAgentignore: vi.fn(),
    },
  };
});

function renderPage(query: string) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <MemoryRouter initialEntries={[`/config?${query}`]}>
      <QueryClientProvider client={client}>
        <I18nProvider>
          <ToastProvider>
            <ConfigPage />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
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
    vi.mocked(api.getSkillignore).mockResolvedValue({ exists: true, path: '', raw: 'draft-*\n' });
    vi.mocked(api.getAgentignore).mockResolvedValue({ exists: true, path: '', raw: 'old-*\n' });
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

  it('sends the revision of the file it just saved with the next save', async () => {
    const user = userEvent.setup();
    vi.mocked(api.putConfig).mockResolvedValue({ success: true, warnings: [] });
    renderPage('tab=config');

    const editor = await screen.findByDisplayValue('source: ~/skills');
    vi.mocked(api.getConfig).mockResolvedValue({
      config: {},
      raw: 'source: ~/mine\n# re-read\n',
      revision: 'saved',
    });
    fireEvent.change(editor, { target: { value: 'source: ~/mine\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() =>
      expect((editor as HTMLTextAreaElement).value).toBe('source: ~/mine\n# re-read\n'),
    );

    fireEvent.change(editor, { target: { value: 'source: ~/next\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));

    expect(api.putConfig).toHaveBeenLastCalledWith('source: ~/next\n', 'saved');
  });

  it('keeps the text when config.yaml changed underneath, until Reload', async () => {
    const user = userEvent.setup();
    vi.mocked(api.putConfig).mockRejectedValue(
      new ApiError(409, 'config changed', { code: 'config_changed' }),
    );
    renderPage('tab=config');

    const editor = await screen.findByDisplayValue('source: ~/skills');
    fireEvent.change(editor, { target: { value: 'source: ~/mine\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    const dialog = await screen.findByRole('dialog');

    expect(api.putConfig).toHaveBeenCalledWith('source: ~/mine\n', 'loaded');
    expect((editor as HTMLTextAreaElement).value).toBe('source: ~/mine\n');
    expect(screen.getByRole('button', { name: 'Save', hidden: true })).toBeEnabled();

    vi.mocked(api.getConfig).mockResolvedValue({
      config: {},
      raw: 'source: ~/theirs\n',
      revision: 'current',
    });
    await user.click(within(dialog).getByRole('button', { name: 'Reload' }));

    await waitFor(() =>
      expect((screen.getByLabelText('editor') as HTMLTextAreaElement).value).toBe(
        'source: ~/theirs\n',
      ),
    );
  });

  it('takes no typing while a save is running', async () => {
    const user = userEvent.setup();
    let finish = () => {};
    vi.mocked(api.putConfig).mockReturnValue(
      new Promise((resolve) => {
        finish = () => resolve({ success: true, warnings: [] });
      }),
    );
    renderPage('tab=config');

    const editor = await screen.findByDisplayValue('source: ~/skills');
    fireEvent.change(editor, { target: { value: 'source: ~/mine\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await user.type(editor, 'x');
    expect((editor as HTMLTextAreaElement).value).toBe('source: ~/mine\n');

    vi.mocked(api.getConfig).mockResolvedValue({
      config: {},
      raw: 'source: ~/mine\n',
      revision: 'saved',
    });
    finish();
    await screen.findByRole('button', { name: 'Save' });
    await user.type(editor, 'x');

    expect((editor as HTMLTextAreaElement).value).toBe('source: ~/mine\nx');
  });

  it('finishes a save on the re-read config, without waiting for other views', async () => {
    const user = userEvent.setup();
    vi.mocked(api.putConfig).mockResolvedValue({ success: true, warnings: [] });
    renderPage('tab=config');

    const editor = await screen.findByDisplayValue('source: ~/skills');
    let finishOverview = () => {};
    vi.mocked(api.getOverview).mockReturnValue(
      new Promise((resolve) => {
        finishOverview = () => resolve({} as Overview);
      }),
    );
    // Another writer changes the file between the save and the re-read.
    vi.mocked(api.getConfig).mockResolvedValue({
      config: {},
      raw: 'source: ~/theirs\n',
      revision: 'theirs',
    });
    fireEvent.change(editor, { target: { value: 'source: ~/mine\n' } });
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await screen.findByDisplayValue('source: ~/theirs');
    await user.type(editor, 'mode: copy');
    finishOverview();
    // Let a save that was waiting on the overview finish before reading the editor.
    await new Promise((resolve) => setTimeout(resolve, 20));

    expect((editor as HTMLTextAreaElement).value).toBe('source: ~/theirs\nmode: copy');
    await user.click(screen.getByRole('button', { name: 'Save' }));
    expect(api.putConfig).toHaveBeenLastCalledWith('source: ~/theirs\n\nmode: copy\n', 'theirs');
  });
});
