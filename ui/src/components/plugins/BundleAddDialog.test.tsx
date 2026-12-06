import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import BundleAddDialog from './BundleAddDialog';
import { bundlesApi } from '../../api/bundles';

vi.mock('../../i18n', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../../i18n')>()),
  useT: () => (key: string) => key,
}));
vi.mock('../Toast', () => ({ useToast: () => ({ toast: vi.fn() }) }));
vi.mock('../../api/bundles', () => ({
  bundlesApi: { list: vi.fn(), discover: vi.fn(), preview: vi.fn(), apply: vi.fn() },
}));
vi.mock('../../hooks/useSharedQueries', () => ({
  useSkillsQuery: () => ({
    data: { resources: [{ kind: 'skill', relPath: 'aws-lambda', name: 'aws-lambda' }] },
  }),
  useMcpQuery: () => ({
    data: { source: { servers: { 'aws-mcp': { command: 'uvx' } }, targets: [] }, paths: {} },
  }),
}));

describe('BundleAddDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(bundlesApi.list).mockResolvedValue({ bundles: [] });
    vi.mocked(bundlesApi.discover).mockResolvedValue({
      source: '/demo',
      plugins: [
        {
          name: 'aws-core',
          path: '.',
          skills: [
            { name: 'aws-cdk', relPath: 'skills/aws-cdk' },
            { name: 'aws-lambda', relPath: 'skills/aws-lambda' },
          ],
          mcpServers: [{ name: 'aws-mcp', server: { command: 'uvx' } }],
        },
      ],
    });
    vi.mocked(bundlesApi.preview).mockResolvedValue({ result: null, failure: '' });
  });

  it('never sends a skill or server whose name the user already has', async () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <BundleAddDialog source="/demo" onClose={() => {}} />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByText('plugins.preview'));
    await waitFor(() => expect(bundlesApi.preview).toHaveBeenCalled());
    expect(bundlesApi.preview).toHaveBeenCalledWith({
      source: '/demo',
      plugin: 'aws-core',
      skills: { include: ['aws-cdk'] },
    });
  });

  // A plugin in one tool's own format cannot be unpacked; the dialog says so and offers to add it whole.
  it('offers to add a plugin without a root plugin.json as a plugin', async () => {
    vi.mocked(bundlesApi.discover).mockResolvedValue({
      source: '/demo',
      plugins: [
        {
          name: 'superpowers',
          path: '.',
          skills: [],
          mcpServers: [],
          problem: 'no Agent Plugins root plugin.json manifest',
          problemKey: 'bundle.add.problem.noManifest',
        },
      ],
    });
    const onPlugin = vi.fn();
    render(
      <QueryClientProvider client={new QueryClient()}>
        <BundleAddDialog source="/demo" onPlugin={onPlugin} onClose={() => {}} />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByText('bundle.add.problem.addWhole'));
    expect(onPlugin).toHaveBeenCalled();
  });

  // What Review and the audit showed belongs to one commit; Apply and Add anyway accept only that.
  it('applies and adds anyway only for the commit it showed', async () => {
    vi.mocked(bundlesApi.preview).mockResolvedValue({
      result: {
        bundle: { name: 'aws-core', source: '/demo' },
        commit: 'abc123',
        items: [{ kind: 'skill', name: 'aws-cdk', action: 'install' }],
      },
      failure: '',
    });
    vi.mocked(bundlesApi.apply)
      .mockResolvedValueOnce({
        result: {
          bundle: { name: 'aws-core', source: '/demo' },
          commit: 'abc123',
          items: [
            { kind: 'skill', name: 'aws-cdk', action: 'blocked', reason: 'aws-cdk [HIGH]: x' },
          ],
        },
        failure: 'security audit blocked 1 skill(s)',
      })
      .mockResolvedValueOnce({ result: null, failure: '' });
    render(
      <QueryClientProvider client={new QueryClient()}>
        <BundleAddDialog source="/demo" onClose={() => {}} />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByText('plugins.preview'));
    fireEvent.click(await screen.findByText('plugins.apply'));
    fireEvent.click(await screen.findByText('bundle.add.review.anyway'));
    await waitFor(() => expect(bundlesApi.apply).toHaveBeenCalledTimes(2));
    expect(vi.mocked(bundlesApi.apply).mock.calls[0][0]).toMatchObject({
      confirmMcp: true,
      commit: 'abc123',
    });
    expect(vi.mocked(bundlesApi.apply).mock.calls[0][0]).not.toHaveProperty('acceptAudit');
    expect(vi.mocked(bundlesApi.apply).mock.calls[1][0]).toMatchObject({
      skills: { include: ['aws-cdk'] },
      acceptAudit: true,
      commit: 'abc123',
    });
  });

  // Changing only what happens to items the plugin adds later changes no item, but is still saved.
  describe('editing a bundle', () => {
    const saved = {
      name: 'aws-core',
      source: '/demo',
      plugin: 'aws-core',
      skills: { include: ['aws-cdk'] },
    };
    const reviewWith = async (next: typeof saved | { skills: { exclude: string[] } }) => {
      vi.mocked(bundlesApi.list).mockResolvedValue({
        bundles: [{ bundle: saved, state: {}, installedSkills: ['aws-cdk'], installedMcps: [] }],
      });
      vi.mocked(bundlesApi.preview).mockResolvedValue({
        result: {
          bundle: { ...saved, ...next },
          items: [{ kind: 'skill', name: 'aws-cdk', action: 'up_to_date' }],
        },
        failure: '',
      });
      vi.mocked(bundlesApi.apply).mockResolvedValue({ result: null, failure: '' });
      render(
        <QueryClientProvider client={new QueryClient()}>
          <BundleAddDialog edit="aws-core" onClose={() => {}} />
        </QueryClientProvider>,
      );
      fireEvent.click(await screen.findByText('plugins.preview'));
      return screen.findByRole('button', { name: 'plugins.apply' });
    };

    it('applies a change to the selection rule alone', async () => {
      fireEvent.click(await reviewWith({ skills: { exclude: [] } }));
      await waitFor(() => expect(bundlesApi.apply).toHaveBeenCalled());
    });

    it('offers no Apply when nothing would change', async () => {
      expect(await reviewWith(saved)).toBeDisabled();
    });
  });

  // A plugin folder without git has no commit: Apply and Add anyway still confirm, without one.
  it('confirms and adds anyway for a plugin folder without a commit', async () => {
    const blocked = {
      bundle: { name: 'aws-core', source: '/demo' },
      items: [{ kind: 'skill' as const, name: 'aws-cdk', action: 'blocked' as const }],
    };
    vi.mocked(bundlesApi.preview).mockResolvedValue({
      result: { ...blocked, items: [{ kind: 'skill', name: 'aws-cdk', action: 'install' }] },
      failure: '',
    });
    vi.mocked(bundlesApi.apply)
      .mockResolvedValueOnce({ result: blocked, failure: 'security audit blocked 1 skill(s)' })
      .mockResolvedValueOnce({ result: null, failure: '' });
    render(
      <QueryClientProvider client={new QueryClient()}>
        <BundleAddDialog source="/demo" onClose={() => {}} />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByText('plugins.preview'));
    fireEvent.click(await screen.findByText('plugins.apply'));
    fireEvent.click(await screen.findByText('bundle.add.review.anyway'));
    await waitFor(() => expect(bundlesApi.apply).toHaveBeenCalledTimes(2));
    expect(vi.mocked(bundlesApi.apply).mock.calls[0][0]).toMatchObject({ confirmMcp: true });
    expect(vi.mocked(bundlesApi.apply).mock.calls[1][0]).toMatchObject({ acceptAudit: true });
    expect(vi.mocked(bundlesApi.apply).mock.calls[1][0]).not.toHaveProperty('commit');
  });
});
