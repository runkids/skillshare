import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { http } from '../../api/http';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import BundleRemoveDialog from './BundleRemoveDialog';

vi.mock('../../api/http', async (load) => ({
  ...(await load<typeof import('../../api/http')>()),
  http: { get: vi.fn(), post: vi.fn() },
}));

const outcome = {
  result: {
    name: 'aws-core',
    items: [
      { kind: 'skill', name: 'aws-cdk', action: 'remove' },
      { kind: 'skill', name: 'aws-iam', action: 'modified' },
      { kind: 'mcp', name: 'aws-mcp', action: 'remove' },
    ],
  },
  failure: '',
};

const removeBodies = () =>
  vi
    .mocked(http.post)
    .mock.calls.filter(([path]) => path === '/bundles/aws-core/remove')
    .map(([, body]) => body);

describe('BundleRemoveDialog', () => {
  beforeEach(() => {
    vi.mocked(http.post).mockReset().mockResolvedValue(outcome);
  });

  // The dry run is the preview; only the button removes for real.
  it('removes nothing until the user confirms, then removes for real', async () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <ToastProvider>
            <BundleRemoveDialog name="aws-core" onClose={() => {}} />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>,
    );
    await screen.findByText('aws-cdk');
    expect(removeBodies()).toEqual([{ dryRun: true }]);

    fireEvent.click(screen.getByRole('button', { name: 'Remove' }));
    await waitFor(() => expect(removeBodies()).toEqual([{ dryRun: true }, { dryRun: false }]));
  });
});
