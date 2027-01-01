import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, expect, it, vi } from 'vitest';
import { api, type Project, type Skill, type SyncMatrixEntry } from '../../api/client';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import GroupTargets from './GroupTargets';

vi.mock('../../api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      getSyncMatrix: vi.fn(),
      listProjects: vi.fn(),
      setProjectExclude: vi.fn(),
      setTargetExclude: vi.fn(),
    },
  };
});

const pool = ['a', 'b'].map((flatName) => ({ flatName, name: flatName }) as Skill);
const row = (skill: string, target: string, status: SyncMatrixEntry['status']) => ({
  skill,
  target,
  status,
  reason: '',
});
const project = (
  name: string,
  skills: Project['skills'] = { mode: '', include: [], exclude: [] },
) => ({ root: `~/code/${name}`, name, skills, missing: false }) as Project;

beforeEach(() => {
  vi.clearAllMocks();
  // `web` gets both skills, `api` one, and `off` takes none; a target is named `web` as well.
  vi.mocked(api.getSyncMatrix).mockResolvedValue({
    entries: ['a', 'b'].flatMap((s) => [
      row(s, 'web', 'synced'),
      row(s, 'web@claude', 'synced'),
      row(s, 'api@claude', s === 'a' ? 'synced' : 'excluded'),
    ]),
  });
  vi.mocked(api.listProjects).mockResolvedValue({
    projects: [project('web'), project('api'), project('off', null)],
    convertible: [],
    tools: [],
  });
  vi.mocked(api.setProjectExclude).mockResolvedValue({ success: true });
});

async function open() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <I18nProvider>
        <ToastProvider>
          <GroupTargets name="Local" pool={pool} />
        </ToastProvider>
      </I18nProvider>
    </QueryClientProvider>,
  );
  await userEvent.click(await screen.findByRole('button', { name: 'Targets for Local' }));
  const all = await screen.findByRole('menuitemcheckbox', { name: /All projects/ });
  const rows = () => screen.getAllByRole('menuitemcheckbox');
  return {
    all,
    projectRow: (name: string) =>
      rows()
        .filter((r) => r.textContent?.includes(name))
        .at(-1)!,
  };
}

it('sends a partly on project its root to turn on, without asking', async () => {
  const { projectRow } = await open();

  await userEvent.click(projectRow('api'));

  expect(api.setProjectExclude).toHaveBeenCalledWith(['~/code/api'], ['a', 'b'], false);
});

it('turns a project off only after the confirmation, not the target of the same name', async () => {
  const { projectRow } = await open();

  await userEvent.click(projectRow('web'));
  const dialog = await screen.findByRole('dialog', { name: /Stop syncing Local to web/ });
  expect(api.setProjectExclude).not.toHaveBeenCalled();
  await userEvent.click(within(dialog).getByRole('button', { name: 'Stop syncing' }));

  await waitFor(() =>
    expect(api.setProjectExclude).toHaveBeenCalledWith(['~/code/web'], ['a', 'b'], true),
  );
  expect(api.setTargetExclude).not.toHaveBeenCalled();
});

it('turns on with All projects only those that are not on', async () => {
  const { all } = await open();

  await userEvent.click(all);

  expect(api.setProjectExclude).toHaveBeenCalledWith(['~/code/api'], ['a', 'b'], false);
});

it('changes nothing at a locked project', async () => {
  const { projectRow } = await open();

  await userEvent.click(projectRow('off'));

  expect(api.setProjectExclude).not.toHaveBeenCalled();
  expect(screen.queryByRole('dialog', { name: /Stop syncing/ })).not.toBeInTheDocument();
});
