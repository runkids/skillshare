import { useState } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { api } from '../../api/client';
import type { SharedInstructionsFile } from '../../api/client';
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
      resolveSharedInstructions: vi.fn().mockResolvedValue({ success: true }),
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

const renderAt = (url: string, creating = false) => {
  const router = createMemoryRouter(
    [
      {
        path: '*',
        element: (
          <QueryClientProvider client={new QueryClient()}>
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

describe('Shared file sizes', () => {
  it("shows a file's count, and on a target's row the synced total and every file left out of it", async () => {
    const target = (name: string, uses: Record<string, string> = {}) => ({
      name,
      path: `/h/.${name}/AGENTS.md`,
      import: true,
      exists: true,
      assigned: Object.entries(uses).map(([used, status]) => ({
        name: used,
        mode: 'import',
        status,
      })),
    });
    vi.mocked(api.listSharedInstructions).mockResolvedValue({
      files: [
        { ...shared('house'), tokens: 412 },
        { ...shared('go'), tokens: 380 },
        { ...shared('empty'), tokens: 0 },
        { ...shared('lost'), exists: false, tokens: 0 },
      ],
      targets: [
        target('claude', { house: 'synced', go: 'synced' }),
        target('codex'),
        target('gemini', { house: 'synced', go: 'drift' }),
        // The selected file's own status has its column, so the line does not repeat it.
        target('opencode', { house: 'modified', go: 'not synced' }),
        // A hint that does not name go leaves it named on its own.
        target('universal', { house: 'drift', go: 'modified' }),
        // Attached files with nothing synced total 0.
        target('windsurf', { house: 'drift' }),
      ],
      file_links: true,
    });
    renderAt('/extras?tab=instructions&file=house');

    expect(await screen.findByRole('button', { name: /house.*~412 tokens/ })).toBeTruthy();
    expect(screen.getByRole('button', { name: /empty.*~0 tokens/ })).toBeTruthy();
    // A missing source has nothing to measure.
    expect(screen.getByRole('button', { name: /lost/ }).textContent).not.toContain('tokens');
    // go is not the selected file, and still counts.
    const note = (name: string) =>
      screen
        .getByRole('checkbox', { name: `Select ${name}` })
        .closest('.ss-r')!
        .querySelector('p')?.textContent;
    expect(note('claude')).toBe('~792 tokens from shared files · Also uses go');
    expect(note('gemini')).toBe('~412 tokens from shared files · Also uses go (drift)');
    expect(note('opencode')).toBe('~0 tokens from shared files · Also uses go (not synced)');
    expect(note('universal')).toBe(
      '~0 tokens from shared files · go: modified · The import line is gone; a sync adds it back.',
    );
    expect(note('windsurf')).toMatch(/^~0 tokens from shared files · /);
    expect(note('codex')).toBeUndefined();
  });
});
