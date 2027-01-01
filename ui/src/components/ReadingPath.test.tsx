import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api } from '../api/client';
import { I18nProvider } from '../i18n';
import { ReadingPathDialog } from './ReadingPath';

const context = vi.hoisted(() => ({ isProjectMode: false }));
vi.mock('../context/AppContext', () => ({ useAppContext: () => context }));
vi.mock('../api/client', async (load) => {
  const actual = await load<typeof import('../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      listSharedInstructions: vi.fn(),
      getProjectInstructions: vi.fn(),
      getMemoryGuidance: vi.fn().mockResolvedValue({ targets: [] }),
    },
  };
});

const show = () =>
  render(
    <MemoryRouter>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ReadingPathDialog page="instructions" onClose={() => {}} />
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );

describe('ReadingPathDialog', () => {
  beforeEach(() => {
    context.isProjectMode = false;
  });

  it('says so when no target has an instruction file', async () => {
    vi.mocked(api.listSharedInstructions).mockResolvedValue({
      files: [],
      targets: [],
      file_links: true,
    });
    show();
    expect(
      await screen.findByText('No tools with instruction files are configured.'),
    ).toBeInTheDocument();
  });

  it('says why the files of a project cannot be read', async () => {
    context.isProjectMode = true;
    vi.mocked(api.getProjectInstructions).mockRejectedValue(new Error('permission denied'));
    show();
    expect(await screen.findByText(/permission denied/)).toBeInTheDocument();
  });

  it('keeps the path of a pressed box and opens its page from there', async () => {
    const box = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(1000);
    // jsdom has no layout: the picture is drawn once its width is known.
    vi.stubGlobal(
      'ResizeObserver',
      class {
        tell: () => void;
        constructor(tell: () => void) {
          this.tell = tell;
        }
        observe() {
          this.tell();
        }
        disconnect() {}
      },
    );
    const reads = (name: string, files: string[]) => ({
      name,
      path: `/${name}/AGENTS.md`,
      exists: true,
      assigned: files.map((file) => ({ name: file, mode: 'symlink', status: 'synced' })),
    });
    vi.mocked(api.listSharedInstructions).mockResolvedValue({
      files: ['general', 'writing'].map((name) => ({ name, path: `/s/${name}/AGENTS.md` })),
      targets: [reads('codex', ['general']), reads('amp', ['writing'])],
      file_links: true,
    } as never);
    show();
    const codex = await screen.findByRole('button', { name: 'codex' });
    await userEvent.click(codex);
    expect(codex).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('button', { name: /^general/ }).parentElement).toHaveClass('lit');
    expect(screen.getByRole('button', { name: /^writing/ }).parentElement).toHaveClass('away');
    await userEvent.click(screen.getByRole('button', { name: /^general/ }));
    expect(screen.getByRole('link', { name: 'Open general' })).toHaveAttribute(
      'href',
      '/?tab=instructions&file=general',
    );
    box.mockRestore();
    vi.unstubAllGlobals();
  });
});
