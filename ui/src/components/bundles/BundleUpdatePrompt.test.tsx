import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { http } from '../../api/http';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import BundleUpdatePrompt from './BundleUpdatePrompt';
import { useBundleActions } from './useBundles';

vi.mock('../../api/http', async (load) => ({
  ...(await load<typeof import('../../api/http')>()),
  http: { get: vi.fn(), post: vi.fn() },
}));

function Harness() {
  const actions = useBundleActions();
  return (
    <>
      <button onClick={() => void actions.update('aws-core')}>go</button>
      <BundleUpdatePrompt actions={actions} />
    </>
  );
}

const updateBodies = () =>
  vi
    .mocked(http.post)
    .mock.calls.filter(([path]) => path === '/bundles/aws-core/update')
    .map(([, body]) => body);

describe('BundleUpdatePrompt', () => {
  beforeEach(() => {
    vi.mocked(http.post)
      .mockReset()
      .mockResolvedValueOnce({
        result: {
          name: 'aws-core',
          status: 'security_blocked',
          latestCommit: 'abc123',
          items: [
            { kind: 'skill', name: 'aws-cdk', action: 'blocked', reason: 'aws-cdk [HIGH]: x' },
          ],
        },
        failure: 'security audit blocked 1 skill(s)',
      })
      .mockResolvedValueOnce({ result: { name: 'aws-core', status: 'updated' }, failure: '' });
  });

  // The findings were shown for one commit; accepting them must not accept another.
  it('shows what the audit stopped and updates anyway only for that commit', async () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <ToastProvider>
            <Harness />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>,
    );
    fireEvent.click(screen.getByText('go'));
    await screen.findByText('aws-cdk [HIGH]: x');
    fireEvent.click(screen.getByRole('button', { name: 'Update anyway' }));
    await waitFor(() =>
      expect(updateBodies()).toEqual([{}, { acceptAudit: true, commit: 'abc123' }]),
    );
    await waitFor(() => expect(screen.queryByText('aws-cdk [HIGH]: x')).toBeNull());
  });

  // Confirming the server change and then accepting the audit's findings: the second request
  // still carries the confirmation, or the update would stop at the servers again.
  it('confirms a server change, then keeps that confirmation when it updates anyway', async () => {
    vi.mocked(http.post)
      .mockReset()
      .mockResolvedValueOnce({
        result: {
          name: 'aws-core',
          status: 'needs_confirm',
          latestCommit: 'abc123',
          items: [
            {
              kind: 'mcp',
              name: 'aws-mcp',
              action: 'update',
              details: ['changed: args', 'args: a==1 → a==2'],
              confirm: true,
            },
            {
              kind: 'mcp',
              name: 'helper',
              action: 'install',
              details: ['npx helper'],
              confirm: true,
            },
          ],
        },
        failure: '',
      })
      .mockResolvedValueOnce({
        result: {
          name: 'aws-core',
          status: 'security_blocked',
          latestCommit: 'abc123',
          items: [
            { kind: 'skill', name: 'aws-cdk', action: 'blocked', reason: 'aws-cdk [HIGH]: x' },
          ],
        },
        failure: '',
      })
      .mockResolvedValueOnce({ result: { name: 'aws-core', status: 'updated' }, failure: '' });
    render(
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <ToastProvider>
            <Harness />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>,
    );
    fireEvent.click(screen.getByText('go'));
    // A server the plugin adds is listed too, with what it would run.
    expect(await screen.findByText('npx helper')).toBeInTheDocument();
    fireEvent.click(await screen.findByRole('button', { name: 'Apply the update' }));
    fireEvent.click(await screen.findByRole('button', { name: 'Update anyway' }));
    await waitFor(() =>
      expect(updateBodies()).toEqual([
        {},
        { confirmMcp: true, commit: 'abc123' },
        { confirmMcp: true, acceptAudit: true, commit: 'abc123' },
      ]),
    );
  });
});
