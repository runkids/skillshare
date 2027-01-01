import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider, MemoryRouter, Route, Routes } from 'react-router-dom';
import { expect, it, vi } from 'vitest';
import { api, type AuditFinding, type Skill } from '../api/client';
import { gitRefs } from '../api/hubDrafts';
import { I18nProvider } from '../i18n';
import { ToastProvider } from '../components/Toast';
import { resourceHref } from '../lib/resourceNames';
import ResourceDetailPage, { ProjectsList } from './ResourceDetailPage';

vi.mock('../api/client', async (load) => ({
  ...(await load<typeof import('../api/client')>()),
  api: {
    getSyncMatrix: vi.fn(),
    listTargets: vi.fn(),
    getResource: vi.fn(),
    saveSkillContent: vi.fn(),
    disableResource: vi.fn(),
    listSkills: vi.fn(),
    auditSkill: vi.fn(),
    diff: vi.fn(),
    batchUninstall: vi.fn(),
    moveResources: vi.fn(),
    update: vi.fn(),
    listCliSkills: vi.fn(),
  },
}));
vi.mock('../api/hubDrafts', () => ({ gitRefs: vi.fn() }));

it('uninstalls only the linked skill from its detail page', async () => {
  const user = userEvent.setup();
  const linked: Skill = {
    name: 'foo',
    kind: 'skill',
    flatName: '_dev__foo',
    relPath: '_dev/foo',
    sourcePath: '/skills/_dev/foo',
    isInRepo: true,
    linkName: '_dev',
    linkTarget: '/checkout',
  };
  vi.mocked(api.getResource).mockResolvedValue({ resource: linked, skillMdContent: '', files: [] });
  vi.mocked(api.listSkills).mockResolvedValue({
    resources: [linked, { ...linked, name: 'bar', flatName: '_dev__bar', relPath: '_dev/bar' }],
  });
  vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 2 });
  vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as never);
  vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as never);
  vi.mocked(api.auditSkill).mockResolvedValue({ result: { findings: [] } } as never);
  vi.mocked(api.batchUninstall).mockResolvedValue({
    results: [],
    summary: { succeeded: 1, failed: 0 },
  });
  render(
    <MemoryRouter initialEntries={['/skills/_dev__foo']}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>
            <Routes>
              <Route path="/skills/:name" element={<ResourceDetailPage />} />
              <Route path="/skills" element={<div>Skills</div>} />
            </Routes>
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  expect(screen.queryByRole('menuitem', { name: 'Uninstall Repo' })).toBeNull();
  expect(screen.queryByRole('menuitem', { name: 'Move to folder…' })).toBeNull();
  await user.click(screen.getByRole('menuitem', { name: 'Uninstall' }));
  const dialog = screen.getByRole('dialog');
  expect(
    within(dialog).getByText('Selected skills are moved out of the linked folder to the trash.'),
  ).toBeInTheDocument();
  expect(within(dialog).getByText('foo')).toBeInTheDocument();
  expect(within(dialog).queryByText('bar')).toBeNull();
  await user.click(within(dialog).getByRole('button', { name: 'Uninstall' }));
  await waitFor(() =>
    expect(api.batchUninstall).toHaveBeenCalledWith({
      names: ['_dev__foo'],
      kind: 'skill',
      force: false,
    }),
  );
});

function renderPlainSkill(tab: string, findings: AuditFinding[]) {
  const plain: Skill = {
    name: 'demo',
    kind: 'skill',
    flatName: 'grp__demo',
    relPath: 'grp/demo',
    sourcePath: '/skills/grp/demo',
    isInRepo: false,
  };
  renderDetail(`/skills/grp__demo?tab=${tab}`, [plain], findings);
}

function renderDetail(path: string, resources: Skill[], findings: AuditFinding[]) {
  vi.mocked(api.getResource).mockResolvedValue({
    resource: resources[0],
    skillMdContent: '',
    contentVersion: 'loaded',
    files: [],
  });
  vi.mocked(api.listSkills).mockResolvedValue({ resources });
  vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 1 });
  vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as never);
  vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as never);
  vi.mocked(api.auditSkill).mockResolvedValue({
    result: { findings, threshold: 'CRITICAL' },
  } as never);
  render(
    <RouterProvider
      router={createMemoryRouter(
        [
          {
            path: '/:kind/:name',
            element: (
              <QueryClientProvider
                client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
              >
                <I18nProvider>
                  <ToastProvider>
                    <ResourceDetailPage />
                  </ToastProvider>
                </I18nProvider>
              </QueryClientProvider>
            ),
          },
        ],
        { initialEntries: [path] },
      )}
    />,
  );
}

