import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api, ApiError } from '../api/client';
import type { Skill, SyncMatrixEntry } from '../api/client';
import { I18nProvider } from '../i18n';
import { ToastProvider } from '../components/Toast';
import {
  byTargetOrProject,
  splitTargets,
  syncedByTarget,
  targetReach,
} from '../lib/resourceGrouping';
import ResourcesPage from './ResourcesPage';

vi.mock('../context/AppContext', () => ({ useAppContext: () => ({ isProjectMode: false }) }));
vi.mock('../api/client', async (load) => {
  const actual = await load<typeof import('../api/client')>();
  // Anything the page asks for that a test does not set up answers with an empty object.
  const stubs: Record<string | symbol, unknown> = {};
  return {
    ...actual,
    api: new Proxy(stubs, { get: (t, k) => (t[k] ??= vi.fn().mockResolvedValue({})) }),
  };
});

const skill = (flatName: string): Skill => ({
  name: flatName,
  kind: 'skill',
  flatName,
  relPath: flatName,
  sourcePath: '',
  isInRepo: false,
});

const entry = (s: string, target: string, status: SyncMatrixEntry['status']): SyncMatrixEntry => ({
  skill: s,
  target,
  status,
  reason: '',
});
// The matrix reports both as 'na': a symlinked folder carries every skill, a target with skills off gets none.
const symlinked = (s: string, target: string): SyncMatrixEntry => ({
  ...entry(s, target, 'na'),
  reasonCode: 'sync_matrix.symlink_filters_not_applicable',
});
const skillsOff = (s: string, target: string) => entry(s, target, 'na');

describe('splitTargets', () => {
  it('groups project targets by project and keeps global tools apart', () => {
    expect(splitTargets(['blog@claude', 'claude', 'codex', 'myapp@claude', 'myapp@codex'])).toEqual(
      {
        global: ['claude', 'codex'],
        projects: [
          ['blog', ['claude']],
          ['myapp', ['claude', 'codex']],
        ],
      },
    );
  });
});

describe('byTargetOrProject', () => {
  it("merges a project's tools into one entry and keeps global targets apart", () => {
    const index = byTargetOrProject(
      new Map([
        ['claude', new Set(['a'])],
        ['blog@claude', new Set(['a'])],
        ['blog@codex', new Set(['b'])],
      ]),
    );

    expect([...index].map(([k, v]) => [k, [...v]])).toEqual([
      ['claude', ['a']],
      ['blog@', ['a', 'b']],
    ]);
  });
});

describe('syncedByTarget', () => {
  it('indexes only entries that are synced and belong to the given items', () => {
    const index = syncedByTarget(
      [skill('a'), skill('b')],
      [
        entry('a', 'claude', 'synced'),
        entry('b', 'claude', 'synced'),
        entry('a', 'cursor', 'not_included'),
        entry('gone', 'codex', 'synced'),
      ],
    );

    expect([...index.keys()]).toEqual(['claude']);
    expect([...index.get('claude')!]).toEqual(['a', 'b']);
  });

  it('counts a symlink-mode target but not one with skills off', () => {
    const index = syncedByTarget([skill('a')], [symlinked('a', 'pi'), skillsOff('a', 'copilot')]);

    expect([...index.keys()]).toEqual(['pi']);
  });
});

describe('targetReach', () => {
  it('lists a symlink-mode target among the targets that get the item', () => {
    expect(
      targetReach([entry('a', 'claude', 'synced'), symlinked('a', 'pi'), skillsOff('a', 'copilot')])
        .synced,
    ).toEqual(['claude', 'pi']);
  });

  it.each([
    ['off', [skillsOff('a', 'copilot')]],
    ['filtered', [skillsOff('a', 'copilot'), entry('a', 'claude', 'excluded')]],
    [null, [symlinked('a', 'pi')]],
    [null, []],
  ] as const)('gives %s as the reason for reaching no target', (none, entries) => {
    expect(targetReach([...entries]).none).toBe(none);
  });

  it('leaves a project with skills off out of the projects the item could reach', () => {
    expect(
      targetReach([skillsOff('a', 'blog@claude'), entry('a', 'app@claude', 'not_included')])
        .reachable,
    ).toEqual(['app']);
  });
});

/* -- Tree view ----------------------------------- */

