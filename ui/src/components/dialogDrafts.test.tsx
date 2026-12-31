import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { expect, it, vi } from 'vitest';
import { I18nProvider } from '../i18n';
import { ToastProvider } from './Toast';
import InstallDialog from './InstallDialog';
import MCPServerDialog from './mcp/MCPServerDialog';
import AddProjectDialog from './projects/AddProjectDialog';
import PluginAddDialog from './plugins/PluginAddDialog';
import { AddExtraDialog } from './extras/AddExtraDialog';

vi.mock('../api/client', async (load) => ({
  ...(await load<typeof import('../api/client')>()),
  api: {
    listSkills: async () => ({ resources: [] }),
    getHubConfig: async () => ({ hubs: [], default: '' }),
  },
}));

it.each(['MCP', 'extra', 'project', 'plugin', 'install'] as const)(
  'protects the %s draft on backdrop and Escape',
  async (kind) => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    const dialogs = {
      MCP: (
        <MCPServerDialog
          defaultTargets={[]}
          existingNames={[]}
          onClose={onClose}
          onSaved={vi.fn()}
        />
      ),
      extra: (
        <AddExtraDialog
          onClose={onClose}
          onCreated={vi.fn()}
          known={[]}
          extensions={[]}
          sharedDir="/shared"
          folders={[]}
        />
      ),
      project: (
        <AddProjectDialog
          tools={[]}
          common={[]}
          existing={[]}
          onClose={onClose}
          onAdded={vi.fn()}
          onScanned={vi.fn()}
        />
      ),
      plugin: <PluginAddDialog onClose={onClose} onPreview={vi.fn()} />,
      install: <InstallDialog initialTab="url" kind="skill" onClose={onClose} />,
    };
    render(
      <MemoryRouter>
        <QueryClientProvider client={new QueryClient()}>
          <I18nProvider>
            <ToastProvider>{dialogs[kind]}</ToastProvider>
          </I18nProvider>
        </QueryClientProvider>
      </MemoryRouter>,
    );
    const input =
      kind === 'extra'
        ? screen.getByPlaceholderText('commands')
        : screen.getByLabelText(/^(Name|Project folder|Repository or folder)$|Git URL/i);
    await user.keyboard('{Escape}');
    expect(onClose).toHaveBeenCalledTimes(1);
    onClose.mockClear();
    await user.type(input, 'draft');
    fireEvent.mouseDown(screen.getByRole('dialog'));
    expect(onClose).not.toHaveBeenCalled();
    const confirm = () => within(screen.getByRole('dialog', { name: 'Unsaved Changes' }));
    await user.click(confirm().getByRole('button', { name: 'Keep editing' }));
    expect(input).toHaveValue('draft');
    await user.keyboard('{Escape}');
    expect(onClose).not.toHaveBeenCalled();
    await user.keyboard('{Escape}');
    expect(input).toHaveValue('draft');
    expect(onClose).not.toHaveBeenCalled();
    await user.keyboard('{Escape}');
    await user.click(confirm().getByRole('button', { name: 'Discard' }));
    expect(onClose).toHaveBeenCalledTimes(1);
  },
);