it('shows related locations inside the expanded audit finding', async () => {
  renderPlainSkill('audit', [
    {
      severity: 'CRITICAL',
      pattern: 'ssrf-metadata',
      message: 'Metadata host',
      file: 'guard.py',
      line: 2,
      snippet: 'metadata.google.internal',
      relatedLocations: [
        { file: 'guard.py', line: 6, kind: 'membership-check', snippet: 'host not in blocked' },
      ],
    },
  ]);
  const toggle = await screen.findByRole('button', { name: /Metadata host/ });
  expect(within(toggle).getByText('guard.py:6')).toBeVisible();
  expect(within(toggle).getByText('host not in blocked')).toBeVisible();
  await userEvent.click(toggle);
  expect(screen.queryByText('guard.py:6')).not.toBeInTheDocument();
});

it('offers Move to folder for a plain skill and opens the dialog', async () => {
  const user = userEvent.setup();
  renderPlainSkill('doc', []);
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(screen.getByRole('menuitem', { name: 'Move to folder…' }));
  expect(await screen.findByRole('dialog', { name: 'Move to folder' })).toBeInTheDocument();
});

it('keeps the move result open after the old name stops loading, and goes to the new name on close', async () => {
  const user = userEvent.setup();
  HTMLElement.prototype.scrollIntoView = vi.fn();
  const plain: Skill = {
    name: 'demo',
    kind: 'skill',
    flatName: 'grp__demo',
    relPath: 'grp/demo',
    sourcePath: '/skills/grp/demo',
    isInRepo: false,
  };
  const moved: Skill = { ...plain, flatName: 'archive__demo', relPath: 'archive/demo' };
  vi.mocked(api.getResource).mockImplementation(async (name) => {
    if (name === 'archive__demo') return { resource: moved, skillMdContent: '', files: [] };
    if (vi.mocked(api.moveResources).mock.calls.some(([o]) => !o.dryRun))
      throw new Error('not found');
    return { resource: plain, skillMdContent: '', files: [] };
  });
  vi.mocked(api.listSkills).mockResolvedValue({
    resources: [plain, { ...plain, name: 'old', flatName: 'archive__old', relPath: 'archive/old' }],
  });
  vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 1 });
  vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as never);
  vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as never);
  vi.mocked(api.auditSkill).mockResolvedValue({ result: { findings: [] } } as never);
  vi.mocked(api.moveResources).mockImplementation(async (o) => ({
    results: [
      {
        name: 'grp__demo',
        success: true,
        from: 'grp/demo',
        to: 'archive/demo',
        flatName: 'archive__demo',
        record: true,
      },
    ],
    summary: { succeeded: 1, failed: 0 },
    warnings: [],
    dryRun: !!o.dryRun,
  }));
  render(
    <MemoryRouter initialEntries={['/skills/grp__demo']}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>
            <Routes>
              <Route path="/skills/:name" element={<ResourceDetailPage />} />
            </Routes>
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(screen.getByRole('menuitem', { name: 'Move to folder…' }));
  await user.click(await screen.findByRole('combobox', { name: 'Destination' }));
  await user.click(await screen.findByRole('option', { name: /^archive/ }));
  await user.click(await screen.findByRole('button', { name: /^Move 1 skill$/ }));

  expect(await screen.findByText('Moved 1 skill')).toBeInTheDocument();
  await waitFor(() => expect(screen.getByText(/Failed to load/i)).toBeInTheDocument());
  expect(screen.getByText('Moved 1 skill')).toBeInTheDocument();

  await user.click(screen.getByRole('button', { name: 'Later' }));
  await waitFor(() => expect(api.getResource).toHaveBeenCalledWith('archive__demo', undefined));
});

