import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { beforeEach, expect, it, vi } from 'vitest';
import { I18nProvider } from '../i18n';
import { api } from '../api/client';
import { hubDrafts, hubRefs } from '../api/hubDrafts';
import type { HubDraft } from '../api/hubDrafts';
import HubPage from './HubPage';

vi.mock('../api/hubDrafts', async (original) => ({
  ...(await original<typeof import('../api/hubDrafts')>()),
  hubDrafts: {
    list: vi.fn(),
    get: vi.fn(),
    candidates: vi.fn(),
    create: vi.fn(),
    save: vi.fn(),
    remove: vi.fn(),
    import: vi.fn(),
    export: vi.fn(),
  },
  hubRefs: vi.fn(),
}));
vi.mock('../api/client', async (original) => {
  const mod = await original<typeof import('../api/client')>();
  return {
    ...mod,
    api: {
      ...mod.api,
      getHubConfig: vi.fn(),
      putHubConfig: vi.fn(),
      addHub: vi.fn(),
      listSkills: vi.fn(),
      searchHub: vi.fn(),
      discover: vi.fn(),
    },
  };
});

const draft: HubDraft = {
  id: 'a',
  revision: 'r1',
  name: 'Team',
  description: '',
  updatedAt: '',
  fields: { publishUrl: 'https://host/team/skillshare-hub.json' },
  entries: [{ id: 'entry', data: { name: 'Review', source: '/local/review', future: 42 } }],
};

function renderPage() {
  const router = createMemoryRouter(
    [
      {
        path: '*',
        element: (
          <I18nProvider>
            <HubPage />
          </I18nProvider>
        ),
      },
    ],
    { initialEntries: ['/hubs'] },
  );
  return render(
    <QueryClientProvider
      client={
        new QueryClient({
          defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
        })
      }
    >
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  // jsdom has no scrollIntoView, which the dropdown calls on its focused option.
  HTMLElement.prototype.scrollIntoView = vi.fn();
  vi.mocked(hubDrafts.list).mockResolvedValue([draft]);
  vi.mocked(hubDrafts.get).mockResolvedValue({
    draft,
    problems: [{ entryId: 'entry', code: 'local_source' }],
    refs: { entry: 'v1.2.0' },
  });
  vi.mocked(api.getHubConfig).mockResolvedValue({
    hubs: [{ label: 'team-copy', url: 'https://host/team/skillshare-hub.json/' }],
    default: '',
  });
  vi.mocked(api.listSkills).mockResolvedValue({ resources: [] } as unknown as Awaited<
    ReturnType<typeof api.listSkills>
  >);
  vi.mocked(api.searchHub).mockResolvedValue({ results: [] });
});

it('saves in-place edits, keeps unknown fields and refreshes the hub list', async () => {
  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  expect(
    screen.getByText('This source is local. Enter a remote repository before exporting.'),
  ).toBeInTheDocument();
  const source = screen.getByLabelText('Source');
  await user.clear(source);
  await user.type(source, 'acme/review');
  vi.mocked(hubDrafts.save).mockImplementation(async (d) => ({
    draft: { ...d, revision: 'r2' },
    problems: [],
  }));
  await user.click(screen.getByRole('button', { name: 'Save' }));
  expect(await screen.findByRole('button', { name: 'Edit' })).toBeInTheDocument();
  expect(vi.mocked(hubDrafts.save).mock.calls[0][0].entries[0].data.future).toBe(42);
  expect(hubDrafts.list).toHaveBeenCalledTimes(2);
});

it('confirms deletion', async () => {
  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'More actions' }));
  await user.click(screen.getByRole('menuitem', { name: 'Delete Hub' }));
  expect(hubDrafts.remove).not.toHaveBeenCalled();
  expect(screen.getByRole('dialog')).toHaveTextContent('Delete this Hub permanently?');
});

it('keeps unsaved edits after a revision conflict', async () => {
  const { ApiError } = await import('../api/client');
  vi.mocked(hubDrafts.save).mockRejectedValue(new ApiError(409, 'stale'));
  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  const name = screen.getByLabelText('Name', { selector: '#hub-name' });
  await user.clear(name);
  await user.type(name, 'My edit');
  await user.click(screen.getByRole('button', { name: 'Save' }));
  expect(await screen.findByRole('alert')).toHaveTextContent('another window');
  expect(screen.getByDisplayValue('My edit')).toBeInTheDocument();
});

it('warns before navigating away from edits', async () => {
  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  await user.type(screen.getByLabelText('Name', { selector: '#hub-name' }), ' edits');
  await user.click(screen.getByRole('link', { name: 'Back' }));
  const dialog = await screen.findByRole('dialog');
  expect(dialog).toHaveTextContent('Discard unsaved changes?');
  await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));
  expect(screen.getByDisplayValue('Team edits')).toBeInTheDocument();
});

