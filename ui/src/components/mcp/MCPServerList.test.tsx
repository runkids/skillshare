import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { MCPServer } from '../../api/mcp';
import { I18nProvider } from '../../i18n';
import MCPServerList from './MCPServerList';

const renderList = (onProjects = vi.fn()) =>
  render(
    <I18nProvider>
      <MCPServerList
        rows={[
          {
            name: 'docs',
            server: { url: 'https://docs.example/mcp', targets: ['claude'], global: false },
            cells: {},
          },
        ]}
        targets={['claude']}
        targetsOf={() => ['claude']}
        onToggle={vi.fn()}
        onMenu={vi.fn()}
        users={{ docs: ['/work/api'] }}
        roots={['/work/api', '/work/web']}
        onProjects={onProjects}
      />
    </I18nProvider>,
  );

describe('MCP server list', () => {
  it("saves the projects ticked in a shared server's row together", async () => {
    const user = userEvent.setup();
    const onProjects = vi.fn();
    renderList(onProjects);
    await user.click(screen.getByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('checkbox', { name: '/work/api' }));
    await user.click(screen.getByRole('checkbox', { name: '/work/web' }));
    await user.click(screen.getByRole('button', { name: 'Save' }));
    expect(onProjects).toHaveBeenCalledWith('docs', ['/work/web']);
  });

  it('waits to open any project while another row has unsaved ticks', async () => {
    const user = userEvent.setup();
    const onUnsavedChange = vi.fn();
    const server = { url: 'https://docs.example/mcp', targets: ['claude'], global: false };
    render(
      <I18nProvider>
        <MCPServerList
          rows={[
            { name: 'docs', server, cells: {} },
            { name: 'wiki', server, cells: {} },
          ]}
          targets={['claude']}
          targetsOf={() => ['claude']}
          onToggle={vi.fn()}
          onMenu={vi.fn()}
          users={{ docs: ['/work/api'], wiki: ['/work/api'] }}
          roots={['/work/api', '/work/web']}
          onProjects={vi.fn()}
          onOpenProject={vi.fn()}
          onUnsavedChange={onUnsavedChange}
        />
      </I18nProvider>,
    );
    await user.click(screen.getByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('button', { name: 'Choose which agents get wiki' }));
    await user.click(screen.getAllByRole('checkbox', { name: '/work/web' })[0]);
    for (const button of screen.getAllByRole('button', { name: /MCP tab$/ }))
      expect(button).toBeDisabled();
    expect(onUnsavedChange).toHaveBeenLastCalledWith(true);
  });

  it('keeps reporting unsaved ticks when another list mounts or the dirty list goes away', async () => {
    const user = userEvent.setup();
    const onUnsavedChange = vi.fn();
    const server = { url: 'https://docs.example/mcp', targets: ['claude'], global: false };
    const list = (name: string, rowServer: typeof server) => (
      <MCPServerList
        key={name}
        rows={[{ name, server: rowServer, cells: {} }]}
        targets={['claude']}
        targetsOf={() => ['claude']}
        onToggle={vi.fn()}
        onMenu={vi.fn()}
        users={{ docs: ['/work/api'] }}
        roots={['/work/api', '/work/web']}
        onProjects={vi.fn()}
        onUnsavedChange={onUnsavedChange}
      />
    );
    const { rerender } = render(<I18nProvider>{list('docs', server)}</I18nProvider>);
    await user.click(screen.getByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('checkbox', { name: '/work/web' }));
    rerender(
      <I18nProvider>
        {list('docs', server)}
        {list('everywhere', { ...server, global: true })}
      </I18nProvider>,
    );
    expect(onUnsavedChange).toHaveBeenLastCalledWith(true);
    rerender(<I18nProvider>{list('everywhere', { ...server, global: true })}</I18nProvider>);
    expect(onUnsavedChange).toHaveBeenLastCalledWith(false);
  });

  it('keeps Save off until a tick changes', async () => {
    const user = userEvent.setup();
    renderList();
    await user.click(screen.getByRole('button', { name: 'Choose which agents get docs' }));
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
  });
});

describe('MCP server list targets mode', () => {
  const renderRow = (targets: string[] | undefined, onInherit = vi.fn()) =>
    render(
      <I18nProvider>
        <MCPServerList
          rows={[{ name: 'docs', server: { url: 'https://docs.example/mcp', targets }, cells: {} }]}
          targets={['claude', 'codex']}
          targetsOf={() => targets ?? ['claude']}
          onToggle={vi.fn()}
          onMenu={vi.fn()}
          defaults={['claude']}
          onInherit={onInherit}
        />
      </I18nProvider>,
    );

  it("asks before dropping a row's own targets for the defaults", async () => {
    const user = userEvent.setup();
    const onInherit = vi.fn();
    renderRow(['codex'], onInherit);
    await user.click(screen.getByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('button', { name: 'Use default targets' }));
    expect(onInherit).not.toHaveBeenCalled();
    await user.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Use default targets' }),
    );
    expect(onInherit).toHaveBeenCalledWith('docs');
  });

  it('returns a row with every Agent cleared to the defaults without asking', async () => {
    const user = userEvent.setup();
    const onInherit = vi.fn();
    renderRow([], onInherit);
    await user.click(screen.getByRole('button', { name: 'Choose which agents get docs' }));
    await user.click(screen.getByRole('button', { name: 'Use default targets' }));
    expect(onInherit).toHaveBeenCalledWith('docs');
  });
});

describe('MCP server list Pi exposure', () => {
  const renderPi = (server: Partial<MCPServer>, selected = ['claude', 'pi']) =>
    render(
      <I18nProvider>
        <MCPServerList
          rows={[
            { name: 'docs', server: { url: 'https://docs.example/mcp', ...server }, cells: {} },
          ]}
          targets={['claude', 'pi']}
          targetsOf={() => selected}
          onToggle={vi.fn()}
          onMenu={vi.fn()}
        />
      </I18nProvider>,
    );

  it('shows an exposure other than the default without opening the row', () => {
    renderPi({ piOptions: { exposure: 'direct' } });
    expect(screen.getByText('Pi loads its tools at the start')).toBeInTheDocument();
  });

  it.each([
    ['the default exposure', { piOptions: { exposure: 'codemode' } }, ['pi']],
    ['no exposure', {}, ['pi']],
    ['a server Pi does not get', { piOptions: { exposure: 'direct' } }, ['claude']],
    ['a server turned off in Pi', { piOptions: { exposure: 'direct', enabled: false } }, ['pi']],
    [
      'hidden tools with some allowed',
      { piOptions: { exposure: 'hidden' }, tools: { allow: ['get_*'] } },
      ['pi'],
    ],
    ['a server that is off', { piOptions: { exposure: 'direct' }, disabled: true }, ['pi']],
  ])('shows no exposure note for %s', (_, server, selected) => {
    renderPi(server, selected);
    expect(screen.queryByText(/^Pi(:| loads)|hidden from Pi/)).not.toBeInTheDocument();
  });
});