// An SSH source cannot pin a ref in its URL but still switches branch (issue #787).
it('reinstalls from the default branch by name only after confirming', async () => {
  const user = userEvent.setup();
  const remote: Skill = {
    name: 'foo',
    kind: 'skill',
    flatName: 'foo',
    relPath: 'foo',
    sourcePath: '/skills/foo',
    isInRepo: false,
    source: 'git@git.example.com:o/r.git//skills/foo',
    repoUrl: 'git@git.example.com:o/r.git',
    branch: 'dev',
  };
  vi.mocked(api.getResource).mockResolvedValue({ resource: remote, skillMdContent: '', files: [] });
  vi.mocked(api.listSkills).mockResolvedValue({ resources: [remote] });
  vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 1 });
  vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as never);
  vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as never);
  vi.mocked(api.auditSkill).mockResolvedValue({ result: { findings: [] } } as never);
  vi.mocked(gitRefs).mockResolvedValue({
    pinnable: false,
    current: '',
    defaultBranch: 'main',
    branches: ['dev', 'main'],
    tags: ['v1'],
  });
  vi.mocked(api.update).mockResolvedValue({
    results: [{ name: 'foo', action: 'updated' }],
  } as never);
  render(
    <MemoryRouter initialEntries={['/skills/foo']}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>
            <Routes>
              <Route path="/skills/:name" element={<ResourceDetailPage />} />
            </Routes>
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  await user.click(await screen.findByRole('combobox', { name: 'Branch' }));
  await user.click(await screen.findByRole('option', { name: /^Default branch/ }));
  const dialog = await screen.findByRole('dialog', { name: 'Switch branch' });
  expect(api.update).not.toHaveBeenCalled();
  await user.click(within(dialog).getByRole('button', { name: 'Switch and reinstall' }));
  await waitFor(() =>
    expect(api.update).toHaveBeenCalledWith({
      name: 'foo',
      kind: 'skill',
      skipAudit: false,
      force: false,
      branch: 'main',
    }),
  );
});

// A merge keeps the local edits, so the skill still counts as modified afterwards.
it.each([
  { action: 'updated', message: 'merged local changes' },
  { action: 'up-to-date', message: undefined },
])('merges into a locally edited skill instead of overwriting it ($action)', async (result) => {
  localStorage.clear();
  const user = userEvent.setup();
  const edited: Skill = {
    name: 'foo',
    kind: 'skill',
    flatName: 'foo',
    relPath: 'foo',
    sourcePath: '/skills/foo',
    isInRepo: false,
    source: 'git@git.example.com:o/r.git//skills/foo',
    repoUrl: 'git@git.example.com:o/r.git',
  };
  vi.mocked(api.getResource).mockResolvedValue({ resource: edited, skillMdContent: '', files: [] });
  vi.mocked(api.listSkills).mockResolvedValue({ resources: [edited] });
  vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 1 });
  vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as never);
  vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as never);
  vi.mocked(api.auditSkill).mockResolvedValue({ result: { findings: [] } } as never);
  vi.mocked(gitRefs).mockResolvedValue({
    pinnable: false,
    current: '',
    defaultBranch: 'main',
    branches: ['main'],
    tags: [],
  });
  vi.mocked(api.update).mockResolvedValue({
    results: [{ name: 'foo', ...result }],
  } as never);
  render(
    <MemoryRouter initialEntries={['/skills/foo?changes=1']}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>
            <Routes>
              <Route path="/skills/:name" element={<ResourceDetailPage />} />
            </Routes>
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  const dialog = await screen.findByRole('dialog', { name: 'Modified locally' });
  await user.click(within(dialog).getByRole('button', { name: 'Merge' }));
  await waitFor(() =>
    expect(api.update).toHaveBeenCalledWith({
      name: 'foo',
      kind: 'skill',
      skipAudit: false,
      force: false,
      merge: true,
    }),
  );
  await waitFor(() =>
    expect(screen.queryByRole('dialog', { name: 'Modified locally' })).not.toBeInTheDocument(),
  );
  expect(localStorage.getItem('skillshare.updateCheckCache.global') ?? '').not.toContain(
    '"status":"up-to-date"',
  );
});

// A branch switch replaces the skill with another branch, so there is no
// upstream of the installed version to merge into: only force applies.
it('offers no merge when a branch switch hits local edits', async () => {
  const user = userEvent.setup();
  const remote: Skill = {
    name: 'foo',
    kind: 'skill',
    flatName: 'foo',
    relPath: 'foo',
    sourcePath: '/skills/foo',
    isInRepo: false,
    source: 'git@git.example.com:o/r.git//skills/foo',
    repoUrl: 'git@git.example.com:o/r.git',
    branch: 'dev',
  };
  vi.mocked(api.getResource).mockResolvedValue({ resource: remote, skillMdContent: '', files: [] });
  vi.mocked(api.listSkills).mockResolvedValue({ resources: [remote] });
  vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 1 });
  vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as never);
  vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as never);
  vi.mocked(api.auditSkill).mockResolvedValue({ result: { findings: [] } } as never);
  vi.mocked(gitRefs).mockResolvedValue({
    pinnable: false,
    current: '',
    defaultBranch: 'main',
    branches: ['dev', 'main'],
    tags: [],
  });
  vi.mocked(api.update).mockResolvedValue({
    results: [
      {
        name: 'foo',
        action: 'skipped',
        message: 'has local changes since install (try force update)',
      },
    ],
  } as never);
  render(
    <MemoryRouter initialEntries={['/skills/foo']}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>
            <Routes>
              <Route path="/skills/:name" element={<ResourceDetailPage />} />
            </Routes>
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  await user.click(await screen.findByRole('combobox', { name: 'Branch' }));
  await user.click(await screen.findByRole('option', { name: /^Default branch/ }));
  const switchDialog = await screen.findByRole('dialog', { name: 'Switch branch' });
  await user.click(within(switchDialog).getByRole('button', { name: 'Switch and reinstall' }));
  const dialog = await screen.findByRole('dialog', { name: 'Modified locally' });
  expect(within(dialog).queryByRole('button', { name: 'Merge' })).not.toBeInTheDocument();
});

