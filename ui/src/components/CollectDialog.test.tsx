import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { I18nProvider } from '../i18n';
import CollectDialog from './CollectDialog';
import { api } from '../api/client';

vi.mock('../api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../api/client')>();
  const copy = (targetName: string) => ({
    targetName,
    skills: [{ name: 'notes', kind: 'skill', targetName, path: '', size: 1, modTime: '' }],
  });
  return {
    ...actual,
    api: {
      ...actual.api,
      listSkills: vi.fn().mockResolvedValue({ resources: [] }),
      collectScan: vi
        .fn()
        .mockResolvedValue({ targets: [copy('claude'), copy('cursor')], totalCount: 2 }),
      collect: vi.fn(),
    },
  };
});

describe('CollectDialog', () => {
  const warning = 'in more than one target; selected the one from claude';
  const duplicate = 'Skipped · in more than one target; selected the one from claude';

  it.each([
    { result: { pulled: ['notes'], failed: {} as Record<string, string> }, first: 'Pulled' },
    { result: { pulled: [], failed: { notes: 'disk full' } }, first: 'Failed · disk full' },
  ])('credits only the first copy of a shared name: $first', async ({ result, first }) => {
    vi.mocked(api.collect).mockResolvedValueOnce({
      ...result,
      skipped: ['notes'],
      warnings: { notes: warning },
    });
    render(
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <CollectDialog onClose={() => {}} />
        </I18nProvider>
      </QueryClientProvider>,
    );

    await userEvent.click(await screen.findByRole('button', { name: 'Collect 2 items' }));

    await screen.findByRole('dialog', { name: 'Collect results' });
    const rows = screen.getAllByText('notes').map((name) => name.closest('.ss-r'));
    expect(rows).toHaveLength(2);
    expect(rows[0]).toHaveTextContent(first);
    expect(rows[1]).toHaveTextContent(duplicate);
  });

  it('keeps same-name skill and agent results separate', async () => {
    const copy = (targetName: string, kind: 'skill' | 'agent') => ({
      name: 'notes.md',
      targetName,
      kind,
      path: '',
      size: 1,
      modTime: '',
    });
    vi.mocked(api.collectScan).mockResolvedValueOnce({
      targets: [
        { targetName: 'claude', skills: [copy('claude', 'skill')] },
        { targetName: 'cursor', skills: [copy('cursor', 'skill'), copy('cursor', 'agent')] },
        { targetName: 'gemini', skills: [copy('gemini', 'agent')] },
      ],
      totalCount: 4,
    });
    for (const target of ['claude', 'cursor']) {
      vi.mocked(api.collect).mockResolvedValueOnce({
        pulled: ['notes.md'],
        skipped: ['notes.md'],
        failed: {},
        warnings: { 'notes.md': warning.replace('claude', target) },
      });
    }
    render(
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <CollectDialog onClose={() => {}} />
        </I18nProvider>
      </QueryClientProvider>,
    );

    await userEvent.click(await screen.findByRole('button', { name: 'Collect 4 items' }));

    await screen.findByRole('dialog', { name: 'Collect results' });
    expect(screen.getByText(duplicate)).toBeInTheDocument();
    expect(screen.getByText(duplicate.replace('claude', 'cursor'))).toBeInTheDocument();
  });

  it('promises updates only for the skills their CLI was set up for', async () => {
    const item = (name: string) => ({
      name,
      kind: 'skill' as const,
      targetName: 'claude',
      path: '',
      size: 1,
      modTime: '',
    });
    const rex = {
      id: 'rex',
      label: 'Rex',
      bin: 'rex',
      command: 'rex skill setup',
      skills: ['rex', 'rex-two'],
    };
    vi.mocked(api.collectScan).mockResolvedValueOnce({
      targets: [{ targetName: 'claude', skills: [item('rex'), item('rex-two')] }],
      totalCount: 2,
    });
    vi.mocked(api.collect).mockResolvedValueOnce({
      pulled: ['rex', 'rex-two'],
      skipped: [],
      failed: {},
    });
    vi.spyOn(api, 'listCliSkills').mockResolvedValue({
      setup: [
        { path: 'rex', provider: 'rex', label: 'Rex' }, // rex-two is not offered
        { path: 'team/rex', provider: 'rex', label: 'Rex' }, // was in the source before
      ],
      recorded: [],
      providers: [rex],
      canEnterCommand: true,
    });
    const update = vi.spyOn(api, 'updateCliSkills').mockResolvedValue({
      results: [{ name: 'rex', action: 'updated' }] as never,
    });
    render(
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <CollectDialog onClose={() => {}} />
        </I18nProvider>
      </QueryClientProvider>,
    );
    await userEvent.click(await screen.findByRole('button', { name: /^Agree and collect 2/ }));

    await screen.findByRole('dialog', { name: 'Collect results' });
    expect(update).toHaveBeenCalledExactlyOnceWith(['rex'], 'rex skill setup');
    expect(screen.getByText('rex').closest('.ss-r')).toHaveTextContent('updates from Rex');
    expect(screen.getByText('rex-two').closest('.ss-r')).not.toHaveTextContent('updates from Rex');
  });
});