const at = (relPath: string, extra: Partial<Skill> = {}): Skill => ({
  name: relPath.split('/').pop()!,
  kind: 'skill',
  flatName: relPath.replace(/\//g, '__'),
  relPath,
  sourcePath: '',
  isInRepo: relPath.startsWith('_'),
  ...extra,
});

const SKILLS = [
  at('_repo/plugins/demo/skills/alpha'),
  at('_repo/plugins/demo/skills/beta'),
  at('_repo/skills/gamma'),
  at('local/one'),
  at('local/two', { disabled: true }),
];

function mount(kind: 'skill' | 'agent' = 'skill') {
  render(
    <MemoryRouter initialEntries={['/skills']}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>
          <ToastProvider>
            <ResourcesPage kind={kind} />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
}

/** The tree row whose name reads `name` ("plugins/demo/skills" for a merged row). */
async function row(name: string) {
  await screen.findAllByRole('treeitem');
  const found = screen
    .getAllByRole('treeitem')
    .find((el) => el.querySelector('.nm')?.textContent === name);
  if (!found) throw new Error(`no tree row ${name}`);
  return found;
}

describe('Skills tree view', () => {
  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem('skillshare:skills-view', 'tree');
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({ resources: SKILLS } as Awaited<
      ReturnType<typeof api.listSkills>
    >);
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as unknown as Awaited<
      ReturnType<typeof api.diff>
    >);
    vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 0 });
    vi.mocked(api.listTrash).mockResolvedValue({ items: [] } as unknown as Awaited<
      ReturnType<typeof api.listTrash>
    >);
    vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as unknown as Awaited<
      ReturnType<typeof api.getSyncMatrix>
    >);
    vi.mocked(api.batchToggleResources).mockResolvedValue({
      results: [],
      summary: { updated: 1, unchanged: 0, failed: 0 },
    } as Awaited<ReturnType<typeof api.batchToggleResources>>);
  });

  it('turns every skill of a partly enabled folder on from its switch', async () => {
    mount();
    fireEvent.click(await row('local'));
    fireEvent.click(screen.getByRole('switch', { name: 'local' }));
    await waitFor(() =>
      expect(api.batchToggleResources).toHaveBeenCalledWith(
        ['local__one', 'local__two'],
        true,
        'skill',
      ),
    );
  });

  it('turns every skill of a fully enabled folder off, without asking first', async () => {
    mount();
    fireEvent.click(await row('repo'));
    const sw = screen.getByRole('switch', { name: 'repo' });
    expect(sw).toHaveAttribute('aria-checked', 'true');
    fireEvent.click(sw);
    await waitFor(() =>
      expect(api.batchToggleResources).toHaveBeenCalledWith(
        [
          '_repo__plugins__demo__skills__alpha',
          '_repo__plugins__demo__skills__beta',
          '_repo__skills__gamma',
        ],
        false,
        'skill',
      ),
    );
  });

  it('offers to move a plain folder whole, but not a tracked repo', async () => {
    mount();
    fireEvent.contextMenu(await row('local'));
    expect(await screen.findByRole('menuitem', { name: 'Move whole folder…' })).toBeInTheDocument();
    fireEvent.keyDown(document, { key: 'Escape' });
    fireEvent.contextMenu(await row('repo'));
    expect(await screen.findByRole('menuitem', { name: 'Update repo' })).toBeInTheDocument();
    expect(screen.queryByRole('menuitem', { name: 'Move whole folder…' })).toBeNull();
  });

  it('stops a folder inside a tracked repo syncing to a custom target, after a confirm', async () => {
    // "my-tool" is in no built-in list of tools; the sync matrix names it all the same.
    const names = ['_repo__plugins__demo__skills__alpha', '_repo__plugins__demo__skills__beta'];
    vi.mocked(api.getSyncMatrix).mockResolvedValue({
      entries: names.map((skill) => ({ skill, target: 'my-tool', status: 'synced', reason: '' })),
    } as unknown as Awaited<ReturnType<typeof api.getSyncMatrix>>);
    const user = userEvent.setup();
    mount();
    await user.click(await row('plugins/demo/skills'));
    await user.click(await screen.findByRole('button', { name: /^Targets for / }));
    await user.click(await screen.findByRole('menuitemcheckbox', { name: /my-tool/ }));
    await user.click(await screen.findByRole('button', { name: 'Stop syncing' }));
    await waitFor(() =>
      expect(api.setTargetExclude).toHaveBeenCalledWith(['my-tool'], names, true),
    );
  });
});