it('adds skills found at a URL, pinned to the chosen version', async () => {
  vi.mocked(hubDrafts.get).mockResolvedValue({
    draft: {
      ...draft,
      entries: [
        {
          id: 'lint',
          data: { name: 'lint', source: 'github.com/acme/skills/tree/v1.0.0/skills/lint' },
        },
      ],
    },
    problems: [],
  });
  const refs = {
    pinnable: true,
    current: '',
    defaultBranch: 'main',
    branches: ['main'],
    tags: ['v1.0.0'],
  };
  vi.mocked(hubRefs).mockImplementation(async (_source, ref) =>
    ref === undefined
      ? refs
      : { ...refs, source: ref ? `github.com/acme/skills/tree/${ref}` : 'github.com/acme/skills' },
  );
  const skills = [
    { name: 'review', path: 'skills/review', description: 'Reviews diffs' },
    { name: 'lint', path: 'skills/lint' },
  ];
  vi.mocked(api.discover).mockResolvedValue({ needsSelection: true, skills, agents: [] });

  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  await user.click(screen.getByRole('button', { name: 'Add skill' }));
  const dialog = screen.getByRole('dialog');
  await user.type(within(dialog).getByLabelText('Git URL'), 'github.com/acme/skills');
  await user.click(within(dialog).getByRole('button', { name: 'Find' }));
  await user.click(await within(dialog).findByRole('combobox', { name: 'Version' }));
  await user.click(screen.getByRole('option', { name: 'v1.0.0' }));
  await waitFor(() =>
    expect(api.discover).toHaveBeenLastCalledWith('github.com/acme/skills/tree/v1.0.0', 'v1.0.0'),
  );
  expect(within(dialog).getByText('Already in this Hub')).toBeInTheDocument();
  await user.click(within(dialog).getByRole('button', { name: 'Add 1' }));
  expect(
    screen.getByDisplayValue('github.com/acme/skills/tree/v1.0.0/skills/review'),
  ).toBeInTheDocument();
});

it('keeps a GitLab repo root apart from the skill paths added under it', async () => {
  const refs = { pinnable: true, current: '', defaultBranch: 'main', branches: ['main'], tags: [] };
  vi.mocked(hubRefs).mockImplementation(async (_source, ref) =>
    ref === undefined ? refs : { ...refs, source: 'https://gitlab.com/g/r.git' },
  );
  vi.mocked(api.discover).mockResolvedValue({
    needsSelection: true,
    skills: [{ name: 'lint', path: 'skills/lint' }],
    agents: [],
  });

  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  await user.click(screen.getByRole('button', { name: 'Add skill' }));
  const dialog = screen.getByRole('dialog');
  await user.type(within(dialog).getByLabelText('Git URL'), 'https://gitlab.com/g/r');
  await user.click(within(dialog).getByRole('button', { name: 'Find' }));
  await user.click(await within(dialog).findByRole('button', { name: 'Add 1' }));
  expect(screen.getByDisplayValue('https://gitlab.com/g/r.git/skills/lint')).toBeInTheDocument();
});

it('shows the source picked last when an earlier pick finishes later', async () => {
  vi.mocked(api.listSkills).mockResolvedValue({
    resources: [
      { source: 'acme/slow/a', repoUrl: 'https://github.com/acme/slow.git', branch: 'dev' },
      { source: 'acme/fast/b', repoUrl: 'https://github.com/acme/fast.git' },
    ].map((r, i) => ({
      ...r,
      name: `s${i}`,
      kind: 'skill',
      flatName: `s${i}`,
      relPath: `s${i}`,
      sourcePath: `/s/s${i}`,
      isInRepo: false,
    })),
  } as unknown as Awaited<ReturnType<typeof api.listSkills>>);
  const refs = { pinnable: false, current: '', defaultBranch: 'main', branches: [], tags: [] };
  let releaseSlow = () => {};
  vi.mocked(hubRefs).mockImplementation((source) =>
    source.includes('slow')
      ? new Promise((resolve) => (releaseSlow = () => resolve(refs)))
      : Promise.resolve(refs),
  );
  vi.mocked(api.discover).mockImplementation(async (source) => ({
    needsSelection: true,
    skills: [{ name: source.includes('slow') ? 'slow-skill' : 'fast-skill', path: 'x' }],
    agents: [],
  }));

  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  await user.click(screen.getByRole('button', { name: 'Add skill' }));
  const dialog = screen.getByRole('dialog');
  const field = within(dialog).getByLabelText('Git URL');
  await user.click(field);
  await user.click(await screen.findByRole('option', { name: /acme\/slow/ }));
  await user.clear(field);
  await user.type(field, 'fast');
  await user.click(await screen.findByRole('option', { name: /acme\/fast/ }));
  expect(await within(dialog).findAllByText('fast-skill')).not.toHaveLength(0);

  releaseSlow();
  await waitFor(() => expect(api.discover).toHaveBeenCalledWith('github.com/acme/slow', undefined));
  expect(within(dialog).queryAllByText('slow-skill')).toHaveLength(0);
});

