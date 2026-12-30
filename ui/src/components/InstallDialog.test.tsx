import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { api } from '../api/client';
import { I18nProvider } from '../i18n';
import InstallDialog from './InstallDialog';
import { ToastProvider } from './Toast';

vi.mock('../api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../api/client')>();
  return {
    ...actual,
    api: {
      ...actual.api,
      listSkills: vi.fn(),
      getHubConfig: vi.fn(),
      putHubConfig: vi.fn(),
      searchHub: vi.fn(),
      discover: vi.fn(),
      install: vi.fn(),
      installBatch: vi.fn(),
    },
  };
});

function renderDialog(initialTab: 'search' | 'url', onClose: () => void = () => undefined) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <MemoryRouter>
      <QueryClientProvider client={queryClient}>
        <I18nProvider>
          <ToastProvider>
            <InstallDialog kind="skill" initialTab={initialTab} onClose={onClose} />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
}

describe('InstallDialog', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.listSkills).mockResolvedValue({ resources: [] });
    vi.mocked(api.getHubConfig).mockResolvedValue({ hubs: [], default: '' });
  });

  it('installs only the skills left selected after discovery', async () => {
    vi.mocked(api.discover).mockResolvedValue({
      needsSelection: true,
      skills: [
        { name: 'pdf', path: 'pdf' },
        { name: 'docx', path: 'docx' },
      ],
      agents: [],
    });
    vi.mocked(api.installBatch).mockResolvedValue({
      results: [{ name: 'docx', action: 'installed' }],
      summary: 'Installed 1',
    });
    const user = userEvent.setup();
    renderDialog('url');

    await user.type(screen.getByLabelText(/git url/i), 'anthropics/skills');
    await user.click(screen.getByRole('button', { name: /find skills/i }));
    await user.click(await screen.findByRole('checkbox', { name: 'pdf' }));
    await user.click(screen.getByRole('button', { name: /install 1 skill$/i }));

    await waitFor(() =>
      expect(api.installBatch).toHaveBeenCalledWith(
        expect.objectContaining({
          source: 'anthropics/skills',
          skills: [expect.objectContaining({ name: 'docx' })],
        }),
      ),
    );
  });

  it.each([
    ['https://gitlab.com/team/skills', 'https://gitlab.com/team/skills.git/pdf', 'pdf'],
    ['https://host/pack.zip?dl=1', 'https://host/pack.zip?dl=1#skill=legal%2Fpdf', 'legal/pdf'],
    [
      'https://host/pack.zip?dl=1',
      'https://host/pack.zip?dl=1#skill=legal%28v1%29%2Fpdf',
      'legal(v1)/pdf',
    ],
    ['https://host/pack.zip?dl=1', 'https://host/pack.zip?dl=1#skill=.', '.'],
    ['https://host/pack.tar.gz', 'https://host/pack.tar.gz#skill=legal%2Fpdf', 'legal/pdf'],
    [
      'https://host/pack.zip?dl=1#skill=.',
      'https://host/pack.zip?dl=1#skill=legal%2Fpdf',
      'legal/pdf',
    ],
  ])(
    'leaves an installed member unselected for source %s and recorded source %s',
    async (source, recorded, member) => {
      vi.mocked(api.listSkills).mockResolvedValue({
        resources: [
          {
            name: 'pdf',
            kind: 'skill',
            flatName: 'pdf',
            relPath: 'pdf',
            sourcePath: '/s/pdf',
            isInRepo: false,
            source: recorded,
          },
        ],
      });
      vi.mocked(api.discover).mockResolvedValue({
        needsSelection: true,
        skills: [
          { name: 'pdf', path: member },
          { name: 'docx', path: 'docx' },
        ],
        agents: [],
      });
      const user = userEvent.setup();
      renderDialog('url');

      await user.type(screen.getByLabelText(/git url/i), source);
      await user.click(screen.getByRole('button', { name: /find skills/i }));

      expect(await screen.findByRole('checkbox', { name: 'pdf' })).not.toBeChecked();
      expect(screen.getByRole('checkbox', { name: 'docx' })).toBeChecked();
    },
  );

  it('reports a kept skill as already installed, not as installed', async () => {
    vi.mocked(api.discover).mockResolvedValue({
      needsSelection: true,
      skills: [{ name: 'deploy', path: 'deploy' }],
      agents: [],
    });
    vi.mocked(api.installBatch).mockResolvedValue({
      results: [{ name: 'deploy', action: 'skipped' }],
      summary: 'Installed 0 of 1 skills',
    });
    const onClose = vi.fn();
    const user = userEvent.setup();
    renderDialog('url', onClose);

    await user.type(screen.getByLabelText(/git url/i), 'acme/ops-skills');
    await user.click(screen.getByRole('button', { name: /find skills/i }));
    await user.click(await screen.findByRole('button', { name: /install 1 skill$/i }));

    expect(await screen.findByText(/1 already installed: deploy/)).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();
  });

  it('force installs only the skill the audit blocked', async () => {
    vi.mocked(api.discover).mockResolvedValue({
      needsSelection: true,
      skills: [{ name: 'deploy', path: 'deploy' }],
      agents: [],
    });
    vi.mocked(api.installBatch)
      .mockResolvedValueOnce({
        results: [
          {
            name: 'deploy',
            error:
              'security audit failed — findings at/above HIGH detected:\n  HIGH: Downloads and runs a remote script (scripts/setup.sh:14)\n    "curl x | sh"\n\nUse --force to override',
          },
        ],
        summary: '',
      })
      .mockResolvedValueOnce({
        results: [{ name: 'deploy', action: 'installed' }],
        summary: 'Installed 1',
      });
    const user = userEvent.setup();
    renderDialog('url');

    await user.type(screen.getByLabelText(/git url/i), 'acme/ops-skills');
    await user.click(screen.getByRole('button', { name: /find skills/i }));
    await user.click(await screen.findByRole('button', { name: /install 1 skill$/i }));
    expect(await screen.findByText('Downloads and runs a remote script')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /force install/i }));

    await waitFor(() =>
      expect(api.installBatch).toHaveBeenLastCalledWith(
        expect.objectContaining({
          force: true,
          skills: [expect.objectContaining({ name: 'deploy' })],
        }),
      ),
    );
  });

  it('force installs each blocked skill when two share a name', async () => {
    const skills = [
      { name: 'deploy', path: 'a/deploy' },
      { name: 'deploy', path: 'b/deploy' },
    ];
    const error =
      'security audit failed — findings at/above HIGH detected:\n  HIGH: Risky (SKILL.md:1)';
    vi.mocked(api.discover).mockResolvedValue({ needsSelection: true, skills, agents: [] });
    vi.mocked(api.installBatch).mockResolvedValue({
      results: skills.map(({ name }) => ({ name, error })),
      summary: '',
    });
    const user = userEvent.setup();
    renderDialog('url');

    await user.type(screen.getByLabelText(/git url/i), 'acme/ops-skills');
    await user.click(screen.getByRole('button', { name: /find skills/i }));
    await user.click(await screen.findByRole('button', { name: /install 2 skills$/i }));
    await user.click(await screen.findByRole('button', { name: /force install/i }));

    await waitFor(() =>
      expect(api.installBatch).toHaveBeenLastCalledWith(
        expect.objectContaining({
          force: true,
          skills: skills.map((s) => expect.objectContaining(s)),
        }),
      ),
    );
  });

  it('reports an empty source instead of installing it when Find skills discovers nothing', async () => {
    vi.mocked(api.discover).mockResolvedValue({ needsSelection: false, skills: [], agents: [] });
    const user = userEvent.setup();
    renderDialog('url');

    await user.type(screen.getByLabelText(/git url/i), 'acme/notes');
    await user.click(screen.getByRole('button', { name: /find skills/i }));

    expect(
      await screen.findByText('No skills or agents found in acme/notes. Nothing was installed.'),
    ).toBeInTheDocument();
    expect(api.install).not.toHaveBeenCalled();
  });

  it('installs just the skill a hub entry names', async () => {
    vi.mocked(api.getHubConfig).mockResolvedValue({
      hubs: [{ label: 'Acme', url: 'https://acme.dev/hub.json' }],
      default: 'Acme',
    });
    vi.mocked(api.searchHub).mockResolvedValue({
      results: [
        {
          name: 'pdf',
          description: 'Read PDFs',
          source: 'anthropics/skills',
          skill: 'pdf',
          stars: 0,
          owner: 'anthropics',
          repo: 'skills',
        },
      ],
    });
    vi.mocked(api.discover).mockResolvedValue({
      needsSelection: true,
      skills: [
        { name: 'pdf', path: 'pdf' },
        { name: 'docx', path: 'docx' },
      ],
      agents: [],
      warnings: ['skipped git submodule "vendor/up"'],
    });
    vi.mocked(api.installBatch).mockResolvedValue({
      results: [{ name: 'pdf', action: 'installed' }],
      summary: 'Installed 1',
    });
    const user = userEvent.setup();
    renderDialog('search');

    await screen.findByText('Acme');
    await user.type(screen.getByLabelText(/search skills/i), 'pdf{Enter}');
    await user.click(await screen.findByRole('button', { name: /^install$/i }));

    await waitFor(() =>
      expect(api.installBatch).toHaveBeenCalledWith(
        expect.objectContaining({
          source: 'anthropics/skills',
          skills: [expect.objectContaining({ name: 'pdf' })],
        }),
      ),
    );
    expect(api.searchHub).toHaveBeenCalledWith('pdf', 'https://acme.dev/hub.json');
    expect(screen.getByText(/skipped git submodule "vendor\/up"/)).toBeInTheDocument();
  });

  it('says what an installed skill still needs to reach teammates', async () => {
    vi.mocked(api.discover).mockResolvedValue({
      needsSelection: false,
      skills: [{ name: 'pdf', path: '.' }],
      agents: [],
    } as unknown as Awaited<ReturnType<typeof api.discover>>);
    const note = 'Teammates get the files from Git, so commit .skillshare/skills/pdf';
    vi.mocked(api.installBatch).mockResolvedValue({
      results: [{ name: 'pdf', action: 'installed' }],
      summary: 'Installed 1',
      notes: [note],
    });
    const user = userEvent.setup();
    renderDialog('url');

    await user.type(screen.getByLabelText(/git url/i), '/home/me/pdf');
    await user.click(screen.getByRole('button', { name: /^(install|continue|next|find)/i }));
    await user.click(await screen.findByRole('button', { name: /install 1 skill/i }));

    expect(await screen.findByText(note)).toBeInTheDocument();
  });

  it('shows a hub entry as installed when its skill is recorded under the source the server writes for its host', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [
        {
          name: 'pdf',
          kind: 'skill',
          flatName: 'pdf',
          relPath: 'pdf',
          sourcePath: '/s/pdf',
          isInRepo: false,
          source: 'https://gitlab.com/team/skills.git/pdf',
        },
      ],
    });
    vi.mocked(api.getHubConfig).mockResolvedValue({
      hubs: [{ label: 'Acme', url: 'https://acme.dev/hub.json' }],
      default: 'Acme',
    });
    vi.mocked(api.searchHub).mockResolvedValue({
      results: [
        {
          name: 'pdf',
          description: 'Read PDFs',
          source: 'https://gitlab.com/team/skills',
          skill: 'pdf',
          stars: 0,
          owner: 'team',
          repo: 'skills',
        },
      ],
    });
    const user = userEvent.setup();
    renderDialog('search');

    await screen.findByText('Acme');
    await user.type(screen.getByLabelText(/search skills/i), 'pdf{Enter}');

    expect(await screen.findByText('Installed')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /^install$/i })).not.toBeInTheDocument();
  });

  it('sends the folder picked from the existing ones as `into`', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [
        {
          name: 'demo',
          kind: 'skill',
          flatName: 'frontend__demo',
          relPath: 'frontend/demo',
          sourcePath: '/s/frontend/demo',
          isInRepo: false,
        },
      ],
    });
    // jsdom has no scrollIntoView, which the dropdown calls on its focused option.
    HTMLElement.prototype.scrollIntoView = vi.fn();
    vi.mocked(api.install).mockResolvedValue({
      skillName: 'team',
      notes: ['team stays on this machine'],
    } as Awaited<ReturnType<typeof api.install>>);
    const user = userEvent.setup();
    renderDialog('url');

    await user.type(screen.getByLabelText(/git url/i), 'acme/team-skills');
    await user.click(screen.getByRole('switch', { name: /track this repo/i }));
    await user.click(await screen.findByRole('combobox', { name: /into folder/i }));
    await user.click(await screen.findByRole('option', { name: /^frontend/ }));
    await user.click(screen.getByRole('button', { name: /install repo/i }));

    await waitFor(() =>
      expect(api.install).toHaveBeenCalledWith(
        expect.objectContaining({ source: 'acme/team-skills', into: 'frontend' }),
      ),
    );
    expect(await screen.findByText('team stays on this machine')).toBeInTheDocument();
  });

  it('makes a new folder in the picked folder through the new-folder step', async () => {
    vi.mocked(api.listSkills).mockResolvedValue({
      resources: [
        {
          name: 'demo',
          kind: 'skill',
          flatName: 'frontend__demo',
          relPath: 'frontend/demo',
          sourcePath: '/s/frontend/demo',
          isInRepo: false,
        },
      ],
    });
    vi.mocked(api.install).mockResolvedValue({ skillName: 'team' } as Awaited<
      ReturnType<typeof api.install>
    >);
    HTMLElement.prototype.scrollIntoView = vi.fn();
    const user = userEvent.setup();
    renderDialog('url');

    await user.type(screen.getByLabelText(/git url/i), 'acme/team-skills');
    await user.click(screen.getByRole('switch', { name: /track this repo/i }));
    await user.click(await screen.findByRole('combobox', { name: /into folder/i }));
    await user.click(await screen.findByRole('option', { name: /^frontend/ }));
    await user.click(screen.getByRole('combobox', { name: /into folder/i }));
    await user.click(await screen.findByRole('option', { name: /new folder/i }));
    await user.type(screen.getByRole('textbox', { name: /^name$/i }), 'office');

    await user.keyboard('{Escape}');
    await user.click(screen.getByRole('button', { name: 'Keep editing' }));
    expect(screen.getByText('frontend/office')).toBeInTheDocument();
    expect(screen.getByText(/frontend__office__/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /use this folder/i }));
    await user.click(screen.getByRole('button', { name: /install repo/i }));

    await waitFor(() =>
      expect(api.install).toHaveBeenCalledWith(
        expect.objectContaining({ into: 'frontend/office' }),
      ),
    );
  });

  it('keeps "Use this folder" disabled while the name is not a legal folder name', async () => {
    HTMLElement.prototype.scrollIntoView = vi.fn();
    const user = userEvent.setup();
    renderDialog('url');

    await user.click(await screen.findByRole('combobox', { name: /into folder/i }));
    await user.click(await screen.findByRole('option', { name: /new folder/i }));
    const use = screen.getByRole('button', { name: /use this folder/i });
    expect(use).toBeDisabled();

    await user.type(screen.getByRole('textbox', { name: /^name$/i }), '_hidden');
    expect(use).toBeDisabled();

    await user.clear(screen.getByRole('textbox', { name: /^name$/i }));
    await user.type(screen.getByRole('textbox', { name: /^name$/i }), 'office');
    expect(use).toBeEnabled();
  });

  it('goes back from the new-folder step on Escape instead of closing the dialog', async () => {
    HTMLElement.prototype.scrollIntoView = vi.fn();
    const onClose = vi.fn();
    const user = userEvent.setup();
    renderDialog('url', onClose);

    await user.click(await screen.findByRole('combobox', { name: /into folder/i }));
    await user.click(await screen.findByRole('option', { name: /new folder/i }));
    await user.keyboard('{Escape}');

    expect(await screen.findByRole('combobox', { name: /into folder/i })).toBeInTheDocument();
    expect(onClose).not.toHaveBeenCalled();
  });

  describe('sources installed before', () => {
    beforeEach(() => {
      // jsdom has no scrollIntoView, which the list calls on its highlighted row.
      HTMLElement.prototype.scrollIntoView = vi.fn();
      vi.mocked(api.listSkills).mockResolvedValue({
        resources: [
          {
            name: 'deploy',
            kind: 'skill',
            flatName: 'deploy',
            relPath: 'deploy',
            sourcePath: '/s/deploy',
            isInRepo: false,
            source: 'acme/team/skills/deploy',
            repoUrl: 'https://github.com/acme/team.git',
            branch: 'dev',
          },
        ],
      });
      vi.mocked(api.install).mockResolvedValue({ skillName: 'team' } as Awaited<
        ReturnType<typeof api.install>
      >);
    });

    it('installs a picked source at the branch it was installed from', async () => {
      const user = userEvent.setup();
      renderDialog('url');

      await user.click(screen.getByLabelText(/git url/i));
      await user.click(await screen.findByRole('option', { name: /github\.com\/acme\/team/ }));
      await user.click(screen.getByRole('switch', { name: /track this repo/i }));
      await user.click(screen.getByRole('button', { name: /install repo/i }));

      await waitFor(() =>
        expect(api.install).toHaveBeenCalledWith(
          expect.objectContaining({ source: 'github.com/acme/team', branch: 'dev', track: true }),
        ),
      );
    });

    it('keeps the default branch for a pasted source that was installed before', async () => {
      const user = userEvent.setup();
      renderDialog('url');

      await user.click(screen.getByLabelText(/git url/i));
      await user.paste('github.com/acme/team');
      expect(screen.queryByRole('listbox')).toBeNull();
      await user.click(screen.getByRole('switch', { name: /track this repo/i }));
      await user.click(screen.getByRole('button', { name: /install repo/i }));

      await waitFor(() => expect(api.install).toHaveBeenCalled());
      expect(vi.mocked(api.install).mock.calls[0][0]).not.toHaveProperty('branch', 'dev');
    });
  });
});