describe('Target switches', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('local/one')],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as unknown as Awaited<
      ReturnType<typeof api.diff>
    >);
    vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 0 });
    vi.mocked(api.getSyncMatrix).mockResolvedValue({
      entries: [{ skill: 'local__one', target: 'claude', status: 'synced', reason: '' }],
    } as unknown as Awaited<ReturnType<typeof api.getSyncMatrix>>);
  });

  // A disabled skill syncs nowhere and the panel does not count it, so switching a group off must
  // not leave it excluded for when it is enabled again.
  it('writes only the enabled skills of a group to the exclude list', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('local/one'), at('local/two', { disabled: true })],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.setTargetExclude).mockResolvedValue({ success: true });
    const user = userEvent.setup();
    mount();
    await user.click(await screen.findByRole('button', { name: 'Targets for Local' }));
    await user.click(
      within(await screen.findByRole('dialog', { name: 'Targets for Local' })).getByRole(
        'menuitemcheckbox',
        { name: /claude/ },
      ),
    );
    await user.click(await screen.findByRole('button', { name: 'Stop syncing' }));
    await waitFor(() =>
      expect(api.setTargetExclude).toHaveBeenCalledWith(['claude'], ['local__one'], true),
    );
  });

  // Its own targets field leaves cursor out: no switch can send it there, so the panel offers to
  // remove the limit, as the menu's "All targets" did.
  it('removes the targets limit that keeps a skill out of a target', async () => {
    vi.mocked(api.getSyncMatrix).mockResolvedValue({
      entries: [
        { skill: 'local__one', target: 'claude', status: 'synced', reason: '' },
        {
          skill: 'local__one',
          target: 'cursor',
          status: 'skill_target_mismatch',
          reason: 'claude',
        },
      ],
    } as unknown as Awaited<ReturnType<typeof api.getSyncMatrix>>);
    const user = userEvent.setup();
    mount();
    fireEvent.contextMenu(await screen.findByRole('link', { name: 'one' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Set targets' }));
    const panel = await screen.findByRole('dialog', { name: 'Targets for one' });
    await user.click(within(panel).getByRole('menuitem', { name: /Remove the targets limit/ }));
    expect(api.clearSkillTargets).toHaveBeenCalledWith('local__one');
  });

  it('says once that a command is changing the project, not for every skill', async () => {
    vi.mocked(api.getSyncMatrix).mockResolvedValue({
      entries: ['local__one', 'local__two'].map((skill) => ({
        skill,
        target: 'cursor',
        status: 'skill_target_mismatch',
        reason: 'claude',
      })),
    } as unknown as Awaited<ReturnType<typeof api.getSyncMatrix>>);
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('local/one'), at('local/two')],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.clearSkillTargets).mockRejectedValue(
      new ApiError(409, 'busy', { code: 'project_busy' }),
    );
    const user = userEvent.setup();
    mount();
    await user.click(await screen.findByRole('button', { name: 'Targets for Local' }));
    const panel = await screen.findByRole('dialog', { name: 'Targets for Local' });
    await user.click(within(panel).getByRole('menuitem', { name: /Remove the targets limit/ }));

    const said = await screen.findAllByText(/Another skillshare command is changing/);
    expect(said).toHaveLength(1);
    expect(said[0].textContent?.match(/Another skillshare command/g)).toHaveLength(1);
  });
});

describe('Move to folder', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('local/one'), at('_repo/skills/gamma')],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as unknown as Awaited<
      ReturnType<typeof api.diff>
    >);
    vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 0 });
    vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as unknown as Awaited<
      ReturnType<typeof api.getSyncMatrix>
    >);
  });

  it('opens from the selection bar with the skills that can move', async () => {
    mount();
    fireEvent.click(await screen.findByRole('checkbox', { name: 'one' }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'gamma' }));
    fireEvent.click(screen.getByRole('button', { name: 'Move to folder…' }));
    const dialog = await screen.findByRole('dialog', { name: 'Move to folder' });
    expect(within(dialog).getByText('one')).toBeInTheDocument();
    expect(within(dialog).queryByText('gamma')).toBeNull();
    expect(within(dialog).getByText(/1 selected items stay where they are/)).toBeInTheDocument();
  });

  it('stays disabled while only a tracked-repo skill is selected', async () => {
    mount();
    fireEvent.click(await screen.findByRole('checkbox', { name: 'gamma' }));
    expect(screen.getByRole('button', { name: 'Move to folder…' })).toBeDisabled();
  });
});