it('drops a picked source still being found once the field is changed', async () => {
  vi.mocked(api.listSkills).mockResolvedValue({
    resources: [
      {
        name: 's0',
        kind: 'skill',
        flatName: 's0',
        relPath: 's0',
        sourcePath: '/s/s0',
        isInRepo: false,
        source: 'acme/slow/a',
        repoUrl: 'https://github.com/acme/slow.git',
      },
    ],
  } as unknown as Awaited<ReturnType<typeof api.listSkills>>);
  const refs = { pinnable: false, current: '', defaultBranch: 'main', branches: [], tags: [] };
  let releaseSlow = () => {};
  vi.mocked(hubRefs).mockImplementation(
    () => new Promise((resolve) => (releaseSlow = () => resolve(refs))),
  );
  vi.mocked(api.discover).mockResolvedValue({
    needsSelection: true,
    skills: [{ name: 'slow-skill', path: 'x' }],
    agents: [],
  });

  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  await user.click(screen.getByRole('button', { name: 'Add skill' }));
  const dialog = screen.getByRole('dialog');
  const field = within(dialog).getByLabelText('Git URL');
  await user.click(field);
  await user.click(await screen.findByRole('option', { name: /acme\/slow/ }));
  await user.clear(field);
  await user.type(field, 'acme/other');

  releaseSlow();
  await waitFor(() => expect(api.discover).toHaveBeenCalled());
  expect(within(dialog).queryAllByText('slow-skill')).toHaveLength(0);
});

it('adds skills from a picked source pinned to the branch it was installed from', async () => {
  vi.mocked(api.listSkills).mockResolvedValue({
    resources: [
      {
        name: 'lint',
        kind: 'skill',
        flatName: 'lint',
        relPath: 'lint',
        sourcePath: '/s/lint',
        isInRepo: false,
        source: 'acme/skills/skills/lint',
        repoUrl: 'https://github.com/acme/skills.git',
        branch: 'dev',
      },
    ],
  } as unknown as Awaited<ReturnType<typeof api.listSkills>>);
  const refs = {
    pinnable: true,
    current: '',
    defaultBranch: 'main',
    branches: ['main', 'dev'],
    tags: [],
  };
  vi.mocked(hubRefs).mockImplementation(async (_source, ref) =>
    ref === undefined ? refs : { ...refs, source: `github.com/acme/skills/tree/${ref}` },
  );
  vi.mocked(api.discover).mockResolvedValue({
    needsSelection: true,
    skills: [{ name: 'review', path: 'skills/review' }],
    agents: [],
  });

  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Edit' }));
  await user.click(screen.getByRole('button', { name: 'Add skill' }));
  const dialog = screen.getByRole('dialog');
  await user.click(within(dialog).getByLabelText('Git URL'));
  await user.click(await screen.findByRole('option', { name: /acme\/skills/ }));
  await user.click(await within(dialog).findByRole('button', { name: 'Add 1' }));

  expect(
    screen.getByDisplayValue('github.com/acme/skills/tree/dev/skills/review'),
  ).toBeInTheDocument();
});

it('adds a hub under a name that no saved hub has, and opens the path the server saved', async () => {
  const other = { label: 'hub.json', url: '/other/hub.json' };
  const saved = { label: 'hub.json (2)', url: '/home/me/hub.json' };
  const user = userEvent.setup();
  renderPage();
  await user.click(await screen.findByRole('button', { name: 'Add or create a Hub' }));
  // Added in the terminal after this page loaded.
  vi.mocked(api.getHubConfig).mockResolvedValue({ hubs: [other], default: '' });
  vi.mocked(api.addHub).mockImplementation(async () => {
    vi.mocked(api.getHubConfig).mockResolvedValue({ hubs: [other, saved], default: '' });
    return { success: true, hub: saved };
  });
  await user.type(screen.getByPlaceholderText('URL or file path'), './hub.json{Enter}');
  await waitFor(() => expect(api.searchHub).toHaveBeenCalledWith('', saved.url));
  expect(api.addHub).toHaveBeenCalledWith({ label: 'hub.json (2)', url: './hub.json' });
  expect(api.putHubConfig).not.toHaveBeenCalled();
});
