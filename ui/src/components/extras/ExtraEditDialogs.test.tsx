import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Extra } from '../../api/client';
import { http } from '../../api/http';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import { EditTargetDialog } from './ExtraEditDialogs';

vi.mock('../../api/http', async (load) => ({
  ...(await load<typeof import('../../api/http')>()),
  http: { get: vi.fn(), post: vi.fn(), put: vi.fn() },
}));

const rules: Extra = {
  name: 'shop-web@rules',
  project: 'shop-web',
  source_dir: '/home/u/extras/projects/shop-web/rules',
  source_type: 'per-extra',
  file_count: 1,
  source_exists: true,
  targets: [
    {
      path: '/home/u/work/shop-web/.claude/rules',
      rel_path: '.claude/rules',
      mode: 'merge',
      flatten: false,
      file_count: 1,
      status: 'synced',
    },
  ],
};

describe('EditTargetDialog', () => {
  beforeEach(() => {
    vi.mocked(http.post)
      .mockReset()
      .mockResolvedValue({
        files: [{ file: 'lint.md', status: 'synced' }],
        unmatched: [],
      });
    vi.mocked(http.put).mockReset().mockResolvedValue({ success: true });
  });

  // A project directory extra with a file preview opens, and a moved target is
  // sent as a path from the project folder.
  it('sends a project target path relative to the project folder', async () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <ToastProvider>
            <EditTargetDialog
              extra={rules}
              target={rules.targets[0]}
              extensions={[]}
              markFor={() => null}
              onClose={() => {}}
              onSaved={() => {}}
            />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>,
    );
    await screen.findAllByText('lint.md');

    fireEvent.change(screen.getByDisplayValue('.claude/rules'), {
      target: { value: './.cursor/rules/' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Save and sync' }));

    await waitFor(() => expect(http.put).toHaveBeenCalled());
    const [url, body] = vi.mocked(http.put).mock.calls[0];
    expect([url, (body as { path: string; target: { path: string } }).target.path]).toEqual([
      '/extras/shop-web%40rules/targets',
      '.cursor/rules',
    ]);
  });
});