describe('Folder view', () => {
  beforeEach(() => {
    localStorage.clear();
    localStorage.setItem('skillshare:resource-filters', '{"skill":{"group":"folder"}}');
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('_drafts/a', { isInRepo: false }), at('drafts/b'), at('_team/c')],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as unknown as Awaited<
      ReturnType<typeof api.diff>
    >);
    vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 0 });
    vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as unknown as Awaited<
      ReturnType<typeof api.getSyncMatrix>
    >);
  });

  it('keeps a plain _ folder apart from its namesake, in headers and the filter', async () => {
    const user = userEvent.setup();
    // jsdom has no scrollIntoView, which the dropdown calls on its focused option.
    HTMLElement.prototype.scrollIntoView = vi.fn();
    mount();
    for (const name of ['_drafts', 'drafts', 'team'])
      expect(await screen.findByRole('button', { name })).toHaveAttribute('aria-expanded');

    await user.click(screen.getByText('Folder', { selector: '[role=combobox] span' }));
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual([
      'All',
      '_drafts (1)',
      'drafts (1)',
      'team (1)',
    ]);
  });
});

describe('Uninstall a package', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('pack'), at('pack/skills/child')],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as unknown as Awaited<
      ReturnType<typeof api.diff>
    >);
    vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 0 });
    vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as unknown as Awaited<
      ReturnType<typeof api.getSyncMatrix>
    >);
    vi.mocked(api.batchUninstall).mockResolvedValue({
      results: [],
      summary: { succeeded: 1, failed: 0 },
    });
  });

  it('sends only the package when its nested skill is selected too', async () => {
    mount();
    fireEvent.click(await screen.findByRole('checkbox', { name: 'Select all' }));
    fireEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Uninstall' }));
    await waitFor(() =>
      expect(api.batchUninstall).toHaveBeenCalledWith({
        names: ['pack'],
        kind: 'skill',
        force: false,
      }),
    );
  });

  it('names a plain _ folder as written in the results', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('_drafts/a', { isInRepo: false }), at('drafts/b')],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.batchUninstall).mockResolvedValue({
      results: [
        { name: '_drafts__a', success: true },
        { name: 'drafts__b', success: false },
      ],
      summary: { succeeded: 1, failed: 1 },
    } as Awaited<ReturnType<typeof api.batchUninstall>>);
    mount();
    fireEvent.click(await screen.findByRole('checkbox', { name: 'Select all' }));
    fireEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Uninstall' }));
    expect(await screen.findByText('_drafts/a')).toBeInTheDocument();
    expect(screen.getByText('drafts/b')).toBeInTheDocument();
  });

  it('still sends the nested skills of a linked folder root, which only unlinks', async () => {
    const link = { linkName: 'team', linkTarget: '/elsewhere/team' };
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('team', link), at('team/skills/child', link)],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    mount();
    fireEvent.click(await screen.findByRole('checkbox', { name: 'Select all' }));
    fireEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Uninstall' }));
    await waitFor(() =>
      expect(api.batchUninstall).toHaveBeenCalledWith({
        names: ['team', 'team__skills__child'],
        kind: 'skill',
        force: false,
      }),
    );
  });

  it('sends the repo of an agent that came with one', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: ['reviewer', 'tutor'].map((name) =>
        at(`_org/${name}.md`, { name, kind: 'agent', isInRepo: true, repoPath: '_org' }),
      ),
    } as Awaited<ReturnType<typeof api.listSkills>>);
    mount('agent');
    fireEvent.click(await screen.findByRole('checkbox', { name: 'reviewer' }));
    fireEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
    const dialog = await screen.findByRole('dialog');
    expect(dialog).toHaveTextContent('Whole repo · 2 agents');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Uninstall' }));
    await waitFor(() =>
      expect(api.batchUninstall).toHaveBeenCalledWith({
        names: ['_org'],
        kind: 'agent',
        force: false,
      }),
    );
  });
});

