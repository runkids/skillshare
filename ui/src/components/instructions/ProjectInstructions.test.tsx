import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, it, vi } from 'vitest';
import { api } from '../../api/client';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import ProjectInstructions from './ProjectInstructions';

vi.mock('./ProjectSharedFiles', () => ({ default: () => null }));

it('names the file that gained the import, even when a local file blocked fallback', async () => {
  vi.spyOn(api, 'getProjectInstructions').mockResolvedValue({
    path: '/project/AGENTS.md',
    exists: true,
    content: 'Rules',
    size: 5,
    targets: [
      { target: 'claude', file: 'CLAUDE.local.md', how: 'shadowed', shim: 'import', reads: false },
    ],
  });
  vi.spyOn(api, 'addProjectInstructionsShim').mockResolvedValue({
    success: true,
    target: { target: 'claude', file: 'CLAUDE.md', how: 'import', reads: true },
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <I18nProvider>
        <ToastProvider>
          <ProjectInstructions creating={false} setCreating={vi.fn()} />
        </ToastProvider>
      </I18nProvider>
    </QueryClientProvider>,
  );
  await userEvent.click(await screen.findByRole('button', { name: 'Add @AGENTS.md' }));
  expect(
    await screen.findByText('claude now reads AGENTS.md through CLAUDE.md.'),
  ).toBeInTheDocument();
});
