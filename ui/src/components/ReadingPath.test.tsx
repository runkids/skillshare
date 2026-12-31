import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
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
          <ReadingPathDialog onClose={() => {}} />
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
});