describe('Select a group', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('local/one'), at('local/two'), at('gamma', { type: 'github' })],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as unknown as Awaited<
      ReturnType<typeof api.diff>
    >);
    vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 0 });
    vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as unknown as Awaited<
      ReturnType<typeof api.getSyncMatrix>
    >);
    vi.mocked(api.batchUninstall).mockResolvedValue({
      results: [],
      summary: { succeeded: 1, failed: 0 },
    });
  });

  /** Uninstalls the selection and returns the names it sent. */
  async function uninstallSelected() {
    fireEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Uninstall' }));
    await waitFor(() => expect(api.batchUninstall).toHaveBeenCalled());
    return vi.mocked(api.batchUninstall).mock.calls[0][0].names;
  }

  it('selects only the skills of the group whose box is ticked', async () => {
    mount();
    fireEvent.click(await screen.findByRole('checkbox', { name: 'Select all in Local' }));
    expect(await uninstallSelected()).toEqual(['local__one', 'local__two']);
  });

  it('keeps the chosen grouping after leaving the page', async () => {
    mount();
    await screen.findByRole('checkbox', { name: 'Select all in Local' });
    fireEvent.click(screen.getByRole('button', { name: 'Group and sort' }));
    fireEvent.click(screen.getByRole('menuitemradio', { name: 'None' }));
    cleanup();

    mount();
    await screen.findByRole('checkbox', { name: 'gamma' });
    expect(screen.queryByRole('checkbox', { name: 'Select all in Local' })).toBeNull();
  });

  it('keeps the rest of the selection when a group box is unticked', async () => {
    mount();
    fireEvent.click(await screen.findByRole('checkbox', { name: 'gamma' }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select all in Local' }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select all in Local' }));
    expect(await uninstallSelected()).toEqual(['gamma']);
  });
});

describe('Agents that share a flat name', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    const agent = (name: string, relPath: string) =>
      at(relPath, { name, kind: 'agent', flatName: 'team__guide.md' });
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [agent('nested', 'team/guide.md'), agent('literal', 'team__guide.md')],
    } as Awaited<ReturnType<typeof api.listSkills>>);
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as unknown as Awaited<
      ReturnType<typeof api.diff>
    >);
    vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 0 });
    vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as unknown as Awaited<
      ReturnType<typeof api.getSyncMatrix>
    >);
    vi.mocked(api.batchUninstall).mockResolvedValue({
      results: [],
      summary: { succeeded: 1, failed: 0 },
    });
  });

  it('uninstalls only the one whose box is ticked', async () => {
    mount('agent');
    fireEvent.click(await screen.findByRole('checkbox', { name: 'nested' }));
    expect(screen.getByRole('checkbox', { name: 'literal' })).not.toBeChecked();
    fireEvent.click(screen.getByRole('button', { name: 'Uninstall' }));
    const dialog = await screen.findByRole('dialog');
    fireEvent.click(within(dialog).getByRole('button', { name: 'Uninstall' }));
    await waitFor(() =>
      expect(api.batchUninstall).toHaveBeenCalledWith({
        names: ['team/guide.md'],
        kind: 'agent',
        force: false,
      }),
    );
  });
});

/** Link folder sits in the menu beside Install. */
async function openLinkFolder() {
  fireEvent.click(await screen.findByRole('button', { name: 'More ways to add' }));
  fireEvent.mouseDown(await screen.findByRole('menuitem', { name: /^Link folder/ }));
}

describe('Link folder', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [] });
    vi.mocked(api.getConfig).mockResolvedValue({
      config: { FollowSourceLinks: false },
      raw: '',
      revision: '',
    });
    vi.mocked(api.createSourceLink).mockResolvedValue({
      path: '/source/_team',
      target: '/work/team',
      kind: 'symlink',
      warning: '',
    });
  });

  it('posts the path, optional name and explicit enable flag and refreshes the list', async () => {
    mount();
    await openLinkFolder();
    fireEvent.change(screen.getByLabelText('Folder path'), { target: { value: '/work/team' } });
    fireEvent.change(screen.getByLabelText('Link name (optional)'), { target: { value: '_team' } });
    fireEvent.click(await screen.findByRole('checkbox', { name: /Enable follow_source_links/ }));
    const calls = vi.mocked(api.listSkills).mock.calls.length;
    fireEvent.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Link folder' }),
    );
    await waitFor(() =>
      expect(api.createSourceLink).toHaveBeenCalledWith({
        path: '/work/team',
        name: '_team',
        enable: true,
      }),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(vi.mocked(api.listSkills).mock.calls.length).toBeGreaterThan(calls);
  });
});

/* -- Folders ------------------------------------- */