it('preserves a literal %2F in the requested agent path', async () => {
  const agent: Skill = {
    name: 'a%2Fb',
    kind: 'agent',
    flatName: 'team__a%2Fb.md',
    relPath: 'team/a%2Fb.md',
    sourcePath: '/agents/team/a%2Fb.md',
    isInRepo: false,
  };
  renderDetail(resourceHref(agent), [agent], []);
  await waitFor(() => expect(api.getResource).toHaveBeenLastCalledWith(agent.relPath, 'agent'));
});

it('saves and disables the nested agent when two paths share a flat name', async () => {
  const user = userEvent.setup();
  const agent = (relPath: string): Skill => ({
    name: 'guide',
    kind: 'agent',
    flatName: 'team__guide.md',
    relPath,
    sourcePath: `/agents/${relPath}`,
    isInRepo: false,
  });
  renderDetail('/agents/team%2Fguide.md', [agent('team/guide.md'), agent('team__guide.md')], []);

  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  await user.type(screen.getByRole('textbox', { name: 'Body' }), 'updated');
  await user.click(screen.getByRole('button', { name: 'Save' }));
  const dialog = await screen.findByRole('dialog');
  await user.click(within(dialog).getByRole('button', { name: 'Save' }));
  expect(api.saveSkillContent).toHaveBeenCalledWith(
    'team/guide.md',
    expect.stringContaining('updated'),
    'agent',
    'loaded',
  );

  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(screen.getByRole('menuitem', { name: 'Disable' }));
  expect(api.disableResource).toHaveBeenCalledWith('team/guide.md', 'agent');
});

it('opens the CLI dialog when the command of a skill fails', async () => {
  const user = userEvent.setup();
  const source = 'command:rex skill setup#skill=rex';
  const rex: Skill = {
    name: 'rex',
    kind: 'skill',
    flatName: 'rex',
    relPath: 'rex',
    sourcePath: '/skills/rex',
    isInRepo: false,
    source,
    type: 'command-subdir',
  };
  renderDetail('/skills/rex', [rex], []);
  vi.mocked(api.update).mockResolvedValue({
    results: [
      { name: 'rex', action: 'error', code: 'command.failed', output: 'unknown command: setup' },
    ],
  } as never);
  vi.mocked(api.listCliSkills).mockResolvedValue({
    setup: [],
    recorded: [{ path: 'rex', label: 'Rex', command: 'rex skill setup', approved: true }],
    providers: [],
    canEnterCommand: true,
  });
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(screen.getByRole('menuitem', { name: 'Update' }));
  const dialog = await screen.findByRole('dialog', { name: 'rex was not updated' });
  expect(within(dialog).getByText('unknown command: setup')).toBeInTheDocument();
  expect(within(dialog).getByText("Paste Rex's new install command")).toBeInTheDocument();
});

it('shows a pending converted agent on its project row', async () => {
  const guide: Skill = {
    name: 'guide',
    kind: 'agent',
    flatName: 'guide.md',
    relPath: 'guide.md',
    sourcePath: '/agents/guide.md',
    isInRepo: false,
  };
  vi.mocked(api.listTargets).mockResolvedValue({
    targets: [{ name: 'app@claude', project: '/work/app' }],
  } as never);
  vi.mocked(api.getSyncMatrix).mockResolvedValue({
    entries: [{ skill: 'guide.md', target: 'app@claude', status: 'synced', kind: 'agent' }],
  } as never);
  render(
    <MemoryRouter>
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <ProjectsList
            resource={guide}
            diffs={[
              {
                target: 'app@claude',
                items: [{ skill: 'guide.txt', source: 'guide.md', action: 'link', kind: 'agent' }],
              },
            ]}
            statusText={(_, action) => `action: ${action}`}
          />
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );

  expect(await screen.findByText('action: link')).toBeInTheDocument();
});