describe('Unlink folder', () => {
  const LINKED = [
    at('team/plugins/skills/alpha', {
      isInRepo: false,
      linkName: 'team',
      linkTarget: '/work/team',
    }),
    at('plain/plugins/skills/beta', { isInRepo: false }),
  ];
  const linkedHeader = () =>
    [...document.querySelectorAll<HTMLElement>('.ss-gh, .ss-gl')].find(
      (g) => g.querySelector('b')?.textContent === 'team',
    )!;
  const openUnlink = async () => {
    await screen.findByText('/work/team');
    const user = userEvent.setup();
    await user.click(within(linkedHeader()).getByRole('button', { name: 'Unlink' }));
    return screen.getByRole('dialog', { name: 'Unlink team?' });
  };

  beforeEach(() => {
    localStorage.clear();
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({ resources: LINKED });
    vi.mocked(api.removeSourceLink).mockResolvedValue({ success: true, name: 'team' });
    vi.mocked(api.batchUninstall).mockResolvedValue({
      results: [],
      summary: { succeeded: 1, failed: 0 },
    });
    vi.mocked(api.diff).mockResolvedValue({ diffs: [] } as unknown as Awaited<
      ReturnType<typeof api.diff>
    >);
    vi.mocked(api.listTargets).mockResolvedValue({ targets: [], sourceSkillCount: 0 });
    vi.mocked(api.listTrash).mockResolvedValue({ items: [] } as unknown as Awaited<
      ReturnType<typeof api.listTrash>
    >);
    vi.mocked(api.getSyncMatrix).mockResolvedValue({ entries: [] } as unknown as Awaited<
      ReturnType<typeof api.getSyncMatrix>
    >);
  });

  it.each(['list', 'cards', 'tree'])(
    'unlinks an empty standalone link in %s view',
    async (view) => {
      localStorage.setItem('skillshare:skills-view', view);
      vi.mocked(api.listSkills).mockResolvedValue({
        resources: [],
        sourceLinks: [{ name: 'team', target: '/work/team', available: true }],
      });
      mount();
      await screen.findByText('/work/team');
      const header = view === 'tree' ? await row('team') : linkedHeader();
      if (view === 'tree') fireEvent.click(header);
      expect(within(header).getByText('0 skills')).toBeInTheDocument();
      fireEvent.click(within(header).getByRole('button', { name: 'Unlink' }));
      const dialog = screen.getByRole('dialog', { name: 'Unlink team?' });
      expect(within(dialog).getByText('0 skills')).toBeInTheDocument();
      fireEvent.click(within(dialog).getByRole('button', { name: 'Unlink' }));
      await waitFor(() => expect(api.removeSourceLink).toHaveBeenCalledWith('team'));
      expect(api.batchUninstall).not.toHaveBeenCalled();
    },
  );

  it('opens unlink confirmation from the icon and preserves plain repo actions', async () => {
    const user = userEvent.setup();
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [{ ...LINKED[0], isInRepo: true }, at('_repo/skills/gamma')],
    });
    mount();
    await screen.findByText('/work/team');
    const unlink = within(linkedHeader()).getByRole('button', { name: 'Unlink' });
    await user.hover(unlink);
    expect(await screen.findByRole('tooltip')).toHaveTextContent('Unlink');
    await user.click(unlink);
    expect(screen.getByRole('dialog', { name: 'Unlink team?' })).toBeInTheDocument();
    expect(screen.queryByRole('menu')).toBeNull();
    expect(api.removeSourceLink).not.toHaveBeenCalled();
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }));
    const plain = [...document.querySelectorAll<HTMLElement>('.ss-gh')].find(
      (g) => g.querySelector('b')?.textContent === 'repo',
    )!;
    await user.click(within(plain).getByRole('button', { name: 'Repo actions' }));
    expect(screen.getByRole('menuitem', { name: 'Update repo' })).toBeInTheDocument();
    expect(screen.getByRole('menuitem', { name: 'Uninstall repo' })).toBeInTheDocument();
  });

  it('confirms the target, affected skills and trash recovery before deleting', async () => {
    mount();
    const dialog = await openUnlink();
    expect(within(dialog).getByText('Target')).toBeInTheDocument();
    expect(within(dialog).getByText('/work/team')).toBeInTheDocument();
    expect(within(dialog).getByText('Skills')).toBeInTheDocument();
    expect(within(dialog).getByText('alpha')).toBeInTheDocument();
    expect(
      within(dialog).getByText('These skills leave every target on the next sync.'),
    ).toBeInTheDocument();
    expect(
      within(dialog).getByText(
        'The link is removed from the skills source, and the folder it points at is not touched.',
      ),
    ).toBeInTheDocument();
    expect(
      within(dialog).getByText('The link goes to trash and can be restored from the Trash page.'),
    ).toBeInTheDocument();
    expect(api.removeSourceLink).not.toHaveBeenCalled();
    const calls = vi.mocked(api.listSkills).mock.calls.length;
    fireEvent.click(within(dialog).getByRole('button', { name: 'Unlink' }));
    await waitFor(() => expect(api.removeSourceLink).toHaveBeenCalledWith('team'));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(vi.mocked(api.listSkills).mock.calls.length).toBeGreaterThan(calls);
    expect(screen.getByText('Unlinked team')).toBeInTheDocument();
  });

  it('closes and refreshes a completed unlink with a metadata warning without retrying', async () => {
    const warning = 'Unlinked, but could not update metadata: failed to save metadata';
    vi.mocked(api.removeSourceLink).mockResolvedValue({ success: true, name: 'team', warning });
    mount();
    const dialog = await openUnlink();
    const calls = vi.mocked(api.listSkills).mock.calls.length;
    fireEvent.click(within(dialog).getByRole('button', { name: 'Unlink' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(vi.mocked(api.listSkills).mock.calls.length).toBeGreaterThan(calls);
    expect(
      screen.getByText(/The link was removed, but its install records may remain/),
    ).toBeInTheDocument();
    expect(screen.queryByText('Unlinked team')).not.toBeInTheDocument();
    expect(vi.mocked(api.removeSourceLink).mock.calls).toEqual([['team']]);
  });

  it.each(['actions', 'right-click', 'cards actions', 'cards right-click', 'tree right-click'])(
    'confirms single linked skill uninstall from %s and sends only that skill name',
    async (action) => {
      const user = userEvent.setup();
      vi.mocked(api.listSkills).mockResolvedValue({
        resources: [
          { ...LINKED[0], isInRepo: true },
          at('team/skills/second', { isInRepo: true, linkName: 'team', linkTarget: '/work/team' }),
        ],
      });
      if (action === 'tree right-click') localStorage.setItem('skillshare:skills-view', 'tree');
      else if (action.startsWith('cards')) localStorage.setItem('skillshare:skills-view', 'cards');
      mount();
      if (action === 'tree right-click') fireEvent.contextMenu(await row('alpha'));
      else {
        const item = (await screen.findByRole('link', { name: 'alpha' })).closest(
          '.ss-r, .ss-tile',
        )!;
        if (action.includes('right-click')) fireEvent.contextMenu(item);
        else await user.click(within(item as HTMLElement).getByRole('button', { name: 'Actions' }));
      }
      expect(screen.queryByRole('menuitem', { name: 'Uninstall repo' })).toBeNull();
      await user.click(screen.getByRole('menuitem', { name: 'Uninstall' }));
      const dialog = screen.getByRole('dialog');
      expect(
        within(dialog).getByText(
          'Selected skills are moved out of the linked folder to the trash.',
        ),
      ).toBeInTheDocument();
      expect(within(dialog).getByText('alpha')).toBeInTheDocument();
      expect(within(dialog).queryByText('second')).toBeNull();
      expect(api.batchUninstall).not.toHaveBeenCalled();
      await user.click(within(dialog).getByRole('button', { name: 'Uninstall' }));
      await waitFor(() =>
        expect(api.batchUninstall).toHaveBeenCalledWith({
          names: ['team__plugins__skills__alpha'],
          kind: 'skill',
          force: false,
        }),
      );
    },
  );

  it('preserves whole-repo uninstall confirmation for a plain tracked skill', async () => {
    const user = userEvent.setup();
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [at('_repo/skills/gamma'), at('_repo/skills/other')],
    });
    mount();
    const item = (await screen.findByRole('link', { name: 'gamma' })).closest('.ss-r')!;
    await user.click(within(item as HTMLElement).getByRole('button', { name: 'Actions' }));
    await user.click(screen.getByRole('menuitem', { name: 'Uninstall repo' }));
    expect(within(screen.getByRole('dialog')).getByText(/Whole repo/)).toBeInTheDocument();
    expect(api.batchUninstall).not.toHaveBeenCalled();
  });
});
